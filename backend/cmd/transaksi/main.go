// Layanan transaksi: transfer antarrekenaing dengan idempotensi dan kompensasi.
package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"bank-uts/backend/internal/migrate"
	"bank-uts/backend/internal/platform"
	"bank-uts/backend/internal/rekening"
	"bank-uts/backend/internal/transaksi"
)

type handler struct {
	st  *transaksi.Store
	svc *platform.Service
}

type transferInput struct {
	DariRekeningID int64  `json:"dari_rekening_id"`
	KeRekeningID   int64  `json:"ke_rekening_id"`
	Jumlah         int64  `json:"jumlah"`
	Keterangan     string `json:"keterangan"`
}

func main() {
	svc, err := platform.NewService("transaksi", "8103")
	if err != nil {
		slog.Error("gagal memulai layanan", "error", err.Error())
		os.Exit(1)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	if err := migrate.Run(ctx, svc.DB, svc.Log, "transaksi"); err != nil {
		slog.Error("migrasi gagal", "error", err.Error())
		os.Exit(1)
	}
	cancel()

	h := &handler{st: transaksi.New(svc.DB), svc: svc}
	svc.Mux.HandleFunc("GET /api/transaksi", h.list)
	svc.Mux.HandleFunc("POST /api/transaksi/transfer", h.transfer)
	svc.Mux.HandleFunc("GET /api/transaksi/{id}", h.get)
	_ = svc.Start()
}

func (h *handler) list(w http.ResponseWriter, r *http.Request) {
	limit := 20
	if n, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && n > 0 && n <= 100 {
		limit = n
	}
	items, err := h.st.List(r.Context(), limit)
	if err != nil {
		h.serverError(w, err)
		return
	}
	platform.WriteJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *handler) get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		platform.WriteError(w, http.StatusBadRequest, "BAD_ID", "id tidak valid")
		return
	}
	t, err := h.st.Get(r.Context(), id)
	if err != nil {
		if err == transaksi.ErrNotFound {
			platform.WriteError(w, http.StatusNotFound, "NOT_FOUND", "transaksi tidak ditemukan")
			return
		}
		h.serverError(w, err)
		return
	}
	platform.WriteJSON(w, http.StatusOK, t)
}

func (h *handler) transfer(w http.ResponseWriter, r *http.Request) {
	var in transferInput
	if err := platform.Decode(w, r, &in); err != nil {
		platform.WriteError(w, http.StatusBadRequest, "BAD_JSON", err.Error())
		return
	}
	in.Keterangan = strings.TrimSpace(in.Keterangan)
	e := map[string]string{}
	if in.DariRekeningID <= 0 {
		e["dari_rekening_id"] = "wajib diisi"
	}
	if in.KeRekeningID <= 0 {
		e["ke_rekening_id"] = "wajib diisi"
	}
	if in.DariRekeningID > 0 && in.DariRekeningID == in.KeRekeningID {
		e["ke_rekening_id"] = "rekening asal dan tujuan tidak boleh sama"
	}
	if in.Jumlah <= 0 {
		e["jumlah"] = "jumlah harus lebih dari 0"
	}
	if len(in.Keterangan) > 255 {
		e["keterangan"] = "keterangan maksimal 255 karakter"
	}
	if len(e) > 0 {
		platform.WriteValidation(w, e)
		return
	}

	// Idempotensi: permintaan dengan kunci sama mengembalikan respons lama.
	kunci := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	if kunci != "" {
		lama, ada, err := h.st.Idempotensi(r.Context(), kunci)
		if err != nil {
			h.serverError(w, err)
			return
		}
		if ada {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.Header().Set("Idempotent-Replay", "true")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(lama)
			return
		}
	}

	peer := strings.TrimRight(h.svc.PeerURL("rekening"), "/")
	var asal, tujuan rekening.Rekening
	if err := platform.CallGETWithRetry(r.Context(), peer+"/api/rekening/"+strconv.FormatInt(in.DariRekeningID, 10), &asal); err != nil {
		h.svc.PublishAudit(r.Context(), "transfer.gagal", "transaksi", "", nil, in, "gagal")
		h.remoteError(w, err, "rekening asal")
		return
	}
	if err := platform.CallGETWithRetry(r.Context(), peer+"/api/rekening/"+strconv.FormatInt(in.KeRekeningID, 10), &tujuan); err != nil {
		h.svc.PublishAudit(r.Context(), "transfer.gagal", "transaksi", "", nil, in, "gagal")
		h.remoteError(w, err, "rekening tujuan")
		return
	}
	if asal.Saldo < in.Jumlah {
		h.svc.PublishAudit(r.Context(), "transfer.gagal", "transaksi", "", asal, in, "gagal")
		platform.WriteError(w, http.StatusUnprocessableEntity, "SALDO_KURANG", "saldo rekening asal tidak cukup")
		return
	}

	// Debit tidak di-retry (bukan operasi idempoten).
	if kode, err := platform.CallJSON(r.Context(), http.MethodPost, peer+"/api/rekening/"+strconv.FormatInt(in.DariRekeningID, 10)+"/debit", map[string]int64{"jumlah": in.Jumlah}, nil, nil); err != nil || kode >= 400 {
		h.svc.PublishAudit(r.Context(), "transfer.gagal", "transaksi", "", nil, in, "gagal")
		platform.WriteError(w, http.StatusBadGateway, "DEBIT_GAGAL", "debit rekening asal gagal")
		h.svc.Log.Warn("debit gagal", "error", errString(err), "status", kode)
		return
	}
	// Kredit tujuan; bila gagal, kompensasi: kembalikan dana ke rekening asal.
	if kode, err := platform.CallJSON(r.Context(), http.MethodPost, peer+"/api/rekening/"+strconv.FormatInt(in.KeRekeningID, 10)+"/kredit", map[string]int64{"jumlah": in.Jumlah}, nil, nil); err != nil || kode >= 400 {
		_, _ = platform.CallJSON(context.Background(), http.MethodPost, peer+"/api/rekening/"+strconv.FormatInt(in.DariRekeningID, 10)+"/kredit", map[string]int64{"jumlah": in.Jumlah}, nil, nil)
		h.svc.Log.Error("kredit gagal, dana dikembalikan", "error", errString(err), "status", kode)
		if t, e2 := h.st.Simpan(r.Context(), transaksi.Transaksi{
			DariRekeningID: in.DariRekeningID, KeRekeningID: in.KeRekeningID, Jumlah: in.Jumlah,
			Keterangan: in.Keterangan, Status: "gagal", RequestID: platform.RequestID(r.Context()),
		}); e2 == nil {
			h.svc.PublishAudit(r.Context(), "transfer.gagal", "transaksi", strconv.FormatInt(t.ID, 10), nil, in, "gagal")
		}
		platform.WriteError(w, http.StatusBadGateway, "TRANSFER_GAGAL", "transfer gagal; saldo rekening asal sudah dikembalikan")
		return
	}

	t, err := h.st.Simpan(r.Context(), transaksi.Transaksi{
		DariRekeningID: in.DariRekeningID, KeRekeningID: in.KeRekeningID, Jumlah: in.Jumlah,
		Keterangan: in.Keterangan, Status: "sukses", RequestID: platform.RequestID(r.Context()),
	})
	if err != nil {
		h.serverError(w, err)
		return
	}

	// Alur event-driven: notifikasi bereaksi terhadap event ini.
	if err := h.svc.Bus.Publish(r.Context(), "transfer.completed", platform.TransferEvent{
		TransaksiID: t.ID, DariRekeningID: t.DariRekeningID, KeRekeningID: t.KeRekeningID,
		Jumlah: t.Jumlah, RequestID: t.RequestID, Waktu: t.CreatedAt,
	}); err != nil {
		h.svc.Log.Warn("gagal publish event transfer", "error", err.Error())
	}

	if kunci != "" {
		if err := h.st.SimpanIdempotensi(r.Context(), kunci, t.ID, map[string]any{"transaksi": t}); err != nil {
			h.svc.Log.Warn("gagal menyimpan kunci idempotensi", "error", err.Error())
		}
	}
	h.svc.PublishAudit(r.Context(), "transfer.sukses", "transaksi", strconv.FormatInt(t.ID, 10), nil, t, "sukses")
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"transaksi": t})
}

func (h *handler) remoteError(w http.ResponseWriter, err error, sumber string) {
	if err == platform.ErrNotFoundRemote {
		platform.WriteError(w, http.StatusNotFound, "REKENING_TIDAK_ADA", sumber+" tidak ditemukan")
		return
	}
	platform.WriteError(w, http.StatusBadGateway, "REKENING_SERVICE_GAGAL", "layanan rekening tidak dapat dihubungi: "+err.Error())
}

func (h *handler) serverError(w http.ResponseWriter, err error) {
	h.svc.Log.Error("kesalahan server", "error", err.Error())
	platform.WriteError(w, http.StatusInternalServerError, "INTERNAL", "terjadi kesalahan pada server")
}

func errString(err error) string {
	if err == nil {
		return "-"
	}
	return err.Error()
}

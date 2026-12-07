// Layanan rekening: buka rekening, setor, debit/kredit (dipanggil layanan transaksi).
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"bank-uts/backend/internal/migrate"
	"bank-uts/backend/internal/platform"
	"bank-uts/backend/internal/rekening"
)

type handler struct {
	st  *rekening.Store
	svc *platform.Service
}

type bukaInput struct {
	NasabahID int64  `json:"nasabah_id"`
	Jenis     string `json:"jenis"`
	SaldoAwal int64  `json:"saldo_awal"`
}

type mutasiInput struct {
	Jumlah int64 `json:"jumlah"`
}

func main() {
	svc, err := platform.NewService("rekening", "8102")
	if err != nil {
		slog.Error("gagal memulai layanan", "error", err.Error())
		os.Exit(1)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	if err := migrate.Run(ctx, svc.DB, svc.Log, "rekening"); err != nil {
		slog.Error("migrasi gagal", "error", err.Error())
		os.Exit(1)
	}
	cancel()

	h := &handler{st: rekening.New(svc.DB), svc: svc}
	svc.Mux.HandleFunc("GET /api/rekening", h.list)
	svc.Mux.HandleFunc("POST /api/rekening", h.buka)
	svc.Mux.HandleFunc("GET /api/rekening/{id}", h.get)
	svc.Mux.HandleFunc("POST /api/rekening/{id}/setor", h.setor)
	svc.Mux.HandleFunc("POST /api/rekening/{id}/debit", h.debit)
	svc.Mux.HandleFunc("POST /api/rekening/{id}/kredit", h.kredit)
	_ = svc.Start()
}

func (h *handler) list(w http.ResponseWriter, r *http.Request) {
	nasabahID, _ := strconv.ParseInt(r.URL.Query().Get("nasabah_id"), 10, 64)
	items, err := h.st.List(r.Context(), nasabahID)
	if err != nil {
		h.serverError(w, err)
		return
	}
	platform.WriteJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *handler) get(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	rek, err := h.st.Get(r.Context(), id)
	if err != nil {
		h.storeError(w, err)
		return
	}
	platform.WriteJSON(w, http.StatusOK, rek)
}

func (h *handler) buka(w http.ResponseWriter, r *http.Request) {
	var in bukaInput
	if err := platform.Decode(w, r, &in); err != nil {
		platform.WriteError(w, http.StatusBadRequest, "BAD_JSON", err.Error())
		return
	}
	in.Jenis = strings.TrimSpace(strings.ToLower(in.Jenis))
	if in.Jenis == "" {
		in.Jenis = "tabungan"
	}
	e := map[string]string{}
	if in.NasabahID <= 0 {
		e["nasabah_id"] = "wajib diisi"
	}
	if in.Jenis != "tabungan" && in.Jenis != "wadiah" && in.Jenis != "pembiayaan" {
		e["jenis"] = "jenis harus tabungan, wadiah, atau pembiayaan"
	}
	if in.SaldoAwal < 0 {
		e["saldo_awal"] = "saldo awal tidak boleh negatif"
	}
	if len(e) > 0 {
		platform.WriteValidation(w, e)
		return
	}

	// Pastikan nasabah benar-benar ada (GET idempoten: timeout + retry).
	var n map[string]any
	url := strings.TrimRight(h.svc.PeerURL("nasabah"), "/") + "/api/nasabah/" + strconv.FormatInt(in.NasabahID, 10)
	if err := platform.CallGETWithRetry(r.Context(), url, &n); err != nil {
		if errors.Is(err, platform.ErrNotFoundRemote) {
			platform.WriteError(w, http.StatusNotFound, "NASABAH_TIDAK_ADA", "nasabah tidak ditemukan")
		} else {
			platform.WriteError(w, http.StatusBadGateway, "NASABAH_SERVICE_GAGAL", "layanan nasabah tidak dapat dihubungi: "+err.Error())
		}
		return
	}

	rek, err := h.st.Buka(r.Context(), in.NasabahID, in.Jenis, in.SaldoAwal)
	if err != nil {
		h.serverError(w, err)
		return
	}
	h.svc.PublishAudit(r.Context(), "rekening.buka", "rekening", strconv.FormatInt(rek.ID, 10), nil, rek, "sukses")
	platform.WriteJSON(w, http.StatusCreated, rek)
}

func (h *handler) setor(w http.ResponseWriter, r *http.Request)  { h.mutasi(w, r, 1, "rekening.setor") }
func (h *handler) kredit(w http.ResponseWriter, r *http.Request) { h.mutasi(w, r, 1, "rekening.kredit") }
func (h *handler) debit(w http.ResponseWriter, r *http.Request)  { h.mutasi(w, r, -1, "rekening.debit") }

func (h *handler) mutasi(w http.ResponseWriter, r *http.Request, arah int, aksi string) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	var in mutasiInput
	if err := platform.Decode(w, r, &in); err != nil {
		platform.WriteError(w, http.StatusBadRequest, "BAD_JSON", err.Error())
		return
	}
	if in.Jumlah <= 0 {
		platform.WriteValidation(w, map[string]string{"jumlah": "jumlah harus lebih dari 0"})
		return
	}
	lama, err := h.st.Get(r.Context(), id)
	if err != nil {
		h.storeError(w, err)
		return
	}
	rek, err := h.st.Mutasi(r.Context(), id, in.Jumlah*int64(arah))
	if err != nil {
		h.storeError(w, err)
		return
	}
	h.svc.PublishAudit(r.Context(), aksi, "rekening", strconv.FormatInt(id, 10), lama, rek, "sukses")
	platform.WriteJSON(w, http.StatusOK, rek)
}

func (h *handler) storeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, rekening.ErrNotFound):
		platform.WriteError(w, http.StatusNotFound, "NOT_FOUND", "rekening tidak ditemukan")
	case errors.Is(err, rekening.ErrSaldoKurang):
		platform.WriteError(w, http.StatusUnprocessableEntity, "SALDO_KURANG", "saldo tidak cukup")
	case errors.Is(err, rekening.ErrRekeningTutup):
		platform.WriteError(w, http.StatusConflict, "REKENING_TIDAK_AKTIF", "rekening tidak aktif")
	default:
		h.serverError(w, err)
	}
}

func (h *handler) serverError(w http.ResponseWriter, err error) {
	h.svc.Log.Error("kesalahan server", "error", err.Error())
	platform.WriteError(w, http.StatusInternalServerError, "INTERNAL", "terjadi kesalahan pada server")
}

func parseID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		platform.WriteError(w, http.StatusBadRequest, "BAD_ID", "id harus bilangan bulat positif")
		return 0, false
	}
	return id, true
}

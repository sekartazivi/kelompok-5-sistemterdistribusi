// Layanan notifikasi: konsumen event "transfer.completed".
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"time"

	"bank-uts/backend/internal/migrate"
	"bank-uts/backend/internal/notifikasi"
	"bank-uts/backend/internal/platform"
)

func main() {
	svc, err := platform.NewService("notifikasi", "8104")
	if err != nil {
		slog.Error("gagal memulai layanan", "error", err.Error())
		os.Exit(1)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	if err := migrate.Run(ctx, svc.DB, svc.Log, "notifikasi"); err != nil {
		slog.Error("migrasi gagal", "error", err.Error())
		os.Exit(1)
	}
	cancel()

	st := notifikasi.New(svc.DB)

	// Subscriber event transfer: membuat notifikasi untuk tiap transfer sukses.
	err = svc.Bus.Subscribe("transfer.completed", "notifikasi", func(data []byte) {
		var ev platform.TransferEvent
		if err := platform.DecodeEvent(data, &ev); err != nil {
			svc.Log.Warn("event tidak valid", "error", err.Error())
			return
		}
		n := notifikasi.Notifikasi{
			TransaksiID: ev.TransaksiID,
			Pesan: fmt.Sprintf("Transfer #%d berhasil: rekening %d -> %d sebesar Rp%s",
				ev.TransaksiID, ev.DariRekeningID, ev.KeRekeningID, rupiah(ev.Jumlah)),
		}
		if err := st.Simpan(context.Background(), n); err != nil {
			svc.Log.Error("gagal menyimpan notifikasi", "error", err.Error())
			return
		}
		svc.Log.Info("notifikasi dibuat", "transaksi_id", ev.TransaksiID, "request_id", ev.RequestID)
	})
	if err != nil {
		slog.Error("gagal subscribe", "error", err.Error())
		os.Exit(1)
	}

	svc.Mux.HandleFunc("GET /api/notifikasi", func(w http.ResponseWriter, r *http.Request) {
		limit := 20
		if n, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && n > 0 && n <= 100 {
			limit = n
		}
		items, err := st.List(r.Context(), limit)
		if err != nil {
			svc.Log.Error("gagal membaca notifikasi", "error", err.Error())
			platform.WriteError(w, http.StatusInternalServerError, "INTERNAL", "terjadi kesalahan pada server")
			return
		}
		platform.WriteJSON(w, http.StatusOK, map[string]any{"items": items})
	})
	_ = svc.Start()
}

func rupiah(n int64) string {
	s := strconv.FormatInt(n, 10)
	out := ""
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			out += "."
		}
		out += string(c)
	}
	return out
}

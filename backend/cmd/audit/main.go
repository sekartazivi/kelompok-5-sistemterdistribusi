// Layanan audit: konsumen event "audit.events" dan penyimpan audit trail append-only.
package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"bank-uts/backend/internal/audit"
	"bank-uts/backend/internal/migrate"
	"bank-uts/backend/internal/platform"
)

func main() {
	svc, err := platform.NewService("audit", "8105")
	if err != nil {
		slog.Error("gagal memulai layanan", "error", err.Error())
		os.Exit(1)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	if err := migrate.Run(ctx, svc.DB, svc.Log, "audit"); err != nil {
		slog.Error("migrasi gagal", "error", err.Error())
		os.Exit(1)
	}
	cancel()

	st := audit.New(svc.DB)

	err = svc.Bus.Subscribe("audit.events", "audit", func(data []byte) {
		var e audit.Entry
		if err := json.Unmarshal(data, &e); err != nil {
			svc.Log.Warn("event audit tidak valid", "error", err.Error())
			return
		}
		if err := st.Simpan(context.Background(), e); err != nil {
			svc.Log.Error("gagal menyimpan audit", "error", err.Error())
			return
		}
		svc.Log.Info("audit tersimpan", "action", e.Action, "service", e.Service, "request_id", e.RequestID)
	})
	if err != nil {
		slog.Error("gagal subscribe", "error", err.Error())
		os.Exit(1)
	}

	svc.Mux.HandleFunc("GET /api/audit", func(w http.ResponseWriter, r *http.Request) {
		limit := 30
		if n, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && n > 0 && n <= 200 {
			limit = n
		}
		requestID := strings.TrimSpace(r.URL.Query().Get("request_id"))
		items, err := st.List(r.Context(), limit, requestID)
		if err != nil {
			svc.Log.Error("gagal membaca audit", "error", err.Error())
			platform.WriteError(w, http.StatusInternalServerError, "INTERNAL", "terjadi kesalahan pada server")
			return
		}
		platform.WriteJSON(w, http.StatusOK, map[string]any{"items": items})
	})

	// Login dicatat sebagai aksi penting pada audit trail (siapa, kapan, dari mana).
	svc.Mux.HandleFunc("POST /api/audit/login", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Actor string `json:"actor"`
		}
		if err := platform.Decode(w, r, &in); err != nil {
			platform.WriteError(w, http.StatusBadRequest, "BAD_JSON", err.Error())
			return
		}
		in.Actor = strings.TrimSpace(in.Actor)
		if in.Actor == "" {
			platform.WriteValidation(w, map[string]string{"actor": "nama pengguna wajib diisi"})
			return
		}
		e := audit.Entry{
			RequestID: platform.RequestID(r.Context()),
			Service:   "gateway",
			Actor:     in.Actor,
			SourceIP:  r.RemoteAddr,
			Action:    "login",
			Entity:    "session",
			EntityID:  in.Actor,
			Outcome:   "sukses",
		}
		if err := st.Simpan(r.Context(), e); err != nil {
			svc.Log.Error("gagal menyimpan audit login", "error", err.Error())
			platform.WriteError(w, http.StatusInternalServerError, "INTERNAL", "terjadi kesalahan pada server")
			return
		}
		platform.WriteJSON(w, http.StatusCreated, e)
	})
	_ = svc.Start()
}

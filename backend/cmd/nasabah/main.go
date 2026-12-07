// Layanan nasabah: CRUD data nasabah bank syariah.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"bank-uts/backend/internal/migrate"
	"bank-uts/backend/internal/nasabah"
	"bank-uts/backend/internal/platform"
)

type handler struct {
	st  *nasabah.Store
	svc *platform.Service
}

func main() {
	svc, err := platform.NewService("nasabah", "8101")
	if err != nil {
		slog.Error("gagal memulai layanan", "error", err.Error())
		os.Exit(1)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	if err := migrate.Run(ctx, svc.DB, svc.Log, "nasabah"); err != nil {
		slog.Error("migrasi gagal", "error", err.Error())
		os.Exit(1)
	}
	cancel()

	h := &handler{st: nasabah.New(svc.DB), svc: svc}
	svc.Mux.HandleFunc("GET /api/nasabah", h.list)
	svc.Mux.HandleFunc("POST /api/nasabah", h.create)
	svc.Mux.HandleFunc("GET /api/nasabah/{id}", h.get)
	svc.Mux.HandleFunc("PUT /api/nasabah/{id}", h.update)
	svc.Mux.HandleFunc("DELETE /api/nasabah/{id}", h.delete)
	_ = svc.Start()
}

func (h *handler) list(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	page := atoiDefault(r.URL.Query().Get("page"), 1)
	if page < 1 {
		page = 1
	}
	limit := atoiDefault(r.URL.Query().Get("limit"), 10)
	if limit < 1 || limit > 100 {
		limit = 10
	}
	items, total, err := h.st.List(r.Context(), q, page, limit)
	if err != nil {
		h.serverError(w, err)
		return
	}
	platform.WriteJSON(w, http.StatusOK, map[string]any{"items": items, "total": total, "page": page, "limit": limit})
}

func (h *handler) get(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	n, err := h.st.Get(r.Context(), id)
	if err != nil {
		h.storeError(w, err)
		return
	}
	platform.WriteJSON(w, http.StatusOK, n)
}

func (h *handler) create(w http.ResponseWriter, r *http.Request) {
	var in nasabah.Input
	if err := platform.Decode(w, r, &in); err != nil {
		platform.WriteError(w, http.StatusBadRequest, "BAD_JSON", err.Error())
		return
	}
	if fields := validate(&in); len(fields) > 0 {
		platform.WriteValidation(w, fields)
		return
	}
	n, err := h.st.Create(r.Context(), in)
	if err != nil {
		h.storeError(w, err)
		return
	}
	h.svc.PublishAudit(r.Context(), "nasabah.create", "nasabah", strconv.FormatInt(n.ID, 10), nil, n, "sukses")
	w.Header().Set("Location", "/api/nasabah/"+strconv.FormatInt(n.ID, 10))
	platform.WriteJSON(w, http.StatusCreated, n)
}

func (h *handler) update(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	lama, err := h.st.Get(r.Context(), id)
	if err != nil {
		h.storeError(w, err)
		return
	}
	var in nasabah.Input
	if err := platform.Decode(w, r, &in); err != nil {
		platform.WriteError(w, http.StatusBadRequest, "BAD_JSON", err.Error())
		return
	}
	if fields := validate(&in); len(fields) > 0 {
		platform.WriteValidation(w, fields)
		return
	}
	n, err := h.st.Update(r.Context(), id, in)
	if err != nil {
		h.storeError(w, err)
		return
	}
	h.svc.PublishAudit(r.Context(), "nasabah.update", "nasabah", strconv.FormatInt(id, 10), lama, n, "sukses")
	platform.WriteJSON(w, http.StatusOK, n)
}

func (h *handler) delete(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	lama, err := h.st.Get(r.Context(), id)
	if err != nil {
		h.storeError(w, err)
		return
	}
	if err := h.st.Delete(r.Context(), id); err != nil {
		h.storeError(w, err)
		return
	}
	h.svc.PublishAudit(r.Context(), "nasabah.delete", "nasabah", strconv.FormatInt(id, 10), lama, nil, "sukses")
	w.WriteHeader(http.StatusNoContent)
}

func (h *handler) storeError(w http.ResponseWriter, err error) {
	var conflict *nasabah.ConflictError
	switch {
	case errors.Is(err, nasabah.ErrNotFound):
		platform.WriteError(w, http.StatusNotFound, "NOT_FOUND", "nasabah tidak ditemukan")
	case errors.As(err, &conflict):
		platform.WriteJSON(w, http.StatusConflict, map[string]any{"error": map[string]any{
			"code": "CONFLICT", "message": conflict.Error(),
			"fields": map[string]string{conflict.Field: conflict.Error()},
		}})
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

func atoiDefault(s string, def int) int {
	if n, err := strconv.Atoi(s); err == nil {
		return n
	}
	return def
}

var (
	reNIK   = regexp.MustCompile(`^\d{16}$`)
	reEmail = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)
	reHP    = regexp.MustCompile(`^(\+62|62|0)8[1-9][0-9]{6,11}$`)
)

func validate(in *nasabah.Input) map[string]string {
	in.Nama = strings.TrimSpace(in.Nama)
	in.NIK = strings.TrimSpace(in.NIK)
	in.Email = strings.TrimSpace(strings.ToLower(in.Email))
	in.NoHP = strings.TrimSpace(in.NoHP)
	in.Alamat = strings.TrimSpace(in.Alamat)
	in.TanggalLahir = strings.TrimSpace(in.TanggalLahir)
	in.Status = strings.TrimSpace(strings.ToLower(in.Status))
	if in.Status == "" {
		in.Status = "aktif"
	}

	e := map[string]string{}
	if n := utf8.RuneCountInString(in.Nama); n < 3 || n > 100 {
		e["nama"] = "nama harus 3-100 karakter"
	}
	if !reNIK.MatchString(in.NIK) {
		e["nik"] = "NIK harus 16 digit angka"
	}
	if len(in.Email) > 150 || !reEmail.MatchString(in.Email) {
		e["email"] = "format email tidak valid"
	}
	if !reHP.MatchString(in.NoHP) {
		e["no_hp"] = "nomor HP Indonesia, contoh 081234567890"
	}
	if utf8.RuneCountInString(in.Alamat) > 255 {
		e["alamat"] = "alamat maksimal 255 karakter"
	}
	t, err := time.Parse("2006-01-02", in.TanggalLahir)
	switch {
	case err != nil:
		e["tanggal_lahir"] = "format tanggal harus YYYY-MM-DD"
	case t.After(time.Now()):
		e["tanggal_lahir"] = "tanggal lahir tidak boleh di masa depan"
	case umur(t, time.Now()) < 17:
		e["tanggal_lahir"] = "nasabah minimal berumur 17 tahun"
	}
	if in.Status != "aktif" && in.Status != "nonaktif" {
		e["status"] = "status harus aktif atau nonaktif"
	}
	return e
}

func umur(lahir, sekarang time.Time) int {
	u := sekarang.Year() - lahir.Year()
	if sekarang.YearDay() < lahir.YearDay() {
		u--
	}
	return u
}

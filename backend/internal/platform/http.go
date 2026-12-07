package platform

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"
)

type ctxKey string

const (
	reqIDKey  ctxKey = "request_id"
	actorKey  ctxKey = "actor"
	remoteKey ctxKey = "remote_addr"
)

func RequestID(ctx context.Context) string {
	v, _ := ctx.Value(reqIDKey).(string)
	return v
}

// RemoteAddr mengembalikan alamat asal permintaan (dipakai audit trail "dari mana").
func RemoteAddr(ctx context.Context) string {
	v, _ := ctx.Value(remoteKey).(string)
	return v
}

func Actor(ctx context.Context) string {
	v, _ := ctx.Value(actorKey).(string)
	if v == "" {
		return "teller"
	}
	return v
}

func NewRequestID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.ResponseWriter.Write(b)
}

// Middleware meneruskan X-Request-Id (dari nginx) atau membuat id baru,
// lalu mencatat satu baris log JSON per permintaan.
func Middleware(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			id := r.Header.Get("X-Request-Id")
			if id == "" {
				id = NewRequestID()
			}
			actor := r.Header.Get("X-Actor")
			if actor == "" {
				actor = "teller"
			}
			w.Header().Set("X-Request-Id", id)
			ctx := context.WithValue(r.Context(), reqIDKey, id)
			ctx = context.WithValue(ctx, actorKey, actor)
			ctx = context.WithValue(ctx, remoteKey, r.RemoteAddr)
			sw := &statusWriter{ResponseWriter: w}
			start := time.Now()
			next.ServeHTTP(sw, r.WithContext(ctx))
			log.LogAttrs(ctx, slog.LevelInfo, "http_request",
				slog.String("service", logService),
				slog.String("request_id", id),
				slog.String("actor", actor),
				slog.String("method", r.Method),
				slog.String("path", r.URL.Path),
				slog.String("query", r.URL.RawQuery),
				slog.Int("status", sw.status),
				slog.Float64("duration_ms", float64(time.Since(start).Microseconds())/1000.0),
				slog.String("remote_addr", r.RemoteAddr),
			)
		})
	}
}

// logService diisi lewat SetServiceName agar setiap log memuat nama layanan.
var logService = "service"

func SetServiceName(nama string) { logService = nama }

func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func WriteError(w http.ResponseWriter, status int, code, msg string) {
	WriteJSON(w, status, map[string]any{"error": map[string]any{"code": code, "message": msg}})
}

func WriteValidation(w http.ResponseWriter, fields map[string]string) {
	WriteJSON(w, http.StatusBadRequest, map[string]any{
		"error": map[string]any{"code": "VALIDATION_ERROR", "message": "data tidak valid", "fields": fields},
	})
}

func Decode(w http.ResponseWriter, r *http.Request, v any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}

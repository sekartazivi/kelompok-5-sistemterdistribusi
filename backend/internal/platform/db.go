package platform

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// OpenDB membuka koneksi PostgreSQL dan menunggu sampai database siap.
func OpenDB(ctx context.Context, url string, log *slog.Logger) (*sql.DB, error) {
	if url == "" {
		return nil, fmt.Errorf("DATABASE_URL wajib diisi")
	}
	db, err := sql.Open("pgx", url)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(10)
	db.SetConnMaxLifetime(30 * time.Minute)

	var pingErr error
	for i := 1; i <= 10; i++ {
		pingErr = db.PingContext(ctx)
		if pingErr == nil {
			return db, nil
		}
		log.Warn("menunggu database siap", "percobaan", i, "error", pingErr.Error())
		time.Sleep(2 * time.Second)
	}
	return nil, fmt.Errorf("database tidak dapat dihubungi: %w", pingErr)
}

// Health mengembalikan handler /healthz yang mengecek database dan (opsional) NATS.
func Health(db *sql.DB, bus *Bus) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		hasil := map[string]string{"status": "ok"}
		kode := http.StatusOK
		if err := db.PingContext(ctx); err != nil {
			hasil["db"] = "error"
			kode = http.StatusServiceUnavailable
		} else {
			hasil["db"] = "ok"
		}
		if bus != nil {
			if err := bus.Ping(ctx); err != nil {
				hasil["nats"] = "error"
				kode = http.StatusServiceUnavailable
			} else {
				hasil["nats"] = "ok"
			}
		}
		WriteJSON(w, kode, hasil)
	}
}

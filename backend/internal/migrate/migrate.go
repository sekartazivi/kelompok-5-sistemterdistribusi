// Package migrate menjalankan migrasi SQL per layanan.
package migrate

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"log/slog"
	"sort"
)

//go:embed sql/*.sql
var files embed.FS

// Run menerapkan berkas sql/<layanan>_*.sql yang belum pernah dijalankan
// pada database layanan tersebut. Advisory lock mencegah migrasi ganda.
func Run(ctx context.Context, db *sql.DB, log *slog.Logger, layanan string) error {
	if _, err := db.ExecContext(ctx, "SELECT pg_advisory_lock(727272)"); err != nil {
		return fmt.Errorf("ambil advisory lock: %w", err)
	}
	defer db.ExecContext(context.Background(), "SELECT pg_advisory_unlock(727272)")

	if _, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version    TEXT PRIMARY KEY,
		applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
	)`); err != nil {
		return fmt.Errorf("buat tabel schema_migrations: %w", err)
	}

	daftar, err := fs.Glob(files, "sql/"+layanan+"_*.sql")
	if err != nil {
		return err
	}
	sort.Strings(daftar)

	for _, nama := range daftar {
		var sudahAda bool
		if err := db.QueryRowContext(ctx,
			"SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE version = $1)", nama).Scan(&sudahAda); err != nil {
			return err
		}
		if sudahAda {
			continue
		}
		isi, err := fs.ReadFile(files, nama)
		if err != nil {
			return err
		}
		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, string(isi)); err != nil {
			tx.Rollback()
			return fmt.Errorf("terapkan %s: %w", nama, err)
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations (version) VALUES ($1)", nama); err != nil {
			tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
		log.Info("migrasi diterapkan", "version", nama, "service", layanan)
	}
	return nil
}

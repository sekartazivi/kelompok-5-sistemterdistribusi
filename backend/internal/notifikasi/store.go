// Package notifikasi menyimpan notifikasi hasil event transfer.
package notifikasi

import (
	"context"
	"database/sql"
	"time"
)

type Notifikasi struct {
	ID          int64     `json:"id"`
	TransaksiID int64     `json:"transaksi_id"`
	NasabahID   int64     `json:"nasabah_id"`
	Pesan       string    `json:"pesan"`
	Dibaca      bool      `json:"dibaca"`
	CreatedAt   time.Time `json:"created_at"`
}

type Store struct{ db *sql.DB }

func New(db *sql.DB) *Store { return &Store{db: db} }

// Simpan idempoten: event yang sama tidak membuat notifikasi ganda.
func (s *Store) Simpan(ctx context.Context, n Notifikasi) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO notifikasi (transaksi_id, nasabah_id, pesan)
		VALUES ($1, $2, $3)
		ON CONFLICT (transaksi_id) DO NOTHING`,
		n.TransaksiID, n.NasabahID, n.Pesan)
	return err
}

func (s *Store) List(ctx context.Context, limit int) ([]Notifikasi, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, transaksi_id, nasabah_id, pesan, dibaca, created_at
		FROM notifikasi ORDER BY id DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Notifikasi{}
	for rows.Next() {
		var n Notifikasi
		if err := rows.Scan(&n.ID, &n.TransaksiID, &n.NasabahID, &n.Pesan, &n.Dibaca, &n.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, n)
	}
	return items, rows.Err()
}

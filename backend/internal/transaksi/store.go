// Package transaksi menyimpan transaksi transfer antarrekenaing.
package transaksi

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"
)

type Transaksi struct {
	ID             int64     `json:"id"`
	DariRekeningID int64     `json:"dari_rekening_id"`
	KeRekeningID   int64     `json:"ke_rekening_id"`
	Jumlah         int64     `json:"jumlah"`
	Keterangan     string    `json:"keterangan"`
	Status         string    `json:"status"`
	RequestID      string    `json:"request_id"`
	CreatedAt      time.Time `json:"created_at"`
}

var ErrNotFound = errors.New("transaksi tidak ditemukan")

type Store struct{ db *sql.DB }

func New(db *sql.DB) *Store { return &Store{db: db} }

const kolom = `id, dari_rekening_id, ke_rekening_id, jumlah, keterangan, status, request_id, created_at`

type rowScanner interface{ Scan(dest ...any) error }

func scan(row rowScanner) (*Transaksi, error) {
	var t Transaksi
	if err := row.Scan(&t.ID, &t.DariRekeningID, &t.KeRekeningID, &t.Jumlah, &t.Keterangan,
		&t.Status, &t.RequestID, &t.CreatedAt); err != nil {
		return nil, err
	}
	return &t, nil
}

func (s *Store) Simpan(ctx context.Context, t Transaksi) (*Transaksi, error) {
	return scan(s.db.QueryRowContext(ctx, `
		INSERT INTO transaksi (dari_rekening_id, ke_rekening_id, jumlah, keterangan, status, request_id)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING `+kolom,
		t.DariRekeningID, t.KeRekeningID, t.Jumlah, t.Keterangan, t.Status, t.RequestID))
}

func (s *Store) Get(ctx context.Context, id int64) (*Transaksi, error) {
	t, err := scan(s.db.QueryRowContext(ctx, `SELECT `+kolom+` FROM transaksi WHERE id = $1`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return t, err
}

func (s *Store) List(ctx context.Context, limit int) ([]Transaksi, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+kolom+` FROM transaksi ORDER BY id DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Transaksi{}
	for rows.Next() {
		t, err := scan(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *t)
	}
	return items, rows.Err()
}

// Idempotensi mengambil respons lama untuk kunci yang sama (bila ada).
func (s *Store) Idempotensi(ctx context.Context, kunci string) (json.RawMessage, bool, error) {
	var respons []byte
	err := s.db.QueryRowContext(ctx,
		`SELECT respons FROM idempotency_key WHERE kunci = $1`, kunci).Scan(&respons)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return respons, true, nil
}

func (s *Store) SimpanIdempotensi(ctx context.Context, kunci string, trxID int64, respons any) error {
	data, err := json.Marshal(respons)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `
		INSERT INTO idempotency_key (kunci, transaksi_id, respons) VALUES ($1, $2, $3)
		ON CONFLICT (kunci) DO NOTHING`, kunci, trxID, data)
	return err
}

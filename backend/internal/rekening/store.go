// Package rekening menyimpan data rekening bank syariah.
package rekening

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type Rekening struct {
	ID        int64     `json:"id"`
	Nomor     string    `json:"nomor"`
	NasabahID int64     `json:"nasabah_id"`
	Jenis     string    `json:"jenis"`
	Saldo     int64     `json:"saldo"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

var (
	ErrNotFound      = errors.New("rekening tidak ditemukan")
	ErrSaldoKurang   = errors.New("saldo tidak cukup")
	ErrRekeningTutup = errors.New("rekening tidak aktif")
)

type Store struct{ db *sql.DB }

func New(db *sql.DB) *Store { return &Store{db: db} }

const kolom = `id, nomor, nasabah_id, jenis, saldo, status, created_at, updated_at`

type rowScanner interface{ Scan(dest ...any) error }

func scan(row rowScanner) (*Rekening, error) {
	var r Rekening
	if err := row.Scan(&r.ID, &r.Nomor, &r.NasabahID, &r.Jenis, &r.Saldo, &r.Status,
		&r.CreatedAt, &r.UpdatedAt); err != nil {
		return nil, err
	}
	return &r, nil
}

// Buka membuat rekening baru; nomor rekening diturunkan dari id.
func (s *Store) Buka(ctx context.Context, nasabahID int64, jenis string, saldoAwal int64) (*Rekening, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var id int64
	if err := tx.QueryRowContext(ctx, `
		INSERT INTO rekening (nomor, nasabah_id, jenis, saldo)
		VALUES ('', $1, $2, $3) RETURNING id`, nasabahID, jenis, saldoAwal).Scan(&id); err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE rekening SET nomor = $1 WHERE id = $2`, fmt.Sprintf("BS%09d", id), id); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.Get(ctx, id)
}

func (s *Store) Get(ctx context.Context, id int64) (*Rekening, error) {
	r, err := scan(s.db.QueryRowContext(ctx, `SELECT `+kolom+` FROM rekening WHERE id = $1`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return r, err
}

func (s *Store) List(ctx context.Context, nasabahID int64) ([]Rekening, error) {
	q := `SELECT ` + kolom + ` FROM rekening`
	args := []any{}
	if nasabahID > 0 {
		q += ` WHERE nasabah_id = $1`
		args = append(args, nasabahID)
	}
	q += ` ORDER BY id DESC`
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Rekening{}
	for rows.Next() {
		r, err := scan(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *r)
	}
	return items, rows.Err()
}

// Mutasi menambah (delta positif) atau mengurangi (delta negatif) saldo secara atomik.
func (s *Store) Mutasi(ctx context.Context, id int64, delta int64) (*Rekening, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var saldo int64
	var status string
	if err := tx.QueryRowContext(ctx,
		`SELECT saldo, status FROM rekening WHERE id = $1 FOR UPDATE`, id).Scan(&saldo, &status); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if status != "aktif" {
		return nil, ErrRekeningTutup
	}
	if saldo+delta < 0 {
		return nil, ErrSaldoKurang
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE rekening SET saldo = saldo + $1, updated_at = now() WHERE id = $2`, delta, id); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.Get(ctx, id)
}

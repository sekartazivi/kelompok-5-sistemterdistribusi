// Package nasabah menyimpan data nasabah bank.
package nasabah

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

type Nasabah struct {
	ID           int64     `json:"id"`
	Nama         string    `json:"nama"`
	NIK          string    `json:"nik"`
	Email        string    `json:"email"`
	NoHP         string    `json:"no_hp"`
	Alamat       string    `json:"alamat"`
	TanggalLahir string    `json:"tanggal_lahir"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Input struct {
	Nama         string `json:"nama"`
	NIK          string `json:"nik"`
	Email        string `json:"email"`
	NoHP         string `json:"no_hp"`
	Alamat       string `json:"alamat"`
	TanggalLahir string `json:"tanggal_lahir"`
	Status       string `json:"status"`
}

var ErrNotFound = errors.New("nasabah tidak ditemukan")

type ConflictError struct{ Field string }

func (e *ConflictError) Error() string { return "nilai untuk " + e.Field + " sudah digunakan" }

type Store struct{ db *sql.DB }

func New(db *sql.DB) *Store { return &Store{db: db} }

const kolom = `id, nama, nik, email, no_hp, alamat, to_char(tanggal_lahir, 'YYYY-MM-DD'),
	status, created_at, updated_at`

type rowScanner interface{ Scan(dest ...any) error }

func scan(row rowScanner) (*Nasabah, error) {
	var n Nasabah
	err := row.Scan(&n.ID, &n.Nama, &n.NIK, &n.Email, &n.NoHP, &n.Alamat, &n.TanggalLahir,
		&n.Status, &n.CreatedAt, &n.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &n, nil
}

func (s *Store) List(ctx context.Context, q string, page, limit int) ([]Nasabah, int, error) {
	const where = `WHERE ($1 = '' OR nama ILIKE '%' || $1 || '%' OR nik LIKE $1 || '%' OR email ILIKE '%' || $1 || '%')`
	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM nasabah `+where, q).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT `+kolom+` FROM nasabah `+where+
		` ORDER BY id DESC LIMIT $2 OFFSET $3`, q, limit, (page-1)*limit)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	items := make([]Nasabah, 0, limit)
	for rows.Next() {
		n, err := scan(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *n)
	}
	return items, total, rows.Err()
}

func (s *Store) Get(ctx context.Context, id int64) (*Nasabah, error) {
	n, err := scan(s.db.QueryRowContext(ctx, `SELECT `+kolom+` FROM nasabah WHERE id = $1`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return n, err
}

func (s *Store) Create(ctx context.Context, in Input) (*Nasabah, error) {
	n, err := scan(s.db.QueryRowContext(ctx, `
		INSERT INTO nasabah (nama, nik, email, no_hp, alamat, tanggal_lahir, status)
		VALUES ($1, $2, $3, $4, $5, $6::date, $7)
		RETURNING `+kolom,
		in.Nama, in.NIK, in.Email, in.NoHP, in.Alamat, in.TanggalLahir, in.Status))
	return n, mapErr(err)
}

func (s *Store) Update(ctx context.Context, id int64, in Input) (*Nasabah, error) {
	n, err := scan(s.db.QueryRowContext(ctx, `
		UPDATE nasabah SET nama = $2, nik = $3, email = $4, no_hp = $5, alamat = $6,
		       tanggal_lahir = $7::date, status = $8, updated_at = now()
		 WHERE id = $1 RETURNING `+kolom,
		id, in.Nama, in.NIK, in.Email, in.NoHP, in.Alamat, in.TanggalLahir, in.Status))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return n, mapErr(err)
}

func (s *Store) Delete(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM nasabah WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func mapErr(err error) error {
	if err == nil {
		return nil
	}
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" {
		switch pg.ConstraintName {
		case "nasabah_nik_key":
			return &ConflictError{Field: "nik"}
		case "nasabah_email_key":
			return &ConflictError{Field: "email"}
		}
		return &ConflictError{Field: "unik"}
	}
	return err
}

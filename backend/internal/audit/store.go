// Package audit menyimpan audit trail append-only.
package audit

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"
)

type Entry struct {
	RequestID string          `json:"request_id"`
	Service   string          `json:"service"`
	Actor     string          `json:"actor"`
	SourceIP  string          `json:"source_ip"`
	Action    string          `json:"action"`
	Entity    string          `json:"entity"`
	EntityID  string          `json:"entity_id"`
	Before    json.RawMessage `json:"before,omitempty"`
	After     json.RawMessage `json:"after,omitempty"`
	Outcome   string          `json:"outcome"`
}

type Log struct {
	ID int64 `json:"id"`
	Entry
	CreatedAt time.Time `json:"created_at"`
}

type Store struct{ db *sql.DB }

func New(db *sql.DB) *Store { return &Store{db: db} }

// Simpan hanya melakukan INSERT - tidak ada update/delete (lihat trigger di migrasi).
func (s *Store) Simpan(ctx context.Context, e Entry) error {
	if e.Outcome == "" {
		e.Outcome = "sukses"
	}
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO audit_log (request_id, service, actor, source_ip, action, entity, entity_id, before, after, outcome)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
		e.RequestID, e.Service, e.Actor, e.SourceIP, e.Action, e.Entity, e.EntityID, e.Before, e.After, e.Outcome)
	return err
}

// List membaca audit terbaru; requestID (opsional) memfilter satu jejak transaksi.
func (s *Store) List(ctx context.Context, limit int, requestID string) ([]Log, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, request_id, service, actor, source_ip, action, entity, entity_id, before, after, outcome, created_at
		FROM audit_log
		WHERE ($1 = '' OR request_id = $1)
		ORDER BY id DESC LIMIT $2`, requestID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Log{}
	for rows.Next() {
		var l Log
		var before, after []byte
		if err := rows.Scan(&l.ID, &l.RequestID, &l.Service, &l.Actor, &l.SourceIP, &l.Action, &l.Entity,
			&l.EntityID, &before, &after, &l.Outcome, &l.CreatedAt); err != nil {
			return nil, err
		}
		l.Before, l.After = before, after
		items = append(items, l)
	}
	return items, rows.Err()
}

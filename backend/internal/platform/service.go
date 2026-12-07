package platform

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// Service membungkus komponen umum: konfigurasi, log, database, NATS, dan router.
type Service struct {
	Config Config
	Log    *slog.Logger
	DB     *sql.DB
	Bus    *Bus
	Mux    *http.ServeMux
}

// NewService menyiapkan layanan: baca env, buka DB, sambung NATS.
func NewService(nama, defaultPort string) (*Service, error) {
	cfg := Load(nama, defaultPort)
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel}))
	SetServiceName(nama)
	slog.SetDefault(log)

	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()

	db, err := OpenDB(ctx, cfg.DatabaseURL, log)
	if err != nil {
		return nil, err
	}
	bus, err := ConnectNATS(cfg.NATSURL, log)
	if err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", Health(db, bus))
	return &Service{Config: cfg, Log: log, DB: db, Bus: bus, Mux: mux}, nil
}

// AuditEvent adalah bentuk event audit yang dikirim ke NATS.
type AuditEvent struct {
	RequestID string `json:"request_id"`
	Service   string `json:"service"`
	Actor     string `json:"actor"`
	SourceIP  string `json:"source_ip"`
	Action    string `json:"action"`
	Entity    string `json:"entity"`
	EntityID  string `json:"entity_id"`
	Before    any    `json:"before,omitempty"`
	After     any    `json:"after,omitempty"`
	Outcome   string `json:"outcome"`
}

// PublishAudit mengirim satu event audit (tidak memblokir permintaan bila gagal).
func (s *Service) PublishAudit(ctx context.Context, action, entity, entityID string, before, after any, outcome string) {
	if outcome == "" {
		outcome = "sukses"
	}
	ev := AuditEvent{
		RequestID: RequestID(ctx), Service: s.Config.Service, Actor: Actor(ctx), SourceIP: RemoteAddr(ctx),
		Action: action, Entity: entity, EntityID: entityID,
		Before: before, After: after, Outcome: outcome,
	}
	if err := s.Bus.Publish(ctx, "audit.events", ev); err != nil {
		s.Log.Warn("gagal mengirim event audit", "error", err.Error(), "request_id", RequestID(ctx))
	}
}

// Start menjalankan server HTTP dan menunggu sinyal berhenti.
func (s *Service) Start() error {
	srv := &http.Server{
		Addr:              ":" + s.Config.Port,
		Handler:           Middleware(s.Log)(s.Mux),
		ReadHeaderTimeout: 5 * time.Second,
	}
	go func() {
		s.Log.Info("service berjalan", "service", s.Config.Service, "port", s.Config.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			s.Log.Error("server berhenti", "error", err.Error())
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
	s.Bus.Close()
	_ = s.DB.Close()
	s.Log.Info("service berhenti dengan rapi")
	return nil
}

// PeerURL mengembalikan alamat layanan lain dari environment.
func (s *Service) PeerURL(nama string) string { return s.Config.Peers[nama] }

// DecodeEvent membantu subscriber membaca payload JSON.
func DecodeEvent(data []byte, v any) error { return json.Unmarshal(data, v) }

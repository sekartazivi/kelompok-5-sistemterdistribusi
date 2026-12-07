package platform

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/nats-io/nats.go"
)

// Bus membungkus koneksi NATS untuk publish/subscribe event.
type Bus struct {
	nc  *nats.Conn
	log *slog.Logger
}

func ConnectNATS(url string, log *slog.Logger) (*Bus, error) {
	nc, err := nats.Connect(url,
		nats.Name(logService),
		nats.Timeout(5*time.Second),
		nats.MaxReconnects(-1),
		nats.ReconnectWait(time.Second),
	)
	if err != nil {
		return nil, err
	}
	return &Bus{nc: nc, log: log}, nil
}

func (b *Bus) Close() { _ = b.nc.Drain() }

func (b *Bus) Ping(ctx context.Context) error {
	if b.nc.IsConnected() {
		return nil
	}
	return errors.New("nats terputus")
}

// Publish mengirim event JSON dengan batas waktu flush 2 detik.
func (b *Bus) Publish(ctx context.Context, subject string, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if err := b.nc.Publish(subject, data); err != nil {
		return err
	}
	return b.nc.FlushTimeout(2 * time.Second)
}

// Subscribe mendaftarkan handler untuk satu subject (queue group opsional).
func (b *Bus) Subscribe(subject, queue string, handler func([]byte)) error {
	cb := func(m *nats.Msg) {
		handler(m.Data)
	}
	var err error
	if queue != "" {
		_, err = b.nc.QueueSubscribe(subject, queue, cb)
	} else {
		_, err = b.nc.Subscribe(subject, cb)
	}
	return err
}

// TransferEvent adalah kontrak event pada subject "transfer.completed".
type TransferEvent struct {
	TransaksiID    int64     `json:"transaksi_id"`
	DariRekeningID int64     `json:"dari_rekening_id"`
	KeRekeningID   int64     `json:"ke_rekening_id"`
	Jumlah         int64     `json:"jumlah"`
	RequestID      string    `json:"request_id"`
	Waktu          time.Time `json:"waktu"`
}

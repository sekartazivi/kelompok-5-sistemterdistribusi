package platform

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Client dipakai semua panggilan antarlayanan; setiap panggilan punya timeout.
var Client = &http.Client{Timeout: 3 * time.Second}

// CallJSON memanggil layanan lain, meneruskan request id/actor, dan membaca balasan JSON.
func CallJSON(ctx context.Context, method, url string, body, out any, headers map[string]string) (int, error) {
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return 0, err
		}
		rdr = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, url, rdr)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Request-Id", RequestID(ctx))
	req.Header.Set("X-Actor", Actor(ctx))
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	res, err := Client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("memanggil %s: %w", url, err)
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if out != nil && len(data) > 0 {
		if err := json.Unmarshal(data, out); err != nil {
			return res.StatusCode, err
		}
	}
	if res.StatusCode >= 500 {
		return res.StatusCode, errors.New("layanan tujuan gagal: " + string(data))
	}
	return res.StatusCode, nil
}

// CallGETWithRetry hanya untuk operasi idempoten (GET): 3 percobaan, backoff 100/200/400 ms.
func CallGETWithRetry(ctx context.Context, url string, out any) error {
	var err error
	for i := 0; i < 3; i++ {
		var kode int
		kode, err = CallJSON(ctx, http.MethodGet, url, nil, out, nil)
		if err == nil && kode == http.StatusOK {
			return nil
		}
		if kode == http.StatusNotFound {
			return ErrNotFoundRemote
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Duration(100*(1<<i)) * time.Millisecond):
		}
	}
	if err == nil {
		err = errors.New("layanan tujuan tidak merespons dengan benar")
	}
	return err
}

var ErrNotFoundRemote = errors.New("data tidak ditemukan di layanan tujuan")

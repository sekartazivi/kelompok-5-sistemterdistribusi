CREATE TABLE IF NOT EXISTS rekening (
    id         BIGSERIAL PRIMARY KEY,
    nomor      VARCHAR(20) NOT NULL UNIQUE,
    nasabah_id BIGINT      NOT NULL, -- referensi logis ke layanan nasabah
    jenis      VARCHAR(20) NOT NULL DEFAULT 'tabungan'
               CHECK (jenis IN ('tabungan', 'wadiah', 'pembiayaan')),
    saldo      BIGINT      NOT NULL DEFAULT 0 CHECK (saldo >= 0),
    status     VARCHAR(10) NOT NULL DEFAULT 'aktif'
               CHECK (status IN ('aktif', 'blokir', 'tutup')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_rekening_nasabah ON rekening (nasabah_id);

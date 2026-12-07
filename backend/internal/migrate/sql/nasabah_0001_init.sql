CREATE TABLE IF NOT EXISTS nasabah (
    id            BIGSERIAL PRIMARY KEY,
    nama          VARCHAR(100) NOT NULL,
    nik           VARCHAR(16)  NOT NULL UNIQUE,
    email         VARCHAR(150) NOT NULL UNIQUE,
    no_hp         VARCHAR(20)  NOT NULL,
    alamat        VARCHAR(255) NOT NULL DEFAULT '',
    tanggal_lahir DATE         NOT NULL,
    status        VARCHAR(10)  NOT NULL DEFAULT 'aktif'
                  CHECK (status IN ('aktif', 'nonaktif')),
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_nasabah_nama ON nasabah (lower(nama));

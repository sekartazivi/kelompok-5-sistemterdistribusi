CREATE TABLE IF NOT EXISTS transaksi (
    id               BIGSERIAL PRIMARY KEY,
    dari_rekening_id BIGINT      NOT NULL,
    ke_rekening_id   BIGINT      NOT NULL,
    jumlah           BIGINT      NOT NULL CHECK (jumlah > 0),
    keterangan       VARCHAR(255) NOT NULL DEFAULT '',
    status           VARCHAR(10) NOT NULL DEFAULT 'sukses'
                     CHECK (status IN ('sukses', 'gagal')),
    request_id       VARCHAR(64) NOT NULL DEFAULT '',
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Kunci idempotensi: permintaan transfer yang diulang tidak menggandakan uang.
CREATE TABLE IF NOT EXISTS idempotency_key (
    kunci         VARCHAR(100) PRIMARY KEY,
    transaksi_id  BIGINT REFERENCES transaksi (id),
    respons       JSONB        NOT NULL,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT now()
);

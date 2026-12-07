CREATE TABLE IF NOT EXISTS notifikasi (
    id           BIGSERIAL PRIMARY KEY,
    transaksi_id BIGINT       NOT NULL UNIQUE, -- event yang sama tidak diproses dua kali
    nasabah_id   BIGINT       NOT NULL DEFAULT 0,
    pesan        VARCHAR(255) NOT NULL,
    dibaca       BOOLEAN      NOT NULL DEFAULT false,
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT now()
);

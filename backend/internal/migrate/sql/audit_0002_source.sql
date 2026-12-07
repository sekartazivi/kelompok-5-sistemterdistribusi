-- "Dari mana" pada audit trail: alamat asal permintaan.
ALTER TABLE audit_log ADD COLUMN IF NOT EXISTS source_ip VARCHAR(64) NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_audit_source ON audit_log (source_ip);

-- Lapisan tambahan append-only: pengguna aplikasi (role bank_app) hanya boleh INSERT dan SELECT.
-- Role dibuat bila belum ada; dijalankan sebagai superuser saat migrasi.
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'bank_app') THEN
        CREATE ROLE bank_app NOLOGIN;
    END IF;
END
$$;

REVOKE UPDATE, DELETE, TRUNCATE ON audit_log FROM bank_app;
GRANT SELECT, INSERT ON audit_log TO bank_app;
GRANT USAGE, SELECT ON SEQUENCE audit_log_id_seq TO bank_app;

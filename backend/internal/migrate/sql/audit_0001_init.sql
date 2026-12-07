CREATE TABLE IF NOT EXISTS audit_log (
    id         BIGSERIAL PRIMARY KEY,
    request_id VARCHAR(64)  NOT NULL,
    service    VARCHAR(30)  NOT NULL,
    actor      VARCHAR(50)  NOT NULL,
    action     VARCHAR(60)  NOT NULL,
    entity     VARCHAR(40)  NOT NULL,
    entity_id  VARCHAR(40)  NOT NULL DEFAULT '',
    before     JSONB,
    after      JSONB,
    outcome    VARCHAR(20)  NOT NULL DEFAULT 'sukses',
    created_at TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_audit_request ON audit_log (request_id);
CREATE INDEX IF NOT EXISTS idx_audit_created ON audit_log (created_at DESC);

-- Audit trail bersifat append-only: UPDATE dan DELETE ditolak database.
CREATE OR REPLACE FUNCTION tolak_ubah_audit() RETURNS trigger AS $$
BEGIN
    RAISE EXCEPTION 'audit_log bersifat append-only';
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_audit_append_only ON audit_log;
CREATE TRIGGER trg_audit_append_only
    BEFORE UPDATE OR DELETE ON audit_log
    FOR EACH ROW EXECUTE FUNCTION tolak_ubah_audit();

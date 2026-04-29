-- gateway-service operational tables (audit + idempotency + rate-limit snapshot)
CREATE TABLE IF NOT EXISTS gateway_api_audit_logs (
  id BIGSERIAL PRIMARY KEY,
  request_id TEXT,
  principal_user_id TEXT,
  method TEXT NOT NULL,
  path TEXT NOT NULL,
  status_code INT NOT NULL,
  latency_ms BIGINT NOT NULL,
  upstream_service TEXT,
  client_ip INET,
  user_agent TEXT,
  metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_gateway_audit_created ON gateway_api_audit_logs(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_gateway_audit_principal ON gateway_api_audit_logs(principal_user_id);
CREATE INDEX IF NOT EXISTS idx_gateway_audit_path ON gateway_api_audit_logs(path);

CREATE TABLE IF NOT EXISTS gateway_idempotency_keys (
  id BIGSERIAL PRIMARY KEY,
  idempotency_key TEXT NOT NULL,
  request_hash TEXT NOT NULL,
  response_code INT,
  response_body JSONB,
  status TEXT NOT NULL DEFAULT 'processing' CHECK (status IN ('processing','completed','failed')),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  expires_at TIMESTAMPTZ NOT NULL
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_gateway_idem_key ON gateway_idempotency_keys(idempotency_key);
CREATE INDEX IF NOT EXISTS idx_gateway_idem_expires_at ON gateway_idempotency_keys(expires_at);

CREATE TABLE IF NOT EXISTS gateway_rate_limit_counters (
  bucket_key TEXT PRIMARY KEY,
  limit_value INT NOT NULL,
  remaining_value INT NOT NULL,
  window_started_at TIMESTAMPTZ NOT NULL,
  window_ends_at TIMESTAMPTZ NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_gateway_rate_limit_window_ends ON gateway_rate_limit_counters(window_ends_at);

CREATE OR REPLACE FUNCTION gateway_set_updated_at() RETURNS TRIGGER AS $$
BEGIN
  NEW.updated_at = NOW();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_gateway_idem_updated_at ON gateway_idempotency_keys;
CREATE TRIGGER trg_gateway_idem_updated_at
BEFORE UPDATE ON gateway_idempotency_keys
FOR EACH ROW EXECUTE FUNCTION gateway_set_updated_at();

DROP TRIGGER IF EXISTS trg_gateway_rl_updated_at ON gateway_rate_limit_counters;
CREATE TRIGGER trg_gateway_rl_updated_at
BEFORE UPDATE ON gateway_rate_limit_counters
FOR EACH ROW EXECUTE FUNCTION gateway_set_updated_at();

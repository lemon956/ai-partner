-- Only normalized public rates, account observations and sanitized status.
-- Binding hashes isolate credential changes without storing keys here.
CREATE TABLE IF NOT EXISTS provider_pricing (
    binding text PRIMARY KEY,
    result jsonb NOT NULL,
    checked_at timestamptz NOT NULL
);

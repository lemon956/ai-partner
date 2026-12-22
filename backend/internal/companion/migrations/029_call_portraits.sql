CREATE TABLE IF NOT EXISTS call_portraits (
    id text PRIMARY KEY CHECK (id ~ '^[a-f0-9]{64}$'),
    name text NOT NULL,
    content bytea NOT NULL CHECK (octet_length(content) BETWEEN 1 AND 26214400),
    created_at timestamptz NOT NULL DEFAULT now()
);

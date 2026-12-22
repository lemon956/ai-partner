ALTER TABLE call_portraits
    DROP CONSTRAINT IF EXISTS call_portraits_content_check,
    ADD CONSTRAINT call_portraits_content_check CHECK (octet_length(content) BETWEEN 1 AND 104857600);

-- A hardware preset can represent many phones. No device or account identifier.
CREATE TABLE IF NOT EXISTS portrait_devices (
    platform text NOT NULL CHECK (platform IN ('Android', 'HarmonyOS')),
    model text NOT NULL CHECK (length(model) BETWEEN 1 AND 96),
    ram_mib integer NOT NULL CHECK (ram_mib BETWEEN 512 AND 131072),
    max_texture integer NOT NULL CHECK (max_texture BETWEEN 0 AND 65536),
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY(platform, model, ram_mib)
);

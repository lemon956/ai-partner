-- The single user's thumbnail is independent of assistant settings and config exports.
ALTER TABLE settings ADD COLUMN IF NOT EXISTS user_avatar BYTEA;

ALTER TABLE messages ADD COLUMN images JSONB NOT NULL DEFAULT '[]'::jsonb
    CHECK (jsonb_typeof(images) = 'array' AND jsonb_array_length(images) <= 4);

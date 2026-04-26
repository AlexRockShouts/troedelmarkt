ALTER TABLE buyer_preferences ALTER COLUMN keywords TYPE JSONB USING COALESCE(to_jsonb(keywords), '[]'::jsonb);

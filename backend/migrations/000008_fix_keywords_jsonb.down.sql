ALTER TABLE buyer_preferences ALTER COLUMN keywords TYPE TEXT[] USING ARRAY( SELECT jsonb_array_elements_text(keywords) );

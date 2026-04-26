CREATE INDEX IF NOT EXISTS idx_items_agent_metadata ON items USING gin(agent_metadata);

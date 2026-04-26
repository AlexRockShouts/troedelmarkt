CREATE TABLE audit_log (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    entity_type VARCHAR(100) NOT NULL,  -- user, item, negotiation, transaction
    entity_id   UUID NOT NULL,
    action      VARCHAR(100) NOT NULL,  -- created, updated, status_changed, agent_decision, etc.
    actor_id    UUID REFERENCES users(id),
    actor_type  VARCHAR(20) NOT NULL DEFAULT 'system', -- user, agent, system, admin
    old_state   JSONB,
    new_state   JSONB,
    details     JSONB NOT NULL DEFAULT '{}',
    ip_address  INET,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_audit_entity     ON audit_log(entity_type, entity_id);
CREATE INDEX idx_audit_actor      ON audit_log(actor_id);
CREATE INDEX idx_audit_created_at ON audit_log(created_at DESC);

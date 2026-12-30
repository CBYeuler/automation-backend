CREATE INDEX idx_machines_active_status ON machines(status) WHERE deleted_at IS NULL;

-- Existing GORM databases already own this table. Never drop it on rollback.
CREATE TABLE IF NOT EXISTS machines (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    created_at DATETIME,
    updated_at DATETIME,
    deleted_at DATETIME,
    name TEXT NOT NULL UNIQUE,
    status TEXT DEFAULT 'Offline',
    config_json JSONB,
    last_simulated DATETIME,
    simulated_runs INTEGER DEFAULT 0
);

-- Reject incompatible tables before marking the baseline as applied.
SELECT id, created_at, updated_at, deleted_at, name, status, config_json,
       last_simulated, simulated_runs FROM machines LIMIT 0;

CREATE INDEX IF NOT EXISTS idx_machines_deleted_at ON machines(deleted_at);

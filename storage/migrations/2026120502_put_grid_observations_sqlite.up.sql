CREATE TABLE IF NOT EXISTS put_grid_observations (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    scope_key TEXT NOT NULL,
    group_id TEXT NOT NULL,
    policy_fingerprint TEXT NOT NULL,
    observed_at_ms INTEGER NOT NULL,
    valid_until_ms INTEGER NOT NULL,
    covered_sat INTEGER NOT NULL,
    grid_upper_sat INTEGER NOT NULL,
    projected_headroom_sat INTEGER NOT NULL,
    evidence_hash TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(scope_key, evidence_hash)
);
CREATE INDEX IF NOT EXISTS idx_put_grid_observations_scope_time ON put_grid_observations(scope_key, observed_at_ms);

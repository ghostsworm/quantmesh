CREATE TABLE IF NOT EXISTS put_grid_opening_authority (
    scope_key TEXT PRIMARY KEY,
    group_id TEXT NOT NULL,
    evidence_revision INTEGER NOT NULL,
    proof_source TEXT NOT NULL,
    valid_from_ms INTEGER NOT NULL,
    valid_until_ms INTEGER NOT NULL,
    available_sat INTEGER NOT NULL CHECK(available_sat >= 0),
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE IF NOT EXISTS put_grid_opening_reservations (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    scope_key TEXT NOT NULL,
    client_order_id TEXT NOT NULL,
    group_id TEXT NOT NULL,
    evidence_revision INTEGER NOT NULL,
    requested_sat INTEGER NOT NULL,
    occupied_sat INTEGER NOT NULL CHECK(occupied_sat >= 0),
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(scope_key, client_order_id)
);

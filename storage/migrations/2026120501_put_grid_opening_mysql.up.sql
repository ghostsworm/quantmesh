CREATE TABLE IF NOT EXISTS put_grid_opening_authority (
    scope_key CHAR(64) PRIMARY KEY,
    group_id VARCHAR(64) NOT NULL,
    evidence_revision BIGINT NOT NULL,
    proof_source VARCHAR(64) NOT NULL,
    valid_from_ms BIGINT NOT NULL,
    valid_until_ms BIGINT NOT NULL,
    available_sat BIGINT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;
CREATE TABLE IF NOT EXISTS put_grid_opening_reservations (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    scope_key CHAR(64) NOT NULL,
    client_order_id VARCHAR(191) NOT NULL,
    group_id VARCHAR(64) NOT NULL,
    evidence_revision BIGINT NOT NULL,
    requested_sat BIGINT NOT NULL,
    occupied_sat BIGINT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE KEY uk_put_grid_opening_scope_cid(scope_key,client_order_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

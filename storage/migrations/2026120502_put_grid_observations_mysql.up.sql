CREATE TABLE IF NOT EXISTS put_grid_observations (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    scope_key CHAR(64) NOT NULL,
    group_id VARCHAR(64) NOT NULL,
    policy_fingerprint CHAR(64) NOT NULL,
    observed_at_ms BIGINT NOT NULL,
    valid_until_ms BIGINT NOT NULL,
    covered_sat BIGINT NOT NULL,
    grid_upper_sat BIGINT NOT NULL,
    projected_headroom_sat BIGINT NOT NULL,
    evidence_hash CHAR(64) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE KEY uk_put_grid_observations_scope_hash(scope_key,evidence_hash),
    KEY idx_put_grid_observations_scope_time(scope_key, observed_at_ms)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

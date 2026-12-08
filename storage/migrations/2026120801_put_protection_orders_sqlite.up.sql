CREATE TABLE IF NOT EXISTS put_protection_orders (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    attempt_id TEXT NOT NULL UNIQUE,
    plan_id TEXT NOT NULL,
    group_id TEXT NOT NULL,
    policy_fingerprint TEXT NOT NULL,
    account_id INTEGER NOT NULL,
    environment TEXT NOT NULL,
    instrument_name TEXT NOT NULL,
    expiry_ms INTEGER NOT NULL,
    strike_usd_cents INTEGER NOT NULL,
    side TEXT NOT NULL,
    time_in_force TEXT NOT NULL,
    label TEXT NOT NULL UNIQUE,
    remote_order_id TEXT NULL,
    requested_sat INTEGER NOT NULL CHECK(requested_sat > 0),
    filled_sat INTEGER NOT NULL DEFAULT 0 CHECK(filled_sat >= 0),
    limit_usdc_micros_per_btc INTEGER NOT NULL CHECK(limit_usdc_micros_per_btc > 0),
    fee_cap_usdc_micros_per_btc INTEGER NOT NULL DEFAULT 0 CHECK(fee_cap_usdc_micros_per_btc >= 0),
    reserved_budget_usdc_micros INTEGER NOT NULL CHECK(reserved_budget_usdc_micros >= 0),
    spent_usdc_micros INTEGER NOT NULL DEFAULT 0 CHECK(spent_usdc_micros >= 0),
    state TEXT NOT NULL,
    settled INTEGER NOT NULL DEFAULT 0 CHECK(settled IN (0, 1)),
    revision INTEGER NOT NULL DEFAULT 1 CHECK(revision > 0),
    created_at_ms INTEGER NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(group_id, remote_order_id)
);
CREATE INDEX IF NOT EXISTS idx_put_protection_orders_group_settled ON put_protection_orders(group_id, settled, state);
CREATE INDEX IF NOT EXISTS idx_put_protection_orders_group_expiry ON put_protection_orders(group_id, expiry_ms);

CREATE TABLE IF NOT EXISTS put_protection_fills (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    attempt_id TEXT NOT NULL,
    group_id TEXT NOT NULL,
    instrument_name TEXT NOT NULL,
    expiry_ms INTEGER NOT NULL,
    remote_order_id TEXT NOT NULL,
    venue_trade_id TEXT NOT NULL,
    filled_sat INTEGER NOT NULL CHECK(filled_sat > 0),
    price_usdc_micros_per_btc INTEGER NOT NULL CHECK(price_usdc_micros_per_btc >= 0),
    fee_usdc_micros INTEGER NOT NULL CHECK(fee_usdc_micros >= 0),
    gross_cost_usdc_micros INTEGER NOT NULL CHECK(gross_cost_usdc_micros >= 0),
    executed_at_ms INTEGER NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(group_id, instrument_name, venue_trade_id)
);
CREATE INDEX IF NOT EXISTS idx_put_protection_fills_group_time ON put_protection_fills(group_id, executed_at_ms);
CREATE INDEX IF NOT EXISTS idx_put_protection_fills_group_expiry ON put_protection_fills(group_id, expiry_ms);
CREATE INDEX IF NOT EXISTS idx_put_protection_fills_attempt ON put_protection_fills(attempt_id);

CREATE TABLE IF NOT EXISTS put_protection_budget_ledger (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    event_id TEXT NOT NULL,
    group_id TEXT NOT NULL,
    attempt_id TEXT NOT NULL DEFAULT '',
    instrument_name TEXT NOT NULL DEFAULT '',
    expiry_ms INTEGER NOT NULL,
    entry_type TEXT NOT NULL,
    reserved_delta_usdc_micros INTEGER NOT NULL,
    gross_spend_delta_usdc_micros INTEGER NOT NULL,
    settlement_payout_usdc_micros INTEGER NOT NULL DEFAULT 0 CHECK(settlement_payout_usdc_micros >= 0),
    occurred_at_ms INTEGER NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(group_id, event_id)
);
CREATE INDEX IF NOT EXISTS idx_put_protection_budget_group_time ON put_protection_budget_ledger(group_id, occurred_at_ms);
CREATE INDEX IF NOT EXISTS idx_put_protection_budget_group_expiry ON put_protection_budget_ledger(group_id, expiry_ms);

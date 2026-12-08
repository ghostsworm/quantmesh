import { API_BASE_URL, fetchWithAuth } from './apiTransport'

export interface OptionProtectionGroupConfig {
  schema_version: number
  id: string
  mode: 'shadow' | 'paper' | 'verified_grid' | string
  grid_opening_gate?: string
  bot_ids: string[]
  option_account: {
    venue: string
    environment: string
    subaccount_id: number
    contract_family: string
  }
}

export interface OptionProtectionGroupsResponse {
  option_protection_groups: OptionProtectionGroupConfig[]
}

export interface PutGridAuthorityRecord {
  evidence_revision: number
  proof_source: string
  valid_from: string
  valid_until: string
  available_sat: number
  active: boolean
}

export interface PutGridReservationSummary {
  active_count: number
  requested_sat: number
  occupied_sat: number
  stale_revision_count: number
  stale_occupied_sat: number
}

export interface PutGridObservationRecord {
  audit_only: boolean
  evidence_hash: string
  observation: {
    group_id: string
    policy_fingerprint: string
    observed_at: string
    valid_until: string
    covered_sat: number
    grid_upper_sat: number
    projected_headroom_sat: number
  }
}

export interface PutGridAuthorityWorkerStatus {
  active: boolean
  state: string
  reason_code?: string
  admit_until?: string
  last_transition_at?: string
  last_refresh_at?: string
  last_success_at?: string
  evidence_revision?: number
  available_sat?: number
  covered_sat?: number
  grid_upper_sat?: number
  required_covered_sat?: number
  shortfall_sat?: number
}

export interface PutGridExposureBook {
  book_ready: boolean
  gross_quantity: string
  pending_quantity: string
  pending_count: number
  unknown_count: number
  observed_at?: string
}

export interface PutGridRuntimeStatus {
  bot_id: string
  scope_verified: boolean
  opening_blocked: boolean
  put_hold_active: boolean
  block_sources: string[]
  book?: PutGridExposureBook
  authority_worker?: PutGridAuthorityWorkerStatus
}

export interface PutGridMemberStatus {
  bot_id: string
  exchange?: string
  symbol?: string
  market_type?: string
  spot_inventory_policy?: string
  bot_running: boolean
  live_opening_allowed: boolean
  reason_code: string
  runtime?: PutGridRuntimeStatus
  authority?: PutGridAuthorityRecord
  reservations: PutGridReservationSummary
  latest_observation?: PutGridObservationRecord
}

export interface PutProtectionBudgetStatus {
  active_order_count: number
  unknown_order_count: number
  reserved_budget_usdc_micros: number
  rolling_spend_usdc_micros: number
  total_spend_usdc_micros: number
  total_settlement_usdc_micros: number
}

export interface OptionProtectionGroupStatusResponse {
  group: {
    id: string
    mode: string
    grid_opening_gate?: string
    bot_ids: string[]
    policy_fingerprint?: string
    option_venue: string
    option_environment: string
    subaccount_id: number
    contract_family: string
    min_coverage_ppm: number
    target_coverage_ppm: number
    max_exposure_sat: number
    max_order_usdc_micros: number
    max_cycle_usdc_micros: number
    max_rolling_usdc_micros: number
    rolling_window_seconds: number
  }
  observed_at: string
  live_opening_allowed: boolean
  reason_code: string
  budget?: PutProtectionBudgetStatus
  members: PutGridMemberStatus[]
}

export interface PutGridObserveResponse {
  status: string
  live_opening_allowed: boolean
  evidence_hash?: string
  venue_open_orders: number
  owned_opening_orders: number
  unclassified_open_orders: number
}

function formatScaledInteger(value: number, decimals: number): string {
  if (!Number.isFinite(value)) return '--'
  const sign = value < 0 ? '-' : ''
  const abs = Math.abs(Math.trunc(value))
  const scale = 10 ** decimals
  const whole = Math.floor(abs / scale)
  const frac = abs % scale
  if (frac === 0) return `${sign}${whole}`
  const padded = String(frac).padStart(decimals, '0').replace(/0+$/, '')
  return `${sign}${whole}.${padded}`
}

export function formatSatToBTC(sat: number): string {
  return `${formatScaledInteger(sat, 8)} BTC`
}

export function formatMicrosToUSDC(micros: number): string {
  return `${formatScaledInteger(micros, 6)} USDC`
}

export function formatPPMToPercent(ppm: number): string {
  return `${formatScaledInteger(ppm, 4)}%`
}

export async function getOptionProtectionGroups(): Promise<OptionProtectionGroupsResponse> {
  return fetchWithAuth(`${API_BASE_URL}/option-protection-groups`)
}

export async function getOptionProtectionGroupStatus(groupId: string): Promise<OptionProtectionGroupStatusResponse> {
  return fetchWithAuth(`${API_BASE_URL}/option-protection-groups/${encodeURIComponent(groupId)}/status`)
}

export async function triggerOptionProtectionGroupObserve(groupId: string): Promise<PutGridObserveResponse> {
  return fetchWithAuth(`${API_BASE_URL}/option-protection-groups/${encodeURIComponent(groupId)}/observe`, {
    method: 'POST',
  })
}

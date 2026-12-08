import { describe, expect, it } from 'vitest'
import { renderToStaticMarkup } from 'react-dom/server'
import { ChakraProvider } from '@chakra-ui/react'
import { createInstance } from 'i18next'
import { I18nextProvider } from 'react-i18next'
import { OptionProtectionStatusView } from './OptionProtectionStatusPanel'
import {
  formatMicrosToUSDC,
  formatPPMToPercent,
  formatSatToBTC,
  type OptionProtectionGroupStatusResponse,
} from '../services/optionProtection'
import { optionProtectionLocales, withOptionProtection } from '../i18n/optionProtection'

const baseStatus: OptionProtectionGroupStatusResponse = {
  group: {
    id: 'btc-verified',
    mode: 'verified_grid',
    grid_opening_gate: 'hold_unverified',
    bot_ids: ['binance:btcusdt:spot'],
    option_venue: 'deribit',
    option_environment: 'mainnet',
    subaccount_id: 123456,
    contract_family: 'btc_linear_usdc',
    min_coverage_ppm: 500000,
    target_coverage_ppm: 600000,
    max_exposure_sat: 20000000,
    max_order_usdc_micros: 25000000,
    max_cycle_usdc_micros: 75000000,
    max_rolling_usdc_micros: 150000000,
    rolling_window_seconds: 2592000,
  },
  observed_at: '2026-12-08T08:00:00Z',
  live_opening_allowed: true,
  reason_code: 'verified_grid_admitting',
  budget: {
    active_order_count: 1,
    unknown_order_count: 0,
    reserved_budget_usdc_micros: 12500000,
    rolling_spend_usdc_micros: 9800000,
    total_spend_usdc_micros: 9800000,
    total_settlement_usdc_micros: 25000000,
  },
  members: [
    {
      bot_id: 'binance:btcusdt:spot',
      exchange: 'binance',
      symbol: 'BTCUSDT',
      market_type: 'spot',
      spot_inventory_policy: 'restore_owned_cancel_openings',
      bot_running: true,
      live_opening_allowed: true,
      reason_code: 'verified_grid_admitting',
      runtime: {
        bot_id: 'binance:btcusdt:spot',
        scope_verified: true,
        opening_blocked: false,
        put_hold_active: false,
        block_sources: [],
        authority_worker: {
          active: true,
          state: 'admitting',
          admit_until: '2026-12-08T08:00:30Z',
          last_refresh_at: '2026-12-08T07:59:59Z',
          last_success_at: '2026-12-08T07:59:59Z',
          evidence_revision: 4,
          available_sat: 1500000,
          covered_sat: 6000000,
          grid_upper_sat: 10000000,
          required_covered_sat: 5000000,
          shortfall_sat: 0,
        },
      },
      authority: {
        evidence_revision: 4,
        proof_source: 'venue_reconciled_v1',
        valid_from: '2026-12-08T07:59:59Z',
        valid_until: '2026-12-08T08:00:30Z',
        available_sat: 1500000,
        active: true,
      },
      reservations: {
        active_count: 1,
        requested_sat: 500000,
        occupied_sat: 500000,
        stale_revision_count: 0,
        stale_occupied_sat: 0,
      },
    },
  ],
}

async function renderView(status: OptionProtectionGroupStatusResponse, language = 'en-US') {
  const i18n = createInstance()
  await i18n.init({
    lng: language,
    resources: { [language]: { translation: withOptionProtection(language, {}) } },
  })
  return renderToStaticMarkup(
    <ChakraProvider>
      <I18nextProvider i18n={i18n}>
        <OptionProtectionStatusView status={status} botId="binance:btcusdt:spot" />
      </I18nextProvider>
    </ChakraProvider>,
  )
}

describe('OptionProtectionStatusView', () => {
  it('formats satoshis, USDC micros and PPM ratios accurately', () => {
    expect(formatSatToBTC(1500000)).toBe('0.015 BTC')
    expect(formatSatToBTC(1)).toBe('0.00000001 BTC')
    expect(formatSatToBTC(0)).toBe('0 BTC')
    expect(formatMicrosToUSDC(9800000)).toBe('9.8 USDC')
    expect(formatMicrosToUSDC(150000000)).toBe('150 USDC')
    expect(formatPPMToPercent(500000)).toBe('50%')
  })

  it('displays allowed opening capacity, reservations and budget when verified_grid is admitting', async () => {
    const html = await renderView(baseStatus, 'en-US')
    expect(html).toContain(optionProtectionLocales['en-US'].liveAdmitting)
    expect(html).toContain('0.015 BTC')
    expect(html).toContain('0.005 BTC')
    expect(html).toContain('12.5 USDC')
    expect(html).toContain('9.8 USDC')
    expect(html).toContain('25 USDC')
    expect(html).not.toContain('data-testid="option-protection-shortfall-alert"')
  })

  it('highlights existing inventory protection shortfall separately from allowed opening capacity', async () => {
    const shortfallStatus: OptionProtectionGroupStatusResponse = {
      ...baseStatus,
      live_opening_allowed: false,
      reason_code: 'insufficient_put_coverage',
      members: [
        {
          ...baseStatus.members[0],
          live_opening_allowed: false,
          reason_code: 'insufficient_put_coverage',
          runtime: {
            ...baseStatus.members[0].runtime!,
            opening_blocked: true,
            put_hold_active: true,
            block_sources: ['option_protection:btc-verified'],
            authority_worker: {
              ...baseStatus.members[0].runtime!.authority_worker!,
              state: 'insufficient_coverage',
              reason_code: 'insufficient_put_coverage',
              available_sat: 0,
              covered_sat: 4000000,
              required_covered_sat: 5000000,
              shortfall_sat: 1000000,
            },
          },
          authority: {
            ...baseStatus.members[0].authority!,
            available_sat: 0,
          },
        },
      ],
    }

    const html = await renderView(shortfallStatus, 'zh-CN')
    expect(html).toContain('data-testid="option-protection-shortfall-alert"')
    expect(html).toContain('0.01 BTC')
    expect(html).toContain('option_protection:btc-verified')
    expect(html).toContain(optionProtectionLocales['zh-CN'].reason_insufficient_put_coverage)
  })

  it('keeps shadow audit observations clearly labeled as audit_only and never as allowed capacity', async () => {
    const shadowStatus: OptionProtectionGroupStatusResponse = {
      ...baseStatus,
      group: { ...baseStatus.group, mode: 'shadow' },
      live_opening_allowed: false,
      reason_code: 'shadow_mode_hold_only',
      members: [
        {
          ...baseStatus.members[0],
          live_opening_allowed: false,
          reason_code: 'shadow_mode_hold_only',
          authority: undefined,
          latest_observation: {
            audit_only: true,
            evidence_hash: 'abc123',
            observation: {
              group_id: 'btc-verified',
              policy_fingerprint: 'fp',
              observed_at: '2026-12-08T07:59:00Z',
              valid_until: '2026-12-08T08:00:00Z',
              covered_sat: 7000000,
              grid_upper_sat: 5000000,
              projected_headroom_sat: 9000000,
            },
          },
        },
      ],
    }

    const html = await renderView(shadowStatus, 'zh-TW')
    const capacitySection = html.split('data-testid="option-protection-allowed-capacity"')[1].split('data-testid="option-protection-shortfall"')[0]
    expect(capacitySection).toContain(optionProtectionLocales['zh-TW'].unverifiedValue)
    expect(capacitySection).not.toContain('0.09 BTC')
    expect(html).toContain(optionProtectionLocales['zh-TW'].auditOnlyBadge)
    expect(html).toContain('0.09 BTC')
  })

  it('maintains identical i18n keys across en-US, zh-CN and zh-TW with English fallback', () => {
    const enKeys = Object.keys(optionProtectionLocales['en-US']).sort()
    for (const bundle of Object.values(optionProtectionLocales)) {
      expect(Object.keys(bundle).sort()).toEqual(enKeys)
    }
    expect(withOptionProtection('ja-JP', {}).optionProtection).toEqual(optionProtectionLocales['en-US'])
  })
})

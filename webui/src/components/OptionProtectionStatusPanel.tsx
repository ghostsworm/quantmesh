import React, { useCallback, useEffect, useState } from 'react'
import {
  Alert,
  AlertIcon,
  Badge,
  Box,
  Button,
  Card,
  CardBody,
  Divider,
  Flex,
  Heading,
  HStack,
  SimpleGrid,
  Spinner,
  Text,
  useToast,
  VStack,
  Wrap,
  WrapItem,
} from '@chakra-ui/react'
import { useTranslation } from 'react-i18next'
import {
  formatMicrosToUSDC,
  formatPPMToPercent,
  formatSatToBTC,
  getOptionProtectionGroups,
  getOptionProtectionGroupStatus,
  OptionProtectionGroupStatusResponse,
  triggerOptionProtectionGroupObserve,
} from '../services/optionProtection'

export interface OptionProtectionStatusViewProps {
  status: OptionProtectionGroupStatusResponse
  botId: string
  refreshing?: boolean
  observing?: boolean
  onRefresh?: () => void
  onObserve?: () => void
}

function resolveReasonText(t: (key: string, opts?: Record<string, unknown>) => string, code: string): string {
  const key = `optionProtection.reason_${code}`
  const translated = t(key)
  return translated === key ? t('optionProtection.reason_unknown') : translated
}

export const OptionProtectionStatusView: React.FC<OptionProtectionStatusViewProps> = ({
  status,
  botId,
  refreshing = false,
  observing = false,
  onRefresh,
  onObserve,
}) => {
  const { t } = useTranslation()
  const member = status.members.find((m) => m.bot_id === botId) ?? status.members[0]
  const authority = member?.authority
  const worker = member?.runtime?.authority_worker
  const reservations = member?.reservations
  const latestObs = member?.latest_observation
  const budget = status.budget

  const canObserveAudit =
    status.group.mode === 'shadow' &&
    status.group.grid_opening_gate === 'hold_unverified' &&
    Boolean(member?.bot_running) &&
    Boolean(onObserve)

  const allowedCapacityLabel =
    status.group.mode === 'verified_grid' && authority && authority.active
      ? formatSatToBTC(authority.available_sat)
      : t('optionProtection.unverifiedValue')

  const hasWorkerShortfall = worker !== undefined && worker.last_success_at !== undefined
  const shortfallSat = hasWorkerShortfall ? worker.shortfall_sat ?? 0 : null

  return (
    <Card data-testid="option-protection-status-card">
      <CardBody>
        <VStack align="stretch" spacing={3}>
          <Flex justify="space-between" align="center" wrap="wrap" gap={2}>
            <Box>
              <HStack spacing={2} align="center">
                <Heading size="sm">{t('optionProtection.title')}</Heading>
                <Badge colorScheme={status.live_opening_allowed ? 'green' : 'orange'}>
                  {status.live_opening_allowed
                    ? t('optionProtection.liveAdmitting')
                    : t('optionProtection.liveBlocked')}
                </Badge>
              </HStack>
              <Text fontSize="xs" color="gray.500" mt={1}>
                {t('optionProtection.groupMeta', {
                  id: status.group.id,
                  mode: status.group.mode,
                  env: status.group.option_environment,
                  subaccount: status.group.subaccount_id,
                })}
                {' · '}
                {formatPPMToPercent(status.group.min_coverage_ppm)} / {formatPPMToPercent(status.group.target_coverage_ppm)}
              </Text>
            </Box>
            <HStack spacing={2}>
              {canObserveAudit && (
                <Button size="xs" colorScheme="blue" variant="outline" onClick={onObserve} isLoading={observing}>
                  {t('optionProtection.observeAudit')}
                </Button>
              )}
              {onRefresh && (
                <Button size="xs" variant="outline" onClick={onRefresh} isLoading={refreshing}>
                  {t('optionProtection.refresh')}
                </Button>
              )}
            </HStack>
          </Flex>

          <Alert status={status.live_opening_allowed ? 'success' : 'warning'} variant="subtle" borderRadius="md" py={2}>
            <AlertIcon />
            <Text fontSize="sm" data-testid="option-protection-reason">
              {resolveReasonText(t, status.reason_code)}
            </Text>
          </Alert>

          {shortfallSat !== null && shortfallSat > 0 && (
            <Alert status="error" variant="left-accent" borderRadius="md" py={2} data-testid="option-protection-shortfall-alert">
              <AlertIcon />
              <Text fontSize="sm">
                {t('optionProtection.shortfallWarning', { amount: formatSatToBTC(shortfallSat) })}
              </Text>
            </Alert>
          )}

          {/* Separate Allowed New Opening Capacity vs Existing Inventory Protection Shortfall */}
          <SimpleGrid columns={{ base: 1, md: 2 }} spacing={3}>
            <Box p={3} borderWidth="1px" borderRadius="md" data-testid="option-protection-allowed-capacity">
              <Text fontSize="xs" color="gray.500">{t('optionProtection.allowedNewCapacity')}</Text>
              <Text fontSize="lg" fontWeight="bold" mt={1}>
                {allowedCapacityLabel}
              </Text>
              <Text fontSize="xs" color="gray.500" mt={1}>
                {t('optionProtection.allowedNewCapacityHint')}
              </Text>
            </Box>

            <Box p={3} borderWidth="1px" borderRadius="md" data-testid="option-protection-shortfall">
              <Text fontSize="xs" color="gray.500">{t('optionProtection.existingShortfall')}</Text>
              <Text fontSize="lg" fontWeight="bold" color={shortfallSat && shortfallSat > 0 ? 'red.500' : undefined} mt={1}>
                {shortfallSat === null
                  ? t('optionProtection.unverifiedValue')
                  : shortfallSat > 0
                    ? formatSatToBTC(shortfallSat)
                    : t('optionProtection.noShortfall')}
              </Text>
              <Text fontSize="xs" color="gray.500" mt={1}>
                {t('optionProtection.existingShortfallHint')}
              </Text>
            </Box>
          </SimpleGrid>

          <SimpleGrid columns={{ base: 1, md: 2 }} spacing={3}>
            <Box p={3} borderWidth="1px" borderRadius="md" data-testid="option-protection-gate">
              <HStack justify="space-between" mb={1}>
                <Text fontSize="xs" fontWeight="semibold">{t('optionProtection.gateSection')}</Text>
                <Badge colorScheme={member?.runtime?.opening_blocked !== false ? 'red' : 'green'}>
                  {member?.runtime?.opening_blocked !== false
                    ? t('optionProtection.gateBlocked')
                    : t('optionProtection.gateOpen')}
                </Badge>
              </HStack>
              {member?.runtime?.put_hold_active && (
                <Badge colorScheme="purple" mb={1}>{t('optionProtection.putHoldActive')}</Badge>
              )}
              {member?.runtime && member.runtime.block_sources.length > 0 ? (
                <Wrap spacing={1} mt={1}>
                  {member.runtime.block_sources.map((src) => (
                    <WrapItem key={src}>
                      <Badge variant="outline" fontSize="2xs">{src}</Badge>
                    </WrapItem>
                  ))}
                </Wrap>
              ) : (
                <Text fontSize="xs" color="gray.500">{t('optionProtection.noBlockSources')}</Text>
              )}
            </Box>

            <Box p={3} borderWidth="1px" borderRadius="md" data-testid="option-protection-reservations">
              <Text fontSize="xs" fontWeight="semibold" mb={1}>{t('optionProtection.reservationsSection')}</Text>
              <Text fontSize="xs">
                {t('optionProtection.activeReservations')}:{' '}
                <strong>{reservations?.active_count ?? 0}</strong> / {formatSatToBTC(reservations?.occupied_sat ?? 0)}
              </Text>
              <Text fontSize="xs" color="gray.500" mt={1}>
                {t('optionProtection.staleReservations')}: {reservations?.stale_revision_count ?? 0} / {formatSatToBTC(reservations?.stale_occupied_sat ?? 0)}
              </Text>
            </Box>
          </SimpleGrid>

          <Box p={3} borderWidth="1px" borderRadius="md" data-testid="option-protection-authority">
            <HStack justify="space-between" mb={1}>
              <Text fontSize="xs" fontWeight="semibold">{t('optionProtection.authoritySection')}</Text>
              <Badge colorScheme={authority?.active ? 'green' : 'gray'}>
                {authority?.active ? t('optionProtection.authorityActive') : t('optionProtection.authorityInactive')}
              </Badge>
            </HStack>
            {authority && (
              <Text fontSize="xs">
                {t('optionProtection.revision', { rev: authority.evidence_revision })} · {t('optionProtection.validUntil', { time: authority.valid_until })}
              </Text>
            )}
            {worker && worker.last_success_at && (
              <Text fontSize="xs" mt={1}>
                {t('optionProtection.coveredVsRequired', {
                  covered: formatSatToBTC(worker.covered_sat ?? 0),
                  required: formatSatToBTC(worker.required_covered_sat ?? 0),
                  grid: formatSatToBTC(worker.grid_upper_sat ?? 0),
                })}
              </Text>
            )}
            {worker?.last_refresh_at && (
              <Text fontSize="xs" color="gray.500" mt={1}>
                {t('optionProtection.lastRefresh', { time: worker.last_refresh_at })}
              </Text>
            )}
          </Box>

          {budget && (
            <Box p={3} borderWidth="1px" borderRadius="md" data-testid="option-protection-budget">
              <Text fontSize="xs" fontWeight="semibold" mb={1}>{t('optionProtection.budgetSection')}</Text>
              <SimpleGrid columns={{ base: 1, sm: 2 }} spacing={1}>
                <Text fontSize="xs">
                  {t('optionProtection.budgetActiveOrders')}: <strong>{budget.active_order_count}</strong> / {budget.unknown_order_count}
                </Text>
                <Text fontSize="xs">
                  {t('optionProtection.budgetReserved')}: <strong>{formatMicrosToUSDC(budget.reserved_budget_usdc_micros)}</strong>
                </Text>
                <Text fontSize="xs">
                  {t('optionProtection.budgetRollingSpend')}: <strong>{formatMicrosToUSDC(budget.rolling_spend_usdc_micros)}</strong> / {formatMicrosToUSDC(status.group.max_rolling_usdc_micros)}
                </Text>
                <Text fontSize="xs" color="gray.500">
                  {t('optionProtection.budgetSettlement')}: {formatMicrosToUSDC(budget.total_settlement_usdc_micros)}
                </Text>
              </SimpleGrid>
            </Box>
          )}

          <Box p={3} borderWidth="1px" borderRadius="md" data-testid="option-protection-audit">
            <HStack justify="space-between" mb={1}>
              <Text fontSize="xs" fontWeight="semibold">{t('optionProtection.auditSection')}</Text>
              <Badge colorScheme="gray">{t('optionProtection.auditOnlyBadge')}</Badge>
            </HStack>
            {latestObs ? (
              <>
                <Text fontSize="xs">
                  {t('optionProtection.auditSummary', {
                    covered: formatSatToBTC(latestObs.observation.covered_sat),
                    grid: formatSatToBTC(latestObs.observation.grid_upper_sat),
                    headroom: formatSatToBTC(latestObs.observation.projected_headroom_sat),
                  })}
                </Text>
                <Text fontSize="xs" color="gray.500" mt={1}>
                  {t('optionProtection.auditObservedAt', { time: latestObs.observation.observed_at })}
                </Text>
              </>
            ) : (
              <Text fontSize="xs" color="gray.500">{t('optionProtection.noAuditYet')}</Text>
            )}
          </Box>

          <Divider />
          <Text fontSize="xs" color="gray.500">
            {t('optionProtection.riskNotice')}
          </Text>
        </VStack>
      </CardBody>
    </Card>
  )
}

interface OptionProtectionStatusPanelProps {
  botId: string
}

const OptionProtectionStatusPanel: React.FC<OptionProtectionStatusPanelProps> = ({ botId }) => {
  const { t } = useTranslation()
  const toast = useToast()
  const [groupId, setGroupId] = useState<string | null>(null)
  const [status, setStatus] = useState<OptionProtectionGroupStatusResponse | null>(null)
  const [loading, setLoading] = useState(true)
  const [refreshing, setRefreshing] = useState(false)
  const [observing, setObserving] = useState(false)

  const loadStatus = useCallback(async (isManual = false) => {
    if (!botId) {
      setLoading(false)
      return
    }
    if (isManual) setRefreshing(true)
    try {
      const { option_protection_groups: groups } = await getOptionProtectionGroups()
      const matched = (groups || []).find((g) => Array.isArray(g.bot_ids) && g.bot_ids.includes(botId))
      if (!matched) {
        setGroupId(null)
        setStatus(null)
        return
      }
      setGroupId(matched.id)
      const detail = await getOptionProtectionGroupStatus(matched.id)
      setStatus(detail)
    } catch {
      // Non-admin sessions or unconfigured instances receive 403/503; hide panel quietly.
      setGroupId(null)
      setStatus(null)
    } finally {
      setLoading(false)
      setRefreshing(false)
    }
  }, [botId])

  useEffect(() => {
    void loadStatus(false)
    const timer = setInterval(() => { void loadStatus(false) }, 15000)
    return () => clearInterval(timer)
  }, [loadStatus])

  const handleObserve = useCallback(async () => {
    if (!groupId) return
    setObserving(true)
    try {
      const res = await triggerOptionProtectionGroupObserve(groupId)
      toast({
        title: t('optionProtection.observeSuccess', { status: res.status }),
        status: 'info',
        duration: 3000,
      })
      await loadStatus(false)
    } catch {
      toast({
        title: t('optionProtection.observeFailed'),
        status: 'error',
        duration: 3000,
      })
    } finally {
      setObserving(false)
    }
  }, [groupId, loadStatus, t, toast])

  if (loading) {
    return (
      <Flex justify="center" py={2}>
        <Spinner size="sm" />
      </Flex>
    )
  }

  if (!status) {
    return null
  }

  return (
    <OptionProtectionStatusView
      status={status}
      botId={botId}
      refreshing={refreshing}
      observing={observing}
      onRefresh={() => { void loadStatus(true) }}
      onObserve={() => { void handleObserve() }}
    />
  )
}

export default OptionProtectionStatusPanel

# Put 订单与保费预算主库账本（P2 持久化基础）

`3.135.0-rc1` 在主库（SQLite / MySQL）新增版本化加法迁移 `2026120801_put_protection_orders`，建立保护性 Put 订单尝试、逐笔成交与保费预算流水三张业务表。该持久化层**不启动真实期权下单或自动展期**，只为后续受控执行器与只读状态查询提供原子事务基础。

## 表结构与不变量

- `put_protection_orders`：记录逻辑计划 ID、物理尝试 ID（唯一）、唯一关联 `label`、可空字符串远端订单 ID（`(group_id, remote_order_id)` 唯一）、精确聪数（`requested_sat` / `filled_sat`）、限价与费用上限（`*_usdc_micros_per_btc`）、最坏预留保费（`reserved_budget_usdc_micros`）、累计毛支出（`spent_usdc_micros`）、状态机与乐观锁 `revision`。
- `put_protection_fills`：按 `(group_id, instrument_name, venue_trade_id)` 唯一去重，保证逐笔成交可幂等重放；同一成交 ID 若携带冲突数量、价格或费用将被拒绝。
- `put_protection_budget_ledger`：按 `(group_id, event_id)` 唯一去重记录 `RESERVE`、`FILL`、`RELEASE` 与 `EXPIRY_SETTLE` 流水。到期交割入账单列在 `settlement_payout_usdc_micros`，**绝不冲减毛支出预算**。

## 事务规则

1. **原子预算预留（`ReservePutProtectionOrder`）**：在同一写事务中（SQLite 写锁 / MySQL `REPEATABLE READ + FOR UPDATE`）校验单笔上限、保护周期毛支出上限与滚动窗口毛支出上限。若本组存在任意未结 `UNKNOWN` 订单，直接拒绝提交新单。
2. **`UNKNOWN` 保留占额（`MarkPutProtectionOrderUnknown`）**：RPC 超时或状态不明时转入 `UNKNOWN`，不释放 `reserved_budget_usdc_micros`，即使跨过旧保护周期或滚动窗口仍继续计入已占用预算。
3. **逐笔成交结转（`ApplyPutProtectionFill`）**：同一事务写入去重成交、累加 `spent_usdc_micros`、将预留缩减至剩余未成交量的最坏成本，并写预算流水。全部成交时自动结清（`FILLED` / `settled=1`）。
4. **终态释放（`FinalizePutProtectionOrder`）**：仅当核实终态成交量与本地已入账 `filled_sat` 一致时，允许结清 `CANCELED` / `EXPIRED` / `REJECTED` / `FILLED` 并释放未成交部分的预留；已成交毛支出永久计入预算。
5. **只读汇总（`ReadPutProtectionBudgetStatus`）**：已接入管理员只读接口 `GET /api/option-protection-groups/:id/status` 的 `budget` 字段，并与 WebUI 保护组状态面板联动展示。

## 验收边界

- 隔离 SQLite 通过单笔／周期／滚动预算、双连接并发争抢最后一笔预算、`UNKNOWN` 跨窗口保留与阻断、成交幂等重放、部分成交撤单释放余量、到期交割单列，以及 `up` / `down` 迁移回滚验证。
- 真实 Deribit 期权写接口、MySQL 实机压测及私有账户实盘均待后续阶段验收。

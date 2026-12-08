# Put 保护组配置

保护组把网格成员、Deribit 子账户、覆盖规则和保费预算放在同一份主配置里。保存配置不会启动任务。`paper` 可导入 [模拟准入](../tools/putpaper/README.md#使用保护组配置)，单 Bot 的 `shadow` 可导入 [影子预览](../tools/putshadow/README.md#使用保护组配置)。`verified_grid` 是明确启用的受限单网格模式，按已持有 Put 的证据控制网格开仓。

## 范围与单位

- 网格成员须为主配置中的 Binance BTC 普通现货多头单网格，支持 `BTCUSDT` / `BTCUSDC`。允许先添加未启动的 Bot。Bot ID 在各组之间只能出现一次。
- 期权腿限定 Deribit BTC 线性 USDC Put。用 `environment` 与正整数 `subaccount_id` 标识专用账户，同组合不得跨环境，一个子账户只能归属一个组。配置记录账户声明，不是账户认证或持仓证明。
- `*_sat` 是聪（1 BTC = 100,000,000 聪），`*_ppm` 是百万分比，`*_usd_cents` 是美元分，`*_usdc_micros` 是百万分之一 USDC，`*_seconds` 是秒。配置只接受整数金额及阈值，不从成交额、账户余额或浮点数猜测。
- 最低覆盖率不能高于目标覆盖率；补保超额不得高于仓位上限；证据时效、提前续保和保护截止须按顺序设置。保费预算限额按权利金与费用的毛支出口径，单笔 ≤ 单保护周期 ≤ 滚动窗口。当前只是配置阈值，不会预留金额或记账。

以下仅为格式示例，不是交易参数建议。将 Bot ID 与期权子账户替换为自己的已核实值；不要在配置段或消息中填写 Key、Secret 或令牌。

```yaml
option_protection_groups:
  - schema_version: 1
    id: btc-grid-protection
    mode: shadow
    bot_ids: [binance:btcusdt:spot]
    option_account:
      venue: deribit
      environment: mainnet
      subaccount_id: 123456
      contract_family: btc_linear_usdc
    risk:
      min_coverage_ppm: 500000
      target_coverage_ppm: 600000
      max_exposure_sat: 20000000
      max_overbuy_sat: 1000000
      min_strike_usd_cents: 8500000
      max_strike_usd_cents: 9500000
      max_limit_usdc_micros_per_btc: 1300000000
      max_spread_ppm: 50000
      max_evidence_age_seconds: 300
      max_quote_age_seconds: 60
      protection_cutoff_seconds: 86400
      renew_ahead_seconds: 259200
      min_remaining_seconds: 604800
      max_remaining_seconds: 2592000
    budget:
      max_order_usdc_micros: 25000000
      max_cycle_usdc_micros: 75000000
      max_rolling_usdc_micros: 150000000
      rolling_window_seconds: 2592000
```

## 配置保存与维护

- 初次加载的 YAML 及主库 `app_config` 使用相同校验。运行实例的配置管理由管理员访问 `GET /api/option-protection-groups` 获得列表及 `ETag`，然后用 `PUT /api/option-protection-groups` 提交 `{"option_protection_groups": [...]}` 与同一 `If-Match` 值。PUT 是全量列表替换；显式空列表解除所有配置关系。普通用户与免登录模式不能访问。
- 过期版本收到 `412`，重新 GET 核对后再保存。缺少前置版本收到 `428`；不合法数据收到 `400`。保护组独立修改 `app_config`，不写 Bot 镜像。主文档与审计历史同事务写入，并检查实际主文档修订号。
- 老版通用配置保存如果省略这一段，会保留当前组。通用 Web 编辑和迁移导入不用于修改保护组；迁移到新实例时先导入成员配置，再单独提交保护组。有效保护组必须始终引用兼容成员。删除关联 Bot、替换或删除其独立完整配置前，先解除组关系。
- `shadow` 可用 `hold_unverified` 安装持续封锁。`verified_grid` 同样以该屏障启动，要求主网、一个专用 Binance BTC 现货多头 Bot、`restore_owned_cancel_openings` 和专用 Deribit 只读子账户。切换模式或修改已启用的策略，必须在 Bot 停止后通过管理员接口提交。
- `verified_grid` 还要求经授权的进程设置 `QUANTMESH_ENABLE_VERIFIED_PUT_GRID=1`，并从受信环境注入 `PUTSHADOW_DERIBIT_READ_CLIENT_ID` 与 `PUTSHADOW_DERIBIT_READ_CLIENT_SECRET`。这个模式只使用已持有的 Put，期权买入和自动展期仍在模拟阶段。私有账户验收待完成。[运行时和账户核对](PUT_GRID_DURABLE_ADMISSION.md)

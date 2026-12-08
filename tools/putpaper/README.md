# 保护性 Put 模拟开仓准入

`putpaper` 用预先编写的事件演练 BTC 现货多头网格的共享开仓额度。每个 SQLite 文件只保存一个模拟保护组；工具不读取实盘配置、主库或凭据，也不访问网络。

## 运行样例

在仓库根目录运行。目录会在本地临时区创建，命令只写专用模拟库。系统需具备 Go 与 SQLite 驱动所需的 C 编译工具链。

```bash
paper_dir=$(mktemp -d) && go run ./tools/putpaper -db "$paper_dir/demo.putpaper.sqlite" -input tools/putpaper/testdata/admission.json
```

输出 JSON：`receipts` 是每个事件的原始结果，`snapshot` 是最后已提交的模拟账本。第二次用同一文件和脚本时事件返回 `replayed: true`，额度预留和成交不会被应用两次。另一个脚本可省略 `seed`，用相同 `group_id` 接着运行。既有非模拟库及符号链接不会被接管。每个事件单独提交；脚本中途报错时，已完成的事件不回滚，修正后可用相同事件 ID 重跑。

样例从 0.10 BTC 净库存、0.02 BTC 仍可能成交的网格买单、0.07 BTC 已确认 Put 保护开始。演示最低覆盖率 50%，新增 0.02 BTC 的订单通过；第二台 Bot 试图再加 1 聪会被拒。依次模拟部分成交、扣除 BTC 手续费、撤单请求及迟到成交，只有核实最终累计成交量才释放剩余预留。最后在保护截止时拒绝新增，净库存为 0.1099 BTC，仍可能成交的买单为 0.02 BTC。

## 使用保护组配置

通过 `-group-config` 传入管理员接口 `GET /api/option-protection-groups` 的 JSON 响应，或只包含 `option_protection_groups` 的 YAML 文件。工具不会读取主配置，也不会访问该接口或交易所。所选组由脚本 `group_id` 决定，必须声明 `mode: paper`。

```bash
paper_dir=$(mktemp -d) && go run ./tools/putpaper -db "$paper_dir/configured.putpaper.sqlite" -group-config tools/putpaper/testdata/protection-groups.yaml -input tools/putpaper/testdata/admission-configured.json
```

- 脚本种子需为组内每个 Bot 明确提交净库存（无库存也填 `0`），不得额外加入其他 Bot。已有订单与事件仍按成员归属核验。
- 开仓使用 `risk.min_coverage_ppm` 和 `risk.max_exposure_sat`。使用 `-group-config` 时脚本中的两项限额可以省略；如果同时填写非零值，必须与组配置一致。报告列出实际使用的限额和 `policy_fingerprint`。
- 续跑同一账本必须继续提供同规则的保护组。JSON/YAML 两种格式或成员列表排序不会改变摘要。更换账户、成员或任何规则时，用新模拟库演练；不改写旧库，也不能给已有独立样例库补绑。
- 脚本仍提供模拟保护量、保护截止及成交事件。预算、选约及续保规则参与配置校验和摘要绑定，但本阶段不交易 Put、不预留保费，也不重新计算脚本提供的保护量或期限。

## 输入协议

参考 [完整演练脚本](testdata/admission.json)。版本为 `1`，数量是整数聪（1 BTC = 100,000,000 聪），覆盖比例用百万分比（50% 写 `500000`）。时间采用 RFC 3339，规则按脚本逻辑时间生效，不按运行命令的时刻计算。事件不得早于最近已提交的事件；完全匹配的事件重放除外。

`seed.inventory_sat_by_bot` 指定组内 Bot 及其扣费后净库存。已有买单的 `filled_sat` 是已计入库存的历史累计毛成交，账本只预留 `quantity_sat - filled_sat`。`protection` 由演练脚本显式提供模拟的已核实保护量、单调递增版本和保护截止。截止取策略保护线和证据有效期中较早者。未知保护可省略，或使用 `verified: false`、`covered_sat: 0` 且省略 `deadline` 表示丢失证据。它不会读取影子报告的候选 Put，也不使用 `available_btc` 作为已确认覆盖。

| 事件 `kind` | 行为 |
| --- | --- |
| `reserve` | 指定 `bot_id`、`order_id` 和 `quantity_sat`。用 `库存 + 仍可能成交的买量 + 本次买量` 检查总仓位上限及最低数量覆盖率。成功才记为待成交订单。|
| `fill` | 指定订单、成交量 `quantity_sat` 和 BTC 手续费 `fee_sat`（即使为零也显式填）。从预留扣减毛成交，向净库存增加成交减费用。|
| `cancel_request` / `mark_unknown` | 记录待撤销或结果未知，保留剩余额度。未知订单另外阻断新增开仓。|
| `cancel_confirm` / `confirm_open` | 指定订单及交易所已核实的 `cumulative_fill_sat`。与本地账本不一致时事件失败，应先补成交。只有终态确认才释放剩余量；仍活动的订单继续占额。|
| `protection` | 以更高版本替换保护证据。保护不足、未知或到期时阻断新增，但不自动取消旧单。|
| `pause` / `resume` | 指定 `source`（`manual` 或 `circuit_breaker`）和 `hold_revision`。新暂停版本递增，恢复必须匹配活动版本。只操作指定来源。|
| `reduce_inventory` | 模拟真实减仓后的净库存减少量；不超过该 Bot 库存。可以在暂停期间执行。|
| `tick` | 推进模拟时钟并重新观察状态，不变更仓位或订单。|

## 组合账本、买入与结算

使用 `-portfolio` 和 `-group-config` 创建独立的 v3 模拟库。初始 `seed` 须提供 `put_wallet_usdc_micros`，不能注入手写的 `protection`。v1/v2 准入库继续使用原方式；组合库不原地升级或降级。支持无种子续跑及事件回执重放。

```bash
paper_dir=$(mktemp -d) && go run ./tools/putpaper -portfolio -db "$paper_dir/portfolio.putpaper.sqlite" -group-config tools/putpaper/testdata/protection-groups.yaml -input tools/putpaper/testdata/put-portfolio.json
```

`kind: put` 的 `put.action` 支持：

| 动作 | 行为 |
| --- | --- |
| `plan` | 根据现有网格敞口与脚本的计划敞口取较大值，按目标覆盖计算缺口。对期限、执行价、价差、步长和足量深度校验；按含费最高支出选一个合约，并原子预留单笔、周期、滚动和现金预算。靠近续保窗口的旧仓不抵扣新一期需求。 |
| `match` / `fill` | 使用一份新的合成盘口匹配保留的限价，或接收显式模拟成交（含唯一 `trade_id`）。只用已记录成交增加保护。每笔模拟保费和费上限以微 USDC 取整，预留向上、合成成交向下。 |
| `mark_unknown` / `cancel_confirm` | 未知委托不自动重发或撮合，保留剩余预算。终态累计成交必须与账本一致；迟到成交可用 `executed_at` 补记，按实际成交时点归入滚动预算，不刷新过期的整组持仓证据。不能释放未核实的预留。 |
| `reconcile` | `observed_lots_sat` 与所有有余额且未结算的合约逐项对照。差异封锁口径；只有完整对账能修复过期或漂移的证据。 |
| `settle` | 到期、订单归属无未结项时按模拟目的固定线性 USDC 结算，输入结算指数美元分。赔付按内在价值计算，仅入账一次。 |
| `reduce` | 注入已确认的模拟减持成交。订单不能卖空；全组在途网格买入均计入覆盖检查，减持后必须仍达到最低覆盖。卖出收入不冲减累计毛保费。 |

已达到保护截止的老 Put 不计入开仓覆盖，仍保留至结算。若晚于证据时效、持仓漂移或保护不足，现有开仓单进入模拟待撤，发出待撤状态不会释放余量。处理时间由脚本事件推进，工具不运行后台交易循环，也不会对任何交易所提交请求。合约与盘口是模拟输入，非实际推荐。

## 本阶段边界

- SQLite 内以一个事务完成开仓额度确认、预留和回执保存。事务锁覆盖同一个库的多连接请求，不授予交易所提交权。
- 归属库存恢复与只拒绝放行的真实网格门闩已有独立实现；它们不读取模拟账本。真实 Put 交易、有归属的遗留网格委托接管及实盘证据驱动的开仓放行仍未接入。
- 应用只对新模拟库应用内部版本化 schema。未提供修改现有业务数据库或降级的入口。回退 schema 仅在隔离内存库测试，不在真实账本上执行。

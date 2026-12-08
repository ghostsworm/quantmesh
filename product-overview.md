# QuantMesh 产品概览

> 当前版本：`3.135.0-rc1`（2026-12-08，开发中，未发布）

WebUI 风控页新增保护组实时状态面板（i18n），并新增主库 Put 订单、成交与保费预算事务账本（未启用实盘期权下单）。[Put 网格额度](docs/PUT_GRID_DURABLE_ADMISSION.md) · [Put 订单预算账本](docs/PUT_PROTECTION_ORDER_LEDGER.md)

管理员可通过只读端点 `GET /api/option-protection-groups/:id/status` 查看保护组门闩、主库额度修订、活跃预留、存量保护缺口、保费预算摘要与最新审计观测，不触发交易所调用或状态写入。

Deribit 测试网探针支持在发单前独立核对专用账户与拟用合约。[只读预检](tools/puttestnet/README.md#账户准备与只读预检)

启动可恢复成交前缀与交易所逐笔相符的部分入账槽位，Put 额度事务已通过隔离 MySQL 9.5.0 验收。[库存恢复](docs/OWNED_SPOT_INVENTORY_RECOVERY.md) · [额度验收](docs/PUT_GRID_DURABLE_ADMISSION.md)

Put 保护组的[主库额度事务](docs/PUT_GRID_DURABLE_ADMISSION.md)已接入单网格的 `verified_grid` 模式，支持短期准入和失效撤单。本地隔离测试通过，私有账户仍待验收。

[组合压力工具](tools/putstress/README.md)支持离线复现历史盘口驱动的网格与 Put 对比。

[Binance 网格重启恢复](docs/OWNED_SPOT_INVENTORY_RECOVERY.md)可显式启用归属开仓单撤销。账户挂单、订单意图和槽位一致时，按终态、逐笔成交与余额恢复库存。

`3.125.0-rc1` 增加 [Put 与网格证据审计](docs/PUT_GRID_OBSERVATIONS.md)。候选记录不是实盘放行凭据。

`3.124.0-rc1` 已接通 Put 网格保护额度与订单意图的主库事务，尚未开放实盘放行。

`3.123.0-rc1` 新增仅连接 Deribit 测试网的 [`puttestnet` 验收探针](tools/puttestnet/README.md)，未启用实盘。

`3.122.0-rc1` 新增 [`putpaper` 组合模拟](tools/putpaper/README.md) 与 [`putstress` 合成压力比较](tools/putstress/README.md)，真实 Put 交易仍未开放。

`3.121.0-rc1` 新增可显式启用的 [Put 网格开仓门闩](docs/PUT_GRID_OPENING_HOLD.md)。当前只阻断新增仓位，不接入真实 Put 执行。

`3.120.0-rc1` 的 [`putshadow`](tools/putshadow/README.md) 可导入单 Bot 的 `shadow` 保护组。报告列出实际生效的规则和摘要；持仓及预算仍以快照或只读证据为准。

`3.119.0-rc1` 的 [`putpaper`](tools/putpaper/README.md) 可按导出的 `paper` 保护组规则模拟网格准入，账本与规则绑定，重启不会静默切换规则。

`3.118.0-rc1` 新增 [Put 保护组配置](docs/OPTION_PROTECTION_GROUP_CONFIG.md)。管理成员、期权子账户、覆盖与预算，仍未接交易执行。

`3.117.0-rc1` 新增 [Binance BTC 现货网格归属库存恢复](docs/OWNED_SPOT_INVENTORY_RECOVERY.md)。核对原槽位及逐笔成交和费用后才能恢复，默认不启用。

`3.116.0-rc1` 新增 [`putpaper` 模拟准入](tools/putpaper/README.md)，用独立 SQLite 演练保护额度、部分成交、撤单核实及重启恢复。

`3.115.0-rc1` 新增 Deribit 子账户只读持仓与 QuantMesh 管理员网格账本观测。净库存和保费预算仍需核实并导入，采集不改变交易运行状态。

`3.114.0-rc1` 的 Put 影子工具可采集 Deribit 公开盘口，并与本地导入的脱敏账户快照一起评估。工具不连接交易账户，不改变 Bot 状态。

`3.113.0-rc1` 新增 BTC 现货多头网格的 Put 影子报告。用离线快照查看现有保护额度、拟买 Put 与保费上限，提供 JSON 和 Markdown 输出。使用方式见 [Put 影子报告](tools/putshadow/README.md)。

`3.112.0-rc12` 起，创建网页网格 replay 优化任务的预检继承 HTTP 请求取消并设有固定超时，校验和采用有文件大小上限的分块读取；任务仍在实际启动时再次读取行情。网页网格 replay 优化在占运行名额之前先读取本地已校验行情。缺一天或校验失败时不占名额，不会把下一个任务挡成「已有任务运行中」。任务开跑时会再读一次。未连接真实账户验收，也不代表盈利。

`3.112.0-rc10` 起，网页网格 replay 优化创建失败或运行失败时，页面上的原因不再包含行情目录。缺哪一天、校验失败仍然会说明。目录只留在服务端日志。未连接真实账户验收，也不代表盈利。

`3.112.0-rc9` 起，回放读取一个已校验的 zip 时，只接受里面唯一的 csv，条目名必须等于把 `.zip` 换成 `.csv`。带目录、`..`，或另有第二个 csv，整次失败。1 分钟日文件不能超过 2 MiB，一个月的资金费不能超过 256 KiB。未连接真实账户验收，也不代表盈利。

`3.112.0-rc8` 起，回放读取资金费时按窗口覆盖的月份检查。这些月份一个文件都没有，仍沿用填写的固定费率。只要有一个月有文件，其余月份也必须有，缺一个月整次失败，不能用别的月份顶上。结算时间落在文件名月份之外同样失败。未连接真实账户验收，也不代表盈利。

`3.112.0-rc7` 起，网页网格 replay 优化在创建任务时就读取本地已校验行情。缺一天、校验和不符或覆盖不完整，任务不会被保存，已经占上的名额也会释放。任务开跑时会再读一次。这次检查不下载，也不回退到交易所接口。未连接真实账户验收，也不代表盈利。

`3.112.0-rc6` 起，`tools/visionfetch` 下载的每个合约日文件必须是完整的 1440 根 1 分钟 K 线，用的是回放读取同一套检查。缺一根、时间戳重复或落在当天之外，本次下载的全部新文件都会删除；目录里已有但不完整的一天也不会被跳过。资金费文件不按分钟要求。未连接真实账户验收，也不代表盈利。

`3.112.0-rc5` 新增独立命令 `go run ./tools/visionfetch`，从 data.binance.vision 下载 U 本位合约 1 分钟文件和官方校验文件。任一文件校验失败、缺失，或服务器把请求重定向到别处，本次下载的全部新文件都会删除，已经校验过的文件保持不动。回放任务本身不下载。未连接真实账户验收，也不代表盈利。

`3.112.0-rc4` 起，网页网格 replay 优化只读取本地已校验的 Binance U 本位合约 1 分钟文件，目录缺省为 `data/kline/binance_vision`。缺一天、校验和不符或同一天同时存在 zip 与 csv，整次失败，不回退到交易所接口，也不补造 K 线。资金费只在调用方已经开启且本地有已校验结算序列时计入成本，否则沿用填写的固定费率。普通回测任务与不带 replay 的优化任务仍走原来的下载路径。未连接真实账户验收，也不代表盈利。

`3.112.0-rc3` 在盈利页只读展示最近一个已闭合自然日的日账。页面只传交易所，服务端按盈利汇总同一授权范围定位日期；没有报告显示未发布，已发布的一天原样带出差额和原因码。展示不改变汇总核实标志，也不改变提现权限。未连接真实账户验收。

`3.112.0-rc2` 新增合约日账证据导入：已授权的 Binance 账户可以把现有 USDT 本位合约只读证据写入日账的 futures 钱包。该记录标记为候选采样，现货与全仓杠杆仍缺，所以这一天保持未核实；汇总收益与提现权限不变。未连接真实账户验收。

新增单账户、USDT、固定三钱包（spot、spot_margin、futures）历史自然日日账，按精确十进制核对净权益变化与交易净收益、资金费、利息、未实现变化、明示估值变化及其他已核费用；复用既有成交/资金费/利息账本，新增历史证据/报告版本、只读 `GET /api/profit/daily-reconciliation` 与 Ruby 双格式验收。隔离 SQLite 与一次性 MySQL 生产组合通过，生产 Binance spot/Cross Margin 权益连接器、真实账户历史回补、后台调度、部署与盈利未验收，单日通过不解锁汇总或提现权限。

新增网页网格优化 replay 样本外验证：仅在训练窗口选参，冻结后评估紧接的测试窗口，分列固定基线、样本内/外收益与成本；默认每窗独立空仓、warm-up 仅用窗内已闭合 K 线，不跨窗复利。首版限定单向合约 grid 与小规模网格搜索，历史结算资金费率仅用于成本；详见 [回放报告](docs/reports/2026-11-05-replay-walkforward.md)。

FundingCarry 管理员释放在准备提交后中断，可以在新的只读 runtime 上通过显式续办完成。续办复用原释放 operation/receipt，绑定账户范围、当前证据、owner 与 revision，并追加独立管理员审计；普通 takeover 不允许接管 release_pending/released 的规则保持不变。只清理对应 recovery Gate，不启动或重放交易。详见 [续办协议与验收边界](docs/funding-recovery-release-resume.md)。

MCP 客户端配置身份不一致已修复：新令牌的连接地址与各格式 JSON 均来自同一次颁发结果。配置只在当前页面内存中保留，未颁发、吊销当前令牌或刷新页面后不会自动回退到旧全局令牌；重新颁发后旧令牌的延迟吊销响应也不会清除新配置。

此前（`3.111.0-rc1195`）将 MCP 令牌改为按张颁发。只读令牌只能查询且不发通知；读写令牌在颁发时必须指定通知渠道和地址，同一次请求里的修改全部完成后只通知一次。设置页可复制带密钥的 Streamable HTTP 地址。升级前的单个全局令牌继续有效，其写权限仍由原全局开关决定，且不单独通知。

此前 RC1193 将原根目录 `package main`（含同包测试）整体迁至 `internal/app`，并新增 `cmd/quantmesh` 作为启动入口；同步更新构建、部署、CI 与开发说明。此为目录结构整理，不改变交易行为，也不代表真实实盘或盈利验收。

RC1192 在 RC1191 基础上，从原始 `order_fills` 枚举账户成交流，并从 `trades` 与 `order_fills` 双向清点历史账户 scope；孤立成交、无归属/未归档 scope、无效买卖订单号、订单 side/累计成交量不匹配、无法证明计价币的手续费及手续费总额差异均 fail-closed。由于现有权益采样没有按日可核对的净外部资金流证据，累计及日/周/月收益的“已核实”标志暂不通过；逐订单手续费归属和历史权益日账仍待完成，这不是盈利验收。FundingCarry 管理员人工解锁已有 durable 预览/授权/CAS/读回路径；本版本增加 release_pending 跨 runtime 的显式续办与并发/故障注入，当前验证范围以续办协议报告为准。RC1192 已合入并推送至 main；RC1193 结构整理尚未提交或发布。

RC1190 为 SQLite 对账迁移连接获取阶段增加有界、可取消的 BUSY/LOCKED 重试，解决并发冷启动连接因 SQLite 锁竞争而提前失败的问题；MySQL 连接、命名锁和 schema 路径不变。须以本地完整门禁及远端同 SHA CI 结果验收，未发布、未验收真实实盘或盈利。

RC1187 将新 FundingRecovery outbox 的 `ExpectedRuntimeRevision` 纳入投影哈希，并在 receipt/outbox 配对和生产 runtime CAS 前交叉核对。旧格式 payload 仍可读作审计证据，但因缺少该 revision 绑定而禁止自动投影/重放，转人工核账。RC1188 修正 MySQL outbox 测试将十六进制哈希误 CAST 为 JSON 的夹具错误；RC1189 再修正该测试的旧哈希 helper 漏掉 `ExpectedRuntimeRevision`，生产校验逻辑不变。MySQL 与完整 CI 仍须验收。

FundingCarry 管理员 Binance funding-income 核账现支持 durable receipt/outbox 重试；投影失败仅允许精确 operation 的 pending receipt/outbox 恢复；游标推进后重试旧 operation 按 outbox 目标版本校验并返回自身历史 cursor snapshot，不重新查询来源、不修改当前 cursor。生产 service/router 故障注入回归覆盖 pending 恢复、CAS 已写后响应丢失、新 runtime generation 显式 takeover、连续窗口推进及旧操作重放，并确认 Gate/hold 保持。该 restart simulation 使用同一隔离 SQLite StorageService；真实 OS 进程重启、独立多实例 storage handles、MySQL、同 SHA CI 尚待验收。RC1185 新增耐久历史异常记录和管理员追加式 funding adjustment API：原始行不覆盖，迟到/改写/删除差异保存精确差额及审计依据；调整经 operation/CAS 与 receipt/outbox 持久投影，之后须完整来源回扫一致才推进 cursor/标记 verified，hold 仍须独立显式解锁。MySQL、多进程及同 SHA CI 尚待验收。零金额行可留作来源事实，不代表收益；双扫描摘要并非交易所独立签名证明，因此来源完整性仍未闭环。另修复管理员期初 snapshot 时间早于录入时间被错误拒绝的问题。

RC1166 本地集成测试覆盖隔离 SQLite StorageService、生产核账 service/router、显式 owner takeover、原 client order ID venue 查询、attempt 与 provisional child 同步 CAS 绑定及 hold 保持。RC1171 增加经 SymbolManager/BotManager 和 FundingCarry 真实构造函数建立并登记 retained recovery runtime，再由管理员 HTTP 执行 takeover/found 的模拟组合测试；策略循环、订单重放、账务投影和 Gate 解锁均保持关闭。venue 为测试 fixture，MySQL、真实多进程、费用/借贷入账及持久 Gate 解锁仍待验证。

历史阶段里程碑（RC1173）：在 RC1172 的 fill/cursor 基础上，为完整权威 fill 中 commission unknown 的交易增加管理员人工 fee adjustment API。费用记录以 append-only 独立 event 保存，要求准确匹配 episode/child/trade、source revision 和 CAS revision，原始签名 decimal 与币种不折算；凭证以 SHA-256 摘要绑定审计记录，actor 由管理员 session 注入。durable receipt/outbox 与 retained runtime CAS 读回支持响应丢失重试和幂等重复请求；测试中 Gate/hold 保持。正数为新增费用、负数为更正/返佣；人工输入和外部凭证摘要不构成交易所自动核验。

RC1173 阶段限制记录：当时的 permit、Gate 来源约束、recovery outbox 与 takeover 基础能力仍受此前验收边界约束；RC1173 只增加受限人工费用记录能力，不提供借贷/还款/利息/资金费账本、跨币估值、持久 Gate 解锁或自动订单重放。MySQL DSN/多进程竞争、完整真实重启链、正式启动恢复装配、远端同 SHA CI、真实账户与盈利证据尚未验收。以上内容是历史阶段记录；当前状态以本页版本头与 Goal Teams 最新验收记录为准。

## 主要功能

- 多交易所网格 / 趋势 / 套利策略引擎（spot + perpetual）
- 可视化配置 + 多 Bot 并行管理 + 实时风控
- 回测 / 优化器 + 历史数据导出
- 多 AI 上游（OpenAI 兼容 / Claude 原生 / Gemini，含 DeepSeek / Moonshot / 智谱 / Ollama / OneAPI / Poe 等自定义 base_url）的市场解读、参数建议、新闻分析
- WebUI（React + Chakra）+ REST API + WebSocket 推送 + Telegram / 邮件 / Webhook 告警
- **PostHog / Sentry 可观测性错误上报（用户主动配置后启用）**
- **内嵌 MCP Streamable HTTP 服务。按张颁发只读或读写令牌，读写令牌完成修改后按指定渠道通知；可被 Claude Desktop / Cursor / 自研 Agent 直接调用 Bot、持仓、订单、PNL、对账、风控、系统健康与诊断工具**
- CI 会执行 Go 全仓单元测试、覆盖率摘要与 WebUI Vitest 单测，当前 Go 全仓语句覆盖率已推进到 `33.2%`

## 设计思路

- **单进程多 Bot**：每个 Bot 是 `(exchange, symbol, market_type)` 三元组，独立运行时与配置，统一存储
- **存储优先 SQL**：SQLite 默认，可切 MySQL / Postgres；配置文件作为可导入/导出的源
- **配置即数据**：YAML 与数据库双源，热更新；首次启动会自动迁移
- **WebUI 完全独立于后端**：通过 `/api/*` 通信，i18n 走 react-i18next（**禁止硬编码文案**）
- **AI 协议无关执行层**：`ai/service` 的 transport 层（`transport_{gemini,openai,claude}.go`）将「统一中立请求 → provider 协议请求/响应 → 统一结果」三步抽象为 `providerTransport` 接口；所有 provider 统一走异步任务队列 + 轮询，共享重试 / 超时 / token 统计。新增 provider 只需加一个 transport 适配器，业务层与配置层无感。配置通过 `provider + model + api_key + base_url` 任意组合上游（含命名上游 `ai.upstreams` 与模块级 `upstream_ref`）
- **可观测性**：
  - 日志写文件 + SQLite，前端可查询
  - Prometheus `/metrics` 端点
  - HTTP 响应统一带 `X-App-Version` / `X-Server-Version` 头
  - 错误自动上报到 17push（用户提供 API Key 后即生效，无 key 时整套静默）
  - 可选 PostHog / Sentry 错误上报（用户提供 Project API Key / DSN 后即生效）

## 当前待办

- [ ] MCP stdio 适配（目前仅 streamable HTTP，部分老 agent 客户端需要 stdio）
- [ ] 可观测性上报范围扩展：策略/下单失败、交易所 WS 异常断连
- [ ] 移动端响应式适配优化
- [ ] **偶发 CPU 100% busy-loop 现场确认**（社区 issue，rc14 已修复疑似根因，待真实 dump 验证）：现象为运行中偶发某 goroutine 空转占满 CPU、重启又正常。已定位高可能根因——`dynamic_adjuster`/`trend_detector` 读价格订阅 channel 漏判 `ok`，PriceMonitor 停止关闭 channel 后空转（rc14 已修）。另已审计 WebSocket（重连均有退避、出错即 return）并加固 KuCoin ping ticker、PricePollInterval 零值隐患（rc13）。已加入 `SIGUSR1` goroutine 栈快照工具（`monitor/stackdump.go`）用于抓现场，待用户回传一次真实 dump 做最终确认。

## 集成手册

### 17push 错误上报

1. 注册 [17push.com](https://17push.com) 并生成 API Key
2. 进入「全局设置 → 错误自动上报」，粘贴 Key 并启用
3. 点「测试连接」确认通；之后所有 `logger.Error` / 5xx / panic 会自动上报

### PostHog / Sentry 可观测性

1. 进入「全局设置 → 可观测性上报」
2. 填入 PostHog Project API Key 或 Sentry DSN，按需设置环境名
3. 点对应「测试」按钮确认通；之后 `logger.Error` / 5xx / panic 会同步上报到已启用的平台

### MCP 服务

1. 进入「全局设置 → MCP 服务」，为令牌填写名称并选择只读或读写权限。读写令牌必须配置通知渠道及该渠道要求的地址。
2. 颁发后复制连接地址，或切换客户端格式并复制 JSON。JSON 旁显示本次令牌的名称与权限，地址和 Bearer 头使用同一张新令牌；旧全局令牌不会被自动填入此配置。
3. 密钥和配置仅在本次页面中展示，请在刷新或离开前保存。已颁发列表不包含明文密钥；刷新后需重新颁发才能生成新配置，原令牌在被吊销前仍有效。
4. 只读令牌可调用 `qm_list_positions`、`qm_reconciliation_latest`、`qm_order_pnl_audit`、`qm_risk_events` 等查询工具；只有读写令牌允许修改，成功修改按其通知设置发送通知。旧全局写开关只控制旧版全局令牌。
5. 吊销当前展示的令牌后，页面清空对应密钥与 JSON 并禁用复制。吊销其他令牌或停用旧全局令牌不会替换当前新令牌的配置。

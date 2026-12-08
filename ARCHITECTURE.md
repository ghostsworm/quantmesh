# QuantMesh 架构入口

当前版本：`3.135.0-rc1`（开发中，未发布）。详细历史架构见 [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md)，本文记录当前应用边界与本轮验证链路。

## Put 主网观测证据审计

`POST /api/option-protection-groups/:id/observe` 由正式管理员触发。运行时核对持有的 Put 网格门闩、账户范围、Binance 账户挂单与 BTC 余额；严格确认 Deribit 只读身份与保护资格，再复核网格与配置摘要。只追加 `put_grid_observations`，与真实额度表隔离。不补标、接管或取消归属不明的旧订单。另提供正式管理员只读接口 `GET /api/option-protection-groups/:id/status` 与 WebUI 保护组状态面板（`OptionProtectionStatusPanel`），仅读取本地运行时内存状态与主库表，分列门闩来源、工作线程诊断（含存量缺口与允许新增量）、主库额度修订、活跃／旧修订预留汇总、Put 订单与保费预算账本（`2026120801_put_protection_orders`，不启用真实期权下单）及最新审计观测，不触发交易所请求或状态写入。见 [观测接口说明](docs/PUT_GRID_OBSERVATIONS.md)、[额度事务](docs/PUT_GRID_DURABLE_ADMISSION.md) 与 [Put 订单预算账本](docs/PUT_PROTECTION_ORDER_LEDGER.md)。

## Deribit Put 测试网探针

`puttestnet` 通过固定的测试网 JSON-RPC 地址、测试网标记和专用子账户验证隔离目标。只读预检可独立核对账户、合约与限额，不创建订单回执。买入先独占落盘回执，只执行一次限价请求；读取成交、撤单和交割时核对原订单与费用。工具不被生产启动、网格开仓或任何自动交易运行时引用。参见 [测试网验收说明](tools/puttestnet/README.md)。

## Put 组合模拟与压力比较

`putpaper -portfolio` 使用独立 v3 模拟库。网格库存、订单意图、Put 权利金预留、成交、结算及事件回执在同一事务内更新。模拟开仓只认已确认且证据未过期的 Put；未知请求保留预算及阻断。`putstress` 独立比较固定价格路径与假设成本，不读取真实订单或持仓；离线预检不授予交易能力。`putstress` 另支持导入带 SHA-256 的时间对齐历史盘口和交割指数。历史行情驱动 Put 的买入成本和估值，网格成交仍按同一价位穿越模型模拟。详见 [模拟说明](tools/putpaper/README.md#组合账本买入与结算) 与 [压力比较](tools/putstress/README.md)。

## Put 保护组配置

`option_protection_groups` 是 `app_config` 中的独立、版本化配置段。声明的账户不包含凭据。YAML 和数据库 JSON 共用严格校验；真实管理员通过专用 API 更新，列表 ETag 和数据库修订均校验，主文档与历史同事务保存。不写 Bot 镜像，不调用热更新、风控或订单执行。支持 `shadow` 与 `paper` 模式声明，`paper` 配置可显式导入离线准入；单 Bot 的 `shadow` 配置可导入计划预览。两者共用导出解析与规则摘要，不接入真实交易运行时。见 [保护组配置](docs/OPTION_PROTECTION_GROUP_CONFIG.md)。

## Put 网格开仓门闩

显式的 `hold_unverified` 在单 Bot 的影子组上启用。网格构造器先核对合并后的 Bot 范围，再把组专属来源装入共享 `OpeningGate`。执行器仍使用原有物理开仓授权和持仓约束；独立暂停不会被普通恢复移除。启用或解除通过 Bot 生命周期锁串行，只在停止后保存。不接管遗留订单，不将影子或模拟证据用于放行。有保护标签的开仓意图与额度预留共享 SQLite/MySQL 写事务，物理提交前核对预留和证据有效期；新增主库额度发布接口，按主网认证证据、策略指纹和意图修订校验后写入短期有效额度。显式启用的 `verified_grid` 在持仓快照屏障内发布额度，由本地期限检查和 SQL 预留共同约束提交。到期先封锁并核实自有开仓买单终止，再刷新。影子组继续只拒绝。见 [门闩启用说明](docs/PUT_GRID_OPENING_HOLD.md) 与 [额度事务](docs/PUT_GRID_DURABLE_ADMISSION.md)。

## Binance 现货归属库存恢复

`restore_owned` 在现有提交屏障内读取账户与槽位。先恢复并核对归属意图与逐笔成交账本，再用带终态、逐笔成交及手续费证据的 Binance 批次核对槽位净量。两轮账户级挂单和 BTC 余额核对通过后播种敞口账本，保留未归属本次恢复的暂停来源。已证明终态且本地从未入账的遗留开仓买单可在屏障下接管：零成交先保存槽位重放标记；带成交先原子写入 Bot 范围成交账本，再保存净量、成本与费用槽位快照，最后条件结算意图，重启从已落盘标记续核。显式选择 `restore_owned_cancel_openings` 时，先比对全账户活动订单、归属意图与尚未入账的开仓槽位，持久化成交游标下限，再逐笔撤单并重新拉取终态。已部分入账的槽位须以完整成交前缀核对本地累计量、费用和成本，之后才替换为终态快照。撤单回执只代表请求结果，不能替代终态、完整成交或余额核对。首次核对失败直接停止 Bot 启动；周期对账发现差异时不修剪或收编库存。不新增表，不把账户余额当作成本或归属证明。见 [使用范围与拒绝条件](docs/OWNED_SPOT_INVENTORY_RECOVERY.md)。

## 保护性 Put 模拟准入

`tools/putpaper` 将脱敏脚本交给 `option/paper`，以一个模拟保护组对应一个独立 SQLite 文件。组内共享库存与买单剩余量；确认保护量与开仓额度是不同字段。事务串行化额度比较、意图占额、成交转移和事件回执，借助稳定事件 ID 实现可重放恢复。保护证据、到期与具名暂停版本使用脚本逻辑时间。它不接入账户、订单执行器、主库或真实 Bot；脚本提供成交和撤销证据。导入保护组时，成员集合和开仓限制来自该配置，绑定库使用独立格式版本并记录所选组的规范化摘要。未绑定库的格式和重放行为保持不变。参见 [模拟准入用法](tools/putpaper/README.md) 与 [整体方案](docs/AUTOMATIC_PUT_GRID_PROTECTION_PLAN.md)。

## 保护性 Put 影子预览

`tools/putshadow` 在独立进程中读取版本化 JSON，将证据交给 `option/shadow` 进行精确十进制计算。默认离线，按快照时点评估。显式开启公开行情模式后，只向 Deribit 固定公开目录和盘口端点发送 GET，就地合并带时点的本地脱敏账户快照，按本次采集时点评估。输入的账户标签和仓位不会发送到行情接口。可单独启用 Deribit 子账户采集：短期限定权限令牌换取后，只读验证身份、持仓及挂单，不保存令牌。QuantMesh 采集走 `/api/bots/:id/put-shadow-evidence`，由正式管理员会话访问，在敞口账本锁内观察本 Bot 网格仓位与意图，不刷新报价或触发运行时风控。账本毛库存不替代净库存；真实行情、实际账户观测和导入证据分开标记，证据不足保持未知。使用与数据格式见 [Put 影子报告](tools/putshadow/README.md)。

## 应用与持久化

- Go 1.25.4；`cmd/quantmesh` 启动 `internal/app`，装配交易所、策略、存储和 Web 服务。
- React / TypeScript WebUI 使用现有 Chakra 组件和 i18n 资源，由后端嵌入提供；HTTP API 沿用当前认证与访问控制，不新增匿名入口。
- 交易配置、任务与业务数据使用现有 SQLStorage（SQLite / MySQL 等）。日账新增证据/报告版本表及 SQLite/MySQL 成对迁移，沿用启动自动迁移机制，失败阻止启动。
- 实盘策略/订单/仓位与回测隔离：`backtest/replay` 实例化模拟交易所、模拟时钟及 `position.SuperPositionManager`，不连接真实账户或提交真实订单。
- `strategy` 承载策略和开仓 Gate；`accounting` 定义恢复事实与授权；`storage` 以 SQLite/MySQL 保存恢复 episode、hold、操作凭据和投影 outbox；`web` 提供受会话权限保护的 HTTP API。

## FundingCarry 管理员解锁续办

恢复状态以数据库为准，runtime generation 的 capability 是账户范围内的写入 fence；generation ID 仅是非秘密审计标识，不能代替 capability。Bot 操作锁负责单实例生命周期串行化，数据库 generation 锁与 CAS 负责跨连接、跨实例竞争。

正常释放分为三个步骤：准备原释放操作并提交 `release_pending`；事务释放 durable hold 并写入 `released`；清理当前 runtime 的精确 recovery Gate。准备提交后中断时，新 runtime 只保留核账能力；普通 takeover 不处理 `release_pending/released`。专用管理员续办在事务中校验原 operation/receipt、scope、证据、owner 和 revisions，追加独立 owner 续办审计，并原子完成原释放操作。之后只移除 `episode_id + recovery_generation` 对应的 Gate。它不启动策略，也不调用交易执行。

续办审计扩展现有 JSON payload，无新增表或 DDL 迁移。原释放授权身份和证据不被改写；新管理员操作使用独立 operation 与 receipt。幂等重试仍验证当前 generation 及提交后证据，证据变化时停止清理。API actor 由管理员 session 注入，客户端不能提交身份或账务事实替代证明。

详细接口、状态转换、故障边界与验证记录见 [FundingCarry 解锁续办协议](docs/funding-recovery-release-resume.md)。本变更未部署，不表示真实交易或盈利验收。

## 网页网格样本外验证

`WebUI 优化任务 → POST /api/backtest/optim/tasks → optimrun.OptimTaskManager → optimizer.UniversalOptimizer.Run → replay walk-forward → replay.RunGridTaskContext → 模拟 SPM / 撮合`。

- 请求将 `replay_walk_forward` 放入原 `search_space` JSON，完整保存训练/测试/步长、杠杆、固定基线参数；无需迁移任务表。
- 新 grid 优化必须显式指定 replay walk-forward。非 grid 的原路径和既有 legacy 结果读取保持兼容；独立旧 `/api/optimizer/run` 的 legacy walk-forward 不冒充本入口。
- 首版只支持已有 replay 的单向合约网格参数与有界笛卡尔积；32 个候选、12 折、100000 根 K 线、2000000 次 K 线评估。拒绝未接线轴和外部 aggTrade 文件路径，避免静默忽略或使用未冻结行情。
- replay 任务只读本地 data.binance.vision U 本位合约 1 分钟文件，目录由 `backtest_data.binance_vision_dir` 指定，缺省 `data/kline/binance_vision`（已在 `.gitignore` 内）。`go run ./tools/visionfetch -symbol BTCUSDT -from 2026-01-01 -to 2026-01-03` 从 data.binance.vision 下载这些文件和官方校验文件；任一文件校验失败、服务器没有该文件，或某一天不是完整的 1440 根 1 分钟 K 线，本次下载的全部新文件都会删除。已经在目录里但不完整的一天也不会被当作已完成而跳过。回放任务本身不下载。创建回放任务时先做这一次读取，读不到就不保存任务，也不占运行名额；任务开跑时会再读一次。返回给页面的失败原因只说明缺哪一天或校验失败，不包含行情目录；目录只写在服务端日志。每个文件必须带 `sha256sum` 校验文件，缺一天、校验和不符或同一天同时存在 zip 与 csv 都整次失败，不回退到交易所接口，也不补造 K 线。zip 里只接受唯一一个 csv，条目名必须是把 zip 文件名的 `.zip` 换成 `.csv`，不能带目录或 `..`；1 分钟日文件解压前不能超过 2 MiB，一个月的资金费不能超过 256 KiB。请求的更长周期由完整 1 分钟桶精确聚合，桶内缺一根即失败。
- 资金费只在调用方已经开启时，用同一校验规则读到的历史结算序列替换固定费率，只计结算成本；没有该目录，或窗口覆盖的月份都没有资金费文件时，沿用固定费率，不发明零费率序列。窗口里只要有一个月份有资金费文件，其余月份也必须有，缺一个月整次失败，不能用别的月份顶上。来源标识、已校验文件名与哈希写入结果和实验摘要，不写入 `base_params`。
- 普通回测任务和非 replay 的优化任务仍走原有的未校验缓存与交易所下载路径，本轮不改。
- 读入后冻结 OHLCV 副本并校验规则时间序列。每折采用完整 K 线半开窗口 train `[s,s+train)`、test `[s+train,s+train+test)`，step=test；测试窗不重叠。
- 训练按 `净收益率(%) − 最大回撤(%)` 选择唯一候选，同分按规范轴顺序稳定决胜；选中后不再根据测试结果重排。最大回撤取 replay 的逐 tick 统计。
- 每次评估创建全新 replay 状态，各窗同额本金、空仓启动；warm-up 只读取当前窗内且在当前市场 tick 前闭合的 K 线。操作等待时钟不能提前开放特征数据；取消传到 replay 主循环并拒绝成功部分结果。
- 实验固定基线、费用和数据，分别输出四组指标：选中参数的训练/测试、基线的训练/测试。期末持仓按市值计入净收益，未模拟强平手续费；不复利拼接独立窗口。
- 结果包含协议版本、数据/配置/参数/实验 SHA-256、逐折边界与候选训练结果。独立 Ruby 验证器另绑定源码基线与 dirty 工作树摘要，保存原始样本和 JSON/Markdown 报告。

## 日账核验

`accounting/daily` 以精确十进制核对单账户、USDT、固定三钱包（spot、spot_margin、futures）的历史自然日权益变化；`storage` 保存不可变证据/报告版本与当前指针，迁移在启动时自动执行；`web` 提供只读 `GET /api/profit/daily-reconciliation`。`GET /api/profit/daily-reconciliation/latest` 由服务端按盈利汇总同一授权范围解析最近一个已闭合自然日，只读已发布报告；没有报告返回未发布，不返回已核实的零。核算恒等式、数据流与故障边界见 [日账 ADR](docs/decisions/2026-11-05-daily-equity-reconciliation.md) 与 [架构说明](docs/ARCHITECTURE.md)。单日通过不解锁汇总或提现权限。

## 证据边界

K 线内路径、成交量分配和排队为模型假设；没有真实历史盘口、网络延迟或市场冲击。历史结算费率只能进入费用结算，当前入口拒绝将其作为预测资金费信号。模拟结果及基线优劣不构成实盘、FundingCarry 或盈利验收。细节见 [replay ADR](docs/decisions/2026-09-17-replay-backtest.md) 与 [本轮报告](docs/reports/2026-11-05-replay-walkforward.md)。

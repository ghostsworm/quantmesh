# 保护性 Put 影子报告

`putshadow` 用快照评估 BTC 现货多头网格的 Put 保护。默认离线；可按需采集 Deribit 公开行情。报告写到标准输出。

## 运行样例

```bash
go run ./tools/putshadow -input tools/putshadow/testdata/btc-spot.json -format markdown
```

```bash
go run ./tools/putshadow -input tools/putshadow/testdata/btc-spot.json -format json
```

`-input -` 可从标准输入读取。默认输出 JSON。示例中的价格、合约名、乘数和预算均为演示数据。样例预期结果如下。

| 指标 | 样例结果 |
| --- | --- |
| 已成交库存与仍可能成交的买入 | 0.10 BTC + 0.02 BTC |
| 当前合格 Put 覆盖 | 0.07 BTC |
| 当前拟允许新增 | 0.02 BTC |
| 目标覆盖与补保缺口 | 0.085 BTC 与 0.015 BTC |
| 拟买合约 | `DEMO-BTC-31JAN26-90000-P`，向上取整为 2 张 |
| 预计保费与最高支出 | 22 USDC 与 24.2 USDC。最高支出按整笔限价并计入费用上限 |

## 使用保护组配置

`-group-config` 接受管理员接口 `GET /api/option-protection-groups` 的 JSON 响应，或只包含 `option_protection_groups` 的 YAML 文件；`-group-id` 必须同时指定。命令不读取主配置，也不会调用配置 API。首版只支持 `shadow` 组中的唯一 Bot，不将单 Bot 快照解释为多 Bot 组合。

```bash
go run ./tools/putshadow -input tools/putshadow/testdata/btc-spot-configured.json -group-config tools/putshadow/testdata/protection-groups.yaml -group-id btc-shadow-demo -format markdown
```

- `scope.bot_id` 必须是组内的唯一成员；`scope.option_account_id` 采用 `deribit:<environment>:<subaccount_id>`，并在导入的 Put 和预算证据中使用同一标识。这是标签匹配，不是离线账户归属证明。开启私有只读采集时，`-deribit-account-id` 必须与组配置一致，采集器仍会核验真实子账户身份。测试网组联网时须同时传 `-deribit-testnet`，主网组不得使用此参数。选择的环境与组不符时会在网络请求前拒绝。
- 快照 `policy` 只需给出场景的 `planned_exposure_btc`。其他已填写的非空十进制规则及非零秒数须与组配置一致。工具把聪、百万分比、美元分和 USDC 微单位精确转换，不更改原始快照。未提供计划敞口时，已有保护的开仓预览仍可用，补保显示未知。
- 报告列出组 ID、规则摘要、最低和目标覆盖率、敞口上限与单笔支出上限。组配置不会填充库存、Put 持仓、可用现金或剩余保费。续保提前量和周期／滚动预算上限也不替代现场证据；候选期限和保护截止分开应用。
- 未使用 `-group-config` 时，原有独立快照命令与报告语义不变。示例数据仅用于离线演示。

## 输入约定

以 [完整样例](testdata/btc-spot.json) 为模板。`schema_version` 固定为 `1`。`evaluated_at` 和证据时刻使用含时区的 RFC 3339 格式。每次评估以该时点作为统一时钟，因此历史样例也能复现。数量、价格、比率、金额均为十进制字符串，最多 18 位整数和 12 位小数。秒数为 JSON 整数，限制在 1～31,536,000；文件最多 1 MiB。

| 字段 | 口径 |
| --- | --- |
| `scope` | 一个账户下的 BTC 现货做多网格与一个期权账户。账户和 Bot ID 使用脱敏标识。 |
| `policy` | 分别配置最低覆盖率与目标覆盖率、计划与最大 BTC 敞口、执行价区间、保护截止、候选剩余期限、盘口时效、价差、价格、超买量和单笔支出上限。覆盖率按 BTC 数量，取值为 `(0, 1]`。|
| `grid` | `inventory_btc` 为已按成交及 BTC 手续费核对的净库存。`open_buys` 每个经济订单意图只列一次，记录最大可能再成交的余量。`unknown`、`in_flight`、`cancel_pending` 与 `open` 余量都计入。已验证没有挂单时填 `[]`。|
| `puts` | 每个合约一条净持仓，`net_contracts` 为净多头张数，`reserved_sell_contracts` 为仍可能卖出的张数。用实际 `btc_per_contract` 换算。已验证空仓时填 `[]`。只计算符合配置及期限的 BTC 线性 USDC Put。正好达到保护截止时移出覆盖。|
| `market` | 每个候选提供精确到期、乘数、最小下单量和步长、状态、买价、按价格严格升序排列的卖盘、每 BTC 费用上界与报价时刻。盘口价格单位统一为 USDC/BTC，数量用张。执行价口径为 USD。|
| `budget` | 指定期权账户的 USDC 可用现金与剩余保费预算，预算由快照提供。当前只计算 USDC 报价和结算，其他币种待后续加入汇率核对。|

每组数据需提供 `evidence.source`（`fixture` 或 `imported`）、`evidence.at` 和 `evidence.complete`。使用 `complete: true` 表示快照提供者已核对该组证据完整。

## 真实公开行情与账户导入

```bash
go run ./tools/putshadow -input tools/putshadow/testdata/deribit-public.json -deribit-market -format markdown
```

可单独读取已显式绑定测试网的合约与盘口：

```bash
go run ./tools/putshadow -input tools/putshadow/testdata/testnet-public.json -group-config tools/putshadow/testdata/testnet-protection.yaml -group-id btc-testnet-public-demo -deribit-market -deribit-testnet
```

若另外启用测试网私有只读采集，使用测试网专用环境变量 `PUTSHADOW_DERIBIT_TESTNET_READ_CLIENT_ID` / `PUTSHADOW_DERIBIT_TESTNET_READ_CLIENT_SECRET`，不回退到主网凭据。

这些示例只提供筛选规则，没有账户快照。报告展示真实盘口，开仓和补保决策显示「无法判断」。`-deribit-market` 以本轮采集时刻评估，覆盖 `evaluated_at` 与输入文件中的 `market`，公开行情失败时也不回退到文件报价。只向所选 Deribit 环境的公开 `get_instruments` 和 `get_order_book` 发 GET，不发送账户、仓位、预算或鉴权信息，不跟随重定向。默认主网；测试网须显式选择。

如已有脱敏账户证据，可调用：

```bash
go run ./tools/putshadow -input tools/putshadow/testdata/deribit-public.json -deribit-market -accounts ./account-evidence.json -format markdown
```

`-accounts` 文件只接受 `schema_version: 1` 和 `grid`、`puts`、`budget` 三段，字段同[完整样例](testdata/btc-spot.json)。它整体替换 `-input` 中的三个账户段；缺少的段保持缺失。在线模式只接受原始时点内仍有效的 `imported` 证据。请使用与规则文件相同的脱敏范围标识，从同一评估窗口内的自有成交、手续费、买单余量和期权净仓核对后填写，计入所有可能成交的期权卖单；钱包总余额不能替代 Bot 库存或剩余保费预算。现阶段仍需从已核对的只读来源准备扣费后网格净库存和策略保费预算。工具不从钱包余额推导这两个值。

`-samples 3 -interval 30s` 会采三次，每轮重新读本地文件并刷新公开行情，账户证据不会因重读而刷新时点。支持 1～60 次采样，轮间至少 15 秒；多次采样须提供文件路径。JSON 多样本采用每行一份报告；Markdown 用分隔线分开。

公开采集先按执行价、剩余期限筛选目录，再按到期从近到远、同到期日执行价从高到低查询最多 8 个合约，每个最多请求 20 档。报告披露失败与截断；候选只是在取得且通过校验的盘口里比较，不代表全市场最优。盘口时间沿用交易所毫秒时间戳。仅接受已验证规格的 BTC 线性 USDC 系列（1 BTC/张）；最小交易量同时用作数量步长，盘口数量为基础币 BTC。费用预览按 Deribit 标准交易费的 12.5% 权利金上限保守估算，未计交割与后续卖出费用。参考 [Deribit 合约目录](https://docs.deribit.com/api-reference/market-data/public-get_instruments) 和 [Deribit 费率](https://support.deribit.com/hc/en-us/articles/25944746248989-Fees)。

## 可选：自动只读账户采集

使用 `-deribit-account-id` 与 `-quantmesh-origin` 独立开启采集。下例的 `123456` 和本机端口是占位示例，以实际子账户数字 ID 和可信 QuantMesh 服务地址替换。继续用 `-accounts` 提供已核实的网格净库存、买单余量和保费预算。

```bash
go run ./tools/putshadow -input ./shadow-policy.json -deribit-market -accounts ./account-evidence.json -deribit-account-id 123456 -quantmesh-origin http://127.0.0.1:28888 -format markdown
```

- **Deribit**：在受信的本地环境或密钥管理器中注入 `PUTSHADOW_DERIBIT_READ_CLIENT_ID`、`PUTSHADOW_DERIBIT_READ_CLIENT_SECRET`，使用只含 `account:read`、`trade:read` 的专用子账户 HMAC Key。不要把密钥写进快照、命令参数或聊天。采集请求短期令牌并检查实际返回权限、数字账户 ID 和 `subaccount` 类型。先确认无活动挂单，读取并复核持仓，再确认无活动挂单；只接收本子账户支持的 BTC 线性 USDC 多头 Put。查到挂单、非支持持仓、两次持仓差异或证据不全时显示原因，不回退到导入的旧 Put。两次读取是漂移检查，不构成交易所原子快照；子账户应由此保护组独占。余额不用于推断保费预算。
- **QuantMesh**：先用真实管理员会话访问 `GET /api/bots/:id/put-shadow-evidence`，核对响应中的脱敏 `account_id`，将它用于规则和导入的 `grid_account_id`/`account_id`。通过受信环境注入管理员会话 `PUTSHADOW_QUANTMESH_SESSION_ID`，只对自己控制的 HTTPS 实例或本机回环地址启用。免登录模式与普通用户不能访问。工具报告毛库存与仍可能成交的网格买入。如果观测与导入买单的数量或总量不一致，停止给出相关决策。导入中的扣费后净库存仍须独立核实。
- **状态**：公开行情、Deribit 账户和网格账本分别列出状态；只读数据不完整时保持未知。私有采集不随代理环境转发，不跟随重定向，不调用下单、撤单或 Bot 风控更新接口。未执行真实私有账户验收，不要把采集成功当作自动交易授权。

## 决策语义

- **开仓预览**依据现有合格 Put 覆盖、最低覆盖率和总仓位上限。候选 Put 不计入当前可新增量。额度与比值最多保留 12 位小数，额度向下截断。
- **买保预览**先算补保缺口，再按实际合约步长上取整。使用对应数量的卖盘估算保费，预算用可成交最差一档作为整笔限价，并计入费用上限。首版从能够覆盖整笔缺口的单一合约里选最高支出最低的一张；同成本按合约名排序。
- **证据不全**时 JSON 省略受影响的未知数量并输出稳定原因码，Markdown 显示「无法判断」。已核实的零保留为 `"0"`，零敞口的覆盖率为不适用。格式错误退出非零，正常的业务限制仍会输出报告。
- 覆盖率描述数量。执行价、期限、滑点和结算价格仍决定实际保护效果。报告只用于离线预览，实际下单、撤单、预算、持仓和 Bot 开仓状态保持原状。

进一步的只读在线接入、模拟盘与受限实盘见 [实施计划](../../docs/AUTOMATIC_PUT_GRID_PROTECTION_PLAN.md#9-完整实施计划)。

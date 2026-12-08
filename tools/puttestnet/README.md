# Deribit 私有测试网 Put 验收探针

`puttestnet` 是独立人工验收工具，只连接 `https://test.deribit.com`，不接受可配置主机，不走代理，不跟随重定向，不连接主网或真实网格。启动先验证服务端测试网标记、时钟、令牌权限和预期的专用子账户 ID。没有实盘交易能力。

## 运行前提

- 使用仅含一个 Bot 的 `shadow` 测试网保护组导出，配置真实**测试网**子账户数字 ID。该子账户须专供本次验收，提交前不得有挂单或持仓。
- 从受信的本地环境注入 `PUTTESTNET_CLIENT_ID` 与 `PUTTESTNET_CLIENT_SECRET`。只使用专用测试网 Key；不要把凭据写进命令参数、快照或消息。回执不保存凭据。
- `preflight` / `inspect` / `settlement` 只申请 `account:read trade:read`。显式 `submit` / `cancel` 另要求 `-confirm-testnet-write`，申请 `trade:read_write`。主账户、钱包或场外权限不通过。探针没有自动轮询或重发。
- 用一个专用目录保存同一验收的 `.puttestnet.json` 回执；每个子账户同一时段只运行一套验收。不要另换路径来绕过未知结果。一次买入的硬上限为 `0.02 BTC` 对应期权，含费最高 `100 USDC`，且还须满足保护组较小的限额、合约步长、价格档位和真实盘口。示例不代表当前报价。

## 账户准备与只读预检

在 [Deribit 测试网](https://test.deribit.com/) 注册独立账户，新建专用子账户。为这个子账户创建对称 API Key，保存页面给出的 Client ID 和 Client Secret。账户选 `read`，交易选 `read_write`，钱包和场外权限选 `none`。可以用测试网钱包中显示的官方水龙头准备虚拟保证金；请勿向测试网地址发送真实资产。[子账户说明](https://support.deribit.com/hc/en-us/articles/25944616386973-Subaccounts) · [API Key 说明](https://support.deribit.com/hc/en-us/articles/38507223482781-API-guidance) · [测试资金说明](https://support.deribit.com/hc/en-us/articles/28685432379933-Depositing-test-funds-to-your-testnet-account)

准备只包含 `option_protection_groups` 的一个 YAML 或 JSON 文件，把 `option_account.subaccount_id` 设置为测试网子账户的数字 User ID。工作区中的 [`testnet-protection.yaml`](../putshadow/testdata/testnet-protection.yaml) 仅作格式参考。凭据通过受信的环境变量注入。

```bash
go run ./tools/puttestnet -action preflight -group-config ./your-testnet-protection.yaml -group-id your-testnet-group
```

预检核对测试网、只读令牌、子账户身份以及挂单持仓是否为空。如果同时传入 `-instrument`、`-quantity-sat` 和 `-limit-micros-per-btc`，还会核对合约规格、限价、实时报价与最高含费成本。预检不接受回执路径或写确认参数，不创建回执，也不发送委托。实际提交仍会重新核对全部条件。

## 验收顺序

1. 运行 `go run ./tools/puttestnet -help` 查看参数。先用 `putshadow -deribit-testnet` 查看测试网实际可交易合约和报价，确认规格。
2. `submit` 需显式选 `-instrument`、`-quantity-sat` 和 `-limit-micros-per-btc`。默认只挂不吃单的限价 GTC，用于验证开单和撤单；`-ioc` 可用来验证部分成交或余量即撤。发单前独占创建并同步回执，**有已有回执时，禁止再次提交**。
3. 用同一个回执执行 `inspect`。写请求超时或输出 `unknown_reconcile_before_next_action` 时不得重发。近期标签可能为空或多匹配，它不是幂等键；必要时从测试网历史核对唯一订单后提供 `-order-id`，探针仍会严格校验原标签、合约、方向、价量。
4. 对 GTC 验收可运行 `cancel`。只撤回执归属、身份核验通过的单笔订单。以重新查询的终态及逐笔成交累计量为证据，不能只查撤单 ACK。
5. 对保留到期的模拟账户仓位运行 `settlement`。工具核对唯一交割记录和到期后仓位，再用本人 USDC 交易流水核对这笔交割净额。缺少可归属流水、币种、费用或结算现金语义时，只报告交割观测，**不**把账户总体钱包标记为已对账。

## 当前验收状态

本地 HTTP 替身已验证：测试网标志、令牌隔离、回执唯一写入、超时查证不重发、部分成交、撤单回执和终态分离、交割与钱包差额分别核实。Deribit 公开测试网 JSON-RPC 已验证。没有用真实私有测试网凭据运行过写请求，故私有生命周期尚未标为通过；没有启用实盘或解除网格开仓门闩。

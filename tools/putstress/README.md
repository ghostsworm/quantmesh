# BTC 网格与 Put 压力比较

## 固定合成路径

```bash
go run ./tools/putstress -input tools/putstress/testdata/btc.json -group-config tools/putshadow/testdata/protection-groups.yaml -group-id btc-shadow-demo
```

输出同一起始 BTC、网格现金、期权现金下的三套对照：原网格、暂停新增买入、带保护性 Put 和数量覆盖门槛的网格。场景含跌 10%／20%／30%、急跌反弹和区间震荡，共 15 个结果。暂停组仍可卖出已分配库存。Put 保费扣入现金、在起始时作为资产估值，到期只保留结算现金。结果包括期末损益、起点以来最大额外亏损、峰谷最大回撤、峰值库存及成交数量。

这是固定合成路径的压力比较，不读历史盘口，不代表真实成交、实盘保底或收益。网格越过价位时按固定滑点和费率估算；未模拟队列、跳空流动性、真实波动率、永续保证金或强平。Put 的盘中 mark 只是内在价值加假设的时间价值线性衰减；最后一步按合成结算指数计算。与组合订单事件模拟是互补的工具。

## 历史盘口回放

`-input` 提供网格、起始资产、期权数量和模拟费用，省略 `put_premium_usdc_micros`。`-history` 导入一个线性 BTC/USDC Put 的盘口、现货估值和交割指数，`-history-sha256` 使用来源清单中的文件摘要。每帧包含 `at`、`book_observed_at`、现货价、最优买价及按价格递增的卖方深度。盘口时间不得晚于回放时点，报价年龄最多一个采样步长。交割帧必须对齐到期时间，分别提供现货估值、交割指数及模拟交割费用。

```bash
go run ./tools/putstress -input tools/putstress/testdata/history-plan.json -history tools/putstress/testdata/history.json -history-sha256 bc49a80fed21ad15722c9389dea57c5e5ab403bed5a5825bd810170ee252da6e
```

上面的文件是格式演示。实际回放按首帧卖单深度估算一次买入成本，按盘口中间价估值，结算帧用独立交割指数计算净赔付。网格仍按价格穿越、固定滑点和费率撮合，输出 `synthetic: true` 表示成交由模型生成。SHA-256 只保证文件内容和指定摘要一致，报告中的数据来源由导入方声明。公开样本的盈亏、费用假设、来源和复现命令见 [历史行情回放报告](../../docs/reports/2026-12-05-put-grid-public-history.md)。

加上组配置会给出 `preflight` 风险报告。报告只核对配置声明和合成输入，不读密钥、账户或发单；`live_orders_allowed` 永远为 `false`。公开测试网的合约元数据和盘口可用 [putshadow 的测试网只读入口](../putshadow/README.md#真实公开行情与账户导入) 单独核对。私有测试网的开户权限、下单、部分成交、撤单、重启及到期结算仍须单独验收；未通过前不能切换实盘。实盘还需合格 Put 的权威账本、现货订单统一占额和另外的明确授权。

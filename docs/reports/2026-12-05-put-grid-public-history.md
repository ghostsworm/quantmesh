# BTC 网格与保护性 Put 公开行情回放

使用 2026-07-01 07:30–08:00 UTC 的公开行情，以 10 分钟采样比较三种网格策略。三组初始权益均为 9,367.637 USDC，持有 0.10 BTC。保护组买入相当于 0.10 BTC 的 `BTC_USDC-1JUL26-59000-P`，最低数量覆盖率为 90%。模拟参数和价位为演示选择，没有进行样本外验证。

| 策略 | 期末损益（USDC） | 最大回撤（USDC） | 模拟买入 / 卖出 |
| --- | ---: | ---: | ---: |
| 原网格 | +2.631929 | 2.854329 | 1 / 1 |
| 暂停新增买入 | +3.623000 | 2.066000 | 0 / 0 |
| 保护性 Put | −172.685071 | 174.695071 | 1 / 1 |

首帧 Put 最优买价和卖价分别为 10 与 2,100 USDC/BTC，卖方可用量为 0.55 BTC。模拟按卖价买入，支出 210 USDC，另计 0.30 USDC 模拟开仓费。当日 Deribit 的 `btc_usdc` 交割指数为 58,649.17，标的现货回放末价为 58,712.60。Put 以 59,000 行权价计算 35.083 USDC 毛赔付，扣 0.10 USDC 模拟交割费后为 34.983 USDC。宽价差和保费决定了这个短窗口的保护成本。采样回放仍采用模拟成交，覆盖率、费用和结果均不能用于推断长期收益或真实账户成交情况。

## 同日五小时窗口

另用同一合约的 03:00–08:00 UTC 行情，按一小时采样。三组初始权益均为 9,402.019 USDC，起始库存为 0.10 BTC。首帧期权卖价为 280 USDC/BTC，模拟买保支出为 28 USDC。最后一个到期前时点使用约 11 分钟前的实际盘口。

| 策略 | 期末损益（USDC） | 最大回撤（USDC） | 模拟买入 / 卖出 |
| --- | ---: | ---: | ---: |
| 原网格 | −35.802918 | 63.225318 | 2 / 0 |
| 暂停新增买入 | −30.759000 | 57.827000 | 0 / 0 |
| 保护性 Put | −27.599059 | 68.567800 | 1 / 0 |

保护组拒绝了一笔超覆盖买单。其期末亏损较小，盘中最大回撤高于另外两组。五小时窗口与半小时窗口使用了不同入场盘口及演示网格，均属于同一交易日样本。

## 复现

```bash
go run ./tools/putstress -input tools/putstress/testdata/public-2026-07-01-plan.json -history tools/putstress/testdata/public-2026-07-01.json -history-sha256 16711d22e63bad763b464922fb89fe820d80f0fb01378c20d05968512d7726e4
```

```bash
go run ./tools/putstress -input tools/putstress/testdata/public-2026-07-01-5h-plan.json -history tools/putstress/testdata/public-2026-07-01-5h.json -history-sha256 d68a36b0de35cb50edf6e0804b480502a67002228d490b6c0108ad114d4b7a8c
```

- 现货取 1 分钟 K 线收盘价，每个回放时点取刚闭合的 K 线。原始 ZIP 的 SHA-256 为 `57090c2e6aba379ea734ed2f6e0287c187d4675f18cd7d9dc7d9398564d60d9d`，已核对 Binance 官方校验文件。[现货 ZIP](https://data.binance.vision/data/spot/daily/klines/BTCUSDC/1m/BTCUSDC-1m-2026-07-01.zip) · [校验文件](https://data.binance.vision/data/spot/daily/klines/BTCUSDC/1m/BTCUSDC-1m-2026-07-01.zip.CHECKSUM)
- 期权取每个回放时点之前 Tardis `local_timestamp` 最近的盘口，三个盘口的年龄分别约为 78、341、9 秒。原始压缩文件 SHA-256 为 `f522f063ed1c8e2b55a616a7069486196963c86d157aa1f241581630137faea5`。[盘口样本](https://datasets.tardis.dev/v1/deribit/book_snapshot_5/2026/07/01/BTC_USDC-1JUL26-59000-P.csv.gz) · [数据说明](https://docs.tardis.dev/historical-data-details/deribit)
- 合约乘数为 1，最小下单数为 0.01，结算货币为 USDC。交割使用公开指数历史中的 2026-07-01 记录。[合约元数据](https://www.deribit.com/api/v2/public/get_instrument?instrument_name=BTC_USDC-1JUL26-59000-P) · [交割指数接口](https://docs.deribit.com/api-reference/market-data/public-get_delivery_prices)

# Changelog

## [3.135.0-rc1] - 2026-12-08（開發中，未發布）

### Added
- 新增 WebUI 保護組即時狀態面板（`OptionProtectionStatusPanel`，支援 `en-US` / `zh-CN` / `zh-TW` 與英文回退），於 Bot 風控頁單獨呈現「允許新增開倉量」與「存量保護不足缺口」、開倉門閂與阻斷來源、活躍與舊修訂預留、權威租約診斷、保費預算帳本及最新稽核觀測（固定標註僅稽核）。
- 新增主庫 Put 訂單、逐筆成交與保費預算流水遷移（`2026120801_put_protection_orders_{sqlite,mysql}`）及事務帳本（[Put 訂單與預算帳本](docs/PUT_PROTECTION_ORDER_LEDGER.md)）：串行檢核單筆／週期／滾動毛預算，`UNKNOWN` 跨週期保留占額並阻斷新單，成交按遠端成交 ID 冪等入帳，到期交割單列不沖減毛預算。唯讀摘要同步接入 `GET /api/option-protection-groups/:id/status`。未啟用真實期權下單。

## [3.134.0-rc1] - 2026-12-08（開發中，未發布）

### Added
- 新增管理員唯讀狀態端點 `GET /api/option-protection-groups/:id/status`：在不觸發交易所呼叫或寫入的前提下，分列保護組策略摘要、開倉門閂與阻斷來源、敞口帳本、`verified_grid` 額度工作執行緒狀態（含存量保護缺口 `shortfall_sat` 與允許新增量 `available_sat`）、主庫額度修訂、活躍與舊修訂預留匯總，以及最新稽核觀測（固定標記 `audit_only: true`）。
- `verified_grid` 額度工作執行緒於零可用額度租約期間保持封鎖並區分 `insufficient_put_coverage` 與 `exposure_limit_reached`，避免在租約未到期前重複重試。

## [3.133.0-rc1] - 2026-12-06（開發中，未發布）

### Added
- `puttestnet -action preflight` 可獨立使用唯讀權限核對專用測試網子帳戶、掛單與持倉；也可核對指定 Put 的規格、限價與含費成本上限。預檢不建立回執或送單。

## [3.132.0-rc2] - 2026-12-05（開發中，未發布）

### Fixed
- Binance 現貨帳戶回報非零 BTC 時，歸屬庫存恢復會進入錢包及逐筆成交核對，避免在啟動階段被衍生品空倉檢查提前擋下。

## [3.132.0-rc1] - 2026-12-05（開發中，未發布）

### Added
- Binance 現貨網格可恢復本地已記錄部分成交的歸屬買單。依成交 ID 核對完整前綴的毛量、淨量、成交額、成本與費用，再以交易所終態重建槽位並冪等寫入成交帳本。
- MySQL 9.5.0 通過四輪雙連線額度發布、預留競爭、遷移與修訂輪換驗收。公開行情回放新增同日五小時樣本。

## [3.131.0-rc1] - 2026-12-05（開發中，未發布）

### Added
- `verified_grid` 把單一 Binance BTC 現貨網格的開倉，綁定至 Deribit 主網子帳戶已持有的 Put。需停止 Bot 後設定、明確授權程序，並經過雙次帳戶快照與主庫額度預留。額度失效後先封鎖開倉並核實自有買單終止，再嘗試重新取證。停機等待取證與撤單工作退出。
- SQLite 與交易所替身驗證了有額度可送單、超額拒絕、停機封鎖及過期撤單。受保護委託的實際數量必須等於預留，拒絕 Binance 數量正規化改變下單量。私有帳戶實測待驗收。

## [3.130.0-rc1] - 2026-12-05（開發中，未發布）

### Added
- 新增 Put 開倉額度的主庫修訂發布介面。發布須綁定已認證的 Deribit 持倉證據、策略指紋與同帳戶意圖版本；有未決意圖、觀測逾時或舊修訂仍有效時拒絕。SQLite 隔離測試已驗證競爭發布、修訂輪換和舊預留隔離。實盤啟用與運行中續期接線待完成。

## [3.129.0-rc1] - 2026-12-05（開發中，未發布）

### Added
- `putstress` 新增離線歷史行情回放。校驗輸入 SHA-256、對齊的現貨和 Put 盤口、合約規格及到期指數；按首檔賣方深度估算購買成本，盤中按買賣中間價估值，到期以獨立結算指數入帳。輸出仍標示模擬成交，並記錄資料聲明來源和摘要。

## [3.128.0-rc1] - 2026-12-05（開發中，未發布）

### Added
- Binance BTC 現貨網格可明確選用 `restore_owned_cancel_openings`。啟動先核對全帳戶掛單、歸屬意圖與未入帳開倉槽位，再記下活動單的最低累計成交量，逐筆撤銷已核實的買單並重新讀取完整終態。撤單逾時、終態成交量倒退或混有非歸屬單時仍封鎖開倉。WebUI 顯示此設定及啟動行為。

### Fixed
- 現貨舊單重放在確認槽位與費用可恢復後才寫入成交帳本，庫存與交易所原始成交量以精確十進位核對。

## [3.127.0-rc1] - 2026-12-05（開發中，未發布）

### Added
- `restore_owned` 啟動可核對已終態、本地從未入帳的遺留 Binance 現貨網格開倉買單：成交明細須完整且帶手續費，`FILLED` 成交量等於原單量，`CANCELED`／`EXPIRED` 只允許部分成交。按「成交帳本 → 槽位快照 → 意圖結算」順序落盤，重啟可從重放標記續核；成交帳本衝突、未知手續費幣種、活動或部分成交未終態委託仍封鎖啟動。
- 補強歸屬成交驗證：舊版未寫入 `StrategyType` 的網格意圖只能以精確 `grid:LONG:` 敞口鍵匹配，不得冒充其他策略。

## [3.126.0-rc1] - 2026-12-05（開發中，未發布）

### Added
- `restore_owned` 啟動可清理具確切 Bot/槽位歸屬、已核實終態且原始成交量為零的遺留 Binance 現貨網格買單。先持久化槽位的重放標記，再結算意圖；活動、部分成交或歸屬不明的委託繼續封鎖。
- 空委託或成交快照需有明確陣列。啟動核對不會發單或撤單，不解除 Put 保護門閂；未連接真實私有帳戶驗收。

## [3.125.0-rc1] - 2026-12-05（開發中，未發布）

### Added
- 主網 Put 保護組可透過管理員發起唯讀觀測；核對 Deribit 子帳戶、有效 Put、Binance 錢包、帳本與全帳戶委託。觀測只寫稽核表，不寫開倉授權。
- 可辨識與已載入意圖完全相符的存量網格買單；有活動委託時不產生額度候選、不接管或撤單。

## [3.124.0-rc1] - 2026-12-05（開發中，未發布）

### Added
- 保護的 BTC 現貨網格委託意圖可與 Put 開倉額度共用主庫事務。缺少可驗證的有效證據時拒絕預留；未知狀態保留占用，執行前再次核對證據。只有持久化結算與可核實的終態才能釋放未成交額度，已成交量繼續占用。
- 新增加法式 SQLite/MySQL 結構，不生成權威證據。真實開倉門閂仍只拒絕，不從影子或模擬結果放行。

## [3.123.0-rc1] - 2026-12-05（開發中，未發布）

### Added
- `puttestnet` 專用驗收探針只連 Deribit 測試網。明確授權的小額限價買入先寫唯一回執，超時只核對不重發。按歸屬 ID 核實撤單及逐筆成交，並對照到期交割與錢包現金差額。沒有實盤執行能力。
- 已用本機 HTTP 替身驗證限價、權限、重啟核對、撤單回執與交割證據；未針對私有測試帳戶執行。詳見 [測試網驗收](tools/puttestnet/README.md)。

## [3.122.0-rc1] - 2026-12-05（開發中，未發布）

### Added
- `putpaper -portfolio` 把網格意圖、Put 限價計畫、保費預留、模擬成交與回執放入同一隔離 SQLite 帳本。未核實委託繼續占用預算，新買單不提供保護。
- 新增模擬續保、截止停止開倉、待撤保留占用、到期結算、部位漂移偵測及剩餘保護量減持。賣出入帳不沖減毛支出預算。
- 新增 `putstress`，提供五種合成走勢的三策略比較和只讀實盤預檢。公開測試網規格已核對；私有測試網生命週期、實盤自動下單、跨進程接管及合約網格未驗收。

## [3.121.0-rc1] - 2026-12-05（開發中，未發布）

### Added
- `grid_opening_gate: hold_unverified` 可在單一 Binance BTC 現貨網格的 `shadow` 保護組上明確啟用。啟動於首筆開倉前載入獨立的 Put 暫停來源，只拒絕新增倉位，不採納影子或模擬結果為放行依據。
- 設定變更須在 Bot 停止後進行；已啟用的保護組須明確解除暫停才能移除。存量委託仍依既有歸屬恢復與核對流程處理，未加入自動撤單或買入期權。見 [啟用與解除說明](docs/PUT_GRID_OPENING_HOLD.md)。

## [3.120.0-rc1] - 2026-12-05（開發中，未發布）

### Added
- `putshadow` 可匯入單一 Bot 的 `shadow` 保護組，按設定的覆蓋、敞口、期權資格和單筆支出限制產生報告。連線前驗證 Bot 與期權子帳戶，測試網群組僅支援離線快照。匯入設定不替代庫存、持倉或剩餘預算證據，不觸發下單或 Bot 風控。
- 影子與模擬工具共用保護組匯出解析與規則摘要；既有獨立快照及模擬庫維持可用。

## [3.119.0-rc1] - 2026-12-05（開發中，未發布）

### Added
- `putpaper` 支援匯入 `paper` 保護組，以群組成員、最低覆蓋率與敞口上限執行離線准入。群組綁定的模擬庫保存規則摘要並使用獨立格式版本，重啟不接受缺少或變更的配置。原有獨立腳本與模擬庫保持可用；不接入實際訂單或保費帳本。

## [3.118.0-rc1] - 2026-12-05（開發中，未發布）

### Added
- 新增 `option_protection_groups` 主設定，嚴格驗證 Binance BTC 現貨網格成員、Deribit 專用子帳戶、覆蓋與保費限額。P1 僅接受 `shadow`／`paper`，設定不啟動策略或修改風控。
- 新增管理員保護組讀寫 API，同時檢查列表 ETag 和主設定修訂，保持既有 Bot 鏡像不變。舊版設定編輯省略保護組時保留原值。詳見 [保護組設定](docs/OPTION_PROTECTION_GROUP_CONFIG.md)。

## [3.117.0-rc1] - 2026-12-05（開發中，未發布）

### Added
- 新增 Binance BTC 現貨多頭網格的 `restore_owned` 庫存策略。顯式啟用後，啟動僅恢復有歸屬意圖、完整成交及費用證據的原網格槽位，以精確 BTC 餘額與全帳戶掛單複核，不收編錢包差額。
- 帳戶餘額、凍結量或委託狀態不完整時拒絕啟動；啟用後的週期對帳也不自動修剪或補入差額。首批不接管活動委託、部分賣出後的剩餘倉位或取整尾數。請使用專用帳戶；實盤未驗收。

## [3.116.0-rc1] - 2026-12-05（開發中，未發布）

### Added
- 新增 `putpaper`：用隔離 SQLite 帳本演練保護性 Put 的網格開倉准入，支援多 Bot 共用額度、部分成交與 BTC 手續費扣減、撤單終態確認、具名暫停與事件重放。
- 額度校驗、占用與事件回執同一事務提交。過期或未知保護阻止新增風險；模擬不連接實盤、交易所或策略執行器。

## [3.115.0-rc1] - 2026-12-05（開發中，未發布）

### Added
- `putshadow` 可選擇擷取 Deribit 專用子帳戶的只讀 Put 部位。先驗證令牌權限和帳戶身分，再核對同一批部位與所有活動掛單；失敗時不回退至舊部位。
- 新增僅正式管理員會話可讀的網格帳本觀察。報告分開呈現現貨毛庫存和未成交買入，扣費後淨庫存與保費預算仍需核對後匯入。未加入交易、撤單或開倉控制。

## [3.114.0-rc1] - 2026-12-05（開發中，未發布）

### Added
- `putshadow` 可按規則唯讀擷取 Deribit BTC 線性 USDC Put 目錄和訂單簿，支援有限次定時觀測。報告分列市場狀態、行情時效、已查範圍與失敗。
- 支援獨立匯入去識別化的網格、期權部位和預算快照。帳戶證據不完整時仍可查看公開報價，受影響的決策維持未知。沒有加入私人 API、交易提交或 Bot 風控寫入。

## [3.113.0-rc1] - 2026-12-05（開發中，未發布）

### Added
- 新增 `tools/putshadow`，讀取版本化離線快照，預覽 BTC 現貨多頭網格的 Put 數量覆蓋、可新增額度、補保合約與保費上限，支援 JSON 和 Markdown 報告。
- 以精確十進位計入尚可能成交的買單、Put 合約乘數與賣出預留。依實際擬買量檢查賣盤深度、保費及費用上限。證據不足時回報受影響的決策及原因。
- 首版使用本地輸入與模擬樣例。報告產生於獨立命令，交易、帳本及 Bot 開倉狀態保持原狀。使用方式見 [Put 影子報告](tools/putshadow/README.md)。

## [3.112.0-rc12] - 2026-11-13（开发中，未发布）

### Changed
- 回放优化任务创建预检继承 HTTP 请求取消并设置固定超时；后台任务仍使用独立生命周期。
- 本地行情校验和读取采用分块处理并限制原始文件大小，使预检取消和资源上限贯穿到校验阶段。

### Scope
- 不改变回放任务不下载、不回退到交易所接口的边界；创建预检与任务启动仍各自读取一次。
- 未连接真实账户或进行外部行情下载，未发布。

### Verification
- 未运行测试。

## [3.112.0-rc11] - 2026-11-12（开发中，未发布）

### Changed
- 带 `replay_walk_forward` 的优化任务，改为先读取本地已校验行情，再占运行名额。缺一天、校验和不符或覆盖不完整时，请求失败，不占名额，也不会把下一个任务挡成「已有任务运行中」。
- 任务开跑时仍会再读一次。名额只在行情读得到、任务真正开始时才占上。

### Scope
- 不下载，也不回退到交易所接口。普通回测任务和不带 replay 的优化任务不经过这次读取。
- 未连接真实账户验收，也没有对 data.binance.vision 做真实下载。

### Verification
- `go test ./backtest/optimrun/` 与 `go test ./web/ -run '^TestReplayOptimizerAPIWithRuby$'` 覆盖：缺行情不占名额、名额已被占用时仍返回 429、删除会取消正在读取的任务。未跑全仓测试，未发布。

## [3.112.0-rc10] - 2026-11-12（开发中，未发布）

### Changed
- 回放优化任务创建失败或运行失败时，返回给页面的原因不再包含行情目录。缺哪一天、校验和不符、文件打不开仍然会说明，但只保留文件名。
- 行情目录仍写入服务端日志，方便在服务器上排查。页面和已保存的任务错误里都没有这段路径。

### Scope
- 不改变行情是否读得到，也不下载。普通回测和不带 replay 的优化任务不经过这次读取。
- 未连接真实账户验收，也没有对 data.binance.vision 做真实下载。

### Verification
- `go test ./backtest/visionfeed/ ./backtest/visionfetch/ ./backtest/optimrun/ ./tools/visionfetch/` 覆盖：缺目录和缺校验文件时，返回文本不含行情目录，服务端用的详细错误仍含该目录；创建任务因此失败时不入库、不占名额。未跑全仓测试，未发布。

## [3.112.0-rc9] - 2026-11-12（开发中，未发布）

### Changed
- 回放读取一个已校验的 zip 时，只接受里面唯一的一个 csv，而且条目名必须等于把 zip 文件名的 `.zip` 换成 `.csv`。带目录、`..`、绝对路径，或另有第二个 csv，整次失败。
- 这个 csv 在解压前就检查声明的未压缩大小：1 分钟日文件不超过 2 MiB，一个月的资金费不超过 256 KiB。声明更大，或者读出来超过这个上限，整次失败，不把超出的部分拼进当天的 K 线。
- 已经校验通过、条目名和大小都符合的文件照常读取。普通回测和不带 replay 的优化任务不经过这次检查。

### Scope
- 不下载，不改交易、提现或日账。失败只表示这份 zip 不能当作回放行情，不表示行情被补造。
- 未连接真实账户验收，也没有对 data.binance.vision 做真实下载。

### Verification
- `go test ./backtest/visionfeed/ ./backtest/visionfetch/ ./backtest/optimrun/ ./tools/visionfetch/` 覆盖：条目名不符、zip 里有两个 csv、声明超过 2 MiB、裸 csv 超过 2 MiB，都整次失败；名字正确的日 zip 仍可读。未跑全仓测试，未发布。

## [3.112.0-rc8] - 2026-11-12（开发中，未发布）

### Changed
- 回放读取资金费时，按窗口覆盖的每个 UTC 月检查。这些月份一个文件都没有，仍沿用调用方填写的固定费率，窗口之外的月份不读取。
- 窗口里只要有一个月有资金费文件，其余月份也必须有且只有一个 csv 或 zip。缺一个月、同月同时存在 zip 与 csv、文件只有表头，或结算时间落在文件名月份之外，整次失败。不能用别的月份顶上这段缺口。

### Scope
- 不下载，不补造缺失月份的结算。失败只表示这次回放不能用一份缺月的资金费序列，不表示固定费率被改掉。
- 未连接真实账户验收，也没有对 data.binance.vision 做真实下载。

### Verification
- `go test ./backtest/visionfeed/ ./backtest/visionfetch/ ./backtest/optimrun/` 覆盖：缺一个月失败、窗口外的月份不读取、结算时间越界失败、同月 zip 与 csv 同时存在失败、两个月都齐全时按时间排序读入。未跑全仓测试，未发布。

## [3.112.0-rc7] - 2026-11-12（开发中，未发布）

### Changed
- 带 `replay_walk_forward` 的优化任务，在写入存储之前先按回放的同一套规则读取本地已校验的 1 分钟行情。缺一天、校验和不符或覆盖不完整时，请求直接失败，不留下任务。
- 这次读取发生在占上运行名额之后。读不到时名额会立刻释放，不会卡住后面的任务。任务真正开跑时会再读一次。
- 普通回测任务和不带 replay 的优化任务不经过这次检查，仍走原来的下载路径。

### Scope
- 这次检查不下载，也不回退到交易所接口。任务创建成功只表示当时读到了完整的已校验行情，不表示结果已经跑完，也不代表盈利。
- 未连接真实账户验收，也没有对 data.binance.vision 做真实下载。

### Verification
- `go test ./backtest/optimrun/`、`go test ./web/ -run '^TestReplayOptimizerAPIWithRuby$'` 与 `go vet ./backtest/optimrun/ ./web/`。缺行情的任务不会入库，也不会占住名额。未跑全仓测试，未发布。

## [3.112.0-rc6] - 2026-11-12（开发中，未发布）

### Changed
- `tools/visionfetch` 下载的每个 U 本位合约日文件，除了官方校验和，还必须包含该 UTC 日完整的 1440 根 1 分钟 K 线。缺一根、时间戳重复、落在当天之外或无法解析，都记为 `coverage` 失败，本次下载的全部新文件删除。
- 目录里已经存在的合约日文件也按同一套检查判断。校验和通过但不完整的一天不再被跳过，命令改为失败，原文件不覆盖、不删除。
- 回放读取改用这套共享检查，缺根和越界的失败原因不变。资金费文件不按分钟要求。

### Scope
- 不下载、不补造缺失的分钟。命令成功只表示请求范围内的合约日文件都是完整的一天，不表示回放已经跑过，也不代表盈利。
- 未连接真实账户验收，也没有对 data.binance.vision 做真实下载。

### Verification
- `go test ./backtest/visionfetch/ ./backtest/visionfeed/ ./backtest/optimizer/ ./backtest/optimrun/ ./tools/visionfetch/` 与 `go vet` 覆盖：完整的 1440 根可以落地，缺一根时本次新文件全部删除，已完整的文件不覆盖。未跑全仓测试，未发布。

## [3.112.0-rc5] - 2026-11-12（开发中，未发布）

### Added
- 新增 `go run ./tools/visionfetch -symbol BTCUSDT -from 2026-01-01 -to 2026-01-03`。它从 data.binance.vision 下载 U 本位合约 1 分钟压缩包和对应月份的资金费文件，连同官方校验文件写入 `data/kline/binance_vision`。
- 一个文件只有在官方校验文件的哈希和文件名都对得上时才会落到回放能读到的位置。校验失败、文件缺失，或响应被重定向到别的地址时，本次下载的全部新文件都会删除。已经校验通过的文件不覆盖。

### Scope
- 回放任务、普通回测和交易都不下载。命令退出 0 只表示请求的文件都已校验，不表示回放已经跑过，也不代表盈利。
- 未连接真实账户验收，也没有对 data.binance.vision 做真实下载。测试只用本地伪造的响应。

### Verification
- `go test ./backtest/visionfetch/ ./backtest/visionfeed/ ./tools/visionfetch/` 与 `go vet` 覆盖：已校验文件不请求也不覆盖、资金费缺一个月则全部新文件删除、校验和不符不落地、重定向不落地、非法日期在联网前拒绝。未跑全仓测试，未发布。

## [3.112.0-rc4] - 2026-11-12（开发中，未发布）

### Changed
- 带 `replay_walk_forward` 的网页网格优化改为只读本地 data.binance.vision U 本位合约 1 分钟文件，目录由 `backtest_data.binance_vision_dir` 指定，缺省 `data/kline/binance_vision`。每个文件必须带 `sha256sum` 校验文件。
- 窗口覆盖到的每个 UTC 日缺一天、不足 1440 根、时间戳重复、校验和不符，或同一天同时存在 zip 与 csv，整次失败。不回退到交易所接口，不补造 K 线。请求的更长周期按完整 1 分钟桶聚合，桶内缺一根即失败。
- 资金费只在调用方已经开启且本地有已校验结算序列时，用该序列替换固定费率，只计结算成本；目录缺失时沿用固定费率，不发明零费率。不写标记价格，也不改方向。
- 结果新增 `data_source`、`verified_files`、`funding_files`，限制中标明 `binance_vision_um_1m_checksum_verified`，结果页展示来源与文件哈希。这些字段只在有来源时进入实验摘要，不写入 `base_params`。

### Scope
- 普通回测任务与不带 replay 的优化任务仍走原来的未校验缓存和交易所下载，本轮不改。
- 已校验只说明文件与官方清单一致且覆盖完整。没有 aggTrade，没有 FundingCarry 模拟，未连接真实账户验收，不代表盈利。

### Verification
- `go test ./backtest/visionfeed/ ./backtest/optimizer/ ./backtest/optimrun/ ./config/` 与 `go vet` 覆盖校验失败、覆盖缺口、重复文件、资金费开关，以及失败后不回退交易所接口。WebUI `yarn typecheck` 与回放结果测试覆盖来源展示和三语键一致。未跑全仓测试，未发布。

## [3.112.0-rc3] - 2026-11-12（开发中，未发布）

### Added
- 新增只读 `GET /api/profit/daily-reconciliation/latest`：服务端按盈利汇总同一授权范围定位最近一个已闭合自然日（固定 `Asia/Shanghai`，5 分钟安全延迟内仍取前一天）。没有报告返回 `unpublished`，不返回已核实的零；已发布报告原样带出 `equityReconciliationComplete`、差额和原因码。
- 盈利页新增该日的只读展示，中英文文案走 i18n；未登记的原因码原样显示。接口失败时只隐藏这一块，不影响盈利页其余内容。

### Scope
- 只读。不写证据、不发布报告、不新增定时任务，不改 lifetime/today/week/month 的汇总常量，不改提现门禁。调用方不能传入 `account_scope`。
- 未连接真实账户验收。页面上看到的一天只是已发布报告的状态，不代表日账已核实，也不代表盈利。

### Verification
- `go test ./web/ -run 'TestDailyLatest|TestLatestClosed|TestImportDailyFutures|TestProfitReadEndpoints'` 通过，`go vet ./web/` 干净。`TestDailyLatestReportsTheClosedDayWithoutChangingSummaryFlags` 覆盖未发布不含核实标志、发布后保持 `equityReconciliationComplete=false` 且带上合约候选与两个钱包缺失原因。
- WebUI `yarn typecheck` 通过；`yarn vitest run src/components/DailyLatestPanel.test.tsx src/services/dailyLatest.test.ts` 4 项通过，覆盖已发布未核实、未发布不显示差额、未知原因码原样显示，以及请求不带 `account_scope`。未跑全仓测试，未发布。

## [3.112.0-rc2] - 2026-11-12（开发中，未发布）

### Added
- 新增受会话保护的 `POST /api/profit/daily-reconciliation/futures-evidence`：把已有的 Binance USDT 本位合约只读证据（`/fapi/v2/account` 与 `/fapi/v1/income`）写入日账的 futures 钱包并发布该日。来源标记为 `binance_usdm_account_evidence`，只是候选采样，不是期初/期末的历史端点。
- 该日保持 `equityReconciliationComplete=false`，原因固定包含 `futures_evidence_candidate_sample`、`wallet_evidence_missing:spot`、`wallet_evidence_missing:spot_margin`。现货与全仓杠杆没有只读账本型来源，不补造。
- 资金费流水超出约三个月留存窗口、币种不是 USDT、或收入类型无法归类时，整次导入拒绝，不写入部分记录。读取失败不会覆盖已经发布的报告。

### Scope
- 只接受当前会话已授权的 Binance 账户范围，且日期必须是已闭合、过了 5 分钟安全延迟的自然日。不新增定时发布，不改 lifetime/today/week/month 的汇总常量，不改提现门禁。
- 未连接真实账户验收。写入成功只表示合约候选证据已入账，不代表日账已核实，也不代表盈利。

### Verification
- `go test ./accounting/daily/ ./storage/` 通过。`go test ./web/ -run TestImportDailyFuturesEvidenceStaysIncomplete` 覆盖拒绝不落库、导入后保持未核实、再次读取失败不覆盖旧报告。未跑全仓测试与前端构建，未发布。

## [3.112.0-rc1] - 2026-11-05（开发中，未发布）

### Added
- 网页网格参数优化接入 replay walk-forward：训练窗小规模网格搜索后冻结参数，仅在后续测试窗评估；固定基线、每折样本内/外净收益、回撤、成交次数及 maker/taker/资金费成本分列。
- 保存规范化数据、参数、配置与实验 SHA-256；提供可重复的上涨/横盘/下跌隔离合成样本、未来数据扰动负例及 Ruby JSON/Markdown 验证报告。
- 新增单账户、USDT、固定三钱包（spot、spot_margin、futures）历史自然日日账：`accounting/daily` 以 `math/big.Rat` 精确核对“权益变化 − 净外部资金流 = 交易净收益 + 资金费 − 利息 + 未实现变化 + 明示估值变化 − 其他已核费用”，差额容差 `0.00000001` USDT；覆盖不足、未知费用、跨来源冲突、未匹配账本、范围修订变化等一律返回稳定原因码且 `equityReconciliationComplete=false`。
- 新增 `storage` 日账证据/报告表、SQLite/MySQL 成对迁移、启动自动迁移与显式回滚；复用既有 `order_fills`、`funding_payments`、`margin_interest_payments` 及同步覆盖表，不复制经济账本。发布使用完整输入摘要 CAS，源账本事实变化后旧报告读取为 `source_changed`，历史版本保留。
- 新增只读 `GET /api/profit/daily-reconciliation`，要求明确日期、交易所与当前已授权账户范围；缺失报告返回 404，不用“已核实零收益”代替。单日通过不解锁 lifetime/today/week/month 或提现权限。
- 新增 `scripts/verify_account_profit_daily.rb` 与 CI 产物 `daily-equity-evidence-<sha>`：真实 SQLite、一次性 MySQL schema、生产 router/认证/API 组合及源码/版本指纹绑定；必需 MySQL 用例缺失或跳过即失败。

### Fixed
- 严格检查完整 K 线时间边界、周期和窗口互斥；补充 replay 任务取消与模拟等待期间的特征时间隔离，warm-up 只使用当前窗口内已闭合 K 线。
- 历史结算资金费率仅用于费用结算；本优化入口拒绝资金费预测/偏置信号、外部 aggTrade 路径及 replay 不支持的参数，避免忽略参数或读取未冻结数据。
- `AdvanceOrderFillCoverage` 改用显式 UTC 观测时间写入 `updated_at`。此前 MySQL 非 UTC 会话下 `CURRENT_TIMESTAMP` 会被驱动读回为未来 8 小时，导致日账永远无法通过覆盖观测校验。
- `scripts/source_provenance.rb` 以 UTF-8 读取前后端版本源文件，避免非 UTF-8 locale 下 Ruby 解析中文注释时报 `invalid byte sequence in US-ASCII`。
- 修复 FundingCarry 管理员解锁准备提交后跨实例无法续办：`release_pending` 在持久 hold 与投影证据完整时保留停止状态的只读 runtime；独立管理员预览/续办绑定原 release operation/receipt、完整账户 scope、当前证据摘要、新旧 owner 与 episode/hold CAS。
- 续办在同一事务内完成 owner 审计和原释放操作，保留原授权 actor、audit、request hash 与证据；重复请求核对提交后证据，不重复写入，旧 generation、并发竞争或证据变化均拒绝越过 fence。
- Gate 清理失败回报真实 durable hold 状态；精确重试只清理该 episode/recovery generation 的 Gate，保留人工及其他来源，不启动策略、不重放交易。

### Scope
- 单向合约 grid、最多 32 个候选和 12 折；各窗独立空仓、固定本金、期末按市值计价，不强平或跨窗复利。K 线撮合缺历史盘口、延迟/冲击与历史预测费率，不代表实盘盈利或 FundingCarry 验收。
- 日账只覆盖单账户、USDT 与固定三钱包；生产 Binance spot/Cross Margin 权益连接器、真实账户历史回补、后台自动发布与部署仍未验收，单日通过不解锁汇总或提现权限。

### Verification
- 本地 `ruby scripts/verify_replay_walkforward.rb <新建目录>` 生成上涨/横盘/下跌隔离样本与 JSON/Markdown 报告；隔离 HTTP API 报告 23 项通过。`go vet ./...`、WebUI `yarn typecheck`、定向 Vitest 29 项及生产构建通过；`go test ./...` 的 77 个测试包通过，`internal/app` 触发默认 10 分钟包超时（无关的 capital-release 测试，单独重跑 30.5 秒通过），未计为全绿。浏览器仅做隔离预览。合成样本与本地测试不代表真实行情样本外通过、实盘盈利或部署。
- `go test ./accounting/daily ./storage` 与 `go test -run '^Test(SQLite|MySQL)DailyEquityProductionComposition$' ./internal/app` 通过；隔离 MySQL 9.5 一次性 schema 实测通过。
- `ruby scripts/verify_account_profit_daily.rb /tmp/quantmesh-daily-equity` 返回 `accepted:true`，SQLite 与 MySQL 均为 pass，12 项必需证据齐全（本次筛选运行 44 个用例全部 pass）、无 skip/fail、Go JSON 解析零错误、测试期间源码稳定、前后端版本一致。
- 验收仅覆盖隔离 fixture 驱动的真实存储、生产日账服务、HTTP 组合与合成 replay 样本；未连接真实交易账户，生产 Binance 三钱包权益连接器、真实账户历史回补、部署和盈利结论均未验收。
- FundingCarry 续办的隔离 SQLite/MySQL 存储重开、原子性/重放、并发池、授权与证据边界用例通过；`docs/reports/funding-release-resume-rc1196/results.md` 记录 MySQL 专项完成、测试期间源码稳定，Ruby 验收入口输出 JSON 与 Markdown。

## [3.111.0-rc1196] - 2026-11-05（开发中，未发布）

### Fixed
- MCP 设置页从本次颁发结果直接生成客户端 JSON，连接地址与 Bearer 头绑定同一令牌，不再回退旧全局令牌或生成占位密钥。切换配置格式保持身份不变；未颁发、刷新页面或吊销当前令牌后清空配置并禁用复制。
- 令牌吊销使用当前状态核对 ID，避免旧令牌的延迟响应清除后来颁发的新令牌；停用旧全局令牌不再触发配置身份切换。补充配置身份/权限展示、中英文空状态提示和接入说明。

### Verification
- 新增配置生成单测（7 例）及三条真实 HTTP 令牌组合回归；后端新增 `TestMCPTokenClientFlow` 与 Ruby 验收脚本，覆盖无旧令牌、旧可写、旧只读三场景，含只读拒写、Bearer 写通知、批量成功写只通知一次、失败写不通知、吊销及旧令牌兼容，脚本变更可令 Go caching 失效。前端 `yarn verify`（类型检查、325 项测试、生产构建）通过；隔离浏览器场景验证身份一致、刷新/吊销清空、并发吊销不清除新令牌。后端 `go test ./web`（432s）、`go vet ./mcp ./web`、`go test ./mcp ./notify ./event` 及 `TestEmbeddedFrontendProvenance` 通过，`git diff --check` 干净。未提交、未发布，未访问真实账户。

## [3.111.0-rc1195] - 2026-10-30（开发中，未发布）

### Added
- 全局设置可以按张颁发 MCP 令牌，并复制带密钥的 Streamable HTTP 地址。颁发时指定只读或读写；读写令牌必须指定邮件、Telegram、Webhook、飞书、钉钉、企业微信或 Slack 通知。只读调用不通知，读写令牌的修改完成后按指定方式通知一次。
- 旧的单个全局令牌保持可用，写权限仍由原全局开关决定，写操作不单独通知。

### Verification
- `go test ./mcp ./web ./notify ./event` 与 WebUI `yarn typecheck` 通过。未跑全仓测试、生产构建和远端 CI；未发布，不代表真实交易或盈利验收。

## [3.111.0-rc1194] - 2026-10-22（开发中，未发布）

### Fixed
- 修正 Go 目录迁移后交易竞态门禁仍检查根包的问题，并将 FundingCarry MySQL 构造器证据绑定到 `internal/app` 实际包路径。

### Verification
- `ruby scripts/tests/trading_race_gate_test.rb`（21 项、462 断言）、`go test ./...`、`go vet ./...`、WebUI `yarn verify`（318 项测试及生产构建）、`make build-backend`（版本 `3.111.0-rc1194`）和前端嵌入校验通过。远端完整 race/MySQL CI 待本提交 SHA 运行；未发布，不代表真实交易或盈利验收。

## [3.111.0-rc1193] - 2026-10-22（开发中，未发布）

### Changed
- 将根目录 201 个 Go 应用文件（含同包测试）整体迁入 `internal/app`，新增 `cmd/quantmesh` 启动入口；同步更新构建、开发、部署、CI、版本来源、Go 1.25.4 工具链要求和 README 目录说明，避免将同一 `main` 包拆散。
- 重排 README 首屏，压缩语言导航与徽章，补充准确的构建入口、Go/Node/Yarn 要求及当前源码边界。

### Verification
- 本地 `go test ./...`、`go vet ./...`、`make build-backend`、WebUI `yarn verify`（318 项测试及生产构建）及前端嵌入校验通过；两条迁移后的启动装配静态测试通过。远端 CI run 39726704620 中 Go/前端测试与静态分析通过，但旧竞态门禁仍要求根包 `quantmesh`，未匹配 `internal/app`，故本版本未全绿；修复见 RC1194。版本 tag 不代表 GitHub Release、真实交易或盈利验收。

## [3.111.0-rc1192] - 2026-10-19（开发中，未发布）

### Fixed
- 净收益完整性改为检查原始成交账本发现的全部账户交易流；孤立成交、未估值币种手续费、原始成交费与配对交易费用总额不一致时均标为不完整。lifetime 账本覆盖下界统一到 MySQL/SQLite 可表达的 Unix epoch，避免摘要统计与成交覆盖起点错位。
- 从 trades 与 order_fills 双向枚举账户 scope；未归档旧 scope、无归属历史、缺少稳定买卖订单号、订单 side/累计成交量不匹配均阻断完整性声明。总净收益及日/周/月“已核实”标志在日级权益/净外部资金流勾稽尚未实现前保持未通过。

### Verification
- `go test -p 1 ./...`、关键包 `go test -race -p 1 ./accounting ./storage ./strategy ./web . -run 'OrderFill|Profit|FundingIncomeCoverage|AccountExecutionScope|FundingRecoveryReleaseError|ProductionFundingRecoveryRoute|RecoveryOwnerTakeover|RecoveryRelease'`、`go vet -p 1 ./...`、`go build -p 1 ./...`、WebUI `yarn verify`（318 项测试及生产构建）通过。MySQL 专项因未配置隔离 DSN/破坏性 schema opt-in 而跳过；最新源码同 SHA 远端 CI 尚待推送后验证。未发布、未打 tag，不代表真实账户核账或盈利验收。

## [3.111.0-rc1191] - 2026-10-19（开发中，未发布）

### Fixed
- 修复本周起始日在上月时周收益漏计上月日期的问题；为摘要/趋势增加成交覆盖与完整性提示，未完整覆盖时不再把净收益标为已核实；订单级待处理手续费修正无法精确归期时，保守阻断该账户交易流所有区间。
- 为 FundingCarry 增加生产管理员预览与显式解锁路径：持久化 CAS/审计 receipt、只清除精确 recovery Gate、拒绝未决 UNKNOWN/部分成交/费用缺口；解锁还要求操作人确认仓位及借贷均已清零并绑定核账材料摘要。完整成交批次按 source revision 追加只增标记，不覆写旧成交。

### Added
- 新增策略验收证据报告，明确现有网格回放不是 FundingCarry 盈利证明，并列出真实账户、成本账本、样本外策略结果及最终同 SHA CI 的缺口。

### Verification
- 本地 `go test ./...`、关键包 `go test -race ./accounting ./storage ./strategy ./web . -run 'Recovery|Profit|FeeCorrection|FundingRecovery'`、`go vet ./...`、`go build ./...`、前端 `yarn verify` 及 `git diff --check` 通过。MySQL 专项因未配置隔离测试 DSN/破坏性 schema 授权而跳过；最终同 SHA 远端 CI 未验收。未提交、未推送、未打 tag、未发布；未访问真实账户、未下单、未验收实盘或盈利。

## [3.111.0-rc1190] - 2026-10-14（开发中，未发布）

### Fixed
- SQLite 对账表迁移在并发冷启动时，连接建立阶段遇到 BUSY/LOCKED 会在有界且可取消的期限内重试；MySQL 连接、锁及迁移路径不变。

### Test
- 覆盖 SQLite 连接获取的 BUSY 重试、非锁错误快速失败、MySQL 单次连接获取语义，并保留 12 个独立连接的新旧 schema 并发迁移测试。

### Verification
- 全仓 Go 测试、`go vet ./...`、`go build ./...`、SQLite 定向 race、前端 `yarn verify` 通过；当前机器未配置 MySQL 测试 DSN，远端同 SHA MySQL/完整 CI 尚待完成；未发布、未打 tag。

## [3.111.0-rc1189] - 2026-10-13（开发中，未发布）

### Fixed
- 修正 MySQL 旧哈希兼容测试 helper 漏掉 `ExpectedRuntimeRevision` 的问题，使测试哈希覆盖实际受保护的 runtime CAS 版本；新增纯单测防止该 helper 再次遗漏字段；生产 fail-closed 校验不放宽。

### Verification
- RC1188 PR #9 同 SHA CI 的 MySQL 8.0.36 前端测试通过，但 `TestMySQLFundingRecoveryOutboxJSONRoundTripAndLegacyHashBoundProjection` 因测试哈希未包含 runtime revision 而在投影时失败；Go 后续静态分析、race 与 Build 被跳过。RC1189 本地 MySQL 专项及完整门禁、推送后同 SHA CI 尚待验证；未发布、未打 tag。

## [3.111.0-rc1188] - 2026-10-13（开发中，未发布）

### Fixed
- 修正 RC1187 MySQL outbox 集成测试夹具：哈希应作为 JSON 字符串写入，不再将未加引号的十六进制哈希误作 JSON 文档解析；生产校验与 fail-closed 行为不变。

### Verification
- RC1187 PR #9 同 SHA CI 已实际启动 MySQL 8.0.36，前端测试通过；两条 outbox MySQL 测试因错误 CAST 哈希值失败，Go 后续门禁被跳过。RC1188 本地全仓 Go、`go vet ./...` 与 WebUI `yarn verify` 通过；本机 MySQL DSN 未配置，相关集成用例跳过，不计通过。RC1188 推送后的 MySQL 专项及完整同 SHA CI 尚待验证；未发布、未打 tag。

## [3.111.0-rc1187] - 2026-10-13（开发中，未发布）

### Fixed
- 修复 MySQL 原生 JSON 对 FundingRecovery outbox payload 规范化后，按原始字节哈希校验导致待投影恢复被拒绝的问题。新哈希基于完整语义投影的精确 JSON 规范化；保留旧 payload 的 hash 读取/审计兼容，但缺少 runtime revision 哈希绑定的旧 pending 记录 fail-closed 并转人工核账。SHA-256 只检测未同步篡改，不是抵御可改写所有哈希字段的数据库管理员的 MAC。
- 将新写入 outbox 的 `ExpectedRuntimeRevision` 纳入投影哈希，并在 receipt/outbox 配对和 takeover 候选/待处理核验中交叉核对，阻止持久化层单独改写 CAS revision 后进入 runtime CAS。

### Test
- 增加 JSON 规范化精度、重复键/尾随值拒绝、旧 pending 记录兼容、MySQL JSON round-trip、投影/CAS revision 篡改及异常竞争测试；生产 FundingCarry projector 在 CAS 前拒绝被改写的外层 revision。本地定向测试通过；MySQL 专项需由同 SHA 远端 CI 实际验收。

### Verification
- 本地 `go vet ./...`、`git diff --check` 及 storage/strategy/web 定向用例曾通过。后续 PR #9 的同 SHA GitHub CI 实际运行 MySQL 8.0.36，但两个 outbox MySQL 测试因 fixture 将未加引号的哈希错误 CAST 为 JSON 而失败；Go 静态分析、race 与 Build 被跳过。因此 RC1187 不满足 MySQL/完整 CI 验收，修复顺延至 RC1188。

## [3.111.0-rc1186] - 2026-10-13（开发中，未发布）

### Test
- 新增同一 funding source anomaly 上不同人工 adjustment operation 的 SQLite 跨句柄竞争验证，以及 MySQL 8 双连接专项集成测试；验证仅一个 operation 获胜、原始事实不可变、失败方不新增账务/receipt/outbox、不推进 cursor 且 hold 继续保持。

### Verification
- SQLite 专项 race 重复 20 次、`go test ./storage -count=1`、带回环权限的 `go test -p=2 ./... -count=1 -timeout=30m`、`go vet ./...` 与 WebUI `yarn verify`（类型检查、318 项测试、生产前端构建）通过。MySQL 8 专项因本地未配置 DSN 而跳过，等待强制 MySQL CI 对 RC1186 实际运行；同 SHA 远端 CI / release verification 尚未触发。

## [3.111.0-rc1185] - 2026-10-13（已发布预发布版）

### Added
- FundingCarry 对 Binance 历史 funding 迟到、改写、删除及仅摘要变化新增耐久异常记录；以原始事实不覆盖、管理员追加精确十进制调整事件的方式人工结案。
- 新增异常列表状态读回和管理员调整 API；调整经 owner/episode/anomaly CAS 与 receipt/outbox 投影，后续完整复扫通过才验证异常，Gate/hold 不自动解除。

### Verification
- 同 SHA GitHub CI 与 RC/CD 发布验证通过：MySQL 8 Go suite、race 门禁、WebUI typecheck/tests/build、Go 静态分析、Linux amd64 构建均通过；已发布 `v3.111.0-rc1185` Linux amd64 资产。未访问真实账户、未下单，也未验收实盘或盈利。

## [3.111.0-rc1184] - 2026-10-13（开发中，未发布）

### Test
- 加强双独立 SQLite handles 同 operation 并发回归：以逆序 funding events 覆盖规范化排序，并精确核对事件 ID/金额、cursor 证据、episode revision 与 outbox target/hash。

### Verification
- accounting、storage、strategy、exchange、web 与主包完整测试通过；双 handles race 25 次、生产子进程恢复组合 race、go vet、格式及 diff 检查通过。MySQL 专项与同 SHA 远端 CI 未验收。未提交、未推送、未发布。

## [3.111.0-rc1183] - 2026-10-13（开发中，未发布）

### Fixed
- 修复 `RecoveryOperation.CanonicalHash` 对浅拷贝的 source window 原地 UTC 归一化，以及共享 child/event slice 排序导致并发调用数据竞争；规范化只作用于本地副本。
- 新增两个独立 SQLite handles 并发提交相同 recovery operation 的原子幂等测试，校验唯一 ledger event/cursor/receipt/outbox。

### Verification
- accounting、storage、strategy、exchange、web 与主包完整测试通过；双独立 SQLite handles 同 operation race 运行 25 次、hash 输入不可变测试及生产子进程恢复组合 race 测试通过；`go vet` 与格式/diff 检查通过。MySQL 专项与同 SHA 远端 CI 未验收。未提交、未推送、未发布。

## [3.111.0-rc1182] - 2026-10-13（开发中，未发布）

### Fixed
- 将 FundingCarry funding-income CAS response-loss 恢复组合升级为独立 OS 子进程：新进程重开 SQLite，经生产 startup bridge 自动恢复精确 durable Gate 并进入 reconciliation-only，重建 production route，拒绝错误 actor/audit ref 后再以原身份显式 takeover 和重放原 operation；父进程重新读回 projected receipt/outbox、cursor 与仍 held 的 durable hold。

### Verification
- 子进程生产组合普通/race 测试、旧 generation 跨进程 stale-write fencing 定向测试、`go vet . ./strategy ./web` 与 diff 检查通过；全量根包回归与 MySQL/同 SHA 远端 CI 尚未验证。未提交、未推送、未发布。

## [3.111.0-rc1181] - 2026-10-13（开发中，未发布）

### Fixed
- FundingCarry 旧收入核账回放的 takeover revision 例外现在要求审计记录的新 owner generation 与当前 episode owner 完全一致，并补充错配 owner 的拒绝测试。

### Verification
- strategy/web 完整包、accounting/storage/Binance adapter/exchange 包、FundingCarry 生产组合及 race 测试、定向负例、go vet 与 diff 检查通过。响应丢失场景关闭并重开真实 SQLite 文件及 StorageService 后恢复成功；仍不等同于 OS 子进程崩溃恢复或多进程/MySQL 验收。一次主包测试因用户级 Go cache 权限失败，改用 `/private/tmp` 独立缓存后通过。未提交、未推送、未发布。

## [3.111.0-rc1180] - 2026-10-13（开发中，未发布）

### Fixed
- Funding-income 操作按 durable outbox target revision 绑定原始请求，并区分 ledger-committed 与 projected receipt revision；仅当 episode 下精确 operation 的 pending receipt/outbox 一致时允许重试投影，修复后续游标推进后的旧操作快照重放及投影失败后无法恢复的问题。ledger 初始提交前按 SQL signed BIGINT/INTEGER 可表示上限预留两阶段 revision 空间，storage 投影再做防御性检查。
- 增加生产 service/router 故障注入组合回归，验证投影 CAS 首次失败后同 operation 可恢复且不重查来源，并在后续窗口推进后仍返回原 cursor snapshot、不回退当前 cursor、保留 Gate/hold。
- 补充 production resolver 负例，receipt/outbox 的 episode、operation、phase、revision、hash 或请求 revision 不匹配时均不允许恢复。
- 补充 runtime CAS 已提交但调用方响应丢失后的新 generation takeover + 原 operation 重放组合；target+2 receipt 仅在同 episode、精确 target+1 takeover 记录绑定旧 owner 与新 owner 时接受。

### Known limitations
- 独立复核未发现 P1/P2；accounting、storage、strategy、Binance adapter、exchange、web 与主包本地完整测试、race 组合测试、vet 和编译检查通过。MySQL 与同 SHA 远端 CI 尚未完成。持久 anomaly/人工处置、process restart/多进程验收及盈利证据仍缺；未提交、未推送、未发布，真实账户/实盘未验收。

## [3.111.0-rc1179] - 2026-10-13（开发中，未发布）

### Fixed
- 增加 FundingCarry recovery origin-intent 唯一绑定存储原语：stable business client-order identity 唯一映射一个 accounting-only episode 与 UNKNOWN child；owner scope 变化落到同一 identity 并 fail closed，immutable intent revision/hash 冲突时拒绝；episode、initial hold、child 与 origin binding 同事务提交。
- 接入 FundingCarry 启动时未决 journal intent 与运行期 UNKNOWN callback 的 durable recovery episode/hold 创建；仅接受完整加载的 owner-scoped intent payload，物化失败保持 Gate、资金 claim 与 owner lease，不自动重放或解锁。
- 接入受管理员显式确认的 Binance USDⓈ-M funding-income 核账 POST：冻结安全延迟半开窗口、双重完整扫描与原始金额映射，复用 durable episode/event/cursor/receipt/outbox CAS 和 runtime 投影回读；失败时 hold/Gate 保持，不触发下单、permit 或解锁。
- Binance funding cursor 按 symbol 与账户 scope 隔离；同 operation 重试先读 durable receipt/outbox，不重新查询交易所。
- 修正人工期初余额的时间校验：允许 snapshot 时间早于管理员提交/观察时间；拒绝 snapshot 时间晚于观察时间。

### Known limitations
- 新增生产接线的定向编译、单测与旧 operation 重放组合回归已通过。生产 response-loss/restart/多进程测试仍未完成。历史迟到/改写/删除记录会触发全历史回扫差异并 fail-closed，但专用 durable anomaly/reblock 与人工处置路径仍缺；零金额 funding 行可保留为来源事实，不代表收益。verifier digest 是同进程双扫描一致性摘要，不是 Binance 签名或独立真实性证明。MySQL 与同 SHA CI 未验收；真实账户、实盘或盈利均未验收；未提交、未推送、未发布。

## [3.111.0-rc1178] - 2026-10-13（开发中，未发布）

### Fixed
- FundingCarry 期初余额相同 operation 重试现校验 expected episode revision 与 durable receipt 的 revision 关系，拒绝载荷 revision 被改写的冲突重试。

### Known limitations
- RC1177 人工期初快照的账户来源仍未由交易所权威账单独立验证；MySQL/多进程、远端 CI、真实账户及盈利证据未验收。未提交、未推送或发布。

## [3.111.0-rc1177] - 2026-10-13（开发中，未发布）

### Added
- 将 FundingCarry 审计期初余额扩展为受管理员认证的全资产快照提交：服务器规范化并计算摘要，策略层检查账户 scope/episode revision/held 状态，以 durable outbox + runtime CAS 投影并读回。响应明确标注仅为操作人声明、未验证交易所权威来源；不解除 Gate/hold、不重放订单。

### Known limitations
- 尚无对交易所账单原件/完整快照的独立权威 verifier；跨仓利息账户级 ledger、来源 cursor CAS 与逐策略交易所来源写入仍未完成。MySQL/多进程和远端 CI、真实账户及盈利证据未验收；未提交、未推送或发布。

## [3.111.0-rc1176] - 2026-10-13（开发中，未发布）

### Added
- 增加带原始十进制金额、操作人、审计引用、快照时间与摘要的 FundingCarry 核账期初余额事实；SQL 写入强制 operation/event/snapshot 三方证据摘要一致。该事实是账本基线而非收益，不触发 Gate 解锁或订单重放。

### Known limitations
- 此版本只建立期初余额事实 contract 与 durable event 读回测试；生产首次水位 API、跨仓利息账户级独立账簿/未分摊展示、source-window verifier 和逐策略来源写入仍未接线。MySQL/多进程/远端 CI、真实账户及盈利证据未验收；未提交、未推送或发布。

## [3.111.0-rc1175] - 2026-10-13（开发中，未发布）

### Fixed
- 修复不同 FundingCarry recovery episode 竞争同一 runtime snapshot 时，后续 outbox 因旧 runtime revision 永久 pending；以记录输入/输出摘要的完整 revision 链证明当前快照只经历已验证恢复投影，前序 outbox 未完成、普通 runtime 漂移、来源 cursor 冲突或 CAS/readback 失败时仍保持封锁。
- 修正 source-cursor SQLite/MySQL down migration 注释中的分号，避免按分号执行迁移的验收器把注释尾段误当 SQL 执行。

### Known limitations
- MySQL、多进程完整组合、来源 API/账务生产接线及用户待确认的首次历史水位与跨仓利息归属仍未验收；未提交、未推送或发布，无实盘/盈利验收。

## [3.111.0-rc1174] - 2026-10-13（开发中，未发布）

### Changed
- FundingCarry 借还款、利息与资金费 adapter 增加只读原始十进制载体；durable SQL recovery 增加完整 source-window cursor CAS、迁移及严格 raw 事件校验。默认缺少可信来源 verifier 时拒绝推进，未接生产 API/runtime，Gate/hold 不释放。

### Known limitations
- Binance 借还款完整历史回补 caller、跨仓利息到策略的可审计分摊、服务端可信 source verifier、FundingCarry 生产 runtime/API 接线与 source cursor restart projection 尚未完成；MySQL 专项未实测。
- 本版本未提交、未推送或发布；无真实账户、实盘或盈利验收证据。

## [3.111.0-rc1173] - 2026-10-13（开发中，未发布）

### Fixed
- FundingCarry 对完整权威 fill 中 commission unknown 的成交提供管理员显式 fee adjustment：按 episode/child/trade 与 source revision/CAS 绑定，原币 raw signed decimal、审计 actor、operation receipt/outbox 与证据摘要持久化；重复/响应丢失可重试，正数记费用增加、负数记更正/返佣，Gate/hold 不会解除。

### Known limitations
- fee adjustment 是基于外部凭证摘要的人工认定，不代表交易所费用自动核实；未支持借款/还款/利息/资金费账本、跨币种估值或显式 Gate 解锁。
- MySQL/多进程/真实 restart 全链路、远端同提交 CI、真实账户/实盘与盈利证据未验收；本版本未提交、未推送、未发布。

## [3.111.0-rc1172] - 2026-10-13（开发中，未发布）

### Fixed
- FundingCarry 人工核账可从权威完整逐单 fill batch 写入 durable fill/cursor，并经 SQL receipt/outbox 与 retained runtime CAS 投影读回；响应丢失和重复请求按原始 operation 证据收敛，Gate/hold 始终保持。
- 原始成交手续费和已知 realized PnL 必须带可信 raw decimal 与资产归属；Binance wrapper 仅在适配器结算币种明确时补全 PnL asset，缺字段或未知状态夹带值均拒绝入账。
- 恢复 attempt 原 owner 可沿经验证的完整 takeover 链继续核账；无关或断裂 owner 链拒绝。独立审查所报 response-loss 哈希冲突经当前 outbox payload 与重试测试核验未复现。

### Known limitations
- 未知手续费的独立人工补录/费用调整事件、借贷/利息/资金费账本及显式 Gate 解锁尚未接通；未知费用仍保持 held。
- MySQL DSN/多进程竞态、正式启动恢复装配、远端同提交 CI、真实账户/实盘与盈利证据均未验收。本 RC 未提交、未推送、未发布。

## [3.111.0-rc1171] - 2026-10-13（开发中，未发布）

### Fixed
- FundingCarry 重启遇到有效持久化核账 hold 时保留仅核账 runtime，并将人工核账操作纳入 Bot 停止生命周期协调；旧 owner episode 仅可在 scope 完全一致且新 generation 拥有存储权时显式审计接管，撤销未消费 permit、保留旧 attempt/hold，绝不自动重放。
- 人工“确认已找到”现可从已确认的 Acknowledged attempt 推进到 Found，但必须经原 client order ID 查询并核对 venue order ID 与完整订单身份；NotSent、查询失败、无订单和身份不符继续 fail-closed。账务投影、释放 Gate 与策略恢复仍不在此步骤。
- 管理员显式接管旧 owner episode 后，可仅投影唯一既存、SHA-256 hash 匹配且业务快照一致的非 fill/fee outbox；运行态 CAS 与 SQL 投影标记均读回确认，并在新 revision 保留 takeover 审计记录。hash/身份漂移、多 outbox、fill/fee 证据或 runtime revision 不匹配均保持 held；不查交易所、不下单、不创建成交/费用记录、不发放 permit、不解锁 Gate。
- 收紧 outbox 接管读回：若仍有 pending outbox 却没有与 takeover 前 revision 精确匹配的唯一记录则报错；逐项核对持久化索引列与 JSON payload，覆盖 revision/key 漂移及 SQL 标记已提交但响应丢失的测试。
- 放宽 Bot lifecycle 取消测试的调度窗口，避免并行全包测试负载下因 30ms deadline 先于 waiter 调度而产生误报；仍要求 waiter 在释放 lifecycle lock 前因 context deadline 返回。

## [3.111.0-rc1170] - 2026-10-13（开发中，未发布）

### Fixed
- 将 FundingRecovery MySQL 8 并发迁移和 stale-generation fencing 两项测试纳入 `verify_trading_race.rb --require-mysql` 强制证据集，并更新门禁缺失数与拒绝 skip/fail/错包的 Ruby 契约测试。
- 校正阶段验收文档：确认本地 SQLite production composition→HTTP→venue fixture 纵向测试已完成，同时明确 MySQL、正式启动创建 runtime、费用/借贷投影与显式解锁尚未验收。

## [3.111.0-rc1169] - 2026-10-13（开发中，未发布）

### Fixed
- 统一 session manager 未初始化、显式 nil、Set 与 Swap 语义：由同一互斥锁保护 ready 状态，显式 nil 始终 fail-closed；恢复核账 route tests 均用 ephemeral session 注入/恢复，不依赖全局初始化顺序。

## [3.111.0-rc1168] - 2026-10-13（开发中，未发布）

### Fixed
- 保持 session manager 的显式 nil 注入语义：未初始化时惰性创建，但已初始化后被设置为 nil 代表明确不可用，不自动恢复，从而维持认证 fail-closed 行为。

## [3.111.0-rc1167] - 2026-10-13（开发中，未发布）

### Fixed
- 让 session manager 注入/替换使用线程安全的延迟初始化，提供不落盘的 ephemeral manager；隔离核账 HTTP 集成测试不再初始化或写入仓库 `data/auth.db`，并在测试结束恢复原单例。

## [3.111.0-rc1166] - 2026-10-13（开发中，未发布）

### Fixed
- 收紧 FundingCarry 人工发现订单的数量/限价比较：仅接受可表示的精确数值相等，极小数量差异不再被绝对 epsilon 吞掉；增加微小数量回归测试。
- 增加真实 `SetupRoutesWithConfig` + session/authMiddleware 路由覆盖，验证无会话拒绝、非管理员拒绝及管理员会话进入 found 核证处理器。
- 增加隔离 SQLite `StorageService` + 生产 recovery service composition 的 takeover→found HTTP 纵向测试：新 generation 经持久接管后按原 CID 查询，CAS 同时绑定 attempt/原 child，核证后 hold 仍为 held；runtime 使用测试构造的 retained reconciliation-only fixture，不代表真实交易所或生产账户验收。

## [3.111.0-rc1165] - 2026-10-13（开发中，未发布）

### Changed
- 将显式 runtime takeover 与人工 found 裁决接入受保护 API：actor 取认证 session，generation/旧 owner/CID/订单事实全部从服务端或持久记录解析；found 仅按原 CID 查询并校验 exchange/market、CID、symbol、side、type、quantity 与可验证限价，再以 SQLite/MySQL CAS 绑定原 provisional child。空查询、查询错误及任何身份/意图不匹配继续 UNKNOWN，hold 保持不变；账务投影、费用/借贷核对及显式解锁仍未完成。
- 为核账 API 增加只读现存 runtime generation resolver，仅接受 reconciliation-only runtime、当前 owner、精确 bot/strategy/account scope 与仍 held 的 durable episode；不 claim 或轮换 generation。
- 同 operation 响应丢失重试先读回原裁决；幂等 hash 绑定操作输入而不包含会变化的 venue 状态快照，确保重复请求返回已持久化的原证据结果。

## [3.111.0-rc1164] - 2026-10-12（开发中，未发布）

### Fixed
- 针对 RC1163 独立评审发现，推进一次性 recovery permit 的耐久 attempt、预建 provisional child、成功 ACK CAS 与人工裁决基础；旧 CID/intent/permit 不得重放，证据不完整继续封锁。人工裁决 API/服务、借贷账务及 MySQL/生产验收仍未完成。
- 增加 owner/recovery generation 写入围栏与重启读回测试；任何尚无账务结清终态的 submission attempt（包括 `found`）及 provisional child 都会阻止底层 release prepare，活动 episode 之外不能再消费或创建 permit。新 owner takeover、完整人工核账 API 与最终 release 仍未验收。
- 实现同账户 scope 新 runtime 的显式审计接管：事务内撤销未消费 permit、保留 consumed attempt/hold 及原 action owner 归属；接管后允许携带 actor/audit/evidence 的账务 CAS，但投影完成后仍禁止创建新的执行 permit。修正全量 SQLite 分页测试的 fixture 装载方式，避免 2,101 次 FULL-sync 单行写入拖垮完整 storage 回归；生产写入 durability/CAS 仍由专门测试覆盖。

## [3.111.0-rc1163] - 2026-10-12（开发中，未发布）

### Changed
- 启动 FundingCarry 人工核账垂直切片；补入耐久 recovery episode/hold/permit/outbox 存储、受保护只读状态 API，并将普通开仓 gate lease 接到通用订单 executor 与 FundingPerpSpread 直连路径的每次真实 RPC 前原子授权。已准入双腿 operation 仅能继续穿过自己绑定的 execution-ledger hold；manual/risk 及其他 hold 仍拒绝。Permit CAS 仅允许获胜事务拿到一次 `maySubmit`，重复读回不授予再次下单权。
- 增加 SQLite/MySQL 并发迁移、并发 permit claim、开仓封锁与恢复 lease 边界测试，以及生产存储/API/重启组合覆盖。SQLite 本地 fail-closed composition 与 migration race 定向测试通过；MySQL 8.0.36 migration race 有此前本机执行记录，但当前工作树未配置 DSN，本轮复验明确跳过，不能计作当前同提交门禁；MySQL HTTP production composition 与远端同 SHA CI 尚未验收。此版本仍未接入策略 accounting 与持久化 Gate 解锁桥，未解锁自动或人工执行能力。
- 按用户批准扩展公共 `OrderFill` 与 Binance futures/spot/margin 原始 decimal/手续费已知映射，并增加 adapter、wrapper 小数精度与零值测试；新增可选 `RecoveryFillEvidence` 持久化子合同，保留原始价格/数量/quote/手续费及 known 标记并纳入 operation hash。FundingCarry 启动恢复初步读取 durable holds/outbox、CAS 投影并读回，active hold 仍 fail-closed；逐单账务 writer 尚未接入。策略账务、显式解锁和生产组合完整验收仍未完成。
- 修复共享 execution UNKNOWN 启动屏障将只读核账 runtime 误判为启动回滚失败的问题：恢复 pending ledger/owner 状态，允许仅对原始 CID 查询订单/成交证据，未决标志与封锁保持不变。Gate 恢复 lease 现在与 durable permit `LeaseID` 精确绑定且消费后保留进程内 tombstone；生产 FundingCarry 装配强制完整 executor，缺失时拒绝启动且禁止 direct exchange fallback。恢复 permit executor bridge 已有本地实现与定向覆盖，但生产 action dispatcher、成交账本投影和释放流程仍未完成。
- 新增明确的 FundingCarry `SubmitRecoveryOrderAction` → production wrapper → `ExchangeOrderExecutor.PlaceRecoveryOrderContext` 桥接：先从 durable store 复核 episode、active hold、owner generation、next action、来源集合及完整订单意图 hash，再于 RPC 前 CAS 消费 permit；每个 permit 最多一次 venue RPC，拒单/UNKNOWN 均不自动重试，漂移及独立 manual/risk source 在消费前拒绝。当前仍无生产 dispatcher/API 创建并调用该 action，fill/cursor/fee/debt projection 和人工 release 未接通，不构成可操作恢复闭环。
- 按用户确认，将恢复 permit 的 Gate 例外来源集合持久化并做精确匹配；只允许显式白名单的执行 intent / FundingCarry recovery 来源，集合外 manual、risk、未知来源继续封锁且不会被核账清除。新增提交前来源变化、旧 JSON 兼容、非规范/危险来源拒绝与零值 lease fail-closed 测试；现有 executor bridge 尚无生产 action dispatcher。

## [3.111.0-rc1162] - 2026-10-12（开发中，未发布）

### Fixed
- 加固人工核账 schema 在 SQLite/MySQL 多实例并发初始化时的迁移安全，并补充生产装配至受保护 API、持久化读回及缺依赖 fail-closed 的组合验收；策略补账与解锁仍保持关闭。

## [3.111.0-rc1161] - 2026-10-11（开发中，未发布）

### Changed
- 在生产启动流程装配耐久核账案/审计存储与只读运行态证据；策略补账和封锁解除能力保持关闭，直至逐策略核验 durable cursor/CAS、幂等账务与账户归属。

## [3.111.0-rc1160] - 2026-10-11（开发中，未发布）

### Fixed
- 统一自动提现规则 claim 起始时间为 UTC，避免 MySQL 服务器本地时区与 UTC 回收截止时间不一致，导致过期 claim 无法回收。
- 核账审计历史在操作完成后刷新，并增加生产路由及缺失核账案/审计存储故障覆盖。

## [3.111.0-rc1159] - 2026-10-11（开发中，未发布）

### Added
- 为管理员核账台增加按核账案读取耐久审计历史的 API 与界面，非管理员拒绝访问；本版仍不宣称策略账务与 Gate 已完成生产接线。

### Fixed
- 延续 rc1158 Bot 状态 MySQL 时间写入修复，并在本机隔离 MySQL 8.0.46 上通过 BotState 时间往返集成测试；GitHub 同提交验证待交付后执行。

## [3.111.0-rc1158] - 2026-10-10（开发中，未发布）

### Fixed
- 修正 MySQL Bot 啟停狀態時間寫入：以原生 UTC 時間參數保存 `updated_at`，並兼容讀取 MySQL DATETIME/TIMESTAMP 與 SQLite RFC3339 值；新增 MySQL 整合及 SQLite 回歸測試。

## [3.111.0-rc1157] - 2026-10-10（开发中，未发布）

### Added
- 新增策略订单人工核账/显式解锁界面、SQLite/MySQL 核账案与审计存储、双阶段管理员 API，以及只读 runtime 订单/成交证据适配器；拆分 intent 与 strategy revision，按完整成交历史校验游标前缀并只提交缺失后缀，已入账结果仅允许只读核对。已知 UNKNOWN intent 只有在精确 owner、交易所终态订单、完整成交与费用均重新核实后才可进入人工核账，且不会自动清除 UNKNOWN/gate。生产策略账 CAS/幂等适配器与 owner-scoped durable gate bridge 尚未接通，因此当前仍不具备生产解锁能力。

## [3.111.0-rc1156] - 2026-10-10（开发中，未发布）

### Fixed
- 同一订单的正成交更新串行执行成交明细/费用耐久、策略经济账和 intent 结算；零成交终态先精确复查交易所订单，再记账并结算。
- 同一执行意图 journal 绑定重入保持已恢复 owner 状态；对不确定 CAS 结果执行精确读回与同绑定恢复，避免把已发送执行降级为未发送。

## [3.111.0-rc1155] - 2026-10-09（开发中，未发布）

### Fixed
- 普通 Bot、Funding Carry 与 Funding Perp Spread 在每次实际交易所下单（含保护性平仓和确定性拒绝后的重试）前同步校验运行租约；租约失效时阻止后续 RPC，Funding Perp Spread 将可证明未发送的平仓 intent 恢复为 prepared，已发出或结果未知的请求仍走核账。

## [3.111.0-rc1154] - 2026-10-09（开发中，未发布）

### Fixed
- 普通 Bot 的策略、网格与对冲策略运行态快照改用持久化 owner generation fencing；新进程接管后，旧进程迟到的 Save/CAS 不能覆盖新状态。

## [3.111.0-rc1153] - 2026-10-09（开发中，未发布）

### Fixed
- 正成交的策略执行意图改为在完整逐笔成交及费用记录耐久保存后才结算；成交账本失败时保留未结算意图，确保重启仍进入 UNKNOWN 封锁。
- 修复同一订单累计成交量并发增长时过早确认捕获成功的竞态，只有最新观察到的累计目标均已持久化才进入结算。

## [3.111.0-rc1152] - 2026-10-09（开发中，未发布）

### Fixed
- 网格终态成交在槽位运行态与完整成交明细均耐久保存后，按实际 grid owner 结算执行 intent；仅完成结算后才重试共享暴露核账，避免正常网格成交在重启时被误恢复为 UNKNOWN 并永久阻断开仓。

## [3.111.0-rc1151] - 2026-10-09（开发中，未发布）

### Fixed
- SpotShort 启动阶段运行态对账未完成时，保留专属开仓封锁并启动后台重试；核对成功后解除自身封锁并重试账户暴露核账，避免只能重启 Bot 才能恢复。

## [3.111.0-rc1150] - 2026-10-09（开发中，未发布）

### Fixed
- SpotShort 延后结算借贷卖单时，先持久化可重试的终态结算 outbox；只有 owner-scoped execution journal 确认结算后才清理借贷待办，并在对账恢复后仅解除专属封锁、重试账户暴露核账。

## [3.111.0-rc1149] - 2026-10-09（开发中，未发布）

### Fixed
- SpotLong 实时回报与重启恢复拒绝成交量不足的 FILLED 状态，保留耐久 pending 和开仓保护。

## [3.111.0-rc1148] - 2026-10-09（开发中，未发布）

### Fixed
- 策略恢复就绪后若暴露核账仍因活动挂单等原因失败，后续已核账的策略终态订单会串行重试启动暴露核账；失败继续保持开仓封锁。

## [3.111.0-rc1147] - 2026-10-09（开发中，未发布）

### Fixed
- FuturesLong/FuturesShort 恢复跟踪器拒绝成交量不足的 FILLED 回报或 REST 快照，并保留耐久 pending 保护。

## [3.111.0-rc1146] - 2026-10-09（开发中，未发布）

### Fixed
- Combo 额度准入包装器透传策略归属适配器的恢复 intent 结算能力；底层不支持时明确失败并保持恢复封锁。

## [Unreleased]

### Changed
- 信号与马丁格尔恢复器在耐久核账终态成交后，通过策略归属适配器结算对应 UNKNOWN intent；共享暴露账本仍须通过全 Bot 策略库存、交易所持仓与挂单复核后才能解除启动封锁。
- 启动时若策略恢复已耐久核账的终态订单，允许按精确订单身份结算对应 UNKNOWN intent，再重新加载全部策略库存并重试持仓/挂单核对；整体暴露核账成功前仍保持开仓封锁。
- 新增盈利准备度高风险整改顺序复核记录，明确 R12/R09 的受控恢复仍未闭环及所缺验收证据。

## [3.111.0-rc1145] - 2026-10-09（开发中，未发布）

### Fixed
- 信号策略与马丁格尔策略仅在启动恢复已核实终态订单并成功持久化策略经济账本后，才通知共享执行日志结算该策略所有的 UNKNOWN intent；FILLED 成交量与请求量不符、部分成交、活动订单与恢复失败仍保持未结算。

## [3.111.0-rc1144] - 2026-10-09（开发中，未发布）

### Fixed
- 修复策略已恢复订单但共享执行 intent 仍为 UNKNOWN 时，启动暴露账本无法在策略恢复后重试核账的问题；仅为 DCA 恢复接入受限结算，其他恢复路径仍需分别验证。

## [3.111.0-rc1143] - 2026-10-09（開發中，未發布）

### Fixed
- 退役帳戶唯讀核驗結果不再把不支援市場、觀測器初始化失敗、查詢失敗與不完整回應全部壓成 `incomplete`。僅持久化不含原始交易所錯誤/憑據的安全原因碼，並在管理頁列出最近結果；任何非 flat 狀態仍清除連續零暴露計數並保持開倉封鎖。

## [3.111.0-rc1142] - 2026-10-09（開發中，未發布）

### Added
- 增加退役帳戶重置工作流 MySQL 故障恢復測試：模擬新權益基線已持久化但 reset audit 寫入失敗，驗證舊帳戶歸檔與開倉 hold 在重啟後保留，並以同一管理員操作 ID 幂等完成審計及解除 hold。

## [3.111.0-rc1141] - 2026-10-09（開發中，未發布）

### Added
- 增加退役帳戶歸檔的 MySQL 端到端測試：確認舊 API 憑據僅以主密鑰加密後持久化，重新開啟存儲後可解密恢復相同帳戶與 scope；使用獨立 checkpoint key 隔離測試狀態。

## [3.111.0-rc1140] - 2026-10-09（開發中，未發布）

### Added
- 增加真實 MySQL 8 集成測試覆蓋耐久權益 checkpoint 的明確遷移、首次寫入、重複初始化衝突、並發 CAS 單一勝出、revision 重載與非法 JSON 拒絕；測試僅操作唯一鍵隔離的測試資料。

## [3.111.0-rc1139] - 2026-10-09（開發中，未發布）

### Added
- 在安全設定頁加入管理員退役帳戶檢視、重置確認與完成審計歷史；僅當所有退役帳戶都達完整清零證據門檻時啟用確認按鈕，後端仍會重新核驗並保持失敗封鎖。

## [3.111.0-rc1138] - 2026-10-09（開發中，未發布）

### Added
- 接通管理員退役帳戶顯式重置 API 與審計歷史：先持久化同操作者可重試的 reset intent，再重新唯讀核驗全部舊帳戶、CAS 建立/確認新 scope 權益基線、記錄操作者/帳戶雜湊/基線 revision 並清除舊密文，最後才用 `ReleaseChecked` 解除專屬 hold。任一中途失敗保留 intent/暫停；不支援或不完整的 Spot 證據仍拒絕重置。

## [3.111.0-rc1137] - 2026-10-09（開發中，未發布）

### Fixed
- 修正退役帳戶已達兩次零暴露門檻後，週期核驗仍持續遞增計數並寫入無效歸檔的問題；就緒計數現在飽和於門檻，持續平倉觀測只更新時間，寫入前再驗證整筆證據狀態，避免損壞狀態污染持久資料。

## [3.111.0-rc1136] - 2026-10-09（開發中，未發布）

### Added
- 為耐久權益 checkpoint 增加帶操作 ID 的顯式基線 CAS 重置底座；只接受新範圍的完整逐錢包帳本觀測，保留 revision 並支援同一操作的安全重試。此底座不解除舊帳戶開倉暫停，尚未接入退役帳戶核驗/審計/API 編排。

## [3.111.0-rc1135] - 2026-10-09（開發中，未發布）

### Fixed
- 權益範圍變更或指標 tick 失敗時使 MetricsFeeder 的 checkpoint cache 失效並要求重新讀取持久狀態；仍保留舊狀態作為 fail-closed 證據，不會因記憶體清空而自動建立新基線。後續明確 CAS 重置寫入的新範圍會被既有 feeder 載入。

## [3.111.0-rc1134] - 2026-10-09（開發中，未發布）

### Added
- 新增管理員專用退役帳戶證據狀態 API，只回傳雜湊帳戶識別、scope、觀測狀態與時間戳，不回傳憑據；讀取/解密失敗時回傳不可用，不將空結果偽裝成無退役帳戶。

## [3.111.0-rc1133] - 2026-10-09（開發中，未發布）

### Added
- 退役 Futures 帳戶接入 REST-only 周期觀測，分開保存完整非零證據與不完整/失敗查詢；只有完整且平倉/無掛單觀測累計達標才可進入待顯式重置狀態。Bitget Spot 保持未核驗封鎖，直到現貨資產歸零標準與只讀觀測接線完成。

## [3.111.0-rc1132] - 2026-10-09（開發中，未發布）

### Fixed
- 退役帳戶記錄兩次相隔至少一分鐘的完整零暴露觀測才標記為可顯式重置；不完整、仍有暴露或時間倒退的觀測不會授權重置。帳戶範圍切換後持有專屬開倉暫停，重啟時恢復持久化暫停；只讀 verifier、實際採樣、reset API/UI 尚未接線，不能視作清零驗收。

## [3.111.0-rc1131] - 2026-10-09（開發中，未發布）

### Fixed
- 帳戶範圍/憑據輪換前，先以現有主密鑰加密並耐久保存將退役的舊帳戶唯讀憑據；存儲、密鑰或加密失敗時拒絕配置變更，不寫入明文或先發布新權益範圍。舊帳戶清零核驗及顯式重置流程仍待接線。

## [3.111.0-rc1130] - 2026-10-09（開發中，未發布）

### Added
- 增加 Binance Spot Margin REST-only flatness verifier factory，使用既有跨倉/逐倉負債與全帳戶保證金掛單核驗，同時明確封鎖下單、撤單、借幣及還款。此能力不核驗 Futures/Spot 倉位、全部現貨庫存或第三方 writer，不能單獨允許舊帳戶重置。

## [3.111.0-rc1129] - 2026-10-09（開發中，未發布）

### Added
- 新增統一的 REST-only account Futures flatness verifier factory，支援 Binance/Bitget。Binance 透過簽名 REST 讀原始全 symbol 倉位與全帳戶未結單，精確 decimal 判斷 positionAmt/isolatedWallet，避免 SDK float/null 解碼把微小倉位或未知資料錯當零。此非原子快照，不含 spot/margin 負債，不足以單獨解除舊帳戶追蹤或重置基線。

## [3.111.0-rc1128] - 2026-10-09（開發中，未發布）

### Added
- Bitget REST-only Futures evidence adapter 將全產品倉位與帳戶級未結訂單合成一次只讀觀測，只有兩類查詢均完整成功且倉位數量/訂單數均為零才回報 flat。此觀測非交易所原子快照，不能單獨授權舊帳戶重置，且不涵蓋借貸負債。

## [3.111.0-rc1127] - 2026-10-09（開發中，未發布）

### Added
- Bitget REST-only account-evidence adapter 增加全帳戶 Futures 倉位快照，逐一查詢 USDT/USDC/COIN 產品，要求每個回應都有明確陣列並驗證身份/方向/精確數量；微小非零倉位不得因浮點容差變成零。此為舊帳戶清零證據底座，尚未接入追蹤/重置流程，不代表帳戶核驗或盈利驗收。

## [3.111.0-rc1126] - 2026-10-09（開發中，未發布）

### Fixed
- 權益核賬依 Funding Carry 的現貨/合約帳戶及跨所永續套利兩條合約腿展開底層帳戶，複合運行時改由明確支援的唯讀證據來源核驗；不支援的帳戶組合仍封鎖。新增組合範圍與實際採樣回歸，未連接真實帳戶、未發布，不代表實盤或盈利驗收。

## [3.111.0-rc1125] - 2026-10-09（開發中，未發布）

### Fixed
- 權益憑據輪換後不再按未變的 APIKey scope 復用舊運行時 adapter；以進程內憑據版本比對，改用配置中的只讀來源重新核驗，避免舊憑據採樣解除開倉封鎖。新增回歸覆蓋 SecretKey 輪換；未連接真實賬戶、未發布，不代表實盤或盈利驗收。

## [3.111.0-rc1124] - 2026-10-09（開發中，未發布）

### Fixed
- Funding Carry 核帳狀態增加穩定原因碼及持久化帳本證據展示，明確標示其不代表交易所即時負債/倉位，且不觸發自動平倉或還款；未知外部結果仍維持封鎖。尚未提交/發布，未驗收真實交易或盈利。

## [3.111.0-rc1123] - 2026-10-09（開發中，未發布）

### Fixed
- 權益賬戶範圍或憑據變更時，先與指標採樣串行化並撤銷舊範圍的健康證據，再發布新範圍；新範圍重新核驗前保持開倉門禁封鎖，避免週期採樣間隔內沿用舊賬戶權益。

## [3.111.0-rc1122] - 2026-10-09（開發中，未發布）

### Security
- Bitget/Binance 獨立服務的標準庫日誌脫敏補齊 access/client/private key、refresh/listen token、簽名查詢參數、URL 認證資訊與 PEM 私鑰遮蔽；兩個獨立 Go module 新增對抗性 writer 回歸。仍不能保證識別任意自訂密鑰格式；未提交/發布，不代表真實交易或盈利驗收。

## [3.111.0-rc1121] - 2026-10-09（開發中，未發布）

### Security
- 擴充通用日誌脫敏，遮蔽多段 Cookie/Set-Cookie、結構化 cookie 欄位及 Proxy-Authorization；核心日誌存儲在入隊和持久化前再次脫敏，主服務與 Bitget/Binance 獨立服務啟動時也為標準庫 logger 安裝脫敏 writer，覆蓋原始認證響應及帳戶消息日誌；新增 writer 與資料庫邊界回歸。未安裝此 writer 的其他獨立程式仍不在覆蓋範圍；未提交/發布，不代表真實交易或盈利驗收。

## [3.111.0-rc1120] - 2026-10-09（開發中，未發布）

### Security
- 通用日誌入口現在在輸出到控制台、文件、資料庫及錯誤外送 hook 前遮蔽常見簽名查詢參數、API key/secret、Bearer token、密碼及 URL 認證信息；核心策略資金核帳錯誤也改用此日誌入口，避免繞過脫敏。保留非敏感診斷上下文，並補充多出口回歸測試。未提交/發布，不代表真實交易或盈利驗收。

## [3.111.0-rc1119] - 2026-10-09（開發中，未發布）

### Security
- 自動啟動及 Funding Carry 批量啟動失敗日誌不再輸出底層交易所錯誤文本，避免簽名 URL、憑據或響應內容進入通用日誌；新增日誌回歸測試，定向 race 測試連跑三次與 `go vet ./...` 通過。未提交/發布，不代表真實交易或盈利驗收。

## [3.111.0-rc1118] - 2026-10-09（開發中，未發布）

### Security
- Bot 啟動失敗過去會將底層錯誤原文存入管理器、透過 Bot 狀態 API/UI、傳統啟動端點及啟動事件轉發；交易所 HTTP/URL 錯誤可能帶有簽名查詢參數或響應內容。現改為僅保存/返回安全錯誤碼，前端使用 i18n 安全提示，傳統端點使用既有本地化通用錯誤，並避免啟動事件與 Bot 啟動通用日誌輸出原始診斷。新增管理器、Bot API 適配器及啟動事件回歸；未提交/發布，不代表實盤或盈利驗收。

## [3.111.0-rc1117] - 2026-10-09（開發中，未發布）

### Fixed
- 交易核心 race 門禁單包超時由 600 秒增至 1,200 秒；全倉 race 實測 Web 包需 808.564 秒，舊上限會在完成前終止驗證。更新後強制 MySQL race runner 對 rc1117 dirty 快照通過：10 包 2,272 pass、19/19 必需 MySQL 父例及 62 條父/子證據齊全、缺包/缺例/解析錯誤為 0；SHA-256 `9e60f822d4d26fae63bec958b702cfdc3a6b10beafd97e4ccf885e5885001cb5` 測試前後穩定。門禁契約 20 runs/446 assertions、全倉 vet 與定向快照 race 三輪通過。未提交或發布，不代表實盤或盈利驗收。

## [3.111.0-rc1116] - 2026-10-09（開發中，未發布）

### Fixed
- 手動平倉在讀取 Bot 交易對與市場類型時改用運行配置讀鎖內的成對快照，避免與運行時熱配置整體替換競爭或將不同快照的路由字段混用；交易所 RPC 仍在釋放讀鎖後執行。定向 race 回歸通過；未連接真實帳戶、未提交或發布，不代表實盤或盈利驗收。

## [3.111.0-rc1115] - 2026-10-09（開發中，未發布）

### Fixed
- Bot 詳情 API 不再無鎖讀取或直接返回運行時可變配置；現在在配置讀鎖內生成獨立 JSON 快照，避免熱更新與 HTTP 序列化並發時讀取撕裂或資料競爭。快照隔離與並發回歸 race 驗證通過；未訪問真實帳戶、未提交或發布，不代表實盤或盈利驗收。

## [3.111.0-rc1114] - 2026-10-09（開發中，未發布）

### Fixed
- 資金使用明細現在沿用 BotRuntime 的權威 Bot ID，並在缺少顯式 ID 時依市場類型生成，避免相同交易對的現貨/合約或自定義 Bot 被合併到錯誤歸屬。定向 API/適配器測試及 race 驗證通過；未訪問真實帳戶、未提交或發布，不代表實盤或盈利驗收。

## [3.111.0-rc1113] - 2026-10-09（開發中，未發布）

### Fixed
- `SetSymbolEnabled` 操作期间固定使用同一个配置管理器引用，避免全局管理器被替换时锁住与解锁不同对象；权益范围重入测试的有界等待从 3 秒增至 30 秒，避免整仓 race 并发负载下误报并在清理阶段制造二次解锁崩溃。两个定向回归 race 连跑 5 轮、`go test -race -p=2 ./...` 全仓 race（Web 包 578.387 秒）、`go vet ./...` 通过。完整准备度回归 3210 pass、25 skip、0 fail；19 项跳过需隔离 MySQL，另 6 项为显式网络交易所测试。随后在隔离 MySQL 8.0.36 上执行强制 `--require-mysql` race 门禁，2267 pass、62 条必需父/子路径证据齐全、0 skip/fail/解析错误。该门禁快照 SHA-256 为 `2350fba450d102a10edd8fe9439f8cebca92bf759cab8e2f5b217619ae85186d`，测试期间稳定，前后端 `3.111.0-rc1113` 一致；测试后临时容器已删除。CI/CD 同提交 race 门禁、前端嵌入和准备度 runner 合约分别 20 runs/446 assertions、14/27、14/123 通过；发布流程验证与构建显式 checkout 同一 `github.sha`。准备度报告另绑定 SHA-256 `d19d3d31075af54d4e5ec41ce436467a862419469e91b0d316098476e02ad644`；之后仅更新审计/版本说明文档，Go 源码与测试未改变，不将旧哈希表述为最终文档树哈希。未发布、未访问真实账户，不代表实盘或盈利验收。

## [3.111.0-rc1112] - 2026-10-09（開發中，未發布）

### Fixed
- Binance 收入分頁簽名時鐘錨點測試改用與本機相差 30 秒的模擬服務端時間，並將合法單調推進窗口放寬至 20 秒；並發負載下容忍排程延遲，同時仍可識別錯用本機時鐘。全倉 race 門禁仍未通過，不代表整倉驗收、實盤或盈利。

## [3.111.0-rc1111] - 2026-10-09（開發中，未發布）

### Fixed
- Funding Carry 反向平倉檢查點、還款意圖清除、買回訂單 ACK/成交證據及最終 intent 完成遇到已確認 durable COMMIT 後調用取消時，保留與持久快照一致的內存狀態並向調用方傳回取消；未知提交結果和普通寫入失敗仍回滾並封鎖。補充提交確認後取消的針對性回歸測試。

## [3.111.0-rc1110] - 2026-10-08（开发中，未发布）

### Fixed
- Funding Carry 已收到且确认的借/还款流水及已核实归还本金，在 generation-fenced durable COMMIT 明确确认、但调用上下文同时取消时，不再回滚与已提交账本相符的内存事件/本金；取消仍返回调用方并阻止当前流程继续。COMMIT outcome unknown 或普通写失败仍保持原失败关闭处理。

## [3.111.0-rc1109] - 2026-10-08（开发中，未发布）

### Fixed
- 增加 FundingPerpSpread 生产构造器回归：交易所元数据确认双腿 base asset 不一致时，必须在读取账户权益或写入策略运行状态前拒绝启动；不连接真实交易所或账户，也不代表实盘或盈利验收。

## [3.111.0-rc1108] - 2026-10-08（开发中，未发布）

### Fixed
- 盈利准备度 Go 测试报告器现保留 `go test -json` 的包构建诊断与 package 结果并写入 JSON/Markdown；build-output 与包失败事件会做凭据脱敏，避免编译/setup 失败只显示笼统的 setup failed 而丢失诊断。报告契约 14 runs/123 assertions、原始 11 项审查回归均通过；不代表完整整仓/实盘或盈利验收。

## [3.111.0-rc1107] - 2026-10-08（开发中，未发布）

### Fixed
- 统一 Funding Carry 七处启动状态/金融恢复读取要求：必须先验证 context-aware reader 与调用 context，再开始任何 durable read。覆盖准备阶段意图、挂单/成交、借款/还款回执、剩余资产和最终完整状态恢复；legacy reader 不再被调用后才报告不可取消。UNKNOWN/部分成交仍需原有核账，不自动放行。

## [3.111.0-rc1106] - 2026-10-08（开发中，未发布）

### Fixed
- Funding Carry 启动恢复成交费用回执时，现先验证 durable store 支持 context-aware 读取，再发起首次状态读取；无可取消读取能力或已取消的 context 不会进入旧的无期限读取路径，避免 15 秒启动恢复期限被绕过。旧接口零调用回归及成交/借款回执 race（`-count=2`）、完整 strategy race、构造器恢复/最终核验生产接线 race 与 `go vet ./strategy` 通过；此修复只约束读取可取消性，不会自动解决 UNKNOWN 成交或放行交易。

## [3.111.0-rc1105] - 2026-10-08（开发中，未发布）

### Fixed
- 额度超限触发的撤单若首次只收到 ACK 或终态查询失败，会保留开仓封锁；之后受管重试一旦核实所有自有开仓订单均已终结，现在会清除陈旧的撤单调度锁存并重新计算额度风险。未核实/部分失败仍保持封锁；不会据 ACK 清理订单占用，也不会在额度仍超限时恢复开仓。回归覆盖失败后重试终态、额度占用归零及门控恢复。

## [3.111.0-rc1104] - 2026-10-08（开发中，未发布）

### Fixed
- 盈利准备度验证脚本现通过标准选项解析处理 `--help`、完整测试别名和未知参数；帮助/无效选项在启动 Go 测试、创建输出目录或写报告前退出，避免将选项误作输出路径覆盖既有报告。回归门禁 13 runs/103 assertions 通过，Ruby 语法检查及直接帮助命令验证通过。

## [3.111.0-rc1103] - 2026-10-08（开发中，未发布）

### Fixed
- 交易核心 race 门禁单包超时上限由 360s 调整为 600s。当前完整工作树实测 `quantmesh/web` race 包耗时 370.9s，旧上限会中断尚在运行的测试；不跳过、不缩减测试集。门禁契约测试 20 runs/446 assertions 通过；`yarn --cwd webui verify` 的 TypeScript 检查、51 个 Vitest 文件/304 个测试及生产嵌入/PWA 构建通过。首次强制 MySQL 运行暴露临时容器漏建 `quantmesh_test` schema（已在该空 tmpfs 实例中补建），并实测 Web 包超时；修正后强制十包 MySQL race 门禁报告 `/private/tmp/quantmesh-trading-race-rc1103-mysql/results.json`：2257 pass、0 fail，19 个必需 MySQL 父用例及 43 个子路径共 62 项通过，无缺包/缺例/解析错误；测试期间源码稳定，SHA-256 `2cce0ec18c000cead98bdb0b0b4e8dadec59b272d090d834bb2585a25d98270c`，前后端版本一致 `3.111.0-rc1103`。仅隔离本地 MySQL/race 与自动化 UI 验证，不代表渲染验收、发布、真实账户或盈利验收。

## [3.111.0-rc1102] - 2026-10-08（开发中，未发布）

### Fixed
- 整仓准备度报告器此前为每个 Go 测试用例重复扫描完整事件列表，事件规模扩大后会在测试结束后的报告汇总阶段近似二次方卡住；现按包/父子测试路径一次性索引诊断输出，并补充防相邻名称串扰的回归测试。
- 当前工作树整仓回归首轮为 2781 pass、25 fail、21 skip；25 项全部是沙箱拒绝 httptest 绑定 `[::1]:0`。loopback 获准后，Go 测试阶段完成，但旧报告器在 O(用例数×事件数) 诊断归集中长时间无法产出报告。修复后 Ruby 契约测试 11 runs/92 assertions 全通过；同一 dirty 源码快照整仓 Go 回归为 3200 pass、25 skip、0 fail，JSON 解析错误 0、测试期间源码稳定、SHA-256 `f027c1d391876ecf68953dc81164863f9436ddbe7554180d46046d05fea1b2d8`。25 项 skip 为 19 个需独立 MySQL DSN 的测试、6 个显式真实公网交易所测试；强制 MySQL race 门禁仍待执行，不代表生产或盈利验收。

## [3.111.0-rc1101] - 2026-10-08（开发中，未发布）

### Security
- 主配置及其历史快照写入数据库前加密交易所与 AI 凭据；启动时以事务和持久版本标记迁移旧明文、更新内容哈希并保留 revision，迁移/密钥验证失败则拒绝启动或保存。修复此前不可逆密文编码，改用版本化无损 Base64URL，并避免将短的真实 `AKIA...` Key ID 误认作密文。SQLite 可生成本地密钥；MySQL 必须预置所有实例共享的主密钥。`go test -race ./config ./storage -count=1`、Web 配置定向测试、主程序编译、相关包 vet 与 diff 检查通过；未运行 MySQL 实例门禁或整仓门禁，未发布、未访问真实账户。

## [3.111.0-rc1100] - 2026-10-08（開發中，未發布）

### Fixed
- FundingCarry 借款回執恢復在讀取持久狀態前即要求 context-aware reader，避免先走不可取消的舊讀取介面而繞過啟動恢復期限；新增回歸確認舊介面不會被呼叫。
- FundingCarry 平倉資本釋放核驗不再以數量精度容差吞掉非零持倉/策略庫存；只讀最終核驗失敗保留停止待核與資金預留，但不把乾淨金融賬本永久污染成 UNKNOWN。新增低於精度半步的殘倉測試，並驗證外部恢復為精確零後可重試釋放。
- 成交捕獲先驗證整筆訂單的成交集合及累計數量；SQL 存儲以單一事務原子寫入整筆訂單的成交行，衝突/寫入錯誤會回滾，避免日彙總讀到部分訂單。僅實作舊式單行 writer 的兼容路徑仍不承諾批次原子性。

## [3.111.0-rc1099] - 2026-10-08（开发中，未发布）

### Fixed
- 交易核心 race gate 复现 Spot 重启后第二代流在 10ms 测试期限内偶发未退出；测试先验证旧代超时仍保持封锁，再为已确认可重启的第二代使用独立 1s 等待预算，避免将并发调度延迟误判为生产 worker 泄漏；生产默认关闭期限与行为不变。

## [3.111.0-rc1098] - 2026-10-08（开发中，未发布）

### Changed
- Binance Spot order-stream restart race fixture 现在等待第二代连接实际进入离线 serve fixture 后再停止，消除并行包负载下 10ms stop deadline 对调度时序的偶发依赖；不改变生产超时或确认语义。

## [3.111.0-rc1097] - 2026-10-08（开发中，未发布）

### Fixed
- FundingPerpSpread recovery-proof 测试改为以当前 runtime-state schema 常量断言有效版本，并拒绝未来版本，避免 schema 7 被陈旧测试错误报告为可接受缺陷。

## [3.111.0-rc1096] - 2026-10-08（开发中，未发布）

### Changed
- 为 FundingPerpSpread 完整 runtime constructor 增加可注入离线交易所工厂，并用真实 SQLite runtime-state/capital storage 与离线交易所验证 generation-fenced adapter 在策略启动前完成绑定；测试没有连接真实交易所账户。

## [3.111.0-rc1095] - 2026-10-08（开发中，未发布）

### Fixed
- FundingPerpSpread 启动取得双腿 Redis 运行租约后，原子 claim 对应 SQL owner generation，并以 generation-fenced runtime-state adapter 执行 Save/CAS；若 claim 后租约已丢失则在策略启动前失败关闭。此 fencing 不使 Redis lease 与交易所 RPC 原子化。

## [3.111.0-rc1094] - 2026-10-08（开发中，未发布）

### Fixed
- FundingCarry 的 `prepared` intent 恢复新增真实 runtime constructor 回归，走生产 generation-fenced state adapter 与 CAS；只清理可证明尚未进入外部写 RPC 的意图，保留旧 schema/dispatching UNKNOWN 且不发金融写请求。
- 停止交易 API 现在把 `market_type` 传到精确运行时路由；未提供时仅在运行实例或配置唯一匹配时推断，遇到同币多市场歧义以 400 要求明确指定，并只更新实际停止市场的状态。

## [3.111.0-rc1093] - 2026-10-08（开发中，未发布）

### Fixed
- FundingPerpSpread 双腿开仓现对每笔物理订单在耐久意图后重验运行所有权与资金准入，避免第一腿成交后租约丢失仍发送第二腿；意图增加 prepared/dispatching 阶段，重启只对可证明未发送的 prepared 请求核验仓位并清理，同时对已成交单腿安排受管应急平仓。旧 schema 意图仍按可能已发送处理。跨系统 lease 与交易所 RPC 仍无原子 fencing；未发布、未访问真实账户。

## [3.111.0-rc1092] - 2026-10-08（开发中，未发布）

### Fixed
- FundingPerpSpread 专用运行时此前绕过通用 Bot 风控配置注入，双腿开仓也未执行最大名义金额/数量限制。现在启动时应用 Bot 风控并受已核验资金上限约束；开仓前按双腿总敞口执行名义金额及合计数量限制，并将成对仓位按一个策略层处理，支持运行中热更新。策略下单夹具覆盖限制与热更新并通过定向测试；未发布、未访问真实账户，其他生产账户核账与盈利仍未验收。

## [3.111.0-rc1091] - 2026-10-08（开发中，未发布）

### Fixed
- FundingCarry 启动恢复任一核账步骤失败时，持久记录本次启动未完成；未启动实例的停止/平账证明不得再因空内存快照误报完成，控制面同时暴露待核状态。借款回执查询失败生产恢复回归先在旧实现复现“停止误报成功”，修复后定向 race 三轮、策略全包及构造器恢复/停止测试通过。本次 rc1091 实现源码快照通过十包 `--require-mysql` race 门禁：2241 pass、0 fail/skip，19 个必需 MySQL 父案例和 62 条父/子证据全通过，源码 SHA-256 测试前后一致；`go vet . ./strategy` 与版本/diff 检查通过。隔离 MySQL 临时容器已清理。未发布、未访问真实账户；生产核账及盈利仍未验收。

## [3.111.0-rc1090] - 2026-10-08（开发中，未发布）

### Fixed
- 对齐 FundingCarry schema 8 与构造器恢复/停止集成测试断言，避免旧 schema 7 检查将真实持久化状态误判为缺失。隔离 MySQL 8.0.36（数据目录为临时 tmpfs）下整仓回归 3198 pass、6 skip、0 fail；十包强制 MySQL race 门禁 2240 pass，19 个必需 MySQL 父案例及 62 条父/子证据通过，两份门禁报告绑定相同源码 SHA-256。6 项跳过仅为主动关闭的外网/交易所测试；临时数据库容器已删除。未验证真实账户、生产发布或盈利。

## [3.111.0-rc1089] - 2026-10-08（开发中，未发布）

### Fixed
- FundingCarry 将金融写操作意图区分为 `prepared` 与 `dispatching`：仅在精确读回、owner-generation CAS 证明交易所写 RPC 尚未进入时恢复 S0；提交结果未知、读回冲突或 owner 丢失仍保持封锁。启动恢复可清理已持久化的 prepared 覆盖 CID，并保留 DirectionNone 下显式归属的现货；反向平仓先持久化 CID 再标记 dispatching，独立停止现货平仓不得复用其他在途意图。未验证 MySQL wire、真实账户、发布或盈利。

## [3.111.0-rc1088] - 2026-10-08（開發中，未發布）

### Fixed
- 修复 FundingCarry 提交后调用方取消的状态闭环：只有存储层明确确认提交时，才用独立限时读回和 owner-generation CAS 撤销尚未提交交易 RPC 的意图；无法证明回滚时保持本地封锁且不覆盖冲突快照。补充真实 SQLite Set/CAS 成功提交后取消测试及策略转账/收益提取冲突路径测试。未验证真实账户、发布或盈利。

## [3.111.0-rc1087] - 2026-10-08（開發中，未發布）

### Fixed
- FundingCarry fenced runtime Save/CAS 遇到 COMMIT 回执不确定时，不再盲目重放；同一事务持久化唯一回执，经独立连接池按单条一致性快照核对全部 owner scope 与精确目标状态。隔离 MySQL 首轮验证暴露多语句迁移启动失败，已拆分 generation/receipt 迁移；修正 wire fixture 对 `COM_STMT_PREPARE` 的识别。MySQL 8.0.36 `-race` 九条生产 adapter Save/CAS 故障子路径及 MySQL/SQLite up/down migration 定向验证通过；最终十包 `--require-mysql` race 门禁 2232 pass、0 skip/fail，19 个必需 MySQL 父案例及 61 条父/子证据全 PASS，报告记录的源码快照 SHA-256 测试前后相同。调用方在已确认提交但取消时的内存/耐久状态重同步仍未闭环。

## [3.111.0-rc1086] - 2026-10-08（開發中，未發布）

### Fixed
- 強化 FundingCarry MySQL generation fencing 測試：核對多 scope 的 generation/token、後續 claim 部分失敗時 InnoDB 全量回滾，以及新 owner Save/CAS 寫入後的實際讀回。最終 rc1086 完整交易核心 `--require-mysql` race 門禁通過：2230 pass、0 skip/fail，18 项必需 MySQL 案例及 51 条父/子路径证据全 PASS、无缺包/缺用例/解析错误；测试前后源码指纹一致。报告及 SHA-256 见盈利准备度整改记录；仍未验证真实账户、发布或实盘盈利。

## [3.111.0-rc1085] - 2026-10-08（開發中，未發布）

### Fixed
- 將 FundingCarry runtime owner-generation 的 MySQL stale-owner fencing 用例納入強制 MySQL race 證據清單，並補充門禁契約測試。隔离 MySQL 8.0.36 上 `go test -race ./storage -run '^TestMySQLFundingCarryRuntimeGenerationFencesOldOwner$' -count=1` 通过；完整交易核心 race 门禁 2230 pass、0 skip/fail、18 项必需 MySQL 证据齐全，源码指纹测试前后稳定（baseline `5c048825`、工作树 SHA-256 `560f2b4c2e28fa97c413c42d7e2b7d59a6131bb5f3ce91f5fc36a05df2153af4`）。本地证据仅为 dirty 工作树与隔离容器，不等同于干净提交 CI、发布或实盘验收。
- 以完整 FundingCarry constructor/SQLite storage 路徑覆蓋 recovery checkpoint 的 current/stale/write-error 與 close verification 接管前 stale-generation；失败时断言保留未核实风险、三市场资本预留且不重放金融请求。rc1085 初版门禁与 rc1086 补强后的最终完整交易核心门禁均通过；rc1086 的 MySQL 读回/多 scope 回滚和最终报告证据见其对应条目。

## [3.111.0-rc1084] - 2026-10-08（開發中，未發布）

### Fixed
- FundingCarry runtime-state Save/CAS 接入持久 owner-generation fencing：完整 ownership scope 集合须整体 claim，claim 后旧 generation 的持久写入被拒绝；不覆盖 Redis 租约与交易所 RPC 的原子性边界。验收仍进行中，未发布、未实盘或盈利验收。

## [3.111.0-rc1083] - 2026-10-07（開發中，未發布）

### Fixed
- FundingCarry 統一 runtime state 持久化邊界核驗本地 runtime ownership；失租後拒絕舊實例覆寫 durable recovery checkpoint，買賣庫存提交亦回錯並停止後續操作。

## [3.111.0-rc1082] - 2026-10-07（開發中，未發布）

### Fixed
- FundingCarry 收到合約開倉 ACK 時若本地已確認執行租約失效，拒絕舊實例提交成交狀態並保留持久化中的待恢復意圖；此防護不構成跨系統原子 fencing。

## [3.111.0-rc1081] - 2026-10-07（開發中，未發布）

### Fixed
- 盈利准备度交易核心 race 门禁现在复用统一源码指纹，报告记录测试前后 SHA-256、后端/前端版本，并在测试中源码变化或版本不一致时失败；避免 CI/CD 与本地报告把 dirty HEAD 误当作被验证的确切工作树。新增源码漂移失败契约测试。

## [3.111.0-rc1080] - 2026-10-07（開發中，未發布）

### Fixed
- 將交易核心 race 門禁的單包逾時從 180 秒提高到 360 秒；rc1079 強制 MySQL 驗證顯示根包在新增停止恢復故障注入案例尚未跑完時到達原逾時上限，導致必需 MySQL 證據缺失。此變更只放寬測試執行窗口，不代表測試通過或擴大驗收結論。

## [3.111.0-rc1079] - 2026-10-07（開發中，未發布）

### Fixed
- 盈利准备度验证报告脱敏 Go 测试输出与 stderr，并将 JSON 解析错误纳入失败条件，避免凭据进入报告或不完整输出被当作有效证据。

## [3.111.0-rc1078] - 2026-10-07（開發中，未發布）

### Changed
- 盈利准备度验证报告新增后端/前端版本一致性门禁、未提交源码快照 SHA-256 与脏工作树标记，并在测试前后复核快照稳定性；避免把未提交源码测试误认作基线提交的验证证据。契约测试 9 项/65 断言通过；RC1078 全仓 `go test ./... -count=1` 为 3156 pass、23 skip、0 fail，跳过项含 MySQL 与 live-network 集成，不能据此宣称这些路径已验收。

## [3.111.0-rc1077] - 2026-10-07（開發中，未發布）

### Fixed
- 同步租约续验失败现在立即复用原 ownership-loss 通知，持久化封锁/风险状态与后台续租失败语义一致，且通知仅触发一次；避免开仓前检查拦住订单、却未向运行时报告租约丢失。

## [3.111.0-rc1076] - 2026-10-07（開發中，未發布）

### Fixed
- 资金策略开仓 admission 在每次物理 RPC 前同步续验 futures/spot/margin runtime ownership lease，租约已失效或钱包证据检查失败时不进入下一次重试；资本释放前也同步续验。该检查缩短陈旧租约发现窗口，但不构成交易所侧原子 fencing，也不能撤回已发送 RPC；未访问真实账户、未发布或验收盈利。

## [3.111.0-rc1075] - 2026-10-07（開發中，未發布）

### Fixed
- 将 Binance futures/spot REST-only 停止核账适配器通过受限 `IExchange` wrapper 接入 FundingCarry 重启恢复；wrapper 保留底层写操作拒绝保护。停机回调进行中重复启动保持幂等，停机状态持久化待处理则明确报错；测试使用隔离 journal 路径。尚需验证恢复回调全路径、失败时 journal/资本/租约保持不变及跨进程原子 fencing；未进行真实账户访问、发布或盈利验收。

## [3.111.0-rc1074] - 2026-10-07（開發中，未發布）

### Fixed
- 新增 Binance futures/spot/spot-margin 專用停止核帳證據 adapter：僅以 REST 讀取精確交易對 metadata，不初始化 WebSocket；停止核帳模式拒絕下單、撤單、內部轉帳及借還款，且不暴露 margin mutation client。僅有本地 HTTP fixture 定向 race 證據；BotManager durable stop 恢復尚未接線，不代表真實帳戶核帳、完整金融恢復或盈利驗收。

## [3.111.0-rc1073] - 2026-10-07（開發中，未發布）

### Fixed
- 補上 FundingCarry 停止末階段 CAS 已清除標記、但資本/租約釋放與停止日誌退役前進程重啟的只讀核驗入口；新進程只接受完全乾淨且帳戶作用域匹配的耐久狀態，再重新核對即時負債、持倉及掛單並持續檢查當前 runtime ownership。未解決標記仍拒絕；不啟動生產者、不執行資金操作、不釋放 claim/租約或退役 journal。策略層定向 race 通過；BotManager 恢復接線、跨進程原子 fencing 仍未完成。

## [3.111.0-rc1072] - 2026-10-07（開發中，未發布）

### Fixed
- 新增 FundingCarry 從持久化的明確「僅待最終只讀核驗」checkpoint 重建 stopped verifier 的能力；恢復前要求可取消帳本讀取、精確交易所/市場與帳戶作用域、未決狀態標記、權威保證金證據源及必需的當前 runtime ownership guard，並在交易所證據和 CAS 邊界複核 guard。複用既有持倉/負債/掛單/來源 CAS 核驗；不啟動策略生產者、不重播借貸/成交、不直接釋放資本或租約。管理器級 journal/租約/資本釋放接線及原子跨進程 fencing 仍未完成；不代表完整金融恢復或盈利驗收。

## [3.111.0-rc1071] - 2026-10-07（開發中，未發布）

### Fixed
- 修復批量 StopAll 將已耐久化的停止意圖誤標為「停止持久化待完成」直到整個回調返回，致使單純提交排空等待失敗被錯誤呈報為持久化故障。現在以獨立生命週期進行中狀態覆蓋回調期間，只有回調成功後的 journal 完成寫入才標記為持久化待完成；針對性回歸測試涵蓋停機、重試與禁止熱更新。未提交或發布，不代表完整金融重啟恢復或盈利驗收。

## [3.111.0-rc1070] - 2026-10-07（開發中，未發布）

### Fixed
- 修復停止 journal 原子發布後目錄同步失敗造成 runtime 遺失 operation 身份、後續重試永久衝突的風險。operation/path 現在先綁定 runtime；重試只重同步或在原路徑補發同一 operation，不覆蓋其他 operation。十項根包生命周期/故障注入 race 用例三輪及根 vet 通過；未提交或發布，不代表金融恢復或盈利驗收。

## [3.111.0-rc1069] - 2026-10-07（開發中，未發布）

### Fixed
- 修復批量 StopAll 未先持久化停機意圖的崩潰窗口：回調前落盤；未完成時重啟封鎖；已驗證完成時安全退役並保留原啟用狀態。九項根包生命週期/子程序 race 用例三輪通過，根 vet 與 diff 檢查通過；不代表完整金融恢復或盈利驗收，未提交或發布。

## [3.111.0-rc1068] - 2026-10-07（開發中，未發布）

### Fixed
- 停止回調前將最小資金預留代際證據寫入 0700 目錄/0600 文件的停止日誌，重建後保留原 token 與歸屬，供後續核帳識別舊代；不自動釋放、不暴露於 API，也不代表金融恢復或盈利驗收。五項針對性根包 race 用例三輪通過，未提交或發布。

## [3.111.0-rc1067] - 2026-10-04（開發中，未發布）

### Fixed
- 修復Bot重建後無內存運行時的列表/詳情隱藏持久停止待核帳：存在未退役日志或讀取錯誤時返回stop_pending且非running，保留原有准入封鎖，不清日志、不重播金融或洩漏路徑；完成持久化並退役後正常回復。實際列表/詳情四狀態、進程驟停重建與租約待核控制面四父例三輪race及根vet通過；不代表完整金融重啟恢復或盈利驗收，未提交或發布。

## [3.111.0-rc1066] - 2026-10-04（開發中，未發布）

### Fixed
- 補SQLite新進程提交替代預留後驟停的持久化回歸：重新開庫後舊代三腿釋放必須整筆回滾，保留新代token、金額及歸屬元資料，當前代仍可釋放。第一/最後腿對照三輪race、完整storage包三輪552PASS/27外部SKIP、vet及diff檢查通過；僅補證據，不宣稱修復生產語義或完整FundingCarry崩潰恢復、MySQL、分散式fencing或盈利驗收，未提交或發布。

## [3.111.0-rc1065] - 2026-10-04（開發中，未發布）

### Fixed
- 補本機隔離MySQL真實驅動COMMIT連線中斷的完整非零倉位構造器驗證：對照發送COMMIT前中斷與已收到伺服器OK但不傳給驅動，獨立SQL讀回資本結果並保留故障來源/歸屬及只讀恢復，不重播金融；代理僅空憑據回環合成schema，無封包日誌。四停止路徑三輪race、原marker/歸屬六模式三輪、完整十包2198PASS/17項必需MySQL及50條父子終態、vet與門禁契約通過；生產金融語義不變，不代表未知遠端結果、崩潰/跨進程fencing、同提交發布或真實盈利驗收，未提交或發布。

## [3.111.0-rc1064] - 2026-10-04（開發中，未發布）

### Fixed
- 修正資本SQL釋放結果未核實時錯稱預留仍存在，錯誤及原故障標記只承諾釋放未核實/未主動釋放運行歸屬，不猜測資本存在或租約仍有效；補提交前錯誤/取消及提交後回執丟失/取消對照、禁啟用/重啟/熱套用及真實狀態adapter停止待核驗證據。SQLite/MySQL八路徑三輪race、完整十包2197PASS/16項必需MySQL與45條父子終態、vet及門禁契約通過；不代表未知SQL結果、跨進程fencing或盈利驗收，未提交或發布。

## [3.111.0-rc1063] - 2026-10-04（開發中，未發布）

### Fixed
- 補非零反向倉位完整構造器的資本SQL提交後回執丟失/子請求取消證據，要求已刪除資本但歸屬仍保留、新故障來源精確保護、再次查詢故障不得改帳本，重新核帳後冪等釋放而不重播金融。私有釋放依賴邊界不改生產預設金融語義；六父例三輪診斷、完整十包2197PASS/16项必需MySQL與41條父子終態、vet及門禁契約通過，首輪組合失敗保留。非真實網路斷連、未知提交結果、跨進程fencing或盈利驗收，未提交或發布。

## [3.111.0-rc1062] - 2026-10-04（開發中，未發布）

### Fixed
- 修復CPU容量占比歸一化壓低既有watchdog告警：同一次讀取保留進程單核100%的原用量，固定/增量閾值與通知採用一致單位，API展示仍是容量占比；不同來源樣本不混算增量，不反推歷史資料。記憶體超限不再誤發CPU超限通知。針對性三輪race、完整十包2180PASS/15MySQL SKIP、vet及驗證器契約通過；陳舊快取/歷史口徑與資本及盈利準備度仍未閉合，未提交或發布。

## [3.111.0-rc1061] - 2026-10-04（開發中，未發布）

### Fixed
- 監控採集無可用證據時不再生成當前時間的正常零值，空歷史回退傳播錯誤；實際當前指標HTTP接口對缺提供者、失敗或空結果返回503及固定錯誤碼，不洩漏原始診斷。真實零值仍有效；三輪針對性race、完整十包2174PASS/15MySQL SKIP、vet及驗證器契約通過。舊快取新鮮度、CPU告警口徑兼容及資本/盈利準備度仍待閉合，未提交或發布。


## [3.111.0-rc1060] - 2026-10-04（開發中，未發布）

### Fixed
- CPU新採樣統一為進程生命週期平均用量佔系統邏輯CPU總容量百分比，按核數換算而非鉗位，保留零值且讀取失敗不改用整機來源；歷史混合口徑數據不重寫，非即時CPU或容器quota使用率。開發驗證中，資本恢復及盈利準備度仍未全部閉合。
## [3.111.0-rc1059] - 2026-10-04（開發中，未發布）

### Fixed
- 補停止核驗的持倉查詢取消分類，取消不成為空倉證據、已停止只讀核驗不污染乾淨帳本，普通同步仍嚴格封鎖；策略三輪及完整構造器真實StopAll核驗超時三輪race、vet與門禁契約通過。完整十包因Web CPU指標101.370776越過測試0–100範圍而失敗，診斷已留存，不作整體門禁、實庫或盈利驗收。

## [3.111.0-rc1058] - 2026-10-04（開發中，未發布）

### Fixed
- 補FundingCarry金融停止完成後獨立資本核驗查詢失敗的受管重試，要求原故障指標及當前所有權，重新核帳且不重播金融或成功清理步驟；專用停止核驗不因純讀取錯誤改寫乾淨帳本，普通同步、既有UNKNOWN及不匹配持倉仍拒絕。構造器與策略三輪race、完整十包2169PASS/15MySQL SKIP、vet及門禁契約通過；SQL提交應答丟失、完整持倉/實庫及取消恢復仍待補證，實盤盈利未驗收。

## [3.111.0-rc1057] - 2026-10-04（開發中，未發布）

### Fixed
- 修補交易race驗證器失敗診斷證據遺失，JSON/Markdown保留脫敏父子斷言、package panic、stderr與解析故障，防反引號破壞證據圍欄；不改動原通過條件或放寬實庫門禁。真實Go故意失敗夾具及寫入契約18項308斷言、完整十包2166PASS/15MySQL SKIP、根vet及超時契約通過；舊失敗原因未找回，不作實庫、發布或盈利驗收。

## [3.111.0-rc1056] - 2026-10-04（開發中，未發布）

### Fixed
- 補普通金融UNKNOWN停止失敗的控制面待核帳狀態，拒絕啟用、重啟與熱套用，API不得冒充仍運行；保留原故障、金融來源及資本/租約，不將狀態標記當恢復授權。實際構造器控制面三輪race、原樣第二輪完整十包2166PASS/15MySQL SKIP、vet及門禁契約通過；首輪Web指標測試失敗報告保留且原因未定位，不作實庫、實盤盈利或發布驗收。

## [3.111.0-rc1055] - 2026-10-04（開發中，未發布）

### Fixed
- 補FundingCarry外層失敗訂單流清理的同實例重試，金融停止仍一次，成功清理腿不重播，保留資本及所有權直至清理與獨立核帳完成；原失敗指標、混合金融故障和所有權檢查不放寬。針對性三輪race、完整十包2181PASS/15項必需MySQL及36條父子終態、全倉3139PASS/6外部SKIP、vet與門禁契約通過；普通金融UNKNOWN控制面狀態及資本核驗失敗恢復仍開放，不作實盤盈利或發布驗收。

## [3.111.0-rc1054] - 2026-10-04（開發中，未發布）

### Fixed
- 修復Binance合約/現貨訂單流停止超時虛假成功：等待SDK連線讀取/回調與保活確認退出，超時保留原實例並拒絕重啟，公開適配器傳播錯誤；啟動中的REST可取消並等待，停止不持鎖等待或重複關閉通道。十四生命週期場景三輪race、完整十包2176pass/13項MySQL及Go全倉3134pass/6外部skip、vet通過；外層非金融清理重試與同提交發布等仍開放，不作實盤或盈利證明。

### Security
- 移除現貨訂單流debug日誌的原始listenKey，不輸出憑據。

## [3.111.0-rc1053] - 2026-10-04（開發中，未發布）

### Fixed
- 補完整構造器/實際停止的SQL條件寫入已提交後應答丟失與SQL子請求取消回歸，要求乾淨耐久快照但原停止證據、資本與三腿租約保留，再由只讀重試釋放且不重播金融操作；隔離MySQL診斷時鐘凍結覆蓋相同快照無變化寫入。SQLite/MySQL三輪race、完整十包2174pass/13項MySQL及必需子路径、vet/門禁契約通過；非金融清理恢復、同提交發布等仍開放，不作實盤或盈利驗收。

## [3.111.0-rc1052] - 2026-10-04（開發中，未發布）

### Fixed
- 修復MySQL相同快照/診斷時間未變時RowsAffected=0被誤認來源衝突：僅相同目標且零行時再按Bot/策略/schema/字節payload精確比較，普通寫入不放寬、不重放金融動作。獨立合成schema時鐘冻结紅測復現，修復後三輪race、完整十包門禁2172pass及12項MySQL、vet通過；完整CAS應答丟失到資本釋放串聯仍待補證，不作實盤或盈利驗收。

## [3.111.0-rc1051] - 2026-10-04（開發中，未發布）

### Fixed
- 完整構造器末階段故障恢復串聯回歸擴展至隔離MySQL，復用SQLite全部帳本/資本/租約/停止日誌斷言；發布門禁必須取得新增父例與StopBot/StopAll兩子例準確通過，缺失/skip/重複/錯包不得視作驗收，JSON/Markdown保留父子終態。共用三輪race與最終完整十包門禁2172pass、12項MySQL及必需子例通過；CAS提交後應答丟失等實庫恢復仍待補證，非實盤盈利或同提交發布證明。

## [3.111.0-rc1050] - 2026-10-04（開發中，未發布）

### Fixed
- 補完整構造器已歸屬反向倉位的末階段故障—StopBot/StopAll只讀重試—SQLite資本/三腿租約釋放同路徑回歸，核驗持久化金融來源及共享執行結清、停止日誌清理，訂單/還款/流清理不重播。最終擴大三輪race、Go1.25.4全倉3118pass/17skip與vet通過；交易所與租約為離線夾具，非MySQL/跨進程fencing、實盤盈利或同提交發布驗收。

## [3.111.0-rc1049] - 2026-10-04（開發中，未發布）

### Fixed
- 外層FundingCarry停止快取接入明確末階段只讀重試，金融停止與流清理仍只執行一次；核驗前後檢查當前所有權，僅CAS清理本次錯誤指標，不清理後來的其他故障。StopBot/StopAll保留核驗待辦，禁止啟用/重複啟動/熱更新。
- 停止流清理錯誤納入合併結果，混合故障不得當作單純核驗待辦；只讀成功後仍獨立驗證資本並釋放租約。錯誤指標九模式、實際StopBot/StopAll邊界與完整構造器清理拒絕、擴大三輪race及Go1.25.4全倉3117pass/17skip與vet通過；完整構造器正向金融故障—只讀恢復—SQL資本釋放串聯仍待補證，不作實盤或盈利驗收。

## [3.111.0-rc1048] - 2026-10-04（開發中，未發布）

### Fixed
- 策略停止錯誤新增私有「僅待最終只讀核驗」候選類型，須明確marker與完整本地歸屬/借款/成交帳本，保留原錯誤；混合準備、所有權或其他策略失敗不得因errors.As匹配而誤清。實際停止、十種錯誤樹、十七種缺失證據及擴大三輪race、Go1.25.4全倉3114pass/17skip與vet通過；僅分類，不替代完整核驗、外層重試接線或資本釋放。

## [3.111.0-rc1047] - 2026-10-04（開發中，未發布）

### Fixed
- 新增已停止策略的明確只讀末階段核驗接口，完整當前證據及來源CAS成功後才導入確切已提交狀態並完成策略停止，不重啟生產者、不重播金融請求或釋放資本/租約；外層停止快取接線仍待後續。
- 若前次CAS已提交後才取消，僅原停止实例保留的借款/marker來源可重新核驗乾淨快照；泛化UNKNOWN及活躍生產者拒絕。十八模式、擴大三輪race、Go1.25.4全倉3111pass/17skip及vet通過；外層生產接線未完成，不作實盤/盈利验收。

## [3.111.0-rc1046] - 2026-10-04（開發中，未發布）

### Fixed
- 完整反向平倉在金融階段已核清後持久化「僅待最終核驗」標記，避免只讀末次核驗故障只能永久懸置；重啟需完整帳本、零剩餘資產、即時零負債/期貨、帳戶無掛單、無未決共享執行及來源CAS核驗，才條件清理，不重發金融請求。
- 普通UNKNOWN、舊快照無明確標記、未決/不完整金融證據不自動解除；新標記保持原schema7未決flags，舊讀者仍拒絕交易。停止—重啟17模式、三類保存故障、擴大三輪race及Go1.25.4全倉通過；17項MySQL/外部交易所跳過不作驗收，進程內停止重試/完整發布與盈利仍未閉環。

## [3.111.0-rc1045] - 2026-10-04（開發中，未發布）

### Fixed
- 反向FundingCarry保護性平倉前與還款後核驗接入獨立保證金本金/利息接口，避免空倉視圖因帳戶持幣拒絕而阻斷已歸屬債務處置；接口失敗不回退掩蓋，舊接口仍嚴格核驗。
### Changed
- 新增實際closeReverse的有效平倉、外部/微額本金、壞金額、查詢失敗、取消/所有權丟失與還款後微額殘債回歸；不採納帳戶餘額，成交净量、還款來源與剩餘資產約束保留。十四模式平倉及十二模式舊接口、擴大三輪race與Go1.25.4全倉通過；MySQL/外部交易所跳過不作驗收。

## [3.111.0-rc1044] - 2026-10-04（開發中，未發布）

### Changed
- FundingCarry借款與還款收據完整構造器回歸接入生產MySQL存儲初始化與適配器，每例獨立臨時庫，保留正確/錯誤身份/來源變更、三腿資本與租約、零金融RPC及流清理斷言；實庫六模式與同組三輪race通過，不作經濟處置或盈利驗收。
- CI/CD共用race門禁新增恢復CAS及完整構造器MySQL必需證據，核對三個命名子用例各一次通過，拒絕父例PASS掩蓋skip、缺失、錯誤包或重複證據；完整十包執行入口不縮減。

## [3.111.0-rc1043] - 2026-10-04（開發中，未發布）

### Fixed
- 審查腳本全倉模式採用Go常規10分鐘測試預算，避免恢復測試超過原120秒時被假判超時；原始審查模式仍保留120秒，完整案例與失敗傳播不變。
### Changed
- 新增兩個全倉入口、原始審查、失敗/非零退出/skip及缺失證據的Ruby契約測試，接入CI/CD必需檢查；不將預算修正宣稱為測試提速或盈利驗收。

## [3.111.0-rc1042] - 2026-10-04（開發中，未發布）

### Changed
- 補上真實隔離MySQL8.0.36恢復檢查點條件更新測試：共用SQLite身份/schema/payload/取消回歸，驗證大小寫不敏感欄位下的字節精確拒絕及八個並行舊寫者僅一個成功。
- 僅測試與版本/驗證記錄變更，不修改生產金融語義；隔離MySQL集成通過不代表真實帳戶/跨進程fencing或盈利验收。

## [3.111.0-rc1041] - 2026-10-04（開發中，未發布）

### Fixed
- FundingCarry資本釋放前核清證明要求可取消耐久讀取，讀後拒絕取消，最終持鎖複核上下文及運行所有權，不把失效證據當核清。
### Changed
- 新增等待取消/返回資料時取消/讀後租約丟失/舊接口拒絕回歸；局部升級核清與鎖序夾具能力，不擴張通用legacy store或放寬生產證明。
- 補充目前未提交工作區的前端類型/304測試、產物來源與編譯嵌入字節、完整Web及macOS arm64主程式構建證據；未執行程式，不作同一乾淨提交發布或盈利驗收。
- 補充Go1.26.3全倉、原始審查11項及CI Go1.25.4六個關鍵包完整回歸；明確記錄8項MySQL集成用例跳過與審查腳本全倉120s假超時風險，非Linux/實庫/發布验收。

## [3.111.0-rc1040] - 2026-10-04（開發中，未發布）

### Fixed
- FundingCarry負債核帳不再套用下單數量精度；反向本金與策略帳本按金融金額一致性核驗，無倉/正向不得忽略任何正本金或利息，舊空倉視圖的本金利息分解也按金融精度核驗。
### Changed
- 新增獨立reader/舊接口的小額外部本金、缺失本金、純利息與正向微額負債回歸及實際Start拒絕；有效利息和二進位舍入仍可核驗，不重寫策略本金或觸發金融RPC。

## [3.111.0-rc1039] - 2026-10-04（開發中，未發布）

### Fixed
- FundingCarry持倉核帳優先讀取獨立保證金本金/利息，不再因買回資產令空倉視圖拒絕而無法核驗負債；無能力時保留既有嚴格持倉證據路徑。
- 負債讀取後核驗取消及有限非負金額，既有UNKNOWN仍封鎖，不採納帳戶餘額或重寫策略本金。
### Changed
- 新增有效負債、外部本金、負數/NaN/溢位、查詢失敗、取消及既有未知狀態回歸；本次不提供資產歸屬或處置完成證明。

## [3.111.0-rc1038] - 2026-10-04（開發中，未發布）

### Fixed
- 普通FundingCarry啟動恢復向最終檢查點讀取傳遞啟動上下文，讀取返回後及持鎖導入前再次核驗取消，不在取消後採納所有權/金融狀態。
### Changed
- 新增實際Start的最終讀取等待取消及返回資料同時取消回歸；保留直接無上下文恢復的既有契約，舊讀取接口等待仍非有界保證。

## [3.111.0-rc1037] - 2026-10-04（開發中，未發布）

### Fixed
- 剩餘資產歷史核算恢復的探測/錢包內重讀接入啟動與操作上下文，已識別補幣帳本但缺可取消讀取時拒絕恢復；取消不發布managed reconciliation或採納舊資產證據。
### Changed
- 新增實際Start两階段取消回歸，保留原檢查點並釋放鎖/操作槽；局部升級剩餘資產恢復夾具，保留錢包內來源變更與歸屬驗證語義。

## [3.111.0-rc1036] - 2026-10-04（開發中，未發布）

### Fixed
- 補幣CID與成交費用恢復的探測/錢包內重讀使用啟動及操作上下文，已識別pending請求或未核驗成交但缺可取消能力時拒絕恢復，不退回後台讀取。
### Changed
- 增加實際Start四階段取消回歸，要求原請求/ACK不變、零交易所查詢及金融RPC、策略鎖與操作槽釋放；局部升級恢復測試夾具，不改通用legacy接口前提。

## [3.111.0-rc1035] - 2026-10-04（開發中，未發布）

### Changed
- 補上完整構造器/實際SQLite補幣CID恢復正例、錯誤CID及查詢期間新請求回歸；核驗原子ACK保存的身份/數量、資本與所有權保留、零金融RPC及流清理，不修改生产金融語義。

## [3.111.0-rc1034] - 2026-10-04（開發中，未發布）

### Fixed
- 補幣CID查單恢復的ACK檢查點也使用原子條件更新，拒絕查詢期間變更的原请求，不把舊ACK覆寫為最新證據；不重買、不還款。
### Changed
- 增加實際Start中CID查詢期間耐久請求變更回歸；普通即時金融ACK無恢復來源時保持原保存契約，讀取等待及未知訂單經濟恢復仍待核驗。

## [3.111.0-rc1033] - 2026-10-04（開發中，未發布）

### Fixed
- 補幣成交恢復的全成/終態部分成交費用與淨量檢查點接入來源schema/payload原子條件更新，拒絕查询期間的新證據覆寫；衝突不發布managed reconciliation、不還款或重買。
### Changed
- 復用金融恢復條件更新鏈，普通即時成交保存保持舊契約；增加全成與取消部分成交的實際Start覆寫紅測及回歸，其他補幣ACK恢復與讀取等待仍待核驗。

## [3.111.0-rc1032] - 2026-10-04（開發中，未發布）

### Fixed
- 啟動還款恢復的初次探測與錢包內檢查點重讀使用調用者/操作上下文，識別pending還款後缺可取消能力時拒絕恢復，不退回後台讀取。
### Changed
- 新增實際Start兩個還款讀取階段的取消回歸，要求原ACK不變、零收據查詢/還款RPC、策略鎖與操作槽釋放；舊接口初次探測及其他恢復讀取不屬本次保證範圍。

## [3.111.0-rc1031] - 2026-10-04（開發中，未發布）

### Changed
- 增加完整構造器/實際SQLite還款收據回歸，驗證本金歸還及意圖清理的CAS生產接線，錯誤ID或查詢期間更新保留原/新payload、三腿資本與所有權，不放開交易或重發金融RPC；不改生产金融語義。

## [3.111.0-rc1030] - 2026-10-04（開發中，未發布）

### Fixed
- 啟動還款恢復將本金歸還及意圖清理兩次保存接入原子條件更新，每次成功寫入成為下一次來源，拒絕交易所查詢期間更新的檢查點；不重發還款，也不放開交易。
### Changed
- 增加實際Start的還款身份並發更新回歸；普通即時還款保持原保存契約，其他金融恢復寫入及等待邊界仍待檢查。

## [3.111.0-rc1029] - 2026-10-04（開發中，未發布）

### Fixed
- 借款ACK恢復使用調用者/錢包操作上下文讀取檢查點，初次探測及鎖內最終讀取不再繞過生產SQL可取消讀取介面；已識別pending借款但缺少可取消讀取能力時拒絕恢復，不退回後台讀取。
### Changed
- 增加三個實際Start讀取階段取消回歸，要求保留原ACK、零金融動作及策略鎖釋放。未識別為pending借款的舊存儲仍保留舊探測契約，其他恢復路徑未涵蓋。

## [3.111.0-rc1028] - 2026-10-04（開發中，未發布）

### Fixed
- 借款收據使用原子條件UPDATE核對來源schema與原始payload，拒絕最後讀取後的並發更新；缺少條件寫入能力不退回無條件覆寫。MySQL來源payload採二進位比較，不受大小寫不敏感collation影響。
### Changed
- 增加SQLite條件寫入的身份/schema/字節差異/取消/過期寫者回歸及策略寫入邊界衝突測試；完整經濟恢復、實際MySQL驗證和同提交發布仍待完成。

## [3.111.0-rc1027] - 2026-10-04（開發中，未發布）

### Fixed
- 借款收據查詢後寫回前重新核對來源schema及原始檢查點，拒絕覆寫查詢期间已更新的恢復證據；重新讀取後再核驗歸屬。此比較不是跨進程原子CAS。
### Changed
- 新增策略內存及完整構造器SQLite的查詢期間檢查點變更回歸；仍不重放借款、不恢復交易，資本保留不代表經濟恢復閉環。

## [3.111.0-rc1026] - 2026-10-04（開發中，未發布）

### Fixed
- 借款收據檢查點保存成功後同步停止策略的本金/方向及UNKNOWN/in-flight；未啟動循環的Stop也檢查待核賬金融狀態，不從cancel=nil誤報成功。不還款或恢復交易。
- 啟動回滾對精確已核驗剩餘帳本結果僅排空生產者並重新驗證，保留既有剩餘資產/部分成交只讀接管能力；一般或混合失敗仍走金融Stop，不將未知借款收據納入豁免。
### Changed
- 補上完整FundingCarry構造器及實際SQLite借款收據回歸：讀回歷史本金/UNKNOWN、三腿資本與運行租約保留，錯誤收據不覆寫，零金融操作且清理資料流。最終組合三輪race、完整根包/策略/風險/訂單/執行包及vet通過，中間失敗保留，完整經濟恢復仍開放。

## [3.111.0-rc1025] - 2026-10-04（開發中，未發布）

### Fixed
- 啟動時按已保存借款ACK及帳戶範圍只讀核驗確切收據，保存實際本金/債務事件但維持UNKNOWN和未完成意圖；不重放借款、還款或訂單，不補造原請求數量/當前負債或資產證據。最終三輪race、完整根包/策略/風險/訂單/執行包及vet通過，完整經濟恢復仍開放。

## [3.111.0-rc1024] - 2026-10-04（開發中，未發布）

### Fixed
- FundingCarry新增負債借款與開倉抵押划轉在意圖保存後、金融RPC前檢查共享開倉gate；已知未發送操作耐久清理意圖，保存/歸屬失敗保持封鎖，不阻止還款與保護性平倉。組合三輪race、完整根包/策略/風險/訂單/執行包及vet通過，非原子fencing或盈利驗收。

## [3.111.0-rc1023] - 2026-10-04（開發中，未發布）

### Changed
- 補強實際重試循環驗證：限速/PostOnly明確拒絕後，第二次嘗試日誌期間健康失效不再開倉；保護性平倉仍重試，模糊回應保持UNKNOWN且重啟不放行。僅新增回歸，不改金融語義；三輪race、完整根包/訂單/執行/風險包及vet通過。

## [3.111.0-rc1022] - 2026-10-04（開發中，未發布）

### Fixed
- 每次實體開倉提交在嘗試日誌寫入後再檢查動態風控，避免准入後慢日誌期間權益失效仍下單；保護性平倉不受此封鎖，結果未知仍不重發。針對性三輪race、完整根包/訂單/執行/風險包及vet通過，非原子RPC fencing或盈利驗收。

## [3.111.0-rc1021] - 2026-10-04（開發中，未發布）

### Fixed
- 動態權益封鎖觸發殘留開倉撤銷時，初始化零值來源map，避免HoldIfBlocked panic；健康恢復仍保留撤銷未核實來源。針對性三輪race、完整根包/執行/訂單/風險包及vet通過，不代表金融恢復或實盤驗收。

## [3.111.0-rc1020] - 2026-10-04（開發中，未發布）

### Fixed
- 開倉准入即時讀取權益觀測有效期，不等待背景輪詢；管理器在普通、FundingCarry、FundingPerpSpread策略啟動前傳入共用唯讀檢查，保留獨立來源暫停及保護性平倉。針對性三輪race、完整根包/風險包/執行控制包及vet通過，不代表在途RPC fencing或盈利驗收。

## [3.111.0-rc1019] - 2026-10-04（開發中，未發布）

### Fixed
- 已知風控暫停先安裝本地來源與Bot開倉gate，再等待持久化ACK，避免慢資料庫期間舊Bot仍開倉。寫入前保留pending持有者，僅寫入成功才清除pending；失敗不解除封鎖，來源獨立恢復規則不變。

## [3.111.0-rc1018] - 2026-10-04（開發中，未發布）

### Fixed
- 啟用日虧損、連續虧損或權益回撤風控時，綁定啟動協調器即同步安裝尚未觀測指標的獨立封鎖，不等待喂數goroutine首輪完成；只有連線類風控時不增加指標門閂。釋放依賴鎖後才套用健康gate，避免遞迴鎖等待。

## [3.111.0-rc1017] - 2026-10-04（開發中，未發布）

### Fixed
- 權益/現金流水未核實的獨立開倉暫停同步至耐久啟動協調器，沒有現存Bot時亦記錄；後續啟動繼承封鎖，不等待下一輪喂數。資料恢復僅解除自己的來源，不清除手動或其他風控持有者，持久化失敗保留封鎖。

## [3.111.0-rc1016] - 2026-10-04（開發中，未發布）

### Changed
- 增加完整FundingCarry乾淨倉位構造器→金融停止→實際核平/SQLite資本釋放→多腿租約重試回歸，拒絕重試重新讀取已交還範圍；不把组件夾具當成完整生產接線證據。針對性race及完整根包通過，非實盤或盈利驗收。

## [3.111.0-rc1015] - 2026-10-04（開發中，未發布）

### Fixed
- FundingCarry核實金融停止及資本釋放後，租約解鎖失敗保留未釋放腿續租並允許受管重試；不重複金融動作、資本釋放或已釋放腿，不採用初始化回滾的停止續租語義。已知歸屬丟失/金融UNKNOWN仍拒絕普通釋放重試。

## [3.111.0-rc1014] - 2026-10-04（開發中，未發布）

### Changed
- 增加完整構造器首次查詢部分成交/原幣費用並寫入隔離SQLite的回歸；從未核實補倉和共享UNKNOWN開始，獨立核驗耐久淨額、債務與歸屬保留，不預置已核實成交。不代表完整經濟恢復或盈利驗收。

### Fixed
- 首次恢復部分成交只在錢包協調清理成功後返回精確只核帳結果；避免成功清理仍包成多因錯誤而被完整構造器拒絕。清理/歸屬失敗仍拒絕接管，不放寬UNKNOWN或交易門禁。

## [3.111.0-rc1013] - 2026-10-04（開發中，未發布）

### Fixed
- 資金費套利共享意圖已完整載入且歸屬核驗通過但經濟結果未解決時，可繼續獨立策略的只核帳恢復檢查，不在策略證據匯入前退出。保留意圖UNKNOWN與開倉封鎖；只有既有嚴格只核帳證明通過才接管運行時，普通交易初始化被不可逆啟動hold拒絕，不清除意圖或釋放資金。

## [3.111.0-rc1012] - 2026-10-04（開發中，未發布）

### Fixed
- 補倉訂單已撤销/过期但部分成交時，重启依精確CID/訂單及逐筆費用恢復耐久淨數量，schema7記錄終態並區分成交證據與全額債務覆蓋。保留债務/UNKNOWN，以只核帳狀態接管，不追加买單或還款；舊schema不採信新部分成交語義，完整恢復仍未閉合。
- 恢復配置證明顯式相容schema6/7；升級不再拒絕合法schema6歷史帳本，schema7未償債務/剩餘資產仍禁止清理恢復配置，缺獨立交易所綁定亦拒絕驗收。

## [3.111.0-rc1011] - 2026-10-04（開發中，未發布）

### Fixed
- 資金費套利借貸補倉以Margin適配器保留的原幣Commission核驗基礎幣扣減，折價證據不得覆蓋原幣費用；折價數量/匯率矛盾時拒絕還款及歷史證據驗收。修正誤將原幣Commission填為折價金額的測試夾具，不自動重寫或採信矛盾歷史帳本。

## [3.111.0-rc1010] - 2026-10-04（開發中，未發布）

### Fixed
- 資金費套利純排空邊界在開始、等待失敗及成功返回時重新核驗已知租約歸屬；等待期間丟失歸屬不再標為單純可重試排空，亦不進入後續撤單金融階段。仍不代表RPC級金融fencing或完整UNKNOWN恢復。

## [3.111.0-rc1009] - 2026-10-04（開發中，未發布）

### Fixed
- 資金費套利在不可重放的撤單/平倉階段之前先封鎖提交、停止生產者並排空操作；純等待失敗可重試，不停止資金續期/觀測工作、不追加金融动作或污染金融UNKNOWN。Bot控制器獨立保留排空待停止狀態，拒絕啟用與熱應用。撤單產生的UNKNOWN及耐久經濟核帳仍未閉合。

## [3.111.0-rc1008] - 2026-10-04（開發中，未發布）

### Fixed
- 資金費套利策略在取得操作鎖後、平倉前發生context取消，不再永久快取為金融停止嘗試；新context可重試該準備階段。UNKNOWN及金融嘗試後錯誤仍保留，未解除外層運行時錯誤快取或完成耐久金融恢復。

## [3.111.0-rc1007] - 2026-10-04（開發中，未發布）

### Fixed
- 金融停機完成但所有權釋放仍待核實時，以獨立atomic待停止狀態保留歸屬，拒絕重複啟動、顯式啟用和熱應用；StopBot/StopAll租約釋放重試仍可完成，不混同主庫持久化待重試階段。
- Bot详情/列表增加stop_pending，不以受管歸屬冒充仍運行；React详情/列表顯示待處理狀態及純停止重試入口，總覽按精確市場查找待處理Bot並導向详情/列表，不追加平倉或猜測多Bot歸屬。文案使用i18n，待處理狀態不混入已停止筛选。

## [3.111.0-rc1006] - 2026-10-04（開發中，未發布）

### Fixed
- 普通运行時將金融停機與所有權租約釋放分階段；金融核實成功後的解鎖失敗可重試釋放，不重放撤單、平倉或賬本變更。明確區分可重試的釋放錯誤與金融UNKNOWN，StopBot/StopAll保留歸屬及開倉封鎖，但不以單純RPC失敗污染已核實金融結果。
- 已管理运行時釋放失敗保留續租，確認釋放後才停止；續期與解鎖共用互斥且等待續期退出時不持該鎖，失敗不再永久快取，失敗亦不回報released=true。初始化回滾保留原有有界清理語義，避免無管理器接管時孤兒續租。金融UNKNOWN恢复、多主機fencing及待釋放狀態的Web可觀測性仍未閉合。

## [3.111.0-rc1005] - 2026-10-04（開發中，未發布）

### Fixed
- 回退Bot狀態文件在共用檔案鎖下讀改寫，不再由不同Bot整檔相互覆蓋或讀到直接覆寫的半截JSON；保留其他及當前Bot的未知恢復欄位，私有臨時檔同步後原子替換並同步目錄。損壞/不可讀文件仍拒絕更新，鎖順序為生命週期、Bot停止意圖、共用狀態文件；未完成金融恢復及多主機租約不因此閉合。

## [3.111.0-rc1004] - 2026-10-04（開發中，未發布）

### Fixed
- 同一資料路徑的Bot停止恢復、退休記錄、顯式啟用、新啟動及StopAll共用持久檔案鎖，在讀停止意圖之前取得，防止陳舊恢復覆蓋較新的啟用。等待有期限並支援啟動context取消；鎖檔不刪除避免inode分叉，進程退出由OS釋放。多主機金融fencing及未完成停止的金融恢復仍未閉合。

## [3.111.0-rc1003] - 2026-10-03（開發中，未發布）

### Fixed
- 定時人工暫停回歸不再固定sleep後假定計時協程已發布結果；限時等待manual gate及其配置狀態均解除，讀配置持讀鎖。保留獨立風控來源/協調器仍持有及顯式解除後門閂清空的原断言，未修改生產風控或聲稱一秒精確調度/全包驗收。

## [3.111.0-rc1002] - 2026-10-03（開發中，未發布）

### Fixed
- 停止記錄回歸增加真實子進程突然退出：在停機回調內及已完成但主庫寫失敗後繞過cleanup退出，新的管理器讀回相同私有SQLite/停止記錄，驗證階段保留、舊enabled不復活、未完成不猜測成功及完成態恢復主庫停用。這不是斷電、任意I/O時點SIGKILL或真實交易終態驗收。
- 舊安全停止失敗/刪除故障夾具改用各自臨時資料路徑，避免測試停止意圖落入預設資料目錄，重跑不再被前一輪恢復記錄攔截；保留原錯誤原因及歸屬/不持久刪除斷言。

## [3.111.0-rc1001] - 2026-10-03（開發中，未發布）

### Fixed
- 停機前原子獨佔發布私有權限的持久停止意圖，核實停機回調完成後更新完成階段；重建管理器優先拒絕未處理停止意圖，不讓舊主庫enabled=true自動復活。完成階段可經StopBot重試主庫停用並退休記錄，不重複金融停機；未完成階段拒絕猜測成功或普通啟用清除，金融恢復仍待核驗。
- 退出排空識別待處理停止意圖，阻止冒充已核實；不重複執行管理器已完成的停機回調。這不是全賬戶已平倉證明，也未完成跨進程金融fencing或實盤驗收。

## [3.111.0-rc1000] - 2026-10-03（開發中，未發布）

### Fixed
- 舊交易對停止適配器按精確交易所/交易對/市場查找Bot，統一委託管理器StopBot，不先執行void Stop再用無返回值Remove重複停機；UNKNOWN或停止記錄持久化失敗傳回呼叫方，不報交易已停止。保留配置停用寫入及正常核實後的完成事件；崩潰後恢复仍待閉合。

## [3.111.0-rc999] - 2026-10-03（開發中，未發布）

### Fixed
- 真實StopBot將金融停止完成與持久化待重試分開：主庫或回退文件寫失敗回傳錯誤並保留歸屬，不以文件成功冒充可用主庫成功；恢復存儲後StopBot/StopAll只重試停止記錄，不重複金融停機。待持久化實例禁止啟用/啟動及熱應用，Web讀回不報仍在運行。進程崩潰後的停止意圖恢復仍未閉合。

## [3.111.0-rc998] - 2026-10-03（開發中，未發布）

### Fixed
- 配置按需建立交易所的撤單回歸使用受控HTTP夾具，保留真實handler與SDK初始化路徑；驗證DELETE表單中的交易對/訂單歸屬及HTTP200，不再容許外網失敗也算通過。未知端點不轉送外網；此測試不是交易所真實終態或盈利證據。

## [3.111.0-rc997] - 2026-10-03（開發中，未發布）

### Fixed
- Bot啟停文件回退在讀取失敗（檔案不存在除外）、JSON損壞或null文檔時拒絕寫入，避免啟用操作覆寫其他Bot停止記錄或發生nil map panic。保留正常新增/更新，檔案並發寫與原子替換、停止錯誤回執仍待閉合。
- 限額下調回歸在原期限內共同等待待成交歸零及開倉暫停解除，不在異步核帳的中間狀態提前斷言；保留兩項最終要求。

## [3.111.0-rc996] - 2026-10-03（開發中，未發布）

### Fixed
- Web非同步啟動受理固定本次provider；清除禁用標記失敗或受理前取消時不派發啟動，回固定錯誤碼與start_accepted=false，不公開啟用錯誤細節或宣稱已回滾。保留已受理任務獨立於HTTP生命週期及已運行Bot冪等行為，後台任務查詢/取消和Enable/Start共同事務仍待閉合。
- 真實EnableBot不再吞掉持久化錯誤：有主庫時主庫寫入失敗即失敗，不用文件回退冒充啟用成功；無主庫時保留文件回退並回傳寫入失敗。停止狀態持久化及文件回退並發/損壞保護仍待核驗。

## [3.111.0-rc995] - 2026-10-03（開發中，未發布）

### Fixed
- 實際StartBot復用可取消的Bot生命週期協調器，呼叫方上下文在等待配置保存/停止鎖時取消即返回，不在之後取得鎖時繼續驗證/啟動；配置驗證前後核對上下文，取消不進入啟動準備。保留受管實例重複啟動的既有冪等行為；Web非同步啟動仍使用Background，不宣稱HTTP取消已接線；驗證回調及其他資料庫/配置鎖阻塞仍待閉合。

## [3.111.0-rc994] - 2026-10-03（開發中，未發布）

### Fixed
- JSON/YAML全局保存前按Bot ID固定順序協調受影響生命週期，拒絕覆寫受管實例、保留資金或未完成/不可核實的金融恢復配置；冷配置判定與運行態共用，允許既有熱參數及顯示資料更新。共享帳戶/策略/交易預設變更保守保護全部配置Bot，保存後通知在解鎖後執行。仍非跨進程協調、完整金融恢復或盈利驗收。

## [3.111.0-rc993] - 2026-10-03（開發中，未發布）

### Fixed
- JSON/YAML全局保存在配置管理器寫鎖內核對讀取基線並檢查取消，不覆寫讀寫間的新Bot修改；快照衝突回未保存409，不繼續热更新。保存錯誤使用固定碼且不宣稱部分寫入已回滾；仍非客戶端版本前置条件、跨進程CAS或完整保存/應用事務。

## [3.111.0-rc992] - 2026-10-03（開發中，未發布）

### Fixed
- 策略保存階段透傳請求上下文到實際生命週期協調器，等鎖時取消即返回且不進入持久化回調；兼容協調器在最終取得鎖後也須拒絕已取消請求。僅確認尚未保存時回config_saved=false，不將保存後取消當作資料已回滾，其他配置鎖及完整事務仍待閉合。

## [3.111.0-rc991] - 2026-10-03（開發中，未發布）

### Fixed
- 策略、JSON與YAML保存透傳HTTP請求上下文到實際熱更新管理器；生命週期鎖等待可取消，回調前取消拒絕套用並回runtime_application_cancelled。取消不代表已執行回調/金融操作回滾，保存/應用事務及其他阻塞點仍待閉合。

## [3.111.0-rc990] - 2026-10-03（開發中，未發布）

### Fixed
- YAML配置保存補接與JSON相同的逐Bot熱參數應用/快照核驗，回傳Applied/Failed/NotRunning；不將更新熱重載器快照當作執行器已套用。應用失敗回409並保留config_saved=true，兼容未核實provider仍不宣稱成功，保存/應用事務與完整恢復仍待閉合。

## [3.111.0-rc989] - 2026-10-03（開發中，未發布）

### Fixed
- 實際Web熱更新適配器在推送前及取得每Bot生命週期鎖後核對保存快照；已被後續保存替代的參數不再推送，回固定runtime_configuration_changed。策略與JSON保存均接線，仍非跨進程版本柵欄或完整保存/應用事務。

## [3.111.0-rc988] - 2026-10-03（開發中，未發布）

### Fixed
- 熱參數逐Bot持生命週期鎖重讀實例，停止完成後不向舊實例推送或冒充已套用，並納入進程退出排空；StopAll同樣逐Bot協調。策略保存先釋放保存鎖再應用，避免重入同鎖與跨Bot鎖序循環；保存/應用仍非共同事務，舊快照與後續寫入的版本柵欄、完整恢復與實盤驗收尚未完成。

## [3.111.0-rc987] - 2026-10-03（開發中，未發布）

### Fixed
- 策略快照記錄map/slice容器身份，避免共享子圖重複展開及循環引用無限遞迴，保持副本與呼叫方隔離及不同slice視圖長度。快照可完成不表示循環配置可合法執行，輸入驗證/深度上限及完整恢復仍待補齊。

## [3.111.0-rc986] - 2026-10-03（開發中，未發布）

### Fixed
- 實際啟動前及兼容註冊時複製策略列表與宣告式嵌套map/slice，保留數字類型，原配置修改不再直接改寫管理器的策略恢復合約。其他冷引用及兼容執行組件已持有的舊引用仍待隔離，非完整運行配置驗收。

## [3.111.0-rc985] - 2026-10-03（開發中，未發布）

### Fixed
- 熱更新不接管呼叫方值相同的冷配置map/slice/pointer，僅合併實際套用字段並複製開倉控制；呼叫方事後修改策略或金融腿不再透過此次更新覆寫運行態。啟動時原配置別名與全局共享引用仍需另外隔離，非完整配置事務驗收。

## [3.111.0-rc984] - 2026-10-03（開發中，未發布）

### Fixed
- 運行態熱參數應用僅接受已有實際應用路徑的字段及展示元資料；交易所/交易對/市場/策略恢復合約和其他冷配置變更先回runtime_restart_required，不覆寫運行身份或呼叫風控回調。專用策略缺SPM時不冒充網格參數已套用；保留正常網格/開倉風控熱更新，非保存與重啟共同事務驗收。

## [3.111.0-rc983] - 2026-10-03（開發中，未發布）

### Fixed
- Bot啟動衝突檢查讀取註冊時固定的金融腿快照，避免與熱更新整份Config競態；重複註冊不讓變更後配置釋放原腿，缺快照不作無衝突證據。快照讀取不在管理器鎖內等待配置鎖，非全局配置/金融路由共同事務驗收。

## [3.111.0-rc982] - 2026-10-03（開發中，未發布）

### Fixed
- Bot啟動以最新配置預留既有衝突策略範圍，在費率RPC/金融初始化前排除另一個尚未註冊的衝突初始化；預留覆蓋雙永續兩腿，退出冪等釋放，費率查詢後取消不再進入初始化。非跨進程fencing或完整現貨多Bot/平倉共同事務驗收。

## [3.111.0-rc981] - 2026-10-03（開發中，未發布）

### Fixed
- 手動平倉生命周期鎖等待納入請求/進程取消與30秒總時限，不再等持鎖停止流程結束才響應取消；共用原生命周期互斥鎖，取消後不進入金融回調。非訂單回滾或完整跨Bot交易協調驗收。

## [3.111.0-rc980] - 2026-10-03（開發中，未發布）

### Fixed
- 手動平倉公開路由改用明確市場/Bot與請求context的適配器，不猜測第一個配置市場；同範圍多實例拒絕，生命周期鎖內重新核對身份，不回退忽略目標的舊provider。配置前置平倉傳遞市場類型；僅使用原所有權執行/耐久記錄流程，非實盤或盈利驗收。

## [3.111.0-rc979] - 2026-10-03（開發中，未發布）

### Fixed
- 待成交介面缺provider回503，不將其他預設交易對當指定市場的訂單證據；保留UNKNOWN與撤單中的訂單，已知空本地槽位回明確陣列。配置前置流程拒絕未知/撤單中/無有效ID的訂單，不將過濾後空ID當核清。資料來源明示local_slots，非完整交易所訂單或實盤空倉證明。
- 修正動態啟動註冊Web provider時漏傳市場類型，不將spot/spot_margin預設登記為futures；匹配運行時的回退也核對實際市場身份。

## [3.111.0-rc978] - 2026-10-03（開發中，未發布）

### Fixed
- 全局JSON/YAML保存頁消費已保存/應用失敗及未核實回執，不能用HTTP200或成功ID冒充完整全局驗收；方向切換缺目標Bot應用證據不自動啟動，查訂單失敗不作空訂單。配置巨型頁拆出展示分頁，保留原字段綁定；正常啟動入口保留，瀏覽器與共同事務仍待驗證。
- 保存前撤單/平倉回執不完整或部分失敗時，不繼續提交配置；回執數量不是交易所終態或真實空倉證明，無provider空列表及市場合約身份仍需補強。

## [3.111.0-rc977] - 2026-10-03（開發中，未發布）

### Fixed
- 策略保存頁區分已保存/已套用、套用失敗、未運行與未核實，僅消費同Bot已保存409回執並保留其他拒絕；網路中斷不宣稱保存失敗或成功，不自動重試。全局JSON/YAML頁、方向切換自動啟動及瀏覽器驗證仍待閉合。

## [3.111.0-rc976] - 2026-10-03（開發中，未發布）

### Fixed
- 新增逐Bot熱參數應用報告，區分成功/失敗/未運行，實際管理器與Web適配器傳遞固定錯誤碼而非原始provider錯誤；策略與JSON配置接口在應用失敗時回409並明示配置已保存，舊更新器結果標未核實。JSON/YAML熱重載錯誤不再吞掉，YAML僅保存不冒充已核實運行態。保存/應用非共同事務，前端展示及全局寫入門禁仍需驗收。

## [3.111.0-rc975] - 2026-10-03（開發中，未發布）

### Fixed
- 運行時熱參數先核驗/套用風控再發布交易參數，拒絕時保留管理器、內層及SPM舊參數，不將失敗實例列為已套用；無SPM的專用策略透過實際風控回調更新，不再靜默跳過。HTTP逐Bot失敗回傳與配置保存/運行時共同事務仍待閉合，非实盤盈利驗收。

## [3.111.0-rc974] - 2026-10-03（開發中，未發布）

### Fixed
- 策略寫入接口加入生命週期協調與持久化前配置快照比較；策略定義/方向/庫存策略變更須拒絕受管實例並核驗歷史資金預留及完整金融記錄，不能覆寫待借款恢復身份。既有非恢復契約熱參數保持寫入及推送，衝突不覆蓋其他入口的新配置；非全配置熱更新、跨進程原子保護或實盤盈利驗收。

## [3.111.0-rc973] - 2026-10-03（開發中，未發布）

### Fixed
- 四個配置覆寫/刪除入口在生命週期協調內完整讀取同Bot策略金融記錄，以獨立配置身份及實際策略鍵分派核驗；未完成經濟游標409，資料/身份/schema不可核實503，不能因無錢包預留刪除恢復依據。已核清與已知無記錄保留正常行為，歷史自訂Combo缺定義不可跳過；離線資產綁定目前限明確Binance穩定幣交易對格式，其他格式須補獨立元資料，非實時空倉、跨進程fencing或盈利驗收。

## [3.111.0-rc972] - 2026-10-03（開發中，未發布）

### Fixed
- 補齊現貨借還款/期貨對沖與 Combo 父記錄的只讀核驗，新增完整 Bot 狀態集合分派；逐一要求獨立類型/身份及實際子記錄命名空間，未知舊策略、缺失/重複/跨 Bot 記錄和父子錯配不能冒充已核清。覆蓋同 Bot 105 個舊記錄末端待辦與 Combo 未完成子記錄；無實時資產證明，配置四入口仍待接線。

## [3.111.0-rc971] - 2026-10-03（開發中，未發布）

### Fixed
- 補齊 DCA、馬丁格爾及訊號策略的耐久平帳配置保留核驗，沿用既有資金釋放的空倉游標判斷；合法空集合 null 按序列化契約接受，但 null 條目、缺失成交/統計欄位、未知身份/schema 不可作為核清證據。不以歷史損益或暫停阻止合法平帳，不接金融RPC或改寫狀態；全策略四入口接線仍未完成。

## [3.111.0-rc970] - 2026-10-03（開發中，未發布）

### Fixed
- 新增 Funding Carry / 雙永續耐久金融狀態的純只讀配置保留核驗：獨立身份綁定、完整當前 schema、借貸與成交帳本、精確歷史餘量及執行帳本/緊急平倉標誌，不把零倉位當作已核清。缺欄位、null、重複鍵、未知欄位和舊 schema 均不可作為安全證據。尚未接入四入口，不宣稱開放紅測已修復或實盤驗收。

## [3.111.0-rc969] - 2026-10-03（開發中，未發布）

### Fixed
- 補齊同Bot全部耐久策略狀態的context讀取契約，包含不在現配置中的舊策略，保留原schema/payload/時間並穩定排序；取消、查詢/掃描失敗不返回部分記錄作為安全證據。此為統一恢復配置門禁的基礎，四入口金融狀態保护尚未接入，不宣稱已修復八項紅測或完成實盤盈利驗收。

## [3.111.0-rc968] - 2026-10-03（開發中，未發布）

### Changed
- 後續隔離審查復現無錢包預留但有有效金融狀態時，整份配置覆寫/文檔刪除/Bot刪除/組刪除仍可改掉恢復依據；八項安全紅測與資料庫讀回已留檔。此為開放缺陷證據，沒有修復或業務代碼變更，版本保持rc968，不宣稱全配置/實盤驗收。

### Fixed
- Bot 整份配置覆寫/配置文檔刪除在生命週期鎖內核查受管實例和持久化錢包預留，拒絕改掉失敗啟動的恢復依據；缺少協調器或預留查詢失敗保持拒絕，不自動停止實例。僅核實已停止且無預留時允許原操作，不代表全配置入口、跨進程 fencing、完整恢復或盈利驗收。

## [3.111.0-rc967] - 2026-10-03（開發中，未發布）

### Fixed
- Funding Carry 有持久化存儲的構造器在預檢/取消等前置失敗後只讀核查歷史錢包預留；存在預留或讀取不可核實時保留結構化診斷與原錯誤，不將讀取失敗當成零預留。核查有獨立超時，不建交易連線、不釋放預留、不放寬恢復准入；完整失敗實例接管與盈利仍未驗收。

## [3.111.0-rc966] - 2026-10-03（開發中，未發布）

### Fixed
- Funding Carry 完整構造器失敗時保留清理/所有權丟失與資金預留釋放未核實的結構化錯誤，不僅記日志；原啟動原因仍可追溯，失敗不得冒充受管恢復准入。新增臨時 SQLite 全構造器資產核賬、三錢包預留及停止失敗保護驗證，不放寬交易/資金門禁，不代表資產處置或盈利驗收。

## [3.111.0-rc965] - 2026-10-03（開發中，未發布）

### Fixed
- Funding Carry 與 Funding Perp Spread 專用構造器合併 Bot 策略前複製外層配置 map，避免失敗啟動覆寫共享基礎參數或並行啟動互相污染；保留其他策略、原權重及本 Bot 設定。此項非全配置深拷貝/熱更新併發保證，不放寬資金或交易門禁，完整恢復與盈利仍未驗收。

## [3.111.0-rc964] - 2026-10-03（開發中，未發布）

### Fixed
- Funding Carry 構造器在預檢、連線及餘額讀取返回後保留取消結果，不繼續建立後續資源；初始報價等待可取消且拒絕非有限價格。失敗路徑提前登記流清理並保留清理失敗原因，無交易/資金門禁放寬；完整失敗實例接管、資產處置與盈利仍未驗收。

## [3.111.0-rc963] - 2026-10-03（開發中，未發布）

### Fixed
- 統一 Yarn 前端構建、來源/產物 SHA256 核驗及 Go 嵌入同步，前端失敗、版本不符、舊產物或缺失引用不得繼續後端構建；CI/CD 移除忽略複製失敗與佔位回退。同步先核驗暫存副本並保留可恢復舊產物，新增編譯後 go:embed 字節回讀測試。构建需 Ruby；本項不證明全環境可重現、目標平台發行或盈利驗收。

## [3.111.0-rc962] - 2026-10-03（開發中，未發布）

### Changed
- 代碼提交 `186818f6` 完成同提交嚴格 MySQL 十包 race：1941 pass、零跳過、零失敗，全部8項強制數據庫用例通過；一次性空庫已清理。另核實本地 Go 嵌入前端未與最新前端同步，部分 CI/CD 複製分支仍忽略失敗；資料庫結果不代表前端交付、發布或盈利驗收。

### Fixed
- 策略啟動失敗先取消全部已啟動決策循環，再逐項停止/平倉回滾，保留所有失敗原因並明確標記回滾未核清，不僅記日志。Funding Carry 受管恢復只接受單一結構化核賬結果，拒絕混有停止失敗的多重錯誤，不解除交易或資金門禁。完整恢復與資產處置仍待閉合。

## [3.111.0-rc961] - 2026-10-03（開發中，未發布）

### Fixed
- Funding Carry 專用啟動接入調用方及管理器雙生命週期 context，取消後不繼續恢復核賬或啟動後續策略，已成功啟動的循環隨調用方取消退出；保留原 StartAll 相容入口與回滾路徑，不解除資金或交易門禁。完整恢復、現時資產處置與實盤盈利仍未驗收。

## [3.111.0-rc960] - 2026-10-03（開發中，未發布）

### Fixed
- Funding Carry Bot API 區分受管實例與實際交易循環，儀表盤明確顯示待核賬/未核實狀態，活躍計數僅包含已確認運行循環且無待核賬的實例；不改動受管停止與資金保護語義。完整構造器恢復、現時庫存及資產處置仍待閉合。

## [3.111.0-rc959] - 2026-10-03（開發中，未發布）

### Fixed
- Funding Carry 已核驗的剩餘資產恢復可保留受管核賬運行時，維持獨立交易封鎖、未核清平倉標記及資金預留；結構化恢復錯誤僅在錢包清理成功後產生，普通錯誤、錯綁定、所有權/錢包釋放失敗不准入。管理器按實際交易循環報告運行狀態，不再把enabled當成running。不代表現時庫存、資產處置、全部初始化失敗的管理接管或實盤盈利已驗收。

## [3.111.0-rc958] - 2026-10-03（開發中，未發布）

### Fixed
- Funding Carry 啟動可在操作門/錢包鎖及所有權核驗後，從重新讀取的完整耐久證據接管剩餘 margin 資產歷史賬本，保留其他腿及金融身份；啟動錯誤明確報告歷史差額，策略狀態讀取可返回已核清歷史量。錯賬戶/資產、無效賬本、取消或本地未保存金融意圖不得覆蓋。失敗運行時仍未完整掛入Web管理，不啟動交易、不收編共享餘額、不自動處置或宣稱完整恢復/實盤盈利已驗收。

## [3.111.0-rc957] - 2026-10-03（開發中，未發布）

### Changed
- 代碼提交 `e6d1260f` 完成同提交嚴格 MySQL 十包 race：1925 pass、零跳過、全部8項強制數據庫用例通過；保留報告並精確清理一次性庫。此項僅補驗證記錄，不代表完整資產恢復、發布或實盤盈利驗收。

### Fixed
- Funding Carry 以已驗證買回淨量減實際確認還款消耗核算剩餘 margin 資產，保留小於下單精度的正差額；未核清差額不得宣告平倉、通過空倉證明或覆蓋操作意圖。狀態 API 返回精確十進位字串、已知標記及歷史核賬依據，無效證據為 null 而非零；不將歷史差額當作現時可支用餘額，不自動出售/轉賬，完整恢復與實盤盈利仍未驗收。

## [3.111.0-rc956] - 2026-10-03（開發中，未發布）

### Changed
- 完成代碼提交 `e0e2f2f0` 的同提交嚴格 MySQL 十包 race：1921 pass、零跳過、全部8項 MySQL 用例通過；保留可追溯報告並清理一次性測試庫。僅補充驗證文檔，不代表實盤或盈利驗收。

### Fixed
- Funding Carry 空倉核驗統一先取操作門、再取同賬戶錢包鎖，避免與啟動恢復/平倉的反向鎖序互相等待；等待操作時不佔用錢包，取消後可正常重試。未放寬資產、訂單、借貸及耐久狀態核驗，也不宣稱完整恢復已閉合。

## [3.111.0-rc955] - 2026-10-03（開發中，未發布）

### Fixed
- Binance margin 餘額不再繼承現貨賬戶讀數，僅返回 margin/account 同資產 free；Funding Carry 還款前從同一響應讀本金、利息與可支用餘額，已花費/凍結或查詢失敗時不得用歷史成交證據直接還款。歷史淨量與交易歸屬門禁保留，全賬戶庫存歸屬、餘額到 RPC 的時序和完整恢复仍待閉合。

## [3.111.0-rc954] - 2026-10-03（開發中，未發布）

### Fixed
- Funding Carry 買回核賬後、還款前重新讀取同基礎幣本金和利息，按現時含息金額檢查已驗證淨成交，拒絕本金變更、利息超額或查詢失敗。Binance margin 新增獨立負債讀取接線，不以買回庫存冒充零負債、不削弱原持倉歸屬門禁；實際可支用餘額、殘餘資產及完整重啟恢復仍待閉合。

## [3.111.0-rc953] - 2026-10-03（開發中，未發布）

### Fixed
- Funding Carry 買回證據消耗按實際還款請求及確認本金加利息核賬，不再強制等於歷史買回目標；淨數量不足、帳戶或事件不匹配及重複消耗仍拒絕。runtime schema6 接受既有1–5格式，不自動還款或冒充現時餘額已核清。

## [3.111.0-rc952] - 2026-10-03（開發中，未發布）

### Fixed
- Funding Carry 啟動恢復由原 CID 接管 ACK 後繼續同訂單逐筆費用與淨數量核賬；已有未核清 ACK 也可恢復，僅接受與原請求相符且確已完成的訂單。未核清成交保留全操作意圖，缺失/重複/錯單及費後不足額不得推進證據或還款；部分成交補償、實體餘額與完整恢復交易仍未閉合。

## [3.111.0-rc951] - 2026-10-03（開發中，未發布）

### Fixed
- Funding Carry 啟動接入原買回 CID 查詢，在策略操作/錢包鎖下核對帳戶、賬本、訂單方向/類型、價格、數量、時間及 CID，再保存 ACK，不重發訂單或還款；原價格及準備時間保留於歷史記錄。查無訂單/不匹配/取消/所有權丟失不推進耐久狀態，啟動恢復共用15秒預算；部分成交與完整資產接管仍待閉合。

## [3.111.0-rc950] - 2026-10-03（開發中，未發布）

### Fixed
- Funding Carry 買回 RPC 前保存同一 CID、帳戶/幣種、數量、價格及目標負債，修復生產適配器丟失 caller CID 的接線缺口；ACK 與原請求匹配後原子轉為訂單記錄。无 ACK/異常 CID 保留待恢復意圖，保存失敗不提交，schema5 拒絕未核清請求；完整按 CID 接管、部分成交與資產處置仍待閉合。

## [3.111.0-rc949] - 2026-10-03（開發中，未發布）

### Fixed
- Funding Carry 平倉還款意圖綁定具體買回訂單，確認本金事件與該訂單的基礎幣消耗一起保存；拒絕缺失/錯帳戶/錯幣種/不足額及已被其他還款消耗的來源。schema4 核對還款身份與本金加利息金額，保存失敗回滾本金、事件及消耗，ACK 重試不再提交 RPC；剩餘資產實體核賬與處置仍待閉合。

## [3.111.0-rc948] - 2026-10-03（開發中，未發布）

### Fixed
- Funding Carry 償債買回在成交查詢前保存訂單 ACK，還款前保存逐筆成交、費用及核驗後淨數量；檢查點失敗不還款，取消/失去所有權保留本地 ACK，失效所有者不覆寫耐久狀態。schema3 核驗恢復證據並兼容舊格式；此為歷史證據，不冒充可支用庫存，剩餘資產與消耗歸屬仍待核賬。

## [3.111.0-rc947] - 2026-10-03（開發中，未發布）

### Fixed
- Funding Carry 啟動接入已受理還款的精確 ACK 核賬：驗證耐久本金賬本、帳戶及借款身份，持策略操作與錢包協調鎖查原交易，不再提交還款；已記賬交易冪等重放。核賬後仍保留未完成操作與 UNKNOWN，不將本金核清冒充訂單/資產恢復完成。

## [3.111.0-rc946] - 2026-10-03（開發中，未發布）

### Fixed
- Funding Carry 四條還本路徑先保存精確請求再提交 RPC，ACK 留存於 schema2 耐久意圖；查詢失败/中斷不得清除待恢復標記，已有 ACK 重試只查原交易、不重發還款，無 ACK 結果禁止盲目重送。新格式拒絕未核清狀態並兼容已核清 schema1；完整重啟接管與資產補償仍未驗收。

## [3.111.0-rc945] - 2026-10-03（開發中，未發布）

### Fixed
- Funding Carry 買回基礎幣扣費須與原幣費用或明確換算金額/匯率一致，拒絕少報、零費用矛盾及無效換算，不能以正的扣費字段冒充足額證據；正常原幣/計價幣換算路徑仍可償債。完整资产恢復與全帳戶核賬仍未驗收。

## [3.111.0-rc944] - 2026-10-03（開發中，未發布）

### Fixed
- Funding Carry 償債買回接入同訂單逐筆成交身份/覆蓋核驗並扣除基礎幣手續費；缺失、重複、外單成交及淨額不足不得触發還款。不以共享餘額替代成交歸屬，完整買回資產耐久恢復與全帳戶核賬仍未驗收。

## [3.111.0-rc943] - 2026-10-03（開發中，未發布）

### Changed
- 補記已提交源碼 `e19a7183` 的嚴格本地驗證：交易核心1894項通過、零跳過，八項隔離 MySQL 用例全部通過，前端224測試及構建通過；僅更新證據，不修改源碼或提升版本，不代表發布/實盤核賬驗收。

### Fixed
- Funding Carry 償債買回核對本金加利息，不再只比較本金或使用交易數量容差；拒絕非法/超量成交及按精度取整後不足額的委託，還款前重新核验取消/所有權。買回費用、淨到帳歸屬和剩餘資產完整核賬仍待完成。

## [3.111.0-rc942] - 2026-10-03（開發中，未發布）

### Fixed
- Funding Carry 反向平倉核實期貨零倉位後、買回償債前保存關閉檢查點，後續失敗不得保留已平期貨數量；保存失敗回滾內存並停止後續錢包操作，失效所有者不得寫入檢查點。交易所微量剩餘期貨倉位不能冒充零倉位，完整接管/補償仍未驗收。

## [3.111.0-rc941] - 2026-10-03（開發中，未發布）

### Fixed
- Funding Carry 反向平倉按確認還本扣減策略本金，不再僅記錄總還款後直接清零；本金/利息核對不使用交易數量容差，微量債務不可跳過處置，還款後負債與組件須確實為零。最終清除借款身份前重新核驗取消/所有權，完整微量資產處置及接管補償仍未驗收。

## [3.111.0-rc940] - 2026-10-03（開發中，未發布）

### Fixed
- Funding Carry 借款呼叫中斷或 ACK 同時帶錯誤時仍保留實際身份，不核實債務或繼續交易；當前所有者可保存取消後的 UNKNOWN 恢復線索，失效所有者只保留本地身份不覆寫耐久狀態。尚未核實借款的錯誤返回保留 in-flight 意圖，完整自動接管、補償與原子世代 fencing 仍未驗收。

## [3.111.0-rc939] - 2026-10-03（開發中，未發布）

### Fixed
- Funding Carry 借款查詢前在未完成意圖下保存已接受 ACK 身份，不冒充核實本金；查詢後提交重新檢查取消與所有權，不再由失效實例寫入借貸事件或繼續賣出/還款。ACK 保存失敗保留內存身份並停止後續 RPC，核實債務使用確認本金。完整接管補償與世代 fencing 仍未驗收。

## [3.111.0-rc938] - 2026-10-03（開發中，未發布）

### Fixed
- Funding Carry 實際借幣返還按保存本金的十進制差額扣減，移除剩餘本金/重播校驗的固定容差；微量未還本金不得被當作清償、清空借款身份或繼續對沖，重播亦不能偽報核清。完整剩餘資產補償與實盤核賬仍未驗收。

## [3.111.0-rc937] - 2026-10-03（開發中，未發布）

### Fixed
- Funding Carry 逐筆借貸確認及恢復組件校驗移除固定絕對/比例容差，只容許有限機器精度誤差；總額須匹配請求及本金與利息，借款本金不得先被總額覆寫以掩蓋錯誤證據。完整實盤金融核賬仍未驗收。

## [3.111.0-rc936] - 2026-10-03（開發中，未發布）

### Fixed
- Funding Carry 累計本金按保存的十進制數值核算，移除固定絕對/比例容差吞掉微量債務的問題；無先前本金的還本不得借容差通過，僅允許有限機器精度誤差，已完成循環不累積二進制漂移。完整金融核賬仍未驗收。

## [3.111.0-rc935] - 2026-10-03（開發中，未發布）

### Fixed
- Funding Carry 恢復核驗保留借貸流水的累計本金與策略債務一致、無先還後借/超額還本或累加溢出，未償本金須匹配最新借款身份與時間；禁止跨幣種抵銷，真實恢復及資金釋放證明核對交易所基礎幣種。缺失歷史不從餘額補造，完整帳戶金融核賬仍未驗收。

## [3.111.0-rc934] - 2026-10-03（開發中，未發布）

### Fixed
- Funding Carry 六處意圖開始/結束接入操作 context 與運行所有權檢查，失效實例不清除待恢復意圖或經異常封鎖覆寫 durable 狀態；未核清意圖禁止被新操作覆蓋，結束校驗失效設定本地 UNKNOWN，保存失敗回滾內存意圖，五個返回 error 的操作傳遞結束錯誤，不僅記錄日誌。跨實例原子 fencing 及完整恢復補償仍未驗收。
- 過期敞口報價撤單回歸等待已核實撤單 worker 完成，而非只觀察 RPC 次數；未核實 ACK 仍要求保留獨立 gate，不放寬生產撤單規則。

## [3.111.0-rc933] - 2026-10-03（開發中，未發布）

### Fixed
- Funding Carry 確認還款後，事件記錄與返還本金提交前重新檢查請求取消及當前運行所有權；失效時不推進財務狀態，普通開倉暫停仍允許保護性核賬。此項非跨實例持久化世代 fencing，完整接管與補償仍待驗收。

## [3.111.0-rc932] - 2026-10-03（開發中，未發布）

### Fixed
- Funding Carry 反向開倉賣出拒絕/零成交/部分成交的借幣返還，按確認還款本金扣減債務，不以含利息總額清零或低估本金；事件與本金餘額同次持久化，餘額不匹配保留借款身份及未核實狀態、不繼續開倉。完整補償與金融核賬仍未驗收。

## [3.111.0-rc931] - 2026-10-03（開發中，未發布）

### Fixed
- Funding Carry 寫入/重啟核實借貸事件本金及已付利息有限非負、合計一致且帳戶範圍匹配；借款不得含已付還款利息。帶借貸證據的無範圍舊狀態不得以配置範圍猜測歸屬，不推斷缺失本金為零利息；缺失/衝突歷史須依實際流水核賬修復。

## [3.111.0-rc930] - 2026-10-03（開發中，未發布）

### Fixed
- Funding Carry 已確認借貸事件按帳戶範圍/操作/流水號核實身份，相同證據重試不追加，金融欄位或時間衝突拒絕；重啟拒絕已有重複流水的帳本，新 Borrow 回執不得沿用舊流水身份。既有重複帳本需按真實證據修復，不靜默去重或宣稱全帳戶金融核賬完成。

## [3.111.0-rc929] - 2026-10-03（開發中，未發布）

### Fixed
- SpotShort schema 9 持久化已消費還款流水及訂單歸屬，與成交游標同次保存；終態清除/重啟後不得再使用同一流水，正常回執與歷史/精確 ID 恢復共用消費約束，保存失敗保留可重試意圖。兼容 schema 3–8，不猜測舊版本未保存的歷史消費證據；全帳戶帳本仍未驗收。

## [3.111.0-rc928] - 2026-10-03（開發中，未發布）

### Fixed
- SpotShort 還款歷史回退不得替換已保存的交易流水號；歷史或精確 ID 恢復在提交游標前拒絕當前策略內重複分配/竞争未核實還款，不清除原始意圖或重複還款。全帳戶歸屬與完整金融帳本仍未驗收。

## [3.111.0-rc927] - 2026-10-03（開發中，未發布）

### Fixed
- SpotShort 借幣歷史恢復在持久化前拒絕當前策略內競爭意圖：同一流水已分配，或仍與另一未核實借幣意圖匹配時保留待核狀態，不重複認領。不代表跨 Bot/全帳戶歸屬或已借未賣補償驗收。
- 還幣回執所有權回歸替身保留實際執行時間戳，不在查詢時生成新事件時間；維持生產時間窗口校驗，消除測試偶發越界。

## [3.111.0-rc926] - 2026-10-03（開發中，未發布）

### Fixed
- CI/CD 共用交易 race 門禁納入 Binance 適配器完整包，缺失/跳過該包證據不得通过；不再僅以九個核心包的通過代表適配器亦已驗證。
- 補記 fbea5bb6 Git 檢查點的同提交本地驗證：十包 race 與八項強制 MySQL 門禁共 1847 項通過、零跳過，前端 224 項測試及構建通過；不代表 GitHub CI、正式發布或真實盈利驗收。

## [3.111.0-rc925] - 2026-10-03（開發中，未發布）

### Fixed
- Binance 跨倉借還幣歷史拒絕逐倉與錯幣種流水，REPAY 必須具有合法且與總額一致的本金/利息，不再猜測本金等於總額、利息為零；BORROW 保留與精確流水查詢一致的本金映射。

## [3.111.0-rc924] - 2026-10-03（開發中，未發布）

### Fixed
- SpotShort 借還幣歷史恢復須驗證完整分页覆蓋：拒絕截斷頁、總數變動/非法、重複流水及取消結果，統一最多 10000 條；不把單條匹配但歷史不完整視為唯一交易證據。

## [3.111.0-rc923] - 2026-10-03（開發中，未發布）

### Fixed
- SpotShort 還幣回執後、成交游標提交前核查運行所有權及取消狀態；已確認交易流水保留為核賬證據，失去所有權不得清除未核實意圖。合法恢復核實流水後推進游標，不再次還幣。

## [3.111.0-rc922] - 2026-10-03（開發中，未發布）

### Fixed
- SpotShort 借款流水、賣單和還款歷史恢復在提交本地/durable 狀態前重查所有權及取消狀態；已知失去租約不得清除未決意圖或推進還款游標。保留合法恢復，不宣稱跨系統原子撤權或自動補償完成。

## [3.111.0-rc921] - 2026-10-03（開發中，未發布）

### Fixed
- 補齊 SpotShort 借款提交階段故障回歸：提交前失敗可按未提交意圖恢復，提交後應答丟失/所有權丟失保持未知；同實例重試和重啟均不得擅自重借或清除未知債務。未新增自動補償或場所原子撤權能力。

## [3.111.0-rc920] - 2026-10-03（開發中，未發布）

### Fixed
- SpotShort schema 8 區分確定未提交借款與可能已提交借款；重啟後可清除未提交意圖，Borrow 前必須持久化 prepared，未知與舊版本 prepared 仍需權威核賬，恢復保存失敗保留原意圖。

## [3.111.0-rc919] - 2026-10-03（開發中，未發布）

### Fixed
- SpotShort 價格查詢後、借款意圖保存後及下單入口重新核查已知運行所有權丟失；停止下一次借幣/下單，已確認借款仍持久化流水及債務意圖，未知 prepared 仍須權威核賬。

## [3.111.0-rc918] - 2026-10-03（開發中，未發布）

### Fixed
- SpotShort 還款意圖區分確定尚未提交與可能已提交：尚未提交可於重啟後重新核實成交並恢復，呼叫還幣前必須持久化未知結果階段；舊 schema 3–6 的未知結果不自動重試，schema 7 驗證 prepared 標記與流水身份。

## [3.111.0-rc917] - 2026-10-03（開發中，未發布）

### Fixed
- SpotShort 成交查詢後生成還款意圖前、意圖持久化後呼叫還幣前重新核查運行所有權；已知租約丟失不得繼續還幣，已保存的未核實意圖保留待對賬，不宣稱 RPC 內原子撤權。

## [3.111.0-rc916] - 2026-10-03（開發中，未發布）

### Fixed
- SpotShort 借還幣協調在註冊前綁定實際共享運行所有權 gate，進入前與取得錢包鎖後拒絕已知失去租約的實例。共用 Funding Carry 所有權檢查，保留手動暫停下合法保護性還币及既有成交補償恢復，不宣稱 RPC 內部原子撤權。

## [3.111.0-rc915] - 2026-10-03（開發中，未發布）

### Fixed
- Funding Carry 錢包協調在進入前及取得帳戶鎖後檢查已知運行所有權丟失，舊實例不得繼續進入借還幣、划轉等操作回呼；拒絕後原鎖正常清理。普通手動开倉暫停仍允許合法保護性錢包操作，不宣稱已覆蓋操作內部所有跨系統競態。

## [3.111.0-rc914] - 2026-10-03（開發中，未發布）

### Fixed
- 已知失去運行所有權的錢包復查不再查詢餘額或發起補償撤單；慢查詢後、刷新後及恢復前重查所有權，失去租約不解除封鎖。保留資料庫代際條件，未宣稱內存檢查能取代跨進程租約或全面撤權。

## [3.111.0-rc913] - 2026-10-03（開發中，未發布）

### Fixed
- 運行中錢包資金刷新與啟動接管分離，刷新在原交易鎖與原子預留事務內核對既有代際；舊實例不能覆寫新實例身份，刷新不得建立已釋放或缺失的預留。啟動仍可在既有所有權流程下接管，不以記憶體暫停代替資料庫身份核验。

## [3.111.0-rc912] - 2026-10-03（開發中，未發布）

### Fixed
- 錢包餘額恢復後仍有未核實自有開倉撤單時，重新執行原物理撤單與終態驗證；ACK 不算恢復成功，失敗保留封鎖，核實後僅解除自身封鎖，保留手動與其他風控暫停。每輪只嘗試一次恢復撤單，不因錯誤 defer 重複撤單。

## [3.111.0-rc911] - 2026-10-03（開發中，未發布）

### Fixed
- 普通 Bot 的共享錢包准入檢查提前至物理執行器建立後，先於網格初始化、首批下單和策略啟動；不再於交易啟動後修改回呼。缺少證據能力拒絕開倉，保護性減倉不受此檢查阻斷。

## [3.111.0-rc910] - 2026-10-03（開發中，未發布）

### Fixed
- 共享錢包同一觀察序號的權威餘額與時間僅寫入一次，重複請求按已存證據核算，不可用高餘額重放覆蓋低餘額或刷新證據時間；恢復必須重新領取序號並查詢。相容入口的新序號同步失效舊證據，既有預留不清除、不改寫遷移檔案。

## [3.111.0-rc909] - 2026-10-03（開發中，未發布）

### Fixed
- 共享錢包最新餘額請求發出時同步失效上一輪准入證據，避免未完成或失敗查詢仍用舊高餘額開倉；只有最新有效回應落庫才能恢復。保留資金預留與相容診斷資料，遲到舊回應不能解除阻斷，不改寫既有遷移或操作生產帳戶。

## [3.111.0-rc908] - 2026-10-03（開發中，未發布）

### Fixed
- CI/CD 明確要求八項 MySQL 集成用例各有且僅有一項正確 storage 包的通過證據；缺失、跳過、失敗、錯誤包或重複終態均不放行，其他包通過不能取代資料庫驗證。JSON/Markdown 記錄必測模式和缺失清單，本地非強制模式仍明示驗收邊界。

## [3.111.0-rc907] - 2026-10-03（開發中，未發布）

### Fixed
- 真實 MySQL 8.0.36 隔離回歸修復兩處建表阻塞：借息分配非唯一查詢索引使用帳戶範圍前綴，不縮短保存身份或唯一鍵；費用更正 TEXT 不使用非法字面預設值，寫入仍明確提供內容。既有版本化遷移檔案不改寫，不操作生產資料庫；SQLite 通過不取代 MySQL 驗證。
- CI/CD 測試作業接入專用一次性 MySQL 服務，避免八項集成用例靜默跳過；修正借息雙筆夾具的總額斷言與提取夾具作用域污染，覆蓋 512 字元帳戶前綴碰撞及明確空費用說明的讀回。

## [3.111.0-rc906] - 2026-10-03（開發中，未發布）

### Fixed
- CI/CD 交易核心競爭檢測共用驗證腳本，補齊根包、strategy、monitor 與 web，執行全包用例而非局部正則；輸出帶提交、版本與未提交狀態的 JSON/Markdown 證據。缺失包/零用例/解析錯誤/測試失敗不可通過，原同 SHA 測試→構建門禁保留；不代表實盤或盈利驗收。

## [3.111.0-rc905] - 2026-10-03（開發中，未發布）

### Fixed
- 資金核驗拒絕缺少私有恢復帳本證明的策略，不以空展示庫存替代證據；庫存/現貨停止核驗要求可取消快照，不回退同步 getter。內建 Grid 仍核實精確管理器綁定與完整槽位證明；其他內建策略能力齊備，失敗保留占用、補齊能力後可正常重試。

## [3.111.0-rc904] - 2026-10-03（開發中，未發布）

### Fixed
- 資金釋放物理快照的租約清理改為可返回錯誤；保留實際已提交金額，合併核驗/排空及清理失敗，不把解鎖失敗報為成功。重複清理只解鎖一次，釋放臨時屏障和本地協調閘門、保留獨立安全封鎖；普通快照介面保持原契約，其他等待仍待核查。

## [3.111.0-rc903] - 2026-10-03（開發中，未發布）

### Fixed
- 資金核驗使用可取消敞口帳本鎖與逐項計算，沿用原行情有效性、Ready、UNKNOWN 及數量/名義敞口規則；生產接入同一原子行情證據的上下文讀取。不回退同步行情回調，不由核驗啟動撤單，不清除帳本；失敗保留占用、有效證據恢復後可重試，其他等待仍待核查。

## [3.111.0-rc902] - 2026-10-03（開發中，未發布）

### Fixed
- 資金釋放及現貨停止庫存核驗在呼叫策略方法前拒絕缺失策略與帶類型空指標，避免私有帳本核驗 panic；保留占用及恢復狀態，修正註冊後可重試，不以空策略推定空倉。敞口同步行情回調等等待仍待核查。

## [3.111.0-rc901] - 2026-10-03（開發中，未發布）

### Fixed
- 獨立 GridStrategy 的資金核驗檢查與 Bot 啟動管理器的精確綁定及完整空倉/費用游標證明，使用請求上下文可取消槽位讀取；不以受限展示快照為空取代核驗，不查展示行情/PnL。未核清或錯綁狀態保留占用，核清且綁定正確後可合法恢復，普通 UI getter 不變。

## [3.111.0-rc900] - 2026-10-03（開發中，未發布）

### Fixed
- Combo 資金庫存快照的父鎖及子策略讀取共用可取消上下文，逐一彙總全部子快照，任一失敗不返回部分庫存；六種內建子配置正常快照與舊介面一致。缺失能力、空子策略與未支援嵌套拒絕核驗，不略過子策略或回退無界 getter；其他鏈路等待仍待核查。

## [3.111.0-rc899] - 2026-10-03（開發中，未發布）

### Fixed
- DCA/增強 DCA 與馬丁資金庫存核驗接入可取消聯合快照，共用原有持倉費用/盈虧、委託数量與成交游標計算；拒絕缺失配置、空層記錄及非法庫存量，不清除恢復狀態。核清後可正常重試，Combo 等其他等待仍待核查。

## [3.111.0-rc898] - 2026-10-03（開發中，未發布）

### Fixed
- 七類信號/現貨/合約多空策略的資金核驗採用可取消持倉/訂單聯合快照，在同一讀鎖內複製記錄，避免核驗共享可變指標；保留非法/空記錄的拒絕條件和原持久化證明。核清後可合法釋放，DCA/馬丁/Combo 等同步 getter 等待仍待核查。

## [3.111.0-rc897] - 2026-10-03（開發中，未發布）

### Fixed
- 網格空倉核驗的槽位讀鎖等待可取消，資金釋放及現貨/槓桿停止庫存核驗傳遞同一上下文；拒絕空或錯誤類型槽位，不清除倉位、委託與費用游標。保留舊同步介面和原空倉條件，核清後可合法重試，其他等待仍待核查。

## [3.111.0-rc896] - 2026-10-03（開發中，未發布）

### Fixed
- 資金釋放及現貨/槓桿停止核驗的策略集合讀取傳遞請求/租約上下文，管理器鎖等待可取消，取得集合後不持鎖查策略；超時保留占用，解除競爭後可合法重試。保留舊同步介面，集合快照不取代庫存及持久化證明，其他等待仍待核查。

## [3.111.0-rc895] - 2026-10-03（開發中，未發布）

### Fixed
- 多策略執行器資金歸屬核驗的讀鎖等待可取消，生產核驗傳遞請求/租約上下文；超時保留未結算訂單/持倉與資金占用，撤回派單屏障後可重新派單，核清後可合法重試釋放。其他鏈路等待仍待核查。

## [3.111.0-rc894] - 2026-10-03（開發中，未發布）

### Fixed
- 資金釋放的 owner 身份與持久化意圖核驗共用可取消意圖鎖等待，生產接線傳遞同一請求/租約上下文；超時不遺留後台取鎖者，不改寫未核清帳本，恢復後可合法重試。其他鏈路等待仍待核查。

## [3.111.0-rc893] - 2026-10-03（開發中，未發布）

### Fixed
- 生產資金釋放前置目標查找改用可取消的策略名稱索引，避免為路由讀取完整資金快照及等待無關行鎖；目標結果僅用於路由，正式釋放仍重新核驗身份、帳本代次和金額。不代表整條釋放鏈路等待已完整驗收。

## [3.111.0-rc892] - 2026-10-03（開發中，未發布）

### Fixed
- 資金分配器核驗釋放的快照/提交/策略行鎖等待遵循上下文；先取得全部目標行鎖並核驗，再統一提交，取消等待不清除部分占用。拒絕空或重複行身份，超時後可合法重試；此項不代表整條釋放鏈路等待已完整驗收。

## [3.111.0-rc891] - 2026-10-03（開發中，未發布）

### Fixed
- 策略資金釋放的私有狀態/追蹤器锁等待遵循請求上下文，超時退出且不遺留後台搶鎖者；保留讀寫鎖語義，正常取得鎖後仍核驗原有證據。此項限於策略專用 proof 的內部鎖，不代表整條釋放鏈路等待已完整驗收。

## [3.111.0-rc890] - 2026-10-03（開發中，未發布）

### Fixed
- 合約多空對沖策略資金釋放核驗共用追蹤器及持久化未決訂單，核對 Bot/策略/組/交易對綁定；讀取可取消，未核清或讀取失敗不清賬，核清後仍允許合法恢復，不重放或清除意圖。

## [3.111.0-rc889] - 2026-10-03（開發中，未發布）

### Fixed
- Combo 資金釋放核驗父級持久化身份/高水位與每個子策略恢復證據；命名空間存儲轉發同一上下文，不回退無界讀取。缺失子核驗能力、未決意圖、髒賬本或讀取失敗拒絕清賬，核清後仍允許合法釋放。

## [3.111.0-rc888] - 2026-10-03（開發中，未發布）

### Fixed
- DCA 資金釋放補驗內存及持久化層、庫存成本、平倉目標與成交/手續費游標；未核清、持久化失敗、身份/schema 異常或不可取消讀取時保留占用。核清空倉後仍可合法釋放，不清除或遷移恢復狀態。

## [3.111.0-rc887] - 2026-10-03（開發中，未發布）

### Fixed
- 趨勢、均值回歸、動量策略資金釋放共用只讀持久化核驗，拒絕未核清持倉、訂單、動作/別名、成本和持久化錯誤；可取消讀取核實 Bot/策略/交易對與 schema，核清後仍允許陳舊占用恢復，不清除或恢復狀態。

## [3.111.0-rc886] - 2026-10-03（開發中，未發布）

### Fixed
- 馬丁策略資金釋放補驗入場、平倉及持久化失败狀態，拒絕尚未核清的層級、庫存/成本和成交游標；持久化證據使用可取消讀取，身份錯配或無法讀取不清賬。核清空倉後仍允許合法陳舊占用恢復，不將歷史已實現盈虧誤作未平倉。

## [3.111.0-rc885] - 2026-10-03（開發中，未發布）

### Fixed
- SpotLong 資金釋放補驗內存與持久化待下單/待核對訂單，避免普通持倉和訂單快照為空時清除仍待恢復的占用；使用可取消讀取，身份錯配、舊 schema、存儲失敗拒絕釋放。核清狀態後仍允許合法陳舊占用恢復，不清除或遷移恢復意圖。

## [3.111.0-rc884] - 2026-10-03（開發中，未發布）

### Fixed
- SpotShort 資金釋放的持久化借貸核驗將請求/租約上下文傳至 SQL QueryRowContext，連接池等待可被取消，避免超時後繼續占用協調鎖；缺失可取消讀取能力時拒絕釋放，保留原有恢復存儲介面。

## [3.111.0-rc883] - 2026-10-03（開發中，未發布）

### Fixed
- SpotShort 資金釋放核驗包含內存及重新讀取的持久化待借幣、還款、買入意圖；舊 schema、身份錯配或狀態讀取失敗拒絕清賬，不以普通持倉/訂單空快照取代借貸證明。
- 現貨與槓桿釋放先取得借貸/Funding Carry 同一帳戶錢包協調鎖，再排空邏輯派單並取得物理快照租約；核验與提交期間保持鎖，正常完成後可恢復合法陳舊占用。已提交後解鎖失敗仍返回實際釋放金額，不隱瞞部分變更。

## [3.111.0-rc882] - 2026-10-03（開發中，未發布）

### Fixed
- 補齊生產策略資金釋放的現貨/槓桿隔離回歸：現貨必須核對總庫存與訂單，槓桿必須核對帳戶級負債；缺失專用能力、查詢失敗或取消不釋放資金，不誤用合約持倉空快照。
- 補齊即時交易所查詢期間新增 durable PREPARED 意圖的核驗回歸，確認讀完交易所後重新核實持久化 owner 帳本，合法空倉仍可恢復陳舊占用。此項補驗證，未另行改動釋放業務邏輯。

## [3.111.0-rc881] - 2026-10-03（開發中，未發布）

### Fixed
- 核驗策略資金釋放組件與目標分配器、物理執行器及同一交易所客戶端實例的綁定；錯配账户/市場/Bot/缺失 owner 身份時拒絕讀取空倉證据並保留占用。
- 固定啟動時完整 owner scope，資金釋放快照使用該 scope 的交易對，不從可變 Config 推導身份。合法一致接線仍可恢復陳舊占用；未發布或實盤驗收。

## [3.111.0-rc880] - 2026-10-03（開發中，未發布）

### Fixed
- 前端保留核驗失敗回應中的實際部分釋放金額，拒絕異常金額及矛盾契約；網絡中斷/非法結果不誤報零釋放。儀表盤區分成功、部分釋放、未釋放和未知結果，所有路徑均刷新資金，刷新失敗單獨警告；重複點擊在刷新完成前不再並發提交。
- 新增資金釋放 i18n 資源，簡繁中文完整翻譯，其餘語言明確回退英文；提示不顯示原始後端錯誤或誤稱已平倉。

## [3.111.0-rc879] - 2026-10-03（開發中，未發布）

### Fixed
- 生產手動策略資金釋放改用可核驗提供者，結合預留前邏輯派單屏障、物理提交協調租約、持久化意圖、策略/網格/敞口帳本及即時交易所空倉證據；核驗期間帳本變動拒絕提交，跨 Bot 部分成功回報實際已釋放金額。
- 排空完整策略派單後才取得交易所快照租約，避免已預留但尚未物理提交的委託被清賬或反向等待鎖死；核驗失敗/完成僅解除本次臨時屏障，保留其他風險來源。

## [3.111.0-rc878] - 2026-10-03（開發中，未發布）

### Fixed
- 開發資金釋放前的持久化意圖證明：重新分頁讀取完整 owner 帳本，拒絕未結算、UNKNOWN、交易帳本待恢復及身份錯配記錄；不以空內存集合取代持久化證據。此證明不代表交易所空倉，生產協調屏障與釋放回調仍待接線，不合入 main。

## [3.111.0-rc877] - 2026-10-03（開發中，未發布）

### Fixed
- 手動資金釋放 API 要求可核驗且可返回錯誤的提供者，失敗不假報成功，部分釋放明確回報；取消不呼叫釋放回調，異常金額不回傳非法 JSON。生產核账回調尚待接線，不合入 main。
- 將策略資金 API 與待成交查詢拆出 api.go，使原文件回到 3000 行以下；既有查詢行為不變。

## [3.111.0-rc876] - 2026-10-03（開發中，未發布）

### Fixed
- 開發核账資金釋放原語：缺失/失敗/過期空倉證明拒絕釋放，核驗期間的資金變動使證明失效，合法陳舊佔用可以恢復；手動 API 生產接線仍待完成，本版本尚不代表接口缺口已修復。

## [3.111.0-rc875] - 2026-10-03（未發布）

### Fixed
- 多策略批量委託在取消、無效名義價值、資金不足或本地提交拒絕時返回明確准入原因；已有待核實意圖的重試保留未知結果與原預留，不再靜默跳過。Combo 保留下游准入旗標，舊批量介面也回報本地准入失敗。

## [3.111.0-rc874] - 2026-10-03（未發布）

### Fixed
- Combo 批量執行器返回 nil 結果時，保留實際已提交訂單的未知結果標記，避免空結果被當成已知失敗並釋放狀態；本地拒絕的開倉單仍維持明確拒絕，不偽報成交或保證金錯誤。

## [3.111.0-rc873] - 2026-10-03（未發布）

### Fixed
- SpotShort 拒絕帶類型的 nil 持倉切片及非空快照中缺失目標交易對身份的資料，避免將其他交易對持倉誤當本交易對空倉而追加借幣；保留顯式空陣列及含唯一目標持倉的帳戶快照。

## [3.111.0-rc872] - 2026-10-03（未發布）

### Fixed
- SpotShort 對沖持倉查詢失敗或證據無效時通知既有未核實負債處理器，接通 Bot 開倉風險閘門與告警，不再僅記錄日誌後靜默跳過；保留原始錯誤供對賬排查。

## [3.111.0-rc871] - 2026-10-03（未發布）

### Fixed
- Binance Margin 持倉核驗拒絕缺失資產列表、重複/缺失目標資產、負債溢出及淨值與本金/利息矛盾；零庫存下按已核實本金加利息計算空頭敞口，顯式空資產列表須有全零帳戶匯總。

## [3.111.0-rc870] - 2026-10-03（未發布）

### Fixed
- 持倉適配層拒絕未核實的 nil 快照及空指針條目，避免將缺失證據轉成已確認空倉或觸發 panic；有效空數組仍表示已確認空倉。
- Binance、Bybit、OKX、Bitget 與 Gate 現貨適配器查得零持倉時返回顯式空數組，保持已確認空倉的啟動相容性。

## [3.111.0-rc869] - 2026-10-03（未發布）

### Fixed
- SpotShort 在借幣或保存下單意圖前拒絕非有限數量/價格、舍入成零的價格及精度換算溢出；無效買回價格返回明確錯誤，非有限對沖目標通知風險閘門。

## [3.111.0-rc868] - 2026-10-03（未發布）

### Fixed
- SpotShort 使用帶 context 的下單介面，將帳戶租約失效或操作取消傳到實際買回/賣出請求；取消後保留借款與未決訂單意圖，帳戶鎖啟用時在借幣前拒絕不支援 context 的執行器。

## [3.111.0-rc867] - 2026-10-03（未發布）

### Fixed
- 修復 rc866 開發態中 SpotShort 恢復還款重複取得帳戶鎖造成自鎖的問題；啟動與運行時恢復共用單次租約，成交回調取得租約後才記錄還款意圖，鎖取得失敗不再生成未執行的未知還款狀態。

## [3.111.0-rc866] - 2026-10-03（未發布）

### Fixed
- SpotShort 與 Funding Carry 共用同一帳戶錢包分布式鎖，序列化借還幣、下單及恢復對賬，避免同帳戶策略並行改動造成資產歸屬與餘額判斷競態。

## [3.111.0-rc865] - 2026-10-02（未發布）

### Fixed
- SpotShort 只接受 base 資產 free/locked 餘額均為零的 Margin 帳戶快照，避免把既有庫存與借入資產混算後重複借幣。

## [3.111.0-rc864] - 2026-10-02（未發布）

### Fixed
- 執行中 SpotShort 借貸/訂單對賬持續失敗時通知風險閘門；相同故障在恢復前只通知一次，避免靜默封鎖與告警刷屏。

## [3.111.0-rc863] - 2026-10-02（未發布）

### Fixed
- SpotShort 僅在借幣賣單完整成交後清除借款意圖；部分成交後取消、過期或拒絕時保留未解決狀態，阻止重複借幣。
- 執行中借貸/訂單對賬失敗時通知風險閘門；同一未解決事件只通知一次，恢復後才允許再次告警。

## [3.111.0-rc862] - 2026-10-02（未發布）

### Fixed
- Binance Spot Margin 空頭敞口改按 base 資產淨值計算；借幣抵銷資產無法歸因時拒絕交易，且借幣賣單在交易所確認終態前保留持久化意圖，避免未成交時重複借幣。

## [3.111.0-rc861] - 2026-10-02（未發布）

### Fixed
- SpotShort 將還幣金額、發起時間與成交游標持久化；Binance Cross Margin 以唯一且已確認的還幣流水恢復不確定結果，沒有唯一權威證據時繼續阻止重複還幣。

## [3.111.0-rc860] - 2026-10-02（未發布）

### Fixed
- SpotShort 啟動後定期重試未核實的借幣/賣出、買回/還幣訂單；重試與開平倉操作串行，查證失敗不清除債務意圖。

## [3.111.0-rc859] - 2026-10-02（未發布）

### Fixed
- 馬丁格爾運行時對賬同時覆核已提交的平倉意圖，漏失平倉終態回報後按 client order ID 查證，未核實前保留持倉與平倉狀態。

## [3.111.0-rc858] - 2026-10-02（未發布）

### Fixed
- DCA 與馬丁格爾策略增加生命週期受控的運行時訂單對賬，漏失撤單終態回報時仍會在鎖外核對交易所訂單與成交證據並重試。

## [3.111.0-rc857] - 2026-10-02（未發布）

### Fixed
- Combo 批量下單按名義價值執行同一敞口准入；超限開倉會明確回報本地拒絕並保留批次中的平倉單，不偽報未知成交或保证金錯誤。

## [3.111.0-rc856] - 2026-10-02（未發布）

### Fixed
- Combo 子策略回調期間按交易所估算名義價值預留開倉額度，避免同一子策略連續提交多筆訂單穿透最大敞口；提交結果未知時保留本回調預留。

## [3.111.0-rc855] - 2026-10-02（未發布）

### Fixed
- Combo 在同一行情回調中逐一重查敞口，避免前序子策略新掛單未計入後續子策略的開倉准入。

## [3.111.0-rc854] - 2026-10-02（未發布）

### Fixed
- Combo 敞口检查纳入子策略活动委托的未成交名义价值；无效委托证据时拒绝新开仓。

## [3.111.0-rc853] - 2026-10-02（未發布）

### Fixed
- Combo 識別內建模板使用的 `dca_enhanced` 類型，並在重啟風險恢復時載入其持倉。

## [3.111.0-rc852] - 2026-10-02（未發布）

### Fixed
- Combo 正式接入 Momentum 子策略的持久化運行態、啟動倉位恢復及風控門控下的只退出行情處理。

## [3.111.0-rc851] - 2026-10-02（未發布）

### Fixed
- Combo 遇到不支援的子策略類型時改為拒絕啟動，避免忽略配置並以不完整策略組合運行。

## [3.111.0-rc850] - 2026-10-02（未發布）

### Fixed
- Bitget Futures 權益核帳明確查詢完整账单，避免 `onlyFunding=yes` 過濾成交與劃轉流水；未知類型仍拒絕樣本。

## [3.111.0-rc849] - 2026-10-02

### Fixed
- 發布工作流改為先建立草稿、上傳並確認 Linux amd64 資產，再將 Release 發布，避免 GitHub 不可變 Release 拒絕發布後補傳資產。

## [3.111.0-rc848] - 2026-10-02（未發布）

### Fixed
- 權益採樣期間即使账户范围未变，API 密钥/Secret/Passphrase 或测试网端点配置轮换也会递增采样修订并拒绝旧配置下的混合样本。

## [3.111.0-rc847] - 2026-10-02（未發布）

### Fixed
- 停用或尚未啟動的 Binance Futures、Bitget Futures/Spot 帳戶改由專用唯讀 REST 證據源納入權益及現金流核對；不初始化交易、WebSocket、遙測或交易所 metadata。未支援來源、憑證不完整或流水證據不足時仍拒絕整體樣本。

## [3.111.0-rc846] - 2026-10-02（未發布）

### Fixed
- 權益觀測範圍納入仍保留在配置中的停用 Bot/舊 Symbol；若其交易所帳戶沒有可讀 runtime，整體權益樣本拒絕發布，避免停用策略被誤當作帳戶資產已消失。

## [3.111.0-rc845] - 2026-10-02（未發布）

### Fixed
- Bitget Spot 賬單分頁逐筆驗證頁內 billId 嚴格遞減，拒絕亂序、重複或無效 ID，避免錯誤頁尾游標跳過流水。

## [3.111.0-rc844] - 2026-10-02（未發布）

### Fixed
- Bitget Spot 權益帳本接入 Classic Spot 賬單與逐筆變動後餘額，資產估值納入 available、frozen、locked；僅處理已明確分類的交易、手續費、充值、提現和劃轉類型，未知類型、資金流捆綁非零手續費或歷史匯率/分頁不完整時 fail-closed。Spot runtime 僅在全範圍帳戶均提供證據時才採樣；現實賬戶與完整業務類型覆蓋仍未驗收。

## [3.111.0-rc843] - 2026-10-02（未發布）

### Fixed
- 允許帳本在缺少獨立簽名金額時，僅以逐筆變動後餘額與已驗證前值推導精確原幣差額；補齊主程式證據轉換，缺少兩種證據時仍拒絕樣本。Bitget Spot 端到端帳單接入仍未完成。

## [3.111.0-rc842] - 2026-10-02（未發布）

### Fixed
- 權益流水現可附帶交易所事件序號及逐筆變動後錢包餘額；檢查點依時間/序號驗證每筆精確金額與前後餘額差，並在流水歸檔後持續核對。

## [3.111.0-rc841] - 2026-10-02（未發布）

### Fixed
- 多幣種權益帳本的非資本流水改按原幣精確核對，不再要求不參與淨值中和的交易/費用流水提供歷史折算；外部注資/提現仍必須提供及時且可追溯的估值證據。

## [3.111.0-rc840] - 2026-10-02（未發布）

### Changed
- Bitget Spot 多資產權益估值改用單次全市場 ticker 快照，避免逐資產行情請求造成不同時點價格混算；仍要求每個非零資產有唯一、有效的直接 USDT 交易對。

## [3.111.0-rc839] - 2026-10-02（未發布）

### Fixed
- Bitget Spot 账户净值按全部非零币种余额及对应 `ASSETUSDT` 现货行情估值，行情缺失、币种重复或余额无效时拒绝生成部分权益样本。

## [3.111.0-rc838] - 2026-10-02（未發布）

### Fixed
- 提現歷史金額、手續費與淨額改用每筆記錄的幣種顯示；缺失/非法幣種或非有限金額不再偽裝成 USDT 金額。

## [3.111.0-rc837] - 2026-10-02（未發布）

### Fixed
- Phemex 新增遍歷 perpetual 產品目錄的帳戶級活動訂單快照，涵蓋 New、PartiallyFilled、Untriggered；產品目錄或任一 symbol 訂單回包不完整時 fail-closed。

## [3.111.0-rc836] - 2026-10-02（未發布）

### Fixed
- Crypto.com 新增跨全部合約的帳戶級活動訂單快照；缺失/空值列表、未知狀態、無效訂單身份/數量及重複 ID 均 fail-closed。

## [3.111.0-rc835] - 2026-10-02（未發布）

### Fixed
- KuCoin Futures 新增帳戶級活動訂單與未觸發 stop 訂單全 symbol 分頁快照；分頁計數變化、缺失欄位、無效/重複訂單身份時 fail-closed。

## [3.111.0-rc834] - 2026-10-02（未發布）

### Fixed
- Bitfinex 活動訂單查詢新增無 symbol 的帳戶級快照；校驗訂單 ID、symbol、剩餘/原始數量及重複 ID，異常回包 fail-closed。

## [3.111.0-rc833] - 2026-10-02（未發布）

### Fixed
- MEXC Futures 以官方账户级未完成订单计数核验空仓准入，覆盖限价、止盈止损、计划单和跟踪单；缺失/不一致计数或存在任一挂单时 fail-closed。此接口仅用于确认空单，不提供订单明细。

## [3.111.0-rc832] - 2026-10-02（未發布）

### Fixed
- Funding Carry 與 Funding Perp Spread 新增 BitMEX 全品種账户级掛單快照；按 500 条上限完整分页，分页/身份/订单字段异常时拒绝放行。

## [3.111.0-rc831] - 2026-10-02（未發布）

### Fixed
- Funding Carry 與 Funding Perp Spread 新增 Deribit 跨幣種、跨品種账户级掛單快照；读取前确保认证 token 就绪，并拒绝缺失结果、重复订单身份和未知状态。

## [3.111.0-rc830] - 2026-10-02（未發布）

### Fixed
- Funding Carry 與 Funding Perp Spread 新增 Kraken Futures 全合約帳戶掛單快照；按官方 `openorders` 回包字段解析并拒絕不完整/重复/未知状态，避免旧字段映射将委托量误读为零。

## [3.111.0-rc829] - 2026-10-02（未發布）

### Fixed
- Funding Carry 與 Funding Perp Spread 新增 BingX 永續全交易對活動委託快照；不帶 symbol 查詢當前掛單，缺失/null 列表、重複訂單身份或未知方向/狀態時拒絕開倉。

## [3.111.0-rc828] - 2026-10-02（未發布）

### Fixed
- Funding Carry 與 Funding Perp Spread 新增 Bitget 合約三種 productType 的全品種活動委託查詢，以及現貨 normal/TPSL 全交易對查詢；完整遍歷分頁，身份或游標證據不完整時拒絕開倉。

## [3.111.0-rc827] - 2026-10-02（未發布）

### Fixed
- Funding Carry 與 Funding Perp Spread 新增 Gate 合約及現貨帳戶級活動委託快照；合約遍歷指定結算錢包全部合約，現貨遍歷 spot/margin/cross_margin/unified 全交易對分頁，快照不完整或無效時拒絕開倉。

## [3.111.0-rc826] - 2026-10-02（未發布）

### Fixed
- Funding Carry 與 Funding Perp Spread 的帳戶級掛單快照新增 OKX SWAP、SPOT 與 MARGIN 市場全品種查詢；依訂單 ID 完整翻頁，null/missing data 或分頁不前進時拒絕開倉。

## [3.111.0-rc825] - 2026-10-02（未發布）

### Fixed
- Funding Carry 與 Funding Perp Spread 的帳戶級掛單快照新增 Bybit 線性合約（USDT/USDC 結算）與現貨支援，並完整讀取 cursor 分頁；缺失或 null 訂單列表視為未知狀態並拒絕開倉。

## [3.111.0-rc824] - 2026-10-02（未發布）

### Fixed
- Funding Carry 與 Funding Perp Spread 的空倉准入及新開倉檢查改用帳戶級活動委託快照；Binance futures、spot、cross-margin 已接入全交易對查詢。持倉中的減倉仍保留本策略交易對核驗；未提供帳戶級快照能力的交易所拒絕啟動空倉策略或新開倉。

## [3.111.0-rc823] - 2026-10-02（未發布）

### Fixed
- 啟動風險恢復區分策略 owner 名稱與執行類型，納入 DCA Enhanced 及 Combo 的 DCA、Martingale、Trend、Mean Reversion 子策略持倉；名稱、類型、持久化成交意圖或訂單身份不匹配時仍阻斷開倉。

## [3.111.0-rc822] - 2026-10-02（未發布）

### Fixed
- 馬丁策略恢復時按方向逐層核驗已結算入場身份並納入共用曝光賬本；未決委託、平倉狀態或身份不足時維持開倉阻斷。

## [3.111.0-rc821] - 2026-10-02（未發布）

### Fixed
- DCA 永續策略恢復持倉時，逐層核驗已結算入場委託身份並併入共用曝光賬本；未決層、平倉中狀態或缺少訂單身份時維持開倉阻斷。

## [3.111.0-rc820] - 2026-10-02（未發布）

### Fixed
- Trend、Mean Reversion、Momentum 的持倉快照保存入場訂單身份；啟動時以 owner-scoped 意圖、訂單賬本及交易所持倉交叉核對後，才將信號策略持倉納入共用曝光賬本。舊快照或未決訂單缺乏核實身份時保持開倉阻斷。

## [3.111.0-rc819] - 2026-10-02（未發布）

### Fixed
- 趨勢、均值回歸及動量策略在缺少持久化運行態存儲時拒絕啟動；恢復/保存 helper 不再把存儲缺失靜默視為空策略狀態。

## [3.111.0-rc818] - 2026-10-02（未發布）

### Fixed
- Funding Carry 與雙永續跨所策略每個週期均檢查活動委託；持倉相同或為零不能再掩蓋外部掛單，委託快照錯誤、nil 或非空時停止核賬與交易。

## [3.111.0-rc817] - 2026-10-02（未發布）

### Fixed
- 運行期持倉對賬逐筆核實交易所活動委託是否對應當前 Bot 的精確持久意圖；外部或無法歸屬的委託即使當下持倉數量相同也會保持開倉封鎖。

## [3.111.0-rc816] - 2026-10-02（未發布）

### Fixed
- K 線內回測 tick 時間戳改按相鄰 K 線實際跨度生成；拒絕空 K 線資料與每根少於四個 tick 的無效模擬配置。

## [3.111.0-rc815] - 2026-10-02（未發布）

### Fixed
- 修正 K 線內 OHLC 模擬路徑未到達收盤價的插值，使每根 K 線最後一個模擬 tick 精確落在 Close。

## [3.111.0-rc814] - 2026-10-02（未發布）

### Fixed
- K 線內回測使用買高賣低的滑點成交價，逐筆記錄並彙總滑點損失；權益改於 tick 策略動作與成交後取樣，避免漏記最後一筆正常平倉。

## [3.111.0-rc813] - 2026-10-02（未發布）

### Fixed
- K 線內回測器在期末強制平倉後同步最後權益點，確保期末平倉手續費計入收益率與風險指標。

## [3.111.0-rc812] - 2026-10-02（未發布）

### Fixed
- DCA 現貨平倉支援有逐筆依據的基礎幣手續費：分開記錄毛賣出量與額外消耗庫存量，按消耗數量分攤持倉成本；重啟補賬核對基礎幣費游標，缺少/矛盾證據仍阻斷記賬。

## [3.111.0-rc811] - 2026-10-02（未發布）

### Fixed
- 日盈虧拆解不再重複扣除現貨基幣手續費：該費用已反映在實際庫存變化中；總手續費明細仍保留，並另示淨盈虧公式實際扣減額。

## [3.111.0-rc810] - 2026-10-02（未發布）

### Fixed
- 盈利摘要按账户范围及交易对核验资金费覆盖；覆盖不完整时将净盈利与对应周期标记为未验证，前端不再展示不完整资金费净额；账户 USDT 期货 PnL 流超过验证上限时拒绝返回截断结果。

## [3.111.0-rc809] - 2026-10-02（未發布）

### Fixed
- Bot 停止時取消普通期貨、資金費套利及雙永续套利的資金費同步；資金費套利的跨倉利息同步亦隨 Runtime 一同停止。

## [3.111.0-rc808] - 2026-10-02（未發布）

### Fixed
- 每個普通期貨 Bot 均啟動獨立資金費收入同步，修復原先僅首個 Runtime 同步導致多交易對盈利漏記的問題。

## [3.111.0-rc807] - 2026-10-02（未發布）

### Fixed
- 利潤趨勢 API 明示數據口徑；圖表將原「總盈利」改為扣除已記錄手續費的累計交易盈虧，並明確提示未含資金費收入及跨倉利息成本。

## [3.111.0-rc806] - 2026-10-02（未發布）

### Fixed
- 統計頁最大回撤金額同步顯示 API 核驗的計價幣種；缺少幣種時不展示無單位金額。

## [3.111.0-rc805] - 2026-10-02（未發布）

### Fixed
- 最大回撤金額明確標記為帳戶採樣器統一提供的 USDT，不再錯用交易對計價幣；補充 USDC 合約場景的 API 回歸測試。

## [3.111.0-rc804] - 2026-10-02（未發布）

### Fixed
- 最大回撤優先使用帳戶範圍的完整小時權益序列計算，僅以沒有小時樣本的日期使用日快照回補；API 明示採樣來源，避免把低頻日終點誤當成完整盤中回撤。

## [3.111.0-rc803] - 2026-10-02（未發布）

### Fixed
- 每小時账户權益採樣不再依賴單一交易對的持倉快照核驗；持倉快照失效時仍保存獨立核驗的帳戶權益，同時繼續拒絕該交易對的市場快照。零權益作為真實樣本保留，可正確計算全額回撤。

## [3.111.0-rc801] - 2026-10-02（未發布）

### Fixed
- 最大回撤改為使用同一帳戶範圍的實際權益樣本計算；缺少至少兩個有效權益樣本時不展示，且不再把已實現策略盈虧或未核實的日內回撤標示為已驗證。

## [3.111.0-rc800] - 2026-10-02（未發布）

### Fixed
- 動態資金分配按策略啟動時的固定分配本金比較盈虧比例；沒有可靠本金基線時不使用絕對盈虧評分。

## [3.111.0-rc799] - 2026-10-02（未發布）

### Fixed
- BingX 改用 v3 帳戶餘額回應，按結算幣種透傳餘額、淨權益及可用保證金；缺少對應幣種時拒絕帳戶快照。

## [3.111.0-rc798] - 2026-10-02（未發布）

### Fixed
- 修正 WOO X 帳戶 API 駝峰欄位解析，並以 API 回傳的 `freeCollateral` 作為可用餘額。

## [3.111.0-rc797] - 2026-10-02（未發布）

### Fixed
- Huobi USDT 合約帳戶使用 API 回傳的保證金資產單位；缺少單位或帳戶資料時拒絕提供權益快照。

## [3.111.0-rc796] - 2026-10-02（未發布）

### Fixed
- Kraken 合約帳戶與 Poloniex 現貨 USDT 子餘額透傳 API 幣種證據，供共享錢包資金核驗驗證單位。

## [3.111.0-rc795] - 2026-10-02（未發布）

### Fixed
- WhiteBIT 抵押帳戶 USDT 權益透傳幣種證據，供共享錢包資金核驗驗證。

## [3.111.0-rc794] - 2026-10-02（未發布）

### Fixed
- KuCoin 合約帳戶權益透傳 API 回傳的結算幣種，供共享錢包資金核驗驗證單位。

## [3.111.0-rc793] - 2026-10-02（未發布）

### Fixed
- Bitkub 現貨帳戶權益透傳選出的 THB 計價單位，供共享錢包資金核驗驗證。

## [3.111.0-rc792] - 2026-10-02（未發布）

### Fixed
- Coins.ph 現貨帳戶權益透傳 API 指定的 Token 計價幣種，供資金核驗驗證單位。

## [3.111.0-rc791] - 2026-10-02（未發布）

### Fixed
- XT.COM 帳戶權益透傳 API 選出的 USDT 餘額單位，供共享錢包資金核驗驗證。

## [3.111.0-rc790] - 2026-10-02（未發布）

### Fixed
- AscendEX 帳戶權益透傳 API 選出的 USDT 資產單位，讓共享錢包資金核驗能驗證餘額幣種。

## [3.111.0-rc789] - 2026-10-02（未發布）

### Fixed
- Crypto.com 帳戶權益透傳 API 回傳的幣種證據，空帳戶摘要改為明確報錯，避免錯誤換算或執行時 panic。

## [3.111.0-rc788] - 2026-10-02（未發布）

### Fixed
- 帳戶保證金權益若以交易對基礎資產計價，僅在帳戶幣種與基礎資產、目標幣種與市場報價幣均有明確匹配時，才用該交易對即時價格換算；補充 BitMEX XBt→BTC 正規化、Deribit 結算幣與 Phemex BTC 權益標記，拒絕未驗證幣種或換算價格。

## [3.111.0-rc787] - 2026-10-02（未發布）

### Fixed
- 普通 Bot、Funding Carry 與 FundingPerpSpread 的衍生品錢包預算核驗改用計價幣一致的帳戶保證金權益，而非會隨持倉/掛單下降的可用保證金；缺失權益或幣種證據時拒絕開倉。現貨仍需核算已買入基幣庫存價值。

## [3.111.0-rc786] - 2026-10-02（未發布）

### Fixed
- Funding Carry 各開倉腿與 FundingPerpSpread 配對開倉，在下單前核驗共享 SQL 錢包餘額樣本新鮮度及全 Bot 預留總額；核驗不可用時拒絕開倉，平倉流程不受影響。

## [3.111.0-rc785] - 2026-10-02（未發布）

### Fixed
- 普通 Bot 每筆開倉前查驗共享資料庫中的全帳戶錢包預留及餘額新鮮度；樣本過期、預留超額或核驗失敗時拒絕開倉，保護性平倉不受影響。

## [3.111.0-rc784] - 2026-10-02（未發布）

### Fixed
- 錢包餘額查詢改用共享資料庫發放的單調請求代次排序，並以代次表中的餘額作為預留核准依據；較早請求即使因跨節點時鐘偏差或網路延遲而較晚返回，也不能覆蓋新查詢，舊版相容表寫入亦不會改變新版本核准值。

## [3.111.0-rc783] - 2026-10-02（未發布）

### Fixed
- 帳戶錢包餘額快照以查詢發起時間排序，而非響應完成時間；較早發起但延遲返回的高餘額不得覆蓋後續查得的低餘額，雙腿共用錢包時最低餘額與其觀測時間保持配對。

## [3.111.0-rc782] - 2026-10-02（未發布）

### Fixed
- 普通 Bot、Funding Carry 與雙永續策略運行期間每分鐘重新核驗其全部帳戶錢包資金預留；餘額讀取失敗或聚合預留超過最新餘額時阻斷新開倉，並撤銷可管理的自有開倉委託，僅在重新核准後解除。

## [3.111.0-rc781] - 2026-10-02（未發布）

### Fixed
- FundingPerpSpread 最終開倉入口要求兩腿均已核實空倉；拒絕重複增加整筆配置名義金額，避免重複呼叫突破單策略資金上限。

## [3.111.0-rc780] - 2026-10-02（未發布）

### Fixed
- 即使可用餘額下降導致新的資金預留申請被拒，也獨立提交較新的餘額觀測；避免觀測與預留共用事務回滾後，舊高餘額再次放行超額承諾。

## [3.111.0-rc779] - 2026-10-02（未發布）

### Fixed
- 帳戶錢包資金預留持久化餘額觀測順序；較早發起但延遲提交的高餘額快照不得覆蓋較新低餘額，並以最新有效觀測值核准聚合預留。

## [3.111.0-rc778] - 2026-10-02（未發布）

### Changed
- CI 與獨立發版驗證新增 `go vet ./...` 及 execution/order/position/risk/storage 核心包 race 測試；發版構建必須等待同一 SHA 的靜態分析、競態與既有測試全部通過。

## [3.111.0-rc777] - 2026-10-02（未發布）

### Fixed
- 每次取得或更新帳戶錢包資金預留時，均以序列化交易核對保留中的本 Bot 預算及其他 Bot 預算不超過最新可用餘額；餘額下降後拒絕不安全重啟，同時保留既有預留以免其他 Bot 重用。

## [3.111.0-rc776] - 2026-10-02（未發布）

### Fixed
- Binance 現貨成交回報校驗本次成交量與累計成交增量；發現漏成交時標記手續費覆蓋不完整，終態補查僅入賬 REST 總額扣除已由推送入賬的部分，避免費用低估或重複計費。

## [3.111.0-rc775] - 2026-10-02（未發布）

### Fixed
- 優化器成本輔助函數只將零值解釋為默認費率/滑點；負值保留到入口校驗並拒絕，不再被預設成本掩蓋。

## [3.111.0-rc774] - 2026-10-02（未發布）

### Fixed
- 網格回測及優化器拒絕負費率/滑點、超過 100% 的費率與不小於 100% 的滑點，避免無效成本設定被默認值吞掉或產生非正成交價。

## [3.111.0-rc773] - 2026-10-02（未發布）

### Fixed
- 通用回測器在末根強制平倉後更新最終權益點，將平倉手續費與滑點納入最終資金及收益率，避免 walk-forward 下一折本金偏高。

## [3.111.0-rc772] - 2026-10-02（未發布）

### Fixed
- Walk-forward 樣本外各折改以實際複利後資金重跑訓練與測試，不再把初始本金回測結果線性放大；避免最低下單量、手續費與資金依賴型策略被錯誤縮放。

## [3.111.0-rc771] - 2026-10-02（未發布）

### Fixed
- 盈利摘要識別非 Binance 的現貨槓桿 Bot；該場所在尚無可核驗利息賬本時，淨利完整性標記為不完整，避免只因跳過該場就誤報完整。

## [3.111.0-rc770] - 2026-10-02（未發布）

### Fixed
- 盈利摘要扣除跨倉利息帳本中可核驗的 USDT 估值成本，並回傳覆蓋完整性；完整歷史未覆蓋或存在未估值費用時不把部分數字標成完整淨利，介面同步顯示缺口及已核驗成本。

## [3.111.0-rc769] - 2026-10-02（未發布）

### Added
- 跨倉利息帳本新增 USDT 歷史估值與來源分鐘，按資產及分鐘批量取得 Binance 1 分鐘收盤價並核對利息×匯率；缺價時明確標記未估值，只有已核對本金歸屬的 Bot 分攤才帶入對應估值。

## [3.111.0-rc768] - 2026-10-02（未發布）

### Fixed
- 跨倉利息入庫前依本金/利息 `DECIMAL(30,12)`、利率 `DECIMAL(30,16)` 規格正規化並做回讀核驗；正數若低於可持久化精度則拒絕推進同步，避免 MySQL 舍入造成整頁同步失敗或費用被靜默歸零。

## [3.111.0-rc767] - 2026-10-02（未發布）

### Fixed
- 按 MySQL `DECIMAL(30,12)` 精度計算跨倉利息 Bot 分攤，將舍入殘差留給最後一個 Bot，確保各 Bot 金額可穩定讀回且總額守恆；補充循環小數及 MySQL 可選集成回歸測試。

## [3.111.0-rc766] - 2026-10-02（未發布）

### Fixed
- Funding Carry 看板的 Bot 狀態表不再將帳戶/交易對級毛資金費重複呈現在每個 Bot 行，並明確列出 Bot ID；資金費歷史 API 附帶毛收入統計口徑，避免誤讀為單一策略淨收益；總覽仍按帳戶與交易對去重統計。

## [3.111.0-rc765] - 2026-10-02（未發布）

### Fixed
- 跨倉利息僅在同帳戶全部 Funding Carry Bot 的同幣種本金可與 Binance 按期計息記錄核對一致時，才按本金比例持久化歸屬；外部負債、未知敞口、轉換扣費及借入即時計息均保留為帳戶級記錄，不推進不安全的策略歸屬。

## [3.111.0-rc764] - 2026-10-02（未發布）

### Fixed
- Funding Carry 借還事件綁定不可逆保證金帳戶範圍並在重啟時拒絕帳戶範圍變更；新增按策略查詢全部 Bot 級持久化運行狀態的存儲能力，供後續帳戶負債核對使用。

## [3.111.0-rc763] - 2026-10-02（未發布）

### Fixed
- Funding Carry 反向借還款在策略落盤前按交易 ID回查 Binance，核實服務端時間、資產、金額及 CONFIRMED 狀態；未能精確驗證即鎖定敞口。

## [3.111.0-rc762] - 2026-10-02（未發布）

### Fixed
- 跨倉利息同步拒絕缺少 `rawAsset` 的記錄，避免無法確認原始負債幣種時仍寫入可被誤用的完整覆蓋水位。

## [3.111.0-rc761] - 2026-10-02（未發布）

### Fixed
- Funding Carry 反向策略將已確認的借幣與還幣流水追加保存於 Bot 級運行狀態；平倉保留事件歷史，無法持久化已確認還幣時鎖定敞口供人工核對。

## [3.111.0-rc760] - 2026-10-02（未發布）

### Fixed
- Funding Carry 反向持倉持久化交易所借幣流水 ID 與借入時間，支援後續利息成本歸屬核對；舊狀態仍可讀取，平倉會清除借幣身份。

## [3.111.0-rc759] - 2026-10-02（未發布）

### Added
- 增加 Binance 現貨槓桿跨倉利息歷史全量分頁採集、帳戶/資產級冪等流水與完整性覆蓋水位；保留扣費資產及原始負債資產，校驗分頁完整性，不偽造交易對歸屬。

## [3.111.0-rc758] - 2026-10-02（未發布）

### Fixed
- Funding Carry 反向持倉同步按 Bot 所有本金核對、另行辨識已累計利息；平倉買回及償還本金與實際利息，避免計息後被錯判外部負債而鎖死。

## [3.111.0-rc757] - 2026-10-02（未發布）

### Fixed
- 將 WebUI 應用版本同步至後端版本，避免前後端顯示及診斷版本不一致。

## [3.111.0-rc756] - 2026-10-02（未發布）

### Test
- 為盈利提取 API 回歸測試成交補齊明確 Bot 歸屬，與最新提取核算安全條件一致。

## [3.111.0-rc755] - 2026-10-02（未發布）

### Security
- 提取核算要求完整期貨成交歷史均歸屬同一個非空 Bot；存在未標記或多 Bot 成交時拒絕手動與自動劃轉，避免帳戶級資金費和成交損益被錯誤歸給單一策略。

## [3.111.0-rc754] - 2026-10-02（未發布）

### Security
- 提取核算若區間內含現貨成交，因現有核算未涵蓋現貨腿已實現損益與費用，將拒絕手動或自動劃轉，避免以期貨單腿結果冒充策略淨利。

## [3.111.0-rc753] - 2026-10-02（未發布）

### Changed
- Funding Carry 看板不再展示以帳戶級資金費毛收入推算的年化收益率，並明確標示 API 與畫面統計口徑不含交易成本且無法區分同帳戶手動交易。

## [3.111.0-rc752] - 2026-10-02（未發布）

### Fixed
- Funding Carry 停止時現貨平倉若執行回報、部分成交或意圖結算未能確認，會持久鎖定未核實敞口，避免帶著未解決的訂單意圖恢復運行。

## [3.111.0-rc751] - 2026-10-02（未發布）

### Fixed
- 將開倉限價允許的最差不利價格偏移納入資金費回收期成本門檻；未來平倉滑點與資金費率變動仍無法預估。


## [3.111.0-rc750] - 2026-10-02（未發布）

### Fixed
- Funding Carry 開倉前依計畫數量讀取現貨與合約雙邊深度，估算完整往返的價差/吃單成本並納入手續費回收期；訂單簿異常、深度不足或淨收益無法在期限內覆蓋成本時拒絕開倉。
- 建倉頁說明回收期估算使用當前盘口快照，未來滑點及資金費率變化仍不保證。

## [3.111.0-rc749] - 2026-10-02（未發布）

### Fixed
- Funding Carry 持倉退出判斷改用實際結算週期歸一後的 8 小時資金費率，避免小時/日結算市場因原始週期費率與退出閾值口徑不同而過早或延遲平倉。

## [3.111.0-rc748] - 2026-10-02（未發布）

### Fixed
- Funding Carry 開倉前按配置手續費率估算雙腿往返交易成本，要求正向及扣除借幣利息後的反向淨資金費能在設定期限（預設 30 天）內覆蓋手續費；手續費率缺失或無效時拒絕開倉。
- Funding Carry 建倉頁增加手續費回收期限設定，並說明估算未涵蓋滑點及費率變化。

## [3.111.0-rc747] - 2026-10-02（未发布）

### Fixed
- Bitget/OKX/KuCoin 从合约行情或资金费率接口读取当前结算周期，Huobi 按官方合约规则标注 8 小时周期；周期缺失或非法仍会拒绝新开仓。

## [3.111.0-rc746] - 2026-10-02（未发布）

### Fixed
- Bybit FundingInfo 填入 ticker 返回的实际 funding interval，支持 Funding Carry 对 Bybit 费率进行 8 小时归一；缺失/非法周期明确报错，避免估猜。

## [3.111.0-rc745] - 2026-10-02（未发布）

### Fixed
- Funding Carry 正反向开仓费率门槛统一归一为 8 小时口径；结算周期未知、标的错误或费率无效时拒绝开仓，避免跨交易所不同周期的费率直接比较。

## [3.111.0-rc744] - 2026-10-02（未发布）

### Fixed
- Funding Carry 反向开仓先核验借币成本和资金费净收益，再检查/补足期货保证金，避免不合格信号先触发资金划转；非有限 `margin_interest_max` 不再放宽上限。

## [3.111.0-rc743] - 2026-10-02（未发布）

### Fixed
- Funding Carry 反向开仓比较归一化后的 8 小时负资金费与借币利息；结算周期未知或资金费收益不覆盖借币成本时拒绝开仓。

## [3.111.0-rc742] - 2026-10-02（未发布）

### Fixed
- Funding Carry 反向开仓前校验 Binance 下一小时借币利率，按日化估算超过 `margin_interest_max` 或无法查询时拒绝借币。

## [3.111.0-rc741] - 2026-10-02（未发布）

### Fixed
- Funding Carry 在提交现货到期货的自动保证金划转前先持久化进行中意图；进程中断或结果不确定时恢复不会重复补款。

## [3.111.0-rc740] - 2026-10-02（未发布）

### Fixed
- Binance 期货内部转账尝试后立即失效账户余额缓存（包括回执错误），避免其他策略继续读取转账前快照。

## [3.111.0-rc739] - 2026-10-02（未发布）

### Fixed
- Funding Carry 在交易所提供新鲜账户快照时绕过余额缓存核验划转前后期货 USDT 可用额，避免旧缓存重复归集或将成功入金误判为失败。

## [3.111.0-rc738] - 2026-10-02（未发布）

### Fixed
- Funding Carry 利润归集在调用交易所前先持久化进行中意图；进程若在转账结果核验前退出，重启将失败关闭而不会再次划转。

## [3.111.0-rc737] - 2026-10-02（未发布）

### Fixed
- Funding Carry 利润归集在提交结果不确定或划转后余额无法核实时会持久锁定自动交易；仅在期货保护资金与现货到账均核验后确认完成，防止重复归集或侵蚀保证金。

## [3.111.0-rc736] - 2026-10-02（未发布）

### Fixed
- Funding Carry 自动划转前若余额读取返回时 context 已取消，会中止流程且不提交转账，避免基于过期快照移动资金。

## [3.111.0-rc735] - 2026-10-02（未发布）

### Fixed
- Funding Carry 自动划转提交结果不确定或划转后余额无法核实时，持久锁存未知状态并禁止再次划转，避免超时重试造成重复转账。

## [3.111.0-rc734] - 2026-10-02（未发布）

### Fixed
- Funding Carry 关闭流程在持仓或现货余额快照失败时锁存未知敞口，不允许后续周期沿用旧归属继续交易。

## [3.111.0-rc733] - 2026-10-02（未发布）

### Fixed
- Funding Carry 的现货余额查询失败或响应晚于 context 结束时，持久锁存未知敞口，阻止后续交易继续使用旧库存状态。

## [3.111.0-rc732] - 2026-10-02（未发布）

### Fixed
- 策略持仓快照查询在调用前及返回后检查 context；超时/取消后返回的快照不再被当作开仓、恢复或资金释放证据。

## [3.111.0-rc731] - 2026-10-02（未发布）

### Fixed
- Funding Carry 与双永续策略的持仓核验拒绝空交易对或跨交易对的持仓行，避免把未归属快照用于恢复、平仓或释放资金预留。

## [3.111.0-rc730] - 2026-10-02（未发布）

### Fixed
- 账户资金预留释放的期货仓位/委托核验要求每行交易对与目标完全匹配；空交易对或跨交易对响应不会再被当作空仓证据。

## [3.111.0-rc729] - 2026-10-02（未发布）

### Fixed
- 停机平仓前校验交易所持仓方向与通用有符号数量一致；SHORT 正数量、LONG 负数量或未知方向均失败关闭，不提交可能反向开仓的订单。

## [3.111.0-rc728] - 2026-10-02（未发布）

### Fixed
- 网格现货基础币手续费事件触发核账后，锁存该订单的待核账状态并持久化；后续缺少手续费字段的部分/终态回报不能推进成交游标或释放持仓槽位。
- 运行态 v4→v5 迁移保守锁定已有 UNKNOWN 现货活动委托，避免升级后旧快照通过后续回报绕过费用核账。

## [3.111.0-rc727] - 2026-10-02（未发布）

### Fixed
- 增加网格现货卖出成交携带基础币手续费时保留持仓与成交游标、进入核账锁的回归保护；该类费用当前不支持自动经济记账。

## [3.111.0-rc726] - 2026-10-02（未发布）

### Fixed
- 网格成交回报的基础币手续费数量无效或超出已成交数量时，暂停账本推进并锁定待核账；暂不支持的市场/方向也不再静默忽略该费用。

## [3.111.0-rc725] - 2026-10-02（未发布）

### Fixed
- DCA 启动前必须找到与实际交易所匹配的有限费率配置；未知费率不再按零手续费估算净收益，避免止盈阈值过早触发。

## [3.111.0-rc724] - 2026-10-02（未发布）

### Fixed
- 增强 DCA 回测平仓遇到部分成交时保留未成交数量，并使用上一根 K 线收盘价续挂，避免剩余仓位失去退出意图。

## [3.111.0-rc723] - 2026-10-02（未发布）

### Fixed
- `dca_enhanced` 回测改用独立分层策略，遵循 ATR 间距、安全单递增、趋势/瀑布过滤及首层/尾层/全仓/追踪止盈与止损；延后一根 K 线撮合信号，并按引擎手续费与卖出滑点估算净收益。K 线 OHLC 路径仍是近似，结果不代表实盘表现。

## [3.111.0-rc722] - 2026-10-01（未发布）

### Fixed
- DCA 回测拒绝非有限/越界资金、费率与滑点参数，以及空值、非正价格或时间乱序的行情数据，避免静默生成失真的回测结果。

## [3.111.0-rc721] - 2026-10-01（未发布）

### Fixed
- DCA 追踪止盈激活状态与回撤峰值在激活/创出新高时持久化，进程重启后继续使用同一退出状态。

## [3.111.0-rc720] - 2026-10-01（未发布）

### Fixed
- DCA 止盈、追踪止盈与止损改用扣除已确认开仓手续费及配置估算平仓手续费后的收益率判断，避免毛收益触发误报净止盈。

## [3.111.0-rc719] - 2026-10-01（未发布）

### Fixed
- DCA 开仓及清仓在发出交易所请求前持久化客户端订单身份；超时、响应丢失或进程重启时按 ClientOrderID 对账，未知结果期间拒绝重复开仓/平仓。

## [3.111.0-rc718] - 2026-10-01（未发布）

### Fixed
- DCA 基础单和安全单将待成交请求数量与已成交持仓分开持久化；恢复兼容旧版待成交快照并保留活动订单，避免重启恢复失败或把请求量误作库存。

## [3.111.0-rc717] - 2026-10-01（未发布）

### Fixed
- DCA 只接受有限正数市场价格；校验价格/数量精度舍入和安全单递增金额，拒绝非有限或溢出订单参数，避免异常数值进入下单路径。

## [3.111.0-rc716] - 2026-10-01（未发布）

### Fixed
- DCA 运行前校验层数、金额、ATR、价格间距、止盈止损和瀑布暂停配置；非法/非有限参数阻止策略初始化，避免负容量 panic 或异常仓位参数继续交易。

## [3.111.0-rc715] - 2026-10-01（未发布）

### Fixed
- DCA 策略市场 API 不再宣传定时定额买入或低风险，参数、特性和多语言展示统一指向实际 ATR 分层 DCA 引擎。

## [3.111.0-rc714] - 2026-10-01（未发布）

### Fixed
- 趋势跟踪与均值回归模板及 Bot 多策略编辑器改用实际运行时参数；趋势/均值周期正确读取 JSON 数值，新增回归测试与中英文参数文案。

## [3.111.0-rc713] - 2026-10-01（未发布）

### Fixed
- 修正旧版 DCA、RSI 动量和马丁格尔模板及 Bot 多策略编辑器中的虚假定时/未消费参数，全部对齐至实际运行时字段；动量表单文案改为 i18n。

## [3.111.0-rc712] - 2026-10-01（未发布）

### Fixed
- Bot runtime 对未知、重复或无法映射的策略类型启动失败关闭，避免静默回退到基础网格。
- 修正马丁格尔与 RSI 动量内置模板，改用已实现的运行时策略及其真实参数；动量 RSI 周期可正确读取 JSON 数值。
- 将定期 DCA 与网格+DCA 模板对齐到 ATR 分层 DCA 增强运行时，移除不会执行的定时定投参数，并明确其真实行为。
- 纯网格模板的价格间距/单笔金额写入 Bot 实际交易字段，移除未接入 runtime 的网格策略参数表单。

## [3.111.0-rc711] - 2026-10-01（未发布）

### Fixed
- Bot 创建向导按真实策略 ID 识别单策略模板，并把单策略/组合模板默认值合并到目标策略配置；组合参数必须声明目标策略，无法路由的模板参数不再静默混入错误层级。

## [3.111.0-rc710] - 2026-10-01（未发布）

### Fixed
- ETH 网格+趋势模板不再展示或暗示未接入的止盈/止损阈值；明确该模板只组合策略，风险阈值须单独配置，并移除不会传入策略运行时的模板参数。

## [3.111.0-rc709] - 2026-10-01（未发布）

### Fixed
- Redis 分布式锁拒绝零或负 TTL，避免获取时创建永不过期的锁，或用非正时长续期。

## [3.111.0-rc708] - 2026-10-01（未发布）

### Fixed
- Redis 分布式锁在本地租约释放前保留 key 所有权记录，避免租约过期后同一实例重获 key，继而被旧调用的延迟 Unlock 提前释放。

## [3.111.0-rc707] - 2026-10-01（未发布）

### Fixed
- 移除未接入运行时的 Bot 级止损/止盈/追踪止损控件，并从保存 payload 中排除旧字段，避免界面让用户误以为保护已生效；保留真正生效的网格风控入口，不自动迁移旧值。

## [3.111.0-rc706] - 2026-10-01（未发布）

### Fixed
- 运行时网格风控更新复用统一阈值校验；无效值拒绝应用，底层无错误返回接口保留最后有效配置并封锁开仓，直到有效更新恢复。

## [3.111.0-rc705] - 2026-10-01（未发布）

### Fixed
- 回放交易所使用显式空持仓快照表示初始空仓，兼容生产初始化对 nil/未知持仓快照的失败关闭要求。

## [3.111.0-rc704] - 2026-10-01（未发布）

### Fixed
- Coinbase 失败事件只能把待处理支付转为失败；迟到或重复的失败事件不再把已完成支付降级，未知 charge_id 明确返回错误。

## [3.111.0-rc703] - 2026-10-01（未发布）

### Test
- 增加未知持仓快照启动回归测试，验证初始化返回错误、持续封锁开仓且不写入恢复持仓槽。

## [3.111.0-rc702] - 2026-10-01（未发布）

### Fixed
- 持仓恢复查询失败、nil 快照、方向不符、BOTH 双腿歧义或非法数量时失败关闭；恢复槽位数量设上限，并在价格、分配和保证金计划全部核验后才写入。

## [3.111.0-rc701] - 2026-10-01（未发布）

### Fixed
- 强制持仓同步拒绝“空仓槽位仍有数量”及“有仓槽位数量为零”的矛盾账本，防止权威零持仓快照清理或掩盖异常记录。

## [3.111.0-rc700] - 2026-10-01（未发布）

### Fixed
- 挂买单资金占用逐单验证价格、已成交数量及聚合有限性；损坏订单不再被静默漏算，资金汇总失败关闭。

## [3.111.0-rc699] - 2026-10-01（未发布）

### Fixed
- 常规与关停平仓必须使用有限且方向明确的 Bot 净持仓汇总；数量溢出或 BOTH 持仓腿缺失时拒绝按零仓/错误数量继续。

## [3.111.0-rc698] - 2026-10-01（未发布）

### Fixed
- 网格持仓市值聚合加入有限性/溢出核验；未核验估值不再用于风险门控、资金占用、计划进度或小时/日终快照。

## [3.111.0-rc697] - 2026-10-01（未发布）

### Fixed
- 将交易财务字段校验下沉至共用 SQL 写入入口，覆盖旧版非幂等交易保存接口及其封装。

## [3.111.0-rc696] - 2026-10-01（未发布）

### Fixed
- 幂等交易账本写入拒绝 NaN/Inf 财务字段及负数量/价格，避免异常已实现盈亏、费用或偏差进入持久化交易记录。

## [3.111.0-rc695] - 2026-10-01（未发布）

### Fixed
- 网格实时开仓手续费累加溢出时，在推进成交游标和修改持仓前锁定订单并触发经济对账。

## [3.111.0-rc694] - 2026-10-01（未发布）

### Fixed
- 网格持仓补记开仓手续费前验证累计费用的有限性；加法溢出时不修改持仓账本，并持久化经济对账锁。

## [3.111.0-rc693] - 2026-10-01（未发布）

### Fixed
- 成交手续费、名义金额与基础币手续费汇总拒绝溢出或超出成交数量的输入；无效补查结果触发持久账本对账锁，不污染持仓费用。

## [3.111.0-rc692] - 2026-10-01（未发布）

### Fixed
- 手续费折算拒绝 NaN/Inf 及基础币手续费换算溢出，避免非有限费用污染持仓与盈亏账本；保留有限返佣的负值语义。

## [3.111.0-rc691] - 2026-10-01（未发布）

### Fixed
- StrategyManager 和 ComboStrategy 为每个接收策略复制订单事件，避免并发或串行广播共享可变的手续费核验字段。

## [3.111.0-rc690] - 2026-10-01（未发布）

### Fixed
- ComboStrategy 汇总并返回子策略订单核账错误，同时继续通知其他子策略，确保同步订单入口不会把未完成核账误报为成功。

## [3.111.0-rc689] - 2026-10-01（未发布）

### Fixed
- 串行化 TrendFollowing、Momentum、MeanReversion 的成交证据核验和持仓入账，防止并发订单回报重复累计手续费。

## [3.111.0-rc688] - 2026-10-01（未发布）

### Fixed
- 串行化 Martingale 成交回报的手续费核验与游标推进，避免并发回报重复计入手续费；已完成入场忽略迟到的旧部分回报。

## [3.111.0-rc687] - 2026-10-01（未发布）

### Fixed
- 串行化 DCA 成交回报的手续费核验与游标推进，防止并发部分/全成交通知按过期成交前缀重复计入手续费；已完成层忽略迟到的旧部分回报。

## [3.111.0-rc686] - 2026-10-01（未发布）

### Fixed
- 自动提现在全部账户分区中先聚合同一凭据作用域/交易所/交易对的启用规则；检测到历史重复时整体拒绝执行，且任一分区规则读取失败即停止本轮。

## [3.111.0-rc685] - 2026-10-01（未发布）

### Fixed
- 提现事务将缺少账户作用域的旧规则及未决流水视为未知归属并失败关闭；自动提现预算聚合也纳入旧分区的无作用域预留。

## [3.111.0-rc684] - 2026-10-01（未发布）

### Fixed
- 提现预留、自动规则冲突检查及手动提现历史核验按不可变账户作用域跨 account_id 分区执行，防止切换当前交易所后重复提款或遗漏未核实流水；为作用域查询补充索引。

## [3.111.0-rc683] - 2026-10-01（未发布）

### Fixed
- Bitget 内部划转金额按 8 位精度向下截断，拒绝无效及截断后为零的金额，避免四舍五入超过提现安全校验额度。

## [3.111.0-rc682] - 2026-10-01（未发布）

### Fixed
- 提现预算核验将窗口内未预留的合约资金转出从已实现利润中扣除；转入仍不计作利润，并严格校验流水身份、USDT 币种与金额方向。

## [3.111.0-rc681] - 2026-10-01（未发布）

### Security
- WebSocket 连接限制为同源 Origin，主状态/日志 WebSocket 额外要求有效会话，降低跨站劫持与未授权数据读取风险。

## [3.111.0-rc680] - 2026-10-01（未发布）

### Security
- 校验 Bot ID 为单一路径组件，拒绝路径分隔符、绝对路径和父目录引用，防止配置导入及文件管理越出专属 Bot 目录。

## [3.111.0-rc679] - 2026-10-01（未发布）

### Fixed
- 配置迁移导入先解析全部 Bot JSON 并校验 bot_id，再在单一数据库事务中写入主配置与 Bot 快照；任一数据库写入失败时整体回滚。

## [3.111.0-rc678] - 2026-10-01（未发布）

### Fixed
- 提现前不再直接信任交易所候选流水；强制刷新并持久化全账户钱包/流水对账结果，核对稳定重叠游标、余额差额及账户范围后才继续按交易对校验可提利润。

## [3.111.0-rc677] - 2026-10-01（未发布）

### Fixed
- 主配置与关联 Bot 配置快照及历史记录现置于同一数据库事务；任一 Bot 快照同步失败时整体回滚，避免配置源分裂。

## [3.111.0-rc676] - 2026-10-01（未发布）

### Fixed
- 交易对启停配置改为复制后持久化，只有主库写入成功才替换内存快照，避免写库失败造成运行配置与持久配置不一致。

## [3.111.0-rc675] - 2026-10-01（未发布）

### Fixed
- 持仓汇总在提供者缺失时不再核验零值；按交易所 NET/对冲方向归一化持仓，仅在方向/数量与本地槽位敞口匹配时采用交易所 PnL。市场价格缺失、偏差异常或单位修正推测时不核验估值/PnL，微量正仓位不再被阈值过滤；前端隐藏未核验金额，全局合计拒绝部分值及溢出。

## [3.111.0-rc674] - 2026-10-01（未发布）

### Fixed
- 全市场持仓汇总复用槽位财务数据验证，异常数据或聚合溢出时保留交易对条目并明确标记不可用；非有限成本价不会进入明细。

## [3.111.0-rc673] - 2026-10-01（未发布）

### Fixed
- 持仓接口拒绝非有限/溢出数量、价格、成本及手续费，避免损坏财务值进入 API 响应或被误标为已核验。

## [3.111.0-rc672] - 2026-10-01（未发布）

### Fixed
- 每日盈亏与资金费接口拒绝空行、重复日期、越界统计、非有限金额及累计溢出，不再错误标为已核验。

## [3.111.0-rc671] - 2026-10-01（未发布）

### Fixed
- 统计接口仅在完整且有限的统计/每日 PnL 有效时标记已核验；交易所维度 PnL 汇总检查身份、范围及数值溢出。

## [3.111.0-rc670] - 2026-10-01（未发布）

### Fixed
- 策略分配接口直接返回已验证的舍入金额，移除最后一处可能溢出的重复乘法舍入。

## [3.111.0-rc669] - 2026-10-01（未发布）

### Fixed
- 单策略资金详情和再平衡预览验证权重、占用、当前/目标金额及差额，拒绝无效值和运算溢出。

## [3.111.0-rc668] - 2026-10-01（未发布）

### Fixed
- 资金使用及分配接口校验交易所余额、委托/持仓占用、策略分配和比例计算，异常或溢出时失败关闭。

## [3.111.0-rc667] - 2026-10-01（未发布）

### Fixed
- 策略资金分配/详情不再把交易所下全部仓位重复归属给每个策略；无策略映射时明确拒绝显示策略级占用。

## [3.111.0-rc666] - 2026-10-01（未发布）

### Fixed
- PnL 诊断的总计、币种分组和日期分组金额统一安全舍入，拒绝无法验证的分组金额。

## [3.111.0-rc665] - 2026-10-01（未发布）

### Fixed
- PnL 诊断拒绝超量、跨账户/市场/计价币、非有限或费用币种不匹配的成交行，并安全累计及舍入诊断金额。

## [3.111.0-rc664] - 2026-10-01（未发布）

### Fixed
- 资金总览校验跨交易所、策略分配及持仓占用计算溢出，估值不完整时清零所有汇总金额。

## [3.111.0-rc663] - 2026-10-01（未发布）

### Fixed
- 资金费套利仪表盘查询失败、非有限值或每日聚合溢出时失败关闭，不再将不完整收益显示为零或成功。

## [3.111.0-rc662] - 2026-10-01（未发布）

### Fixed
- 资金费套利历史复用逐行账户/交易所核验及有限金额舍入，拒绝异常存储行并阻止跨作用域数据返回。

## [3.111.0-rc661] - 2026-10-01（未发布）

### Fixed
- 资金费明细逐行校验账户/交易所作用域，拒绝身份缺失或非有限金额，并采用溢出安全的 8 位小数舍入。

## [3.111.0-rc660] - 2026-10-01（未发布）

### Fixed
- 收益趋势按日/累计金额和费用估算统一采用有限值安全舍入，账本聚合溢出时失败关闭。

## [3.111.0-rc659] - 2026-10-01（未发布）

### Fixed
- 策略盈利列表与详情改用安全分金额舍入，拒绝非有限金额并避免极大有限数乘以 100 溢出。

## [3.111.0-rc658] - 2026-10-01（未发布）

### Fixed
- 自动提现历史预留汇总也将未知或空状态按未终态计入，避免重试计算漏掉异常状态金额。

## [3.111.0-rc657] - 2026-10-01（未发布）

### Fixed
- 提现状态机将所有非终态/未知状态视为未结划转，阻止人工与自动提现越过异常状态，并允许经流水证据人工核账恢复。

## [3.111.0-rc656] - 2026-10-01（未发布）

### Fixed
- 增加真实 SQLite 账本回归测试，确认同交易对存在 unknown 市场流水时，可提现金额必须显示为未核验。

## [3.111.0-rc655] - 2026-10-01（未发布）

### Fixed
- 提现可用额核验不再忽略未知市场类型账本；缺少交易所或交易对身份的盈亏查询行会导致核验失败。

## [3.111.0-rc654] - 2026-10-01（未发布）

### Fixed
- 收益响应区分已核验与未核验的可提金额；历史/资金费/成交覆盖不完整或账目冲突时，界面不再把未知可提余额呈现为已核验的零并允许进入提现。

## [3.111.0-rc653] - 2026-10-01（未发布）

### Fixed
- 提现历史跨策略汇总已提取及待处理金额时检测浮点溢出，拒绝返回失真的财务金额。

## [3.111.0-rc652] - 2026-10-01（未发布）

### Fixed
- 策略盈亏接口拒绝身份缺失、统计越界及非有限值的账本行，避免损坏记录被舍入后作为成功收益返回。

## [3.111.0-rc651] - 2026-10-01（未发布）

### Fixed
- 多交易对持仓不再将交易所级未实现盈亏错误归属给首个交易对；今日策略收益按现货/合约分别聚合，提现选择仅显示可核验的 USDT 合约策略。

## [3.111.0-rc650] - 2026-10-01（未发布）

### Fixed
- 财务摘要金额舍入在超大有限值时避免乘 100 溢出，并拒绝非有限舍入结果。

## [3.111.0-rc649] - 2026-10-01（未发布）

### Fixed
- 财务摘要跨账户与按日聚合拒绝空统计、非有限数值及浮点溢出，避免无效数字进入收益响应。

## [3.111.0-rc648] - 2026-10-01（未发布）

### Fixed
- 财务摘要、策略盈亏、资金费、提现规则/历史与利润趋势在存储不可用时统一返回 503，避免把数据缺失伪装成成功的空结果。

## [3.111.0-rc647] - 2026-10-01（未发布）

### Fixed
- 提现历史存储不可用时返回服务不可用，不再把读取失败伪装成成功的空账本。

## [3.111.0-rc646] - 2026-10-01（未发布）

### Fixed
- 拒绝包含空规则项的自动提现规则替换请求，避免跳过空项后误删该账户全部既有规则。

## [3.111.0-rc645] - 2026-10-01（未发布）

### Fixed
- 自动提现执行器缺少交易所查询回调时安全返回错误，避免 nil 调用导致进程 panic。

## [3.111.0-rc644] - 2026-10-01（未发布）

### Fixed
- 自动提现规则读取遇到损坏行时返回错误而非静默跳过，避免使用不完整规则集继续执行。

## [3.111.0-rc643] - 2026-10-01（未发布）

### Fixed
- DCA 恢复成交游标遇到同时间戳多笔成交时，若游标切分该组则拒绝恢复，避免依赖成交 ID 猜测已入账成交。

## [3.111.0-rc642] - 2026-10-01（未发布）

### Fixed
- DCA 恢复已有部分成交游标时，拒绝缺少成交时间的逐笔记录，避免按成交 ID 猜测历史前缀并错记库存/手续费。

## [3.111.0-rc641] - 2026-10-01（未发布）

### Fixed
- CoinEx 非零资金费用无法由零费率确定收付方向时拒绝计为收入，防止模糊账本抬高提现利润。

## [3.111.0-rc640] - 2026-10-01（未发布）

### Fixed
- 提现 PnL 对同账户/交易对出现未知非空市场类型的成交或资金费失败关闭，避免被 futures 汇总漏掉。

## [3.111.0-rc639] - 2026-10-01（未发布）

### Fixed
- 提现 PnL 按交易所/市场/交易对规范大小写汇总账本，防止大小写混用时遗漏负资金费或成交费用。

## [3.111.0-rc638] - 2026-10-01（未发布）

### Fixed
- 提现 PnL 核算拒绝缺少交易所/账户/市场归属的历史成交，避免遗漏负已实现盈亏而高估可提现利润。

## [3.111.0-rc637] - 2026-10-01（未发布）

### Fixed
- 提现 PnL 核算遇到缺少稳定流水身份或账户/市场归属的历史资金费记录时失败关闭，避免遗漏负资金费导致可提现利润高估。

## [3.111.0-rc636] - 2026-10-01（未发布）

### Test
- 增加 MySQL 毫秒精度 checkpoint 集成回归覆盖，确认同刻手动提款计入窗口而上次自动提款不重复计入。

## [3.111.0-rc635] - 2026-10-01（未发布）

### Fixed
- 自动提现将窗口起点同刻的手动提款计入已用预算，同时排除上次自动提款的同刻 checkpoint 记录，避免时间精度边界下重复划转。

## [3.111.0-rc634] - 2026-10-01（未发布）

### Fixed
- 自动提现预留在账户锁事务内重算同一收益窗口已完成/处理中金额，阻止并发手动提现完成后使用过期预算重复划转。

## [3.111.0-rc633] - 2026-10-01（未发布）

### Fixed
- 订单成交覆盖区间同时拒绝前向与反向跨缺口合并，防止提现把未同步历史误判为完整。

## [3.111.0-rc632] - 2026-10-01（未发布）

### Fixed
- Bybit 订单成交查询消费 `nextPageCursor` 读取完整执行记录；拒绝重复成交/游标及分页安全上限导致的不完整账本。

## [3.111.0-rc631] - 2026-10-01（未发布）

### Fixed
- Binance Margin 对账校验逐笔成交数量之和与订单累计已成交量一致，拒绝空账本或不完整账本被当作完整成交。

## [3.111.0-rc630] - 2026-10-01（未发布）

### Fixed
- Binance Margin 成交核算拒绝订单/交易对/时间/手续费币种身份缺失及 NaN/Inf 金额，避免不完整保证金账本进入还币与收益计算。

## [3.111.0-rc629] - 2026-10-01（未发布）

### Fixed
- Bitget 现货逐笔成交按官方 `idLessThan` 游标完整分页；重复成交或触及分页上限时不再返回不完整账本。

## [3.111.0-rc628] - 2026-10-01（未发布）

### Fixed
- WhiteBIT 订单成交查询改为按 offset 读取完整账本，并在订单身份错配、重复分页或触及安全上限时失败关闭。

## [3.111.0-rc627] - 2026-10-01（未发布）

### Fixed
- Bitget 现货成交转换校验方向、订单和交易对、逐笔手续费币种及数值；不再默认补成 USDT 零手续费。

## [3.111.0-rc626] - 2026-10-01（未发布）

### Fixed
- Gate/WhiteBIT 现货成交转换校验方向、订单归属、手续费币种、数值和时间；无效或未知格式不再被默认映射或静默丢弃。

## [3.111.0-rc625] - 2026-10-01（未发布）

### Fixed
- Bybit/OKX 现货逐笔成交拒绝缺失或无法解析的手续费证据，并校验成交身份、方向和时间，避免将未知费用默认当作报价币零费用。

## [3.111.0-rc624] - 2026-10-01（未发布）

### Fixed
- Bybit 历史与订单成交查询统一校验手续费金额、币种及成交身份；缺失或无法解析时拒绝返回部分成交账本。

## [3.111.0-rc623] - 2026-10-01（未发布）

### Fixed
- 提现收益核算拒绝缺失手续费币种的成交，即使其手续费数值为零也不再当作已核实费用。

## [3.111.0-rc622] - 2026-10-01（未发布）

### Fixed
- 自动与手动利润划转遇到账户流水缺少时间戳时失败关闭，避免无法归属核算窗口的费用或现金流被静默忽略。

## [3.111.0-rc621] - 2026-10-01（未发布）

### Fixed
- SpotShort 仅在完整成交历史与已持久化手续费游标一致后按净到账基础币还币；实时缺少证据时保留债务并失败关闭。

## [3.111.0-rc620] - 2026-10-01（未发布）

### Fixed
- 信号及马丁策略实时成交在手续费字段未被交易所确认时改为查询完整逐笔成交；缺少可核实费用证据则保留委托并失败关闭。

## [3.111.0-rc619] - 2026-10-01（未发布）

### Fixed
- 动态资金权重采用带上下限的归一化投影并整体平滑重平衡，保证可行配置下总权重为 100% 且单轮变化受限。

## [3.111.0-rc618] - 2026-10-01（未发布）

### Fixed
- 动态资金分配仅在盈亏与成交计数均通过校验后原子记入绩效样本，避免计数溢出时只更新盈亏。

## [3.111.0-rc617] - 2026-10-01（未发布）

### Fixed
- 动态资金分配校验评分与权重配置，空评分映射回退到已支持指标；拒绝未实现的 Sharpe/回撤正权重。

## [3.111.0-rc616] - 2026-10-01（未发布）

### Fixed
- 启用动态资金分配时按周期采集策略已实现统计增量，排除无成交数的未实现网格盈亏，避免适配器空转或重复累计。

## [3.111.0-rc615] - 2026-10-01（未发布）

### Fixed
- 动态资金分配忽略非有限及累计溢出的策略盈亏样本，避免无效数据抬高资金权重。

## [3.111.0-rc614] - 2026-10-01（未发布）

### Fixed
- 策略资金账本拒绝累计成交量倒退的开仓 FILLED 回报，保留已确认成交与订单路由供对账。

## [3.111.0-rc613] - 2026-10-01（未发布）

### Fixed
- 资金分配器对非有限总资金、策略权重/固定池及汇总溢出失败关闭，避免 NaN 可用额度绕过预留检查。

## [3.111.0-rc612] - 2026-10-01（未发布）

### Fixed
- 资金分配器拒绝非有限预留/释放金额，避免 NaN/Inf 污染已用资金及可用额度。

## [3.111.0-rc611] - 2026-10-01（未发布）

### Fixed
- 策略资金账本拒绝非有限、负数、超委托量的累计成交回报及零成交量开仓 FILLED，保留预留资金和订单路由供对账。

## [3.111.0-rc610] - 2026-10-01（未发布）

### Fixed
- FuturesLong/FuturesShort 对冲委托提交前持久化客户端身份，活动或未知委托期间阻止重复对冲，启动时按客户端 ID 核实。

## [3.111.0-rc609] - 2026-10-01（未发布）

### Fixed
- SpotShort 拒绝零成交量的 FILLED 回报，并保留待还币对账意图，避免漏记买回成交后解除债务保护。

## [3.111.0-rc608] - 2026-10-01（未发布）

### Fixed
- SpotLong 拒绝零成交量的 FILLED 回报，并保留待核实订单占位，避免错误释放重复下单保护。

## [3.111.0-rc607] - 2026-10-01（未发布）

### Fixed
- DCA 开/平仓拒绝累计成交額倒退的终态回报，保留现有成交游标和订单对账锁，避免错误清除未核实成交。

## [3.111.0-rc606] - 2026-10-01（未发布）

### Fixed
- Bybit 資金費本地流水身份改為僅依賴交易所原始 ID；修正後的金額、時間或幣種不再變成新身份而繞過衝突檢查。

## [3.111.0-rc605] - 2026-10-01（未发布）

### Fixed
- 資金費流水的重放去重改為精確比較金額；同一身份即使只差小於浮點容差，也會作為帳務衝突失敗並阻止覆蓋推進。

## [3.111.0-rc604] - 2026-10-01（未发布）

### Fixed
- 自动与手动划转前，用交易所新鲜账户流水独立核验交易对净已实现 USDT 盈利上限；重复账目身份、未估值费用或金额超过新鲜净收益时拒绝划转。

## [3.111.0-rc603] - 2026-10-01（未发布）

### Changed
- 资金费历史同步改为按上次覆盖终点增量回补 24 小时重叠区间，减少长期运行时重复扫描，同时保持账户观测起点与 30 天恢复边界。

## [3.111.0-rc602] - 2026-10-01（未发布）

### Fixed
- 资金费历史同步遇到无效、越界或落库失败的记录时向调度层返回失败，不推进覆盖水位且不再静默报告成功。

## [3.111.0-rc601] - 2026-10-01（未发布）

### Fixed
- 订单 REST/WS 成交观察拒绝非有限或负的经济数值；无法验证的归属订单保留 UNKNOWN 并阻止策略消费畸形成交。

## [3.111.0-rc600] - 2026-10-01（未发布）

### Fixed
- 提现规则入库时限制提取比例不超过 100%，并拒绝非有限/负金额参数及最小额高于最大额的配置。

## [3.111.0-rc599] - 2026-10-01（未发布）

### Fixed
- 小時淨值和每日回撤快照拒絕非有限金額、時間戳缺失及無效的可選資產數值，避免污染淨值歷史。

## [3.111.0-rc598] - 2026-10-01（未发布）

### Fixed
- 账户权益快照入库前校验身份、时间戳与有限数值，拒绝无效数据覆盖有效净值记录。

## [3.111.0-rc597] - 2026-10-01（未发布）

### Fixed
- 資金費同步改由適配器的完整歷史查詢結果判斷覆蓋，不再把成功翻頁後超過 1000 筆的流水誤判為不完整。

## [3.111.0-rc596] - 2026-10-01（未发布）

### Fixed
- Binance 期货资金费历史按官方 page/limit 参数完整分页，重复记录、无效页或分页预算耗尽时拒绝返回部分账本。

## [3.111.0-rc595] - 2026-10-01（未发布）

### Fixed
- Bitkub、Coins.ph 與 WhiteBIT 底層適配器的未實現收入歷史查詢改為明確報錯，避免直接調用時返回假空賬本。

## [3.111.0-rc594] - 2026-10-01（未发布）

### Fixed
- 26 个未实现资金费历史查询的交易所包装器改为明确报错，避免空结果被资金费同步当作完整历史并推进覆盖水位。

## [3.111.0-rc593] - 2026-10-01（未发布）

### Fixed
- 16 个交易所包装器尚未实现逐笔成交历史时改为明确报错，避免把缺失账目误报为空并推进历史覆盖。

## [3.111.0-rc592] - 2026-10-01（未发布）

### Fixed
- Futures 日盈亏在返回前校验整日资金费流水覆盖；覆盖缺失或不完整时不再把未知资金费显示为零。

## [3.111.0-rc591] - 2026-10-01（未发布）

### Fixed
- MEXC 期货 REST 客户端切换至官方主域名与 Open-API 请求头签名，私有 POST 使用 JSON，并适配当前下单路径及响应结构。

## [3.111.0-rc590] - 2026-10-01（未发布）

### Fixed
- 資金費同步拒絕非有限金額與缺失結算幣種，避免無效賬目進入持倉盈虧統計或推進覆蓋水位。

## [3.111.0-rc589] - 2026-10-01（未发布）

### Fixed
- Bitget 合约资金费同步接通签名账务流水，验证 30 天分窗与 endId 游标，按币对/结算币过滤并保留账本净收支；覆盖 90 天保留期及未知手续费抵扣时失败关闭。

## [3.111.0-rc588] - 2026-10-01（未发布）

### Fixed
- Gate 合约资金费同步接通签名账户账本并按结算币/合约筛选、offset 完整分页；核实流水 ID、账务变化和精确时间。旧于 2023-10-31 的查询因官方记录缺少合约身份而失败关闭。

## [3.111.0-rc587] - 2026-10-01（未发布）

### Fixed
- Bybit 合约资金费同步接通统一账户签名流水接口，按每 7 天时间窗与 cursor 完整分页，使用交易所直接记载的 funding 收支金额/结算币，并校验币对、时间、流水身份及翻页游标。

## [3.111.0-rc586] - 2026-10-01（未发布）

### Fixed
- CoinEx 合约资金费同步改为读取签名分页仓位资金历史，按持仓方向和费率符号还原收支方向，校验市场/时间/结算币，并基于仓位与结算时间生成稳定交易 ID。

## [3.111.0-rc585] - 2026-10-01（未发布）

### Fixed
- CoinEx 合约 wrapper 接通签名版逐笔订单成交查询，按 order_id 分页恢复费用、费用币种与 realized_pnl，并验证订单/市场身份及分页记录唯一性。

## [3.111.0-rc584] - 2026-10-01（未发布）

### Fixed
- BingX 合约 `GetOrderFills` 接通签名历史成交分页接口，按订单过滤并核验成交身份/游标；映射逐笔手续费与已实现盈亏，仅在 USDT/USDC 结算币证据明确时发布金额。

## [3.111.0-rc583] - 2026-10-01（未发布）

### Fixed
- MEXC 合约 `GetOrderFills` 改为查询认证逐笔成交详情，映射官方费用、手续费币种、盈亏、结算资产、成交方向及 maker/taker；校验订单归属、唯一成交 ID 和有限有效字段，不再用 `nil, nil` 表示能力缺失。

## [3.111.0-rc582] - 2026-10-01（未发布）

### Fixed
- OKX 永续逐笔成交补齐官方 `fillPnl` 与结算币种映射；核验订单/合约身份和费用、成交量、价格、时间数值，避免将缺失或无效字段记成零盈亏/零费用。

## [3.111.0-rc581] - 2026-10-01（未发布）

### Fixed
- Bitget 合约 `GetOrderFills` 改为查询认证 REST 成交账本并沿 `endId` 游标完整翻页；仅同一费用币种时汇总费用并转换为支出为正，按明确 `tradeSide` 和合约保证金币种记录逐笔已实现盈亏，缺少证据继续标记未知。

## [3.111.0-rc580] - 2026-10-01（未发布）

### Fixed
- SpotShort 重启时可在 Binance 最近 30 天借币记录中恢复唯一匹配的已确认流水并持久化 transfer ID；币种/数量/状态/时间不能唯一核实或历史查询不可用时仍失败关闭。Binance 借币接口不提供策略 CID，记录匹配不能绑定外部手工操作。

## [3.111.0-rc579] - 2026-09-30（未发布）

### Fixed
- SpotShort 杠杆卖单向 Binance Margin API 传递持久化 CID，并通过 Margin 专属接口按原始 CID 精确查询；借币与卖单结果未能核实前继续阻断启动。

## [3.111.0-rc578] - 2026-09-30（未发布）

### Fixed
- 马丁入场委托在提交前持久化策略级 CID/层级/数量；提交结果不确定时保留 UNKNOWN 意图，重启按 CID 核验订单，覆盖 ACK 前崩溃和早到回报。

## [3.111.0-rc577] - 2026-09-30（未发布）

### Fixed
- Combo 门控期间不再把 risk-only 回退到子策略完整交易逻辑；趋势和均值回归新增只退出模式，配置了市场/组合风险门控却不支持只退出的子策略会在启动前被拒绝。

## [3.111.0-rc576] - 2026-09-30（未发布）

### Fixed
- Combo 组合风控对无效资本基线、零回撤高水位、NaN/Inf 价格/持仓/盈亏及敞口、权益、回撤溢出失败关闭，避免无效证据通过浮点比较绕过开仓限制。

## [3.111.0-rc575] - 2026-09-30（未发布）

### Fixed
- SpotLong 买入/卖出下单前持久化精确 CID；处理回报早于 ACK，并在重启时精确恢复、校验订单身份和数量，无法核实则拒绝启动。

## [3.111.0-rc574] - 2026-09-30（未发布）

### Fixed
- SpotShort 买回前先持久化精确 ClientOrderID；提交结果不确定或成交回报早于下单回执时保留待核实状态，重启后仅凭交易所精确订单查询恢复还币；未结买单期间阻断其他对冲动作。

## [3.111.0-rc573] - 2026-09-30（未发布）

### Fixed
- 双永续恢复中断订单时，按 ID 追踪并校验最新终态及单调成交量；不再用 CID 查询返回的旧部分快照核对当前仓位。

## [3.111.0-rc572] - 2026-09-30（未发布）

### Fixed
- 双永续启动恢复精确核实到中断订单已成交且持仓变化与成交数量一致时，持久化紧急减仓状态并以只减仓委托自动恢复至空仓；恢复失败则保留状态并继续封锁。

## [3.111.0-rc571] - 2026-09-30（未发布）

### Fixed
- 启动恢复发现持久化下单意图对应的精确订单已有成交时，先经逐笔成交记录器核验并幂等补账；仓位归属/双腿敞口恢复未完成前仍拒绝启动策略。

## [3.111.0-rc570] - 2026-09-30（未发布）

### Fixed
- 每条双永续腿在清除下单意图前先持久化精确待补成交身份；若状态存储失败则保留下单意图并阻断，避免崩溃后丢失已成交订单的核账线索。

## [3.111.0-rc569] - 2026-09-30（未发布）

### Fixed
- 双永续未核验成交以精确 CID/订单 ID/交易对/方向/数量写入持久化待补账清单；重启后在账户持仓核验后重查终态与逐笔成交，完整幂等落账且待补清单持久化清空后才解除新开仓门闩。无订单 ID 时仅尝试交易所支持的按 CID 查询；无法证明仍保持阻断。

## [3.111.0-rc568] - 2026-09-30（未发布）

### Fixed
- 双永续逐笔账本未核验标志写入版本化运行状态；进程重启恢复后继续封锁新开仓，但保留已核实仓位供受控风控平仓，避免内存门闩因重启消失。

## [3.111.0-rc567] - 2026-09-30（未发布）

### Fixed
- 双永续策略在物理仓位变化完成核实后，按 CID/交易所订单 ID/交易对/方向/数量逐笔核验并同步记账；成交查询安排在双腿必要对冲/平仓动作之后，避免账本 API 延误风险收敛。账本无法核实时持久化开仓阻断；物理仓位核验失败则保留未决意图并标记敞口未知。

## [3.111.0-rc566] - 2026-09-30（未发布）

### Fixed
- 双永续专用运行时对支持逐笔历史接口的每条腿启动独立、账户作用域化的成交历史补录；不支持的交易所明确记录缺口，停止时先取消补录任务。此补录不代表实时成交账本完整。

## [3.111.0-rc565] - 2026-09-30（未发布）

### Fixed
- 双永续跨所策略不再把未实现的成交统计显示为零值；运行可视化改为公开两腿归属数量及核验状态。没有持仓数据提供器时，持仓 API 与页面明确显示数据不可用，不再伪装为空仓或将成本基础、入场手续费标记为已核实。

## [3.111.0-rc564] - 2026-09-30（未发布）

### Fixed
- 双永续跨所资金费策略现按两条腿分别启动有凭据作用域和覆盖水位的资金费历史同步；特殊运行时不再与主进程首个 Bot 的兼容同步重复采集，避免利润核算漏掉第二腿或重复竞争覆盖状态。

## [3.111.0-rc563] - 2026-09-30（未发布）

### Fixed
- Poloniex 与 XT.COM 适配器按实际 spot REST 端点标记市场类型；因当前持仓接口没有可供 Bot 核账的现货资产明细，私有交易工厂对两种 market type 均失败关闭，公开行情/K 线仍可用。

## [3.111.0-rc562] - 2026-09-30（未发布）

### Fixed
- Crypto.com 合约下单透传官方 `exec_inst: ["REDUCE_ONLY"]`，并接通签名的持仓查询；兼容官方响应中的字符串型 ID、状态码和有符号数量，HTTP mock 覆盖只减仓指令与多空持仓映射。

## [3.111.0-rc561] - 2026-09-30（未发布）

### Fixed
- BTCC 官方公告显示 Futures API 交易服务自 2026-02-13 起暂停；交易工厂现拒绝 BTCC 下单适配器初始化，直至恢复得到核实，独立公开行情入口不受影响。

## [3.111.0-rc560] - 2026-09-30（未发布）

### Fixed
- AscendEX 与 Bitrue 适配器按实际现货 API 标记为 spot；后端工厂、凭据连通性检测与前端配置统一限制为现货模式，未实现的期货模式在初始化前明确拒绝。

## [3.111.0-rc559] - 2026-09-30（未发布）

### Fixed
- CoinEx 保护性减仓改用 V2 合约下单接口并透传 `is_reduce_only=true`；按官方签名规则认证，普通订单继续走原 V1 路径，并以 HTTP mock 验证请求、签名和响应映射。

## [3.111.0-rc558] - 2026-09-30（未发布）

### Fixed
- Deribit 合约买卖下单请求透传原生 `reduce_only=true`，适配器与 JSON-RPC 参数新增请求级回归。

## [3.111.0-rc557] - 2026-09-30（未发布）

### Fixed
- BingX 双向持仓模式下按开/平仓语义选择正确 `positionSide`：平多为 SELL+LONG、平空为 BUY+SHORT；按官方要求不发送 hedge mode 禁止的 `reduceOnly` 参数。

## [3.111.0-rc556] - 2026-09-30（未发布）

### Fixed
- MEXC 原生减仓使用正确的平空/平多 side 编码；修正仓库中平多与平空枚举值和成交方向解码与官方 API 相反的问题，并通过请求级表单验证。

## [3.111.0-rc555] - 2026-09-30（未发布）

### Fixed
- BitMEX 保护性减仓使用官方 `execInst=ReduceOnly` 原生字段透传，并以 HTTP mock 核验最终请求；旧式普通下单入口保持原行为。

## [3.111.0-rc554] - 2026-09-30（未发布）

### Fixed
- Phemex 与 WOO X 适配器现在将保护性减仓标志透传至各自原生请求；旧版 API 调用保持普通订单语义，未接通原生减仓的其他旧式适配器继续显式拒绝，不静默降级。

## [3.111.0-rc553] - 2026-09-30（未发布）

### Fixed
- 对无法向交易所传递原生 reduce-only 标志的适配器，明确拒绝减仓请求，避免把保护性平仓静默转换成可能反向开仓的普通订单。

## [3.111.0-rc552] - 2026-09-30（未发布）

### Fixed
- 重启时允许精确核实的永续网格 owner 恢复持仓账本以支持减仓；必须匹配已恢复槽位、唯一 entry order 的 owner/开仓方向/成交量证据、订单台账及交易所逐腿总仓。未结委托、缺失归属或仓位不一致继续失败关闭，网格完整对账前仍禁止开仓；现货非空库存继续要求独立归属核账。

## [3.111.0-rc551] - 2026-09-30（未发布）

### Fixed
- 启动恢复只把缺少当前 owner 持久化执行意图的历史订单视为 legacy；已验证结算且能按 client order ID 关联的订单不再导致 Bot 后续重启永久失败。

## [3.111.0-rc550] - 2026-09-30（未发布）

### Fixed
- 新运行时 owner 的活动委托空状态核验拒绝 nil、缺失或越界交易对记录，避免错误范围快照被当作无单证明。

## [3.111.0-rc549] - 2026-09-30（未发布）

### Fixed
- 进程退出平仓前拒绝 nil 或越界交易对的活动委托快照，避免把不完整查询当成无挂单证据。

## [3.111.0-rc548] - 2026-09-30（未发布）

### Test
- 新增 opt-in MySQL 风险暂停 owner 迁移幂等与多实例独立释放集成测试；仅在显式配置指向可丢弃 MySQL schema 的 `QUANTMESH_MYSQL_TEST_DSN` 时运行。

## [3.111.0-rc547] - 2026-09-30（未发布）

### Fixed
- 多实例风险暂停使用稳定实例身份和独立 owner 持久化，避免同名风险来源由单一共享行表示、一个实例解除时误删其他实例仍持有的暂停；新增显式迁移、启动前权威刷新及数据库可用时的 1 秒周期同步。该同步不是交易所下单级 fencing。

## [3.111.0-rc546] - 2026-09-30（未发布）

### Fixed
- 风控协调器对支持来源所有权的 Bot 按具名门闩暂停/解除，修复重启恢复后通用 `ResumeOpening()` 留下 `circuit_breaker` 等门闩、导致风险恢复后仍无法开仓的问题；显式限时手动暂停把请求时长同步到运行态并在恢复后清零，计时器不再因配置不匹配而跳过。配置快照克隆显式保留 YAML 排除但 JSON/API 持久化的顶层暂停状态，避免读回时丢失门闩标志。

## [3.111.0-rc545] - 2026-09-30（未发布）

### Fixed
- 持久化熔断、复合风控、额度风控与紧急操作暂停来源；启动无法读取权威状态时为所有 Bot 安装不可自动解除的开仓门闩，并在 Bot 策略启动前恢复已登记来源，避免重启清空全局暂停。风险来源按名称安装和解除运行时门闩，避免重启后只清除通用暂停而遗留具名门闩。新增表仅由显式 `--migrate-opening-pause-holders` 运维命令创建，不在服务启动时自动迁移；首次迁移增加一次性旧状态未核实门闩，需人工核验后清除；暂停/恢复状态写入失败会向调用方报错并保留本地暂停。

## [3.111.0-rc544] - 2026-09-30（未发布）

### Fixed
- 将 Bot 人工、每个对冲组的单腿不一致、限仓、定时及周期暂停拆分为独立开仓门闩；组门闩仅在确认所有组 Bot 均运行后释放，手动恢复不能绕过仍缺腿的保护。自动风控/熔断解除或人工限时暂停到期时不会清除其他来源；恢复状态不确定/持久化失败也保留人工保护门闩。具备订单归属能力的执行器暂停时先排空在途开仓并核验自有订单，不再与在途提交竞态执行立即槽位撤单。

## [3.111.0-rc543] - 2026-09-30（未发布）

### Fixed
- Bot API 手动暂停/恢复同步持久化顶层与嵌套暂停标记；暂停状态未落盘时禁用自动恢复，恢复落盘失败时重新保持运行时暂停。

## [3.111.0-rc542] - 2026-09-30（未发布）

### Fixed
- 熔断/复合风控/紧急操作持有暂停时，手动恢复接口拒绝清除风险暂停；紧急解除仅释放紧急操作自身来源，并与并发风险暂停串行协调。

## [3.111.0-rc541] - 2026-09-30（未发布）

### Fixed
- 关闭紧急模式只清除模式标志，不再直接恢复所有 Bot，避免解除其他仍生效的风控暂停。

## [3.111.0-rc540] - 2026-09-30（未发布）

### Fixed
- 熔断、复合风控、权益/额度健康门控及紧急暂停不再继承 Bot 自动恢复计时；仅明确指定时长的用户暂停可自动恢复，避免自动计时绕过仍持有暂停的风险来源。

## [3.111.0-rc539] - 2026-09-30（未发布）

### Fixed
- Bot 暂停恢复增加代际隔离，旧自动恢复计时器不能解除暂停期间新发生的暂停；热更新暂停控制与恢复过程串行化。

## [3.111.0-rc538] - 2026-09-30（未发布）

### Fixed
- 同一 Bot 正在安全停止时，重复启动请求改为幂等 no-op，避免生命周期锁与停机回调互相等待造成死锁。

## [3.111.0-rc537] - 2026-09-30（未发布）

### Fixed
- 单 Bot 与 Bot 组删除在按 Bot 串行化的生命周期转换内完成停止、claim 核验和配置持久化；仍有 claim 或账本不可查询时保留配置，删除后到达的过期启动请求会在启动门控内被拒绝。

## [3.111.0-rc536] - 2026-09-30（未发布）

### Fixed
- 删除普通 Bot 前先安全停止；停止失败时保留主配置和恢复快照。

## [3.111.0-rc535] - 2026-09-30（未发布）

### Fixed
- Spot Margin 账户级 claim 核验拒绝缺失/超限 OCO 响应，逐项验证 cross/isolated OCO 签名，并覆盖孤立账户单资产负债证据。

## [3.111.0-rc534] - 2026-09-30（未发布）

### Fixed
- Binance Spot Margin 普通 Bot 仅在自有状态、账户全资产本金/利息与总负债、cross/isolated 全账户活动委托均经权威核验为空后释放资金 claim；缺少账户级核验能力时继续失败关闭。

## [3.111.0-rc533] - 2026-09-30（未发布）

### Fixed
- Binance Spot Margin 已确认无本金/利息负债时返回权威空仓位快照，避免 Funding Carry 将 `nil` 误判为状态未知并拒绝安全核验。

## [3.111.0-rc532] - 2026-09-30（未发布）

### Fixed
- 账户钱包预算 claim 增加每次运行的随机代际 token；数据库仅允许创建该代预留的运行时释放，阻止已过期旧实例删除新实例重建的同 Bot claim。

### Changed
- SQLite/MySQL 账户钱包预留表增加运行代际 token 列，旧行迁移为空代并保持占额，需由新运行实例显式重新认领后才可正常释放。

## [3.111.0-rc531] - 2026-09-30（未发布）

### Fixed
- Funding Perp Spread 初始化失败与停止时，钱包预算 claim 仅在双腿运行租约仍有效且平仓核验通过后释放；租约丢失时保留预留。

## [3.111.0-rc530] - 2026-09-30（未发布）

### Test
- 新增显式 opt-in 的 MySQL 账户钱包预留集成测试，覆盖 InnoDB 并发单赢家与双钱包事务失败回滚；只允许指向一次性隔离 schema 的 `QUANTMESH_MYSQL_TEST_DSN`。

## [3.111.0-rc529] - 2026-09-30（未发布）

### Test
- 补充普通 spot Bot 启动核账回归，覆盖总基础币库存、余额读取失败及 nil 活动委托快照，防止现货启动安全路径缺少测试。

## [3.111.0-rc528] - 2026-09-30（未发布）

### Fixed
- 普通 Bot 启动核对交易所活动委托时拒绝 nil 快照；无法证明无旧挂单时保持开仓门控，避免把未知订单状态误当作空账户。

## [3.111.0-rc527] - 2026-09-30（未发布）

### Fixed
- 普通现货 Bot 停止释放预算前核对经启动快照认证的网格/策略自有库存、适配器权威总基础币库存（含冻结额）及交易所活动委托；仅 Binance、Gate、OKX、Bybit、Bitget 提供总库存能力，其他适配器失败关闭。任一账本/余额/委托不能明确证明为空时保留 claim；现货杠杆仍拒绝通用释放。

## [3.111.0-rc526] - 2026-09-30（未发布）

### Fixed
- 普通 Bot 停止时释放账户钱包 claim 改为在空仓/无活动委托核验前后复查运行租约；核验期间租约丢失则保留 claim。

## [3.111.0-rc525] - 2026-09-30（未发布）

### Changed
- 管理员账户钱包预留审计接口增加基于稳定摘要键的有界游标分页，允许继续检查超过单页上限的陈旧 claim，避免 claim 更新时间变化导致翻页重复/遗漏；旧 claim 仍只展示，不按年龄自动删除或提供未核实释放。

## [3.111.0-rc524] - 2026-09-30（未发布）

### Fixed
- 补充跨类型运行时仓位租约互斥回归，证明 Funding Carry 持有的现货、期货和杠杆市场作用域会拒绝同账户同交易对标准运行时，并在安全释放后可重新获取。

## [3.111.0-rc523] - 2026-09-30（未发布）

### Fixed
- Funding Carry 初始化失败后的预算 claim 清理也通过统一的平仓核验与租约守卫执行；核验期间租约丢失时不会删除预留。

## [3.111.0-rc522] - 2026-09-30（未发布）

### Fixed
- Funding Carry 释放钱包 claim 前再次确认共享仓位租约仍有效；租约丢失时标记敞口未核实、停止策略循环但不发起可能与新所有者冲突的自动平仓，并保留 claim。

## [3.111.0-rc521] - 2026-09-30（未发布）

### Fixed
- Funding Carry 在读取交易所运行态/预留预算前获取现货与期货物理仓位租约（反向模式额外覆盖杠杆钱包）；租约丢失时封锁开仓并保留 claim，初始化失败则先停止策略并仅在空仓核验成功后清理预留。

## [3.111.0-rc520] - 2026-09-30（未发布）

### Fixed
- 限制账户钱包资金预留盘点接口仅管理员可读取；缺少管理员会话或处于本地开发模式时拒绝返回资金范围与锁定金额。

## [3.111.0-rc519] - 2026-09-30（未发布）

### Fixed
- 期货 claim 释放核验不再把 nil 持仓/活动委托响应当作空快照；只有交易所明确返回非 nil 空切片才视为无仓位/无挂单。

## [3.111.0-rc518] - 2026-09-30（未发布）

### Fixed
- 为网格初始化未核实状态使用独立开仓门控，避免策略启动成功路径误解除该门控；暂停原因明确标示网格或 Combo 状态核验失败。

## [3.111.0-rc517] - 2026-09-30（未发布）

### Fixed
- 普通 Bot 首批网格初始化部分失败时保持开仓封锁、撤销已登记的开仓委托并保留受管运行时，不再按“启动失败”直接丢弃运行所有权；Combo 运行态恢复失败时跳过该策略、封锁开仓并保留运行时供安全停止与对账。

## [3.111.0-rc516] - 2026-09-30（未发布）

### Fixed
- 普通期货 Bot 停止链路无错误且实时仓位与活动委托均核实为空后释放账户钱包 claim；停止/租约/查询/释放任一环节未核实时保留 claim 与运行租约。现货因通用接口无法证明币库存为空而继续保留。

## [3.111.0-rc515] - 2026-09-30（未发布）

### Added
- 增加认证后的账户钱包资金预留只读盘点 API，最多返回最早的 1000 条并明确标记截断；为新预留保存不含凭据的交易所/市场/币种/交易对映射，旧预留保留并标记为未映射，释放时在同一事务清理元数据。

## [3.111.0-rc514] - 2026-09-30（未发布）

### Fixed
- 普通 Bot 只有在停机无错误且没有未核实状态时才释放共享仓位运行租约；否则继续持有租约并阻止其他实例接管未核账仓位。

## [3.111.0-rc513] - 2026-09-30（未发布）

### Fixed
- 将普通 Bot 钱包预算 claim 延后至风险/意图恢复和保护路径初始化完成、首笔网格订单之前；预留前持续封锁开仓，预留失败时拒绝进入下单初始化，减少启动早期失败造成的陈旧 claim。

## [3.111.0-rc512] - 2026-09-30（未发布）

### Fixed
- 普通 Bot 停止时向管理器传播订单准备、close_on_stop、策略停止及运行租约释放错误；错误时保留运行时并阻断再次开仓，避免未核实敞口被标为已停止。
- close_on_stop 无法读取交易所持仓时停止追加平仓订单，并将核验错误返回给生命周期管理器。

## [3.111.0-rc511] - 2026-09-30（未发布）

### Fixed
- Funding Carry 仅在停止路径成功、实时 futures/spot/margin 敞口与活动委托核验为空、持久化策略所有权快照也确认全平后释放账户钱包预算；核验或释放失败时返回停止错误并保留预留。

## [3.111.0-rc510] - 2026-09-30（未发布）

### Fixed
- 修正 CI/CD 测试顺序：先构建前端并准备 Go embed 目录，再运行全量 Go 测试；修复回测时间测试对 runner 固定时区的假设。

## [3.111.0-rc509] - 2026-09-30（未发布）

### Fixed
- 增加多实例 SQLite 预算预留拒绝回归测试，确保跨进程 SQL 原子性未经验证时不会误放行。

## [3.111.0-rc508] - 2026-09-30（未发布）

### Added
- 将共享 SQL 钱包预算预留推广到普通 Bot 与 Funding Carry；与双永续策略共用凭据/市场/报价币作用域及多 Bot 原子额度校验。跨实例仅允许共享 MySQL 与分布式锁；普通 Bot/Funding Carry 预留在缺少可靠平仓释放流程时保持持久占用，防止重启或停止时过早释放。

## [3.111.0-rc507] - 2026-09-30（未发布）

### Fixed
- 双永续资金费 Bot 启动时持有两条合约腿的进程级运行所有权租约，阻止其他实例或普通 Bot 同时接管同一交易所仓位；失去租约后阻断策略并要求核账。

## [3.111.0-rc506] - 2026-09-30（未发布）

### Changed
- 将双永续资金费 Bot 的 SQL 资金预留表改为版本化 SQLite/MySQL `up/down` 迁移，并由启动路径执行对应迁移。

## [3.111.0-rc505] - 2026-09-30（未发布）

### Fixed
- 双永续资金费 Bot 在共享 SQL 存储中按凭据账户/合约市场/报价币原子预留两腿资金；预留跨重启保留，只有停止流程确认两腿平仓且活动委托快照为空后才释放；多实例模式拒绝本地 SQLite 或未启用分布式锁。

## [3.111.0-rc504] - 2026-09-30（未发布）

### Fixed
- 批量停止 Bot 时保留停止/平仓未核实的专用运行时并返回错误；只移除已安全停止的 Bot，防止运行列表被提前清空。

## [3.111.0-rc503] - 2026-09-30（未发布）

### Fixed
- 双永续资金费 Bot 停止/平仓未核实时，停止错误向 Bot 管理器传播并保留运行记录供重试；只有停止核验成功后才移除运行时、停止订单流并标记 Bot 已停止。

## [3.111.0-rc502] - 2026-09-30（未发布）

### Fixed
- Binance Futures 权益证据的 `ObservedAt` 改为在第二次账户读取完成后记录，使返回的权益值与采样时间对应。

## [3.111.0-rc501] - 2026-09-30（未发布）

### Fixed
- Inspector 账户摘要不再把有歧义的零保证金权益回退成钱包余额，避免 AI 分析、余额告警及报告误报正权益。

## [3.111.0-rc500] - 2026-09-30（未发布）

### Fixed
- 统计净值适配器只接受明确标注为 USDT 的合约账户权益；对负净值、非有限净值及“保证金权益为零但钱包余额非零”的歧义样本不落曲线，避免错币种和钱包回退掩盖账户亏损。

## [3.111.0-rc499] - 2026-09-30（未发布）

### Fixed
- 资金费同步覆盖水位并发更新时合并重叠区间、忽略迟到的旧区间，且不跨越已知断档。

## [3.111.0-rc498] - 2026-09-30（未发布）

### Fixed
- DCA 不再把缺少手续费权威标记的订单事件默认记为零费用；所有市场的新增成交需经权威事件或逐笔成交核验后才入账。

## [3.111.0-rc497] - 2026-09-30（未发布）

### Fixed
- 快照持久化未实现盈亏计价资产，历史消费者仅在币种匹配时恢复浮盈展示；旧数据仍保持未核实。

## [3.111.0-rc496] - 2026-09-30（未发布）

### Fixed
- 日盈亏拆解与时间范围 PnL API 不再发布缺少计价资产元数据的历史快照浮盈。

## [3.111.0-rc495] - 2026-09-30（未发布）

### Fixed
- 日序列仅在整日资金费同步覆盖完整且所有该交易对资金费均使用报价币时，展示该交易对的已核实资金费；完整覆盖日无记录才记为零，部分日、账户级或异币资金费保持未核实。

## [3.111.0-rc494] - 2026-09-30（未发布）

### Fixed
- 主统计与日序列改按交易所、市场、交易对、不可变凭据作用域及 PnL 币种读取配对网格成交；维度不全或归属/币种校验失败时不发布金额。
- 日统计不再把账户级资金费并入单交易对曲线，也不再发布缺少 PnL 币种元数据的快照浮盈/账面盈亏。

## [3.111.0-rc493] - 2026-09-30（未发布）

### Fixed
- 每日盈亏拆解只有在逐笔 `realized_pnl_asset` 全部明确且统一匹配交易对计价币时，才汇总合约已实现盈亏及逐单排名。

## [3.111.0-rc492] - 2026-09-30（未发布）

### Fixed
- Bot 详情止盈止损订单不再回退展示缺少币种/凭据证明的原始 `realized_pnl`；未核实金额明确标识为未核实。

## [3.111.0-rc491] - 2026-09-30（未发布）

### Fixed
- 统计 API 和每日序列不再把缺少计价币/凭据作用域的订单 `realized_pnl` 当作交易所盈亏；接口显式返回未核实状态。

## [3.111.0-rc490] - 2026-09-30（未发布）

### Fixed
- 策略运行态内存 PnL 尚未与精确账本核对；API 不再暴露其金额为累计收益，策略详情与概览明确显示未核实。

## [3.111.0-rc489] - 2026-09-30（未发布）

### Fixed
- 状态接口不再将网格估算盈亏发布为累计净收益；只有精确账本查询成功且计价币明确时才输出已核实值，单币仪表盘据此隐藏未核实金额与 ROI。

## [3.111.0-rc488] - 2026-09-30（未发布）

### Fixed
- 策略运行状态盈亏查询要求精确凭据作用域、交易所、市场与盈亏计价币；遇到未归属记录、缺失币种或手续费币种冲突时拒绝返回混合结果。

## [3.111.0-rc487] - 2026-09-30（未发布）

### Fixed
- MEXC 合约账户资产按官方数组响应解析，并按合约 settleCoin 精确选取余额；账户/可用余额不再读取混币总集合或误用其它币种。

## [3.111.0-rc486] - 2026-09-30（未发布）

### Fixed
- OKX 合约账户余额按 instrument 的结算币匹配账户明细并透传币种；不再固定读取 USDT，缺少对应币种行时不生成权益摘要。

## [3.111.0-rc485] - 2026-09-30（未发布）

### Fixed
- Bitget 合约账户计价币从账户响应的 marginCoin 透传；Gate 合约账户从响应 currency 取值，消除其 Inspector 账户权益因缺少 BalanceAsset 而不可见的问题。

## [3.111.0-rc484] - 2026-09-30（未发布）

### Fixed
- Inspector 账户权益币种改为只接受交易所账户响应明确提供的 BalanceAsset；缺失币种或非有限余额时拒绝生成账户摘要，不再借用交易对报价币或默认 USDT。

## [3.111.0-rc483] - 2026-09-30（未发布）

### Fixed
- Inspector 不再跨账户推断总权益或把混合计价币的未实现盈亏合并；账户查询绑定精确账户，持仓 PnL 显示其计价币，余额变动告警仅比较同账户同币种。

## [3.111.0-rc482] - 2026-09-30（未发布）

### Fixed
- Inspector 已实现盈亏仅在所有来源具备精确凭据作用域且统一计价币时汇总；缺证据、混币或查询失败时报告未核实，不再伪标 USDT。

## [3.111.0-rc481] - 2026-09-30（未发布）

### Fixed
- MCP 今日与区间 PnL 查询改为强制按交易所、凭据作用域和盈亏币种隔离，避免跨账户/跨币种返回误导性金额。

## [3.111.0-rc480] - 2026-09-30（未发布）

### Fixed
- Binance 合约成交历史按官方 7 天查询上限拆分回补窗口，并仅在所有分段完整后推进覆盖水位。

## [3.111.0-rc479] - 2026-09-30（未发布）

### Fixed
- Bybit 执行历史回补按官方 7 天查询上限拆分窗口，全部分页完成后才推进覆盖水位。

## [3.111.0-rc478] - 2026-09-30（未发布）

### Fixed
- Bybit REST 成交账本不再消费未文档化的 `closedPnl` 扩展字段；仅明确无平仓数量的成交可记为零 PnL，发生平仓但缺少官方逐笔盈亏证据时提现核算继续失败关闭。

## [3.111.0-rc477] - 2026-09-30（未发布）

### Fixed
- Bybit 对官方明确为空/零 `closedSize` 的开仓成交记入结算资产下的零已实现盈亏，避免正常开仓成交阻断提现核算；平仓数量非零但缺少 PnL 或缺少平仓证据仍失败关闭。

## [3.111.0-rc476] - 2026-09-30（未发布）

### Fixed
- Binance 逐笔已实现盈亏币种改取合约结算元数据，不再错误使用手续费币种；结算信息缺失时保留未知。

## [3.111.0-rc475] - 2026-09-30（未发布）

### Fixed
- Bybit 逐笔盈亏币种改取合约结算币元数据，不再以手续费币种代替；结算信息缺失时保持未知。

## [3.111.0-rc474] - 2026-09-30（未发布）

### Fixed
- Bybit 未平仓成交不再错误携带“已实现盈亏币种”，避免存储拒绝有效成交记录。

## [3.111.0-rc473] - 2026-09-30（未发布）

### Fixed
- 逐笔已实现盈亏记录计价资产；USDT 提现核算拒绝盈亏计价币缺失或非 USDT 的成交。

## [3.111.0-rc472] - 2026-09-30（未发布）

### Fixed
- 作用域诊断存储查询增加独立归属/计价币完整性校验，避免调用方遗漏前置验证时读出不完整或手续费口径冲突的数据。

## [3.111.0-rc471] - 2026-09-30（未发布）

### Fixed
- 异常成交与盈亏诊断要求指定交易所、市场和计价币，并按当前凭据作用域读取；诊断净盈亏扣除同币种手续费。订单 realized_pnl 缺少币种/作用域证据时不再与成交盈亏比较。

## [3.111.0-rc470] - 2026-09-30（未发布）

### Fixed
- 通用盈亏按凭据作用域与计价资产隔离；交易所/时间区间响应明确携带币种，模糊跨市场查询要求指定账本，缺少归属或币种证据时失败关闭。

## [3.111.0-rc469] - 2026-09-30（未发布）

### Fixed
- 策略盈利列表与详情改按精确 AccountScope、PnLAsset、FeeAsset 查询，USDT 提现可用额只关联 USDT 期货流；多账本详情要求显式交易所/市场范围。未实现盈亏仅在持仓管理器报告的结算币种与报表币种一致时标记已核实。资金费摘要遇到未知交易所、作用域或计价币记录时拒绝返回部分合计。

## [3.111.0-rc468] - 2026-09-30（未发布）

### Fixed
- Funding Carry 面板、資金費明細/歷史及每日統計改為精確匹配帳戶作用域；面板按交易所、期貨交易對及 USDT 計價彙總。盈利摘要與趨勢改按 AccountScope/PnLAsset 匯總，若存在未歸屬交易或幣種/手續費口徑不一致則拒絕顯示。通用 account 查詢不再把空標籤記錄混入指定帳戶。
- 訂單表的交易所已實現盈虧缺少計價資產資訊；盈利摘要暫不返回無法證明幣種的 `exchangeProfit`，避免混幣金額被誤認為 USDT。
- 盈利摘要的已提取/預留金額按提現記錄的幣種隔離，只將明確標記為 USDT 的記錄計入 USDT 摘要；缺少幣種的有效提現記錄會使摘要拒絕報出不完整金額。

## [3.111.0-rc467] - 2026-09-30（未发布）

### Security
- 執行時與資金費 API 帳戶標識改用不可逆憑據作用域摘要；配置導出完整遮蓋 API Key，示例不再輸出 Gemini/License 金鑰片段。
- 歷史 PnL 現按不可變 AccountScope 精確銜接舊 Account 標籤，缺少可驗證作用域的舊數據不猜測歸屬。

## [3.111.0-rc466] - 2026-09-30（未发布）

### Fixed
- 全局及交易对级網格風控配置拒絕非有限/越界比例、負層數限制及未知止損口徑，避免錯誤配置被靜默降級或繞過。

## [3.111.0-rc465] - 2026-09-30（未发布）

### Fixed
- 網格風控所需持倉名義價值非有限或溢出時，維持獨立開倉/自有掛單撤銷門控，避免虧損比例錯算為零。

## [3.111.0-rc464] - 2026-09-30（未发布）

### Fixed
- 網格浮動盈虧只有在已記錄入場費幣種與交易對計價幣一致時才視為可核實；缺失或異幣費用阻止新增風險。

## [3.111.0-rc463] - 2026-09-30（未发布）

### Fixed
- 網格風控現對無效持倉數量、未知對沖腿、非法入場費及未完成費用補查維持獨立開倉阻斷，避免浮盈虧失真時繼續加倉。

## [3.111.0-rc462] - 2026-09-30（未发布）

### Fixed
- 權益止損拒絕零值、負值、NaN/Inf 保證金權益，且不以錢包餘額掩蓋無效的優先估值欄位。

## [3.111.0-rc461] - 2026-09-30（未发布）

### Fixed
- 權益口徑硬止損現在要求帳戶淨值明確標記且匹配交易對計價資產；未知或異幣種淨值按不可用處理並觸發獨立開倉門控。

## [3.111.0-rc460] - 2026-09-30（未发布）

### Fixed
- 權益口徑硬止損在淨值缺失或過期時獨立封鎖新開倉並撤銷自有殘留開倉單；恢復時只解除該止損來源。

## [3.111.0-rc459] - 2026-09-30（未发布）

### Fixed
- 權益口徑硬止損不再使用超過刷新有效期的帳戶快照；快照過期時啟動非同步刷新並暫停該口徑計算。

## [3.111.0-rc458] - 2026-09-30（未发布）

### Fixed
- 權益口徑硬止損在帳戶權益缺失時不再靜默退回持倉口徑，避免槓桿倉位下改變配置的風險分母。

## [3.111.0-rc457] - 2026-09-30（未发布）

### Fixed
- 将 funding_perp_spread 双腿开仓接入共享 Bot 开仓门禁；专用运行时的权益数据阻断改为独立来源，恢复时不再解除手动暂停，并在 Funding Carry 首次阻断时核实撤销自有开仓委托。

## [3.111.0-rc456] - 2026-09-30（未发布）

### Test
- 增加共享执行器并发开仓回归，验证多个策略同时申请时，物理提交与在途额度均受同一个硬层数上限约束。

## [3.111.0-rc455] - 2026-09-30（未发布）

### Fixed
- SpotLong 拒绝 nil、重复、负数或非有限仓位行，避免把不可信响应当作零库存继续调仓。

## [3.111.0-rc454] - 2026-09-30（未发布）

### Fixed
- funding_perp_spread 启动和减仓后的委托核验拒绝 nil 活动单快照；核验缺失时保留未决执行意图及敞口阻断。

## [3.111.0-rc453] - 2026-09-30（未发布）

### Fixed
- funding_carry 启动与周期持仓核对拒绝 nil 持仓/活动单快照，避免把缺失证据当作零敞口并继续交易。

## [3.111.0-rc452] - 2026-09-30（未发布）

### Fixed
- 信号策略恢复时校验活动订单方向与开/平多动作一致，并拒绝缺失交易所订单 ID 或 ClientOrderID 的快照，避免用错误订单证据重建策略仓位。

## [3.111.0-rc451] - 2026-09-30（未发布）

### Fixed
- 补齐对账失败后跨周期恢复回归：活动委托消失且后续权威快照对齐时，仅解除对账专属门控，UNKNOWN 等独立门控保留。

## [3.111.0-rc450] - 2026-09-30（未发布）

### Fixed
- 启动硬额度账本核验拒绝 nil 持仓/挂单快照，避免把缺失证据当作空账户并执行 `Seed(nil)`。

## [3.111.0-rc449] - 2026-09-30（未发布）

### Fixed
- 持久化失败门控仅在完整核账后成功写入已核实运行态快照时解除；存储不可用或写入失败时继续阻断开仓。

## [3.111.0-rc448] - 2026-09-30（未发布）

### Fixed
- 完整持仓核账成功后解除非空网格运行态恢复专属门控；订单未知与人工暂停等独立门控继续保留。

## [3.111.0-rc447] - 2026-09-30（未发布）

### Fixed
- 双向模式拒绝仅含毛额的强制持仓同步 API，避免同一总量掩盖 LONG/SHORT 腿错配。

## [3.111.0-rc446] - 2026-09-30（未发布）

### Fixed
- 持仓快照保留交易所多空腿身份，双向模式逐腿匹配本地 `PositionLeg` 后才记核账成功；净仓或缺失一腿不再因毛额相抵而误放行。
- Bybit 单向空仓数量按权威 `side=Sell` 归一为负值，未知 positionIdx/方向或无效数量拒绝作为持仓证据。

## [3.111.0-rc445] - 2026-09-30（未发布）

### Fixed
- 成功完成权威持仓核账后只解除对账未核实门控；锁丢失等独立阻断源继续保留。

## [3.111.0-rc444] - 2026-09-30（未发布）

### Fixed
- 持仓差异遇到活动委托时不再跳过同步后误报对账成功；执行器保持开仓阻断，等待显式核验恢复。

## [3.111.0-rc443] - 2026-09-30（未发布）

### Fixed
- 期货双向净仓快照或与运行方向冲突的仓位证据不再被记为对账成功；无法证明 LONG/SHORT 可比时封锁新开仓。

## [3.111.0-rc442] - 2026-09-30（未发布）

### Fixed
- 强制持仓核账在修改槽位前预检本地数量、状态与硬额度 lot 身份；发现损坏库存时不再先改动其他正常槽位再报错。

## [3.111.0-rc441] - 2026-09-30（未发布）

### Fixed
- 强制持仓对账使用与最终校验一致的清零容差，避免微量非零持仓被先清空槽位再因不匹配报错。

## [3.111.0-rc440] - 2026-09-30（未发布）

### Fixed
- 持仓定期对账遇到协调屏障、交易所仓位/挂单查询或响应解析错误时保持执行器开仓阻断；调用方主动取消不制造永久误阻断。

## [3.111.0-rc439] - 2026-09-30（未发布）

### Fixed
- 敞口账本按组记录失败的库存重对账阻断；其他组对账成功不再清除尚未解决组的开仓阻断。

## [3.111.0-rc438] - 2026-09-30（未发布）

### Fixed
- 人工平仓后的活动委托核验拒绝空交易对标识或非请求交易对响应，不再将不匹配快照当作目标交易对无挂单。

## [3.111.0-rc437] - 2026-09-30（未发布）

### Fixed
- 停机与平仓持仓核验拒绝缺少交易对标识或返回非请求交易对的记录，避免越界快照被当成目标交易对已清仓。

## [3.111.0-rc436] - 2026-09-30（未发布）

### Fixed
- 启动敞口核验拒绝缺少交易对标识或返回非请求交易对的持仓快照，避免不完整/越界响应被误当作空仓。

## [3.111.0-rc435] - 2026-09-30（未发布）

### Fixed
- 多账户权益检查点按交易所游标重叠窗口归档旧流水，仅保留近期逐笔收据；归档继续精确核对钱包余额与外部资金流，迟到的归档前流水要求历史重对账。

## [3.111.0-rc434] - 2026-09-30（未发布）

### Fixed
- 配置 maker/taker 费用回退率要求有限且处于 `[0,1]`；无效回退值不得解除网格费率未核实阻断。

## [3.111.0-rc433] - 2026-09-30（未发布）

### Fixed
- 启用费率感知利差时若无法核实网格 maker 费率，封锁新开仓；Binance/Bitget 合约费率查询失败后自动重试并在核实后解除该阻断。

## [3.111.0-rc432] - 2026-09-30（未发布）

### Fixed
- Binance Futures 欢迎奖励及其回收按非交易资本流调整权益，避免促销赠金改变策略收益口径。

## [3.111.0-rc431] - 2026-09-30（未发布）

### Fixed
- Bitget Futures 体验金/活动金发放与回收按非交易资本流调整权益，方向矛盾时失败关闭，避免赠金被计为策略收益。

## [3.111.0-rc430] - 2026-09-30（未发布）

### Fixed
- 权益账户范围 revision 仅在预期账户集合或支持状态变化时递增；无关配置热更新不再误使采样失败。

## [3.111.0-rc429] - 2026-09-30（未发布）

### Fixed
- 旧式交易对启停持久化后先释放配置写锁，再通知权益范围 updater，避免 updater 阻塞期间锁住全部配置读取/写入。

## [3.111.0-rc428] - 2026-09-29（未发布）

### Fixed
- 所有主配置持久化更新现统一同步权益账户范围，避免 Bot/批量任务/AI 配置保存后采样仍使用旧账户清单。

## [3.111.0-rc427] - 2026-09-29（未发布）

### Fixed
- 定期/启动前交易所费率 HTTP 查询移出 BotManager 配置锁；结果回写前校验账户凭据仍匹配，避免网络延迟阻塞配置变更并拒绝凭据轮换后的陈旧响应。

## [3.111.0-rc426] - 2026-09-29（未发布）

### Fixed
- `FileConfigManager` 的读取及运行时/持久化写入现通过 YAML 深拷贝隔离权威配置与调用方 maps/slices，避免配置快照及权益账户范围的锁外读写竞争。

## [3.111.0-rc425] - 2026-09-29（未发布）

### Fixed
- 回撤权益采样按已启用 Bot 配置核对预期 Futures 账户清单；缺少账户 runtime、市场范围不支持或清单采样期间变化时失败关闭，避免把运行中 Bot 子集冒充完整账户权益。

## [3.111.0-rc424] - 2026-09-29（未发布）

### Fixed
- 权益采样前后核对活动账户成员集合；采样期间新增/移除账户或切换到未支持市场时丢弃本轮结果，不以旧账户子集推进持久化回撤高水位。

## [3.111.0-rc423] - 2026-09-29（未发布）

### Fixed
- Bitget 单资产 USDT 权益样本额外拒绝非零联合保证金字段及非空多资产列表，避免模式与账户资产字段冲突时漏算资产/负债。

## [3.111.0-rc422] - 2026-09-29（未发布）

### Fixed
- 权益账本将正负利息统一按绩效流水处理，不作为外部入金，也不因合法利息收入阻断回撤核账；正费用仍须显式分类为返还。

## [3.111.0-rc421] - 2026-09-29（未发布）

### Fixed
- Bitget 权益账单请求官方 `onlyFunding=yes` 过滤非资金类仓位保证金调整；若这些流水仍出现或出现语义未明的风险准备金划转、联合保证金兑换，则失败关闭，不将其误记为盈亏或外部资金。

## [3.111.0-rc419] - 2026-09-29（未发布）

### Fixed
- Binance `POSITION_LIMIT_INCREASE_FEE` 作为费用表现项进入权益账本，并拒绝正数费用回报，避免已识别账单无法通过风险检查点。

## [3.111.0-rc418] - 2026-09-29（未发布）

### Fixed
- 权益账本识别 Binance `INSURANCE_CLEAR` 为表现类流水，不再因合法保险清算记录拒绝生成检查点或错误地作为外部入金中和。

## [3.111.0-rc417] - 2026-09-29（未发布）

### Fixed
- 多账户权益合计要求各钱包观测时刻跨度不超过五秒，避免将不同时点净值拼接后更新回撤高水位。

## [3.111.0-rc416] - 2026-09-29（未发布）

### Fixed
- 拒绝同计价币流水使用非 1 折算率，避免外部资金调整金额被人为或错误汇率放大。

## [3.111.0-rc415] - 2026-09-29（未发布）

### Changed
- 权益证据可携带同一账户的多币种钱包与逐笔精确原币金额；非计价币流水必须附正数折算率、非空来源及不晚于流水且相差不超过一分钟的汇率时刻，并经钱包原币差额核对。旧单币种 USDT 检查点继续兼容；Binance 现货完整流水/历史汇率来源仍未接入。

## [3.111.0-rc414] - 2026-09-29（未发布）

### Fixed
- Binance 单资产 USDT 权益候选现在也拒绝非 USDT 资产存在非零可用余额或最大可提余额的响应，避免不一致的跨币种余额字段被漏过；R10 其他交易所、现货、多资产估值及稳定账户范围仍未完成。

## [3.111.0-rc413] - 2026-09-29（未发布）

### Fixed
- 趋势/均值回归/动量策略启动前核对活动订单及逐笔费用游标，补记离线成交；证据缺失或冲突时拒绝启动。

## [3.111.0-rc412] - 2026-09-29（未发布）

### Fixed
- 马丁启动前核对持久化入场订单并按逐笔成交/手续费证据补记离线成交；证据缺失时拒绝启动。

## [3.111.0-rc411] - 2026-09-29（未发布）

### Fixed
- 马丁运行态恢复校验层级、订单状态/身份及委托成交进度；损坏快照拒绝启动。

## [3.111.0-rc410] - 2026-09-29（未发布）

### Fixed
- DCA/马丁回测将可配置不利滑点计入成交价与指标，默认任务/优化器使用 0.03%；权益曲线改为按当根成交后的仓位估值。

## [3.111.0-rc409] - 2026-09-29（未发布）

### Fixed
- Binance/Bitget 现货订单流显式标记手续费证据；缺失、无效或多币种明细不再按零费入账，DCA 改走逐笔成交核验。

## [3.111.0-rc408] - 2026-09-29（未发布）

### Fixed
- 訂單私有流啟動失敗時停止價格監控並拒絕啟動 Bot，避免策略在無法接收成交/撤單回報時繼續下單。

## [3.111.0-rc407] - 2026-09-29（未发布）

### Fixed
- OKX 现货订单流缺失或无法解析逐笔手续费时不再按零费用记账，DCA 改用逐笔成交核验并在证据不足时失败关闭。

## [3.111.0-rc406] - 2026-09-29（未发布）

### Fixed
- DCA 对 Bybit/Gate 现货订单流的非权威手续费字段先核验逐笔成交再记账；核账证据不足或旧快照费用游标未验证时拒绝推进/恢复。

## [3.111.0-rc405] - 2026-09-29（未发布）

### Fixed
- DCA 拒绝手续费币种为基础币、但成交回报未提供基础币扣费数量的开/平仓记录，避免费用已计价而库存仍按毛成交量记账。

## [3.111.0-rc404] - 2026-09-29（未发布）

### Fixed
- DCA 现货开仓按基础币手续费扣减净库存并折算报价币费用，恢复时核对已持久化的基础币费游标；暂不支持的市场及基础币手续费平仓继续失败关闭。

## [3.111.0-rc403] - 2026-09-29（未发布）

### Fixed
- DCA 启动时按已持久化订单 ID 核对在途开仓/平仓及逐笔成交；验证身份、数量、成交游标和费用后幂等补记漏收事件，证据缺失或冲突则拒绝启动。

## [3.111.0-rc402] - 2026-09-29（未发布）

### Fixed
- DCA 持仓快照恢复额外校验层级索引唯一性和合法状态/持仓游标，拒绝重复身份与未知状态，避免平仓目标歧义或遗漏未归属库存。

## [3.111.0-rc401] - 2026-09-29（未发布）

### Fixed
- DCA 恢复运行态时校验目标平仓层、请求/成交进度、持仓均价、费用与数值范围；损坏或悬空快照失败关闭，避免单层平仓意图被恢复成全层平仓。

## [3.111.0-rc400] - 2026-09-29（未发布）

### Fixed
- 补齐 Gate USDT 结算合约马丁恢复逐笔成交查询，按原生订单 ID 拉取成交、手续费与成交时间；按官方 `size`/`left` 字段推导累计成交、识别终态原因，并将合约张数统一换算为基础币数量。非 USDT 结算因计价资产口径未统一而失败关闭；rc399 仅接入订单 CID 查询，不能单独完成含成交订单恢复。

## [3.111.0-rc399] - 2026-09-29（未发布）

### Fixed
- 马丁平仓恢复接入 Gate 合约 `text`（客户端订单 ID）订单查询；该版本单独不含逐笔成交核账能力，完整恢复需 rc400。

## [3.111.0-rc398] - 2026-09-29（未发布）

### Fixed
- 马丁平仓恢复新增 Bitget 合约与现货按 clientOid 查询；校验返回订单身份，现货对重复 CID 匹配失败关闭。

## [3.111.0-rc397] - 2026-09-29（未发布）

### Fixed
- 马丁平仓恢复新增 OKX 合约/现货、Coins.ph 现货和 Bybit 合约/现货的客户端订单 ID 查询；Bybit 使用历史订单接口，并拒绝缺失或重复匹配的 ID，Coins.ph 对重复/错配响应失败关闭。

## [3.111.0-rc396] - 2026-09-29（未发布）

### Fixed
- 马丁平仓请求改用提交前持久化的稳定 ClientOrderID；未知提交结果会封锁策略决策，重启时按该 ID 核对订单和成交/手续费，证据不足则拒绝恢复。

## [3.111.0-rc395] - 2026-09-29（未发布）

### Fixed
- 马丁恢复运行态时校验平仓成交进度、活动平仓订单字段及待平仓意图与库存的一致性；损坏快照拒绝启动。

## [3.111.0-rc394] - 2026-09-29（未发布）

### Fixed
- 马丁待平仓意图先持久化，入场订单终态后重启仍会以最新行情续办；重复撤单请求按 3 秒间隔重试。

## [3.111.0-rc393] - 2026-09-29（未发布）

### Fixed
- 马丁止盈/止损前先撤销 pending/partial 入场单并等待终态回报，之后才按核实库存提交平仓，避免撤单 ACK 后迟到成交造成孤儿仓位。

## [3.111.0-rc392] - 2026-09-29（未发布）

### Fixed
- 马丁运行态恢复时校验平均入场价与成本/库存一致；损坏或不一致的风险基准拒绝启动。

## [3.111.0-rc391] - 2026-09-29（未发布）

### Fixed
- 马丁策略拒绝非法/超额成交数量与无效成交均价；未核实的 UNKNOWN 入场单会保留已有核实库存并阻止自动开/平仓，超额平仓则触发持久核账。

## [3.111.0-rc387] - 2026-09-29（未发布）

### Fixed
- DCA 平仓手续费换算为报价币金额后，账本手续费币种同步标记为报价币；计价币缺失时拒绝写入，避免金额与币种不一致。

## [3.111.0-rc386] - 2026-09-29（未发布）

### Fixed
- 网格平仓成交超过当前 Bot 可归属库存时不再把负仓位截成零并记入盈亏；保留库存/成交游标、锁定槽位并持久化 UNKNOWN 核账状态。

## [3.111.0-rc385] - 2026-09-29（未发布）

### Fixed
- 标准运行时所有权租约改按账户/交易所/市场/交易对共享，不再按 Bot ID 分开；避免不同进程的不同 Bot 同时管理同一交易所合并持仓。

## [3.111.0-rc384] - 2026-09-29（未发布）

### Fixed
- 标准 SymbolRuntime 在共享分布式锁启用时取得并续租 Bot 运行所有权；重复实例启动失败，续租丢失后封锁新提交并禁止该进程独立追加停止平仓。禁用分布式锁时不伪称具备跨进程互斥。

## [3.111.0-rc383] - 2026-09-29（未发布）

### Fixed
- ExposureBook 因组内委托未终态而拒绝持仓同步时暂时关闭额度就绪状态；委托终态经核实且后续持仓对账成功后可恢复，未知结果或已有账本错误仍持续失败关闭。

## [3.111.0-rc382] - 2026-09-29（未发布）

### Fixed
- 受保护的持仓强制同步后，按网格所有者组同步更新物理开仓额度簿，并保留其他策略组库存；额度账本存在未决订单或无法核实时阻断后续开仓。

## [3.111.0-rc381] - 2026-09-29（未发布）

### Fixed
- 期货/合约对账不再把交易所账户级仓位差额自动认领为当前 Bot 的策略仓位；归属无法证明时保持交易门控并要求人工核实。现货 `adopt_all` 显式策略不变。

## [3.111.0-rc380] - 2026-09-29（未发布）

### Fixed
- 已实现的交易所 API 权限检测失败、缺少结果、禁用交易或允许提币/转出资产时拒绝 Bot 启动；权限检查 API 对不支持、失败或空响应不再报告为安全通过。
- Binance USDⓈ-M 权限检测改读签名账户配置，并传播查询错误；不再把账户查询失败推断为有交易权限，也不再假定无转出权限。

## [3.111.0-rc379] - 2026-09-29（未发布）

### Fixed
- 撤回缺乏可复现数据支持的零手续费“实盘盈利”因果结论，并将 GitHub、付费及 Telegram 推广模板中的交易所数量、延迟、交易量声明改为必须先核验证据、测量条件和公开授权。

## [3.111.0-rc378] - 2026-09-29（未发布）

### Fixed
- DCA 止盈/止损平仓现在等待未成交开仓单的终态回报后才提交；撤单 ACK 不再被当作撤单完成，并对未确认撤单做限频重试。

## [3.111.0-rc377] - 2026-09-29（未发布）

### Fixed
- DCA 平仓成交回报超过持久化委托量或策略可归属库存时，保留平仓意图与库存并触发执行器级对账，不再截断成交量后部分结算。

## [3.111.0-rc376] - 2026-09-29（未发布）

### Fixed
- 网格费率输入现在拒绝 NaN、无穷值及超出合理比例范围的 maker/taker 费率；不可信交易所费率回退到配置费率，防止异常浮点值污染费率感知利差和委托价格。

## [3.111.0-rc375] - 2026-09-29（未发布）

### Fixed
- 统一在自动与手动提现的已实现盈亏核验前检查账户范围内所有 Bot 的未结手续费更正；若更正状态未明或旧事件缺少账户范围，则拒绝资金转出，避免低估费用后提走利润。

## [3.111.0-rc374] - 2026-09-29（未发布）

### Fixed
- 为单一开仓订单的配对交易持久记录订单归属；符合计价币与全量成交数量核验的迟到手续费可通过受保护接口事务性分摊，未覆盖、基础币手续费、旧快照或多订单归属不明时拒绝应用并保留开仓锁。
- 将仅存在于旧通用事件表的手续费待核账证据加入只读查询，标记为无精确凭据作用域的人工核验项，不允许走自动回填。

## [3.111.0-rc373] - 2026-09-29（未发布）

### Added
- 新增受保护的待核账手续费查询接口，按当前运行时验证交易范围与凭据作用域，并隐藏账户标识；接口只读，不提供绕过账本修复的解锁操作。

## [3.111.0-rc372] - 2026-09-29（未发布）

### Fixed
- 手续费补查更正写入独立、幂等且按 Bot/交易所/市场/交易对/凭据作用域隔离的待核账记录；启动时恢复未结费用核账门控，避免活动执行意图结算后重启丢锁。

## [3.111.0-rc371] - 2026-09-29（未发布）

### Fixed
- 利润摘要、策略汇总及策略详情改用策略运行时核验后的持仓浮盈（实际均价、方向和已确认开仓费用）；缺少可信成本/费用或有效行情时标记未核实，界面不再显示成零利润。

## [3.111.0-rc370] - 2026-09-29（未发布）

### Fixed
- 未实现 PnL 扣除已核实的开仓手续费；费用未知或补查未完成时不标记盈亏已核实，手续费补查失败则保持经济账本核对门控。
- 持仓 API 暴露开仓费用核实状态与累计费用，并在可核实的本地/交易所浮盈中扣除已确认开仓费用。

## [3.111.0-rc369] - 2026-09-29（未发布）

### Fixed
- 交易所持仓汇总统一拒绝 nil/非有限数量、价格、浮盈及溢出聚合；无效快照不再冒充可信仓位或盈亏。

## [3.111.0-rc368] - 2026-09-29（未发布）

### Fixed
- 持仓与盈亏 API 将 NaN、正负无穷及非正行情价归一为不可用状态，不再生成非有限持仓估值或误标记盈亏已核实。

## [3.111.0-rc367] - 2026-09-29（未发布）

### Fixed
- 交易调整入口拒绝 NaN 与正负无穷行情价，避免非有限价格进入网格计算或委托规划。

## [3.111.0-rc366] - 2026-09-29（未发布）

### Fixed
- 成本基础未核实的持仓不再把占位零盈亏传入止损、移动止盈或自动关闭条件；移动止盈峰值仅在盈亏已核实时更新，持仓清零时才重置。

## [3.111.0-rc365] - 2026-09-29（未发布）

### Fixed
- 交易所仓位恢复/补差不再用网格槽位价伪造入场成本；成本基础未核实时持久标记、阻断新增开仓并抑制未经核实的盈亏，仓位清零后解除专属门控。
- 网格运行态 v2 快照中的持仓因缺少成本来源标记而保守迁移为未核实，并将核实状态暴露给持仓 API；持仓接口盈亏按 LONG/SHORT/BOTH 腿别计算方向。

## [3.111.0-rc364] - 2026-09-29（未发布）

### Fixed
- 强制持仓同步完成后重新核验所有本地槽位数量与目标快照；辅助修剪/补仓未实际对齐或账本含非有限数量时返回失败。

## [3.111.0-rc363] - 2026-09-29（未发布）

### Fixed
- 持仓同步被 UNKNOWN 订单门控拒绝时向对账器返回错误，并且不再提前增加对账成功计数或更新时间。

## [3.111.0-rc362] - 2026-09-29（未发布）

### Fixed
- 持仓对账无法取得分布式锁且服务仍在运行时，不再静默跳过；先阻断新开仓、返回错误并拒绝在未经协调的状态下继续交易。

## [3.111.0-rc361] - 2026-09-29（未发布）

### Fixed
- 对账遇到未知订单状态、无效方向或缺少活跃订单方向时失败关闭；所有本地活跃/未核实订单均禁止单快照强制同步。

## [3.111.0-rc360] - 2026-09-29（未发布）

### Fixed
- 本地 UNKNOWN 开仓/平仓订单现在计入在途订单；单次交易所挂单快照为空也不会触发持仓槽位强制同步。

## [3.111.0-rc359] - 2026-09-29（未发布）

### Fixed
- 持仓对账遇到槽位类型/字段缺失、未知状态或无效槽位价格时失败关闭，避免静默漏算本地持仓或未完成订单后覆盖账本。

## [3.111.0-rc358] - 2026-09-29（未发布）

### Fixed
- 持仓对账发现本地已成交库存为 NaN、无穷、负数或汇总溢出时，立即阻断开仓并停止对账，不再让 NaN 差异绕过同步与完成计数。

## [3.111.0-rc357] - 2026-09-29（未发布）

### Fixed
- 进程级退出前按 Bot 腿台账核对交易所持仓时，异常/负/非有限库存、对冲腿身份缺失及聚合溢出现在显式失败，不再按零库存继续退出。

## [3.111.0-rc356] - 2026-09-29（未发布）

### Fixed
- 交易所下单调用返回成功但回报缺少可验证身份或方向冲突时按 UNKNOWN 保留执行意图与敞口占用；不再误当确定拒单释放预留。

## [3.111.0-rc355] - 2026-09-29（未发布）

### Fixed
- 策略成交意图归属或交易所精确查单未能核实时立即暂停新开仓，并发布需对账风险事件；避免只留到重启时才阻断。

## [3.111.0-rc354] - 2026-09-29（未发布）

### Fixed
- 策略订单正成交终态在精确策略状态持久化后，按自有订单 ID 向交易所复核并结算执行意图；归属不符或查单失败时保留未结算状态，避免正常成交重启误阻断或错误清账。

## [3.111.0-rc353] - 2026-09-29（未发布）

### Fixed
- 网格持仓数量出现 NaN、无穷、负值或汇总溢出时，不再被当成空仓；敞口汇总转为不可估值的非零风险状态，使现有数量/名义限额及 Bot 持仓归属检查失败关闭。

## [3.111.0-rc352] - 2026-09-29（未发布）

### Fixed
- 信号策略收到成交量低于原委托量的 `FILLED` 时，先按已验证累计成交记账并保留 UNKNOWN 订单身份；策略局部状态修复不解除执行器持久核账门控。

## [3.111.0-rc351] - 2026-09-29（未发布）

### Changed
- 校准盈利准备度 R10 汇总：明确 Binance USDT 与 Bitget Classic USDT Futures 已提供受限账户流水证据，其他交易所、现货/多资产估值及真实账户账单核验仍开放。

## [3.111.0-rc350] - 2026-09-29（未发布）

### Fixed
- Bitget 账户流水证据 wrapper 在底层适配器缺失时明确失败关闭，并增加 `accounting.Source` 编译约束和回归测试。

## [3.111.0-rc349] - 2026-09-29（未发布）

### Fixed
- 双永续恢复仓位时校验按基础币数量和实时价格计算的两腿名义偏差；持仓期间失衡超过配置的基差容差则走受管平仓。

## [3.111.0-rc348] - 2026-09-29（未发布）

### Fixed
- Gate 合约持仓按 `quanto_multiplier` 转换为基础币数量；合约乘数缺失时拒绝持仓核验/下单，少于一张或有余数的请求只向下取整、不再强制扩张为一张。

## [3.111.0-rc347] - 2026-09-29（未发布）

### Fixed
- 双永续跨交易所资金费比较统一换算为每 8 小时费率；适配器未提供可信结算周期、费率非有限或交易对不匹配时拒绝按错误费率开仓/评估方向。

## [3.111.0-rc346] - 2026-09-29（未发布）

### Fixed
- 双永续持仓期间，当前费率排序不再支持原持仓方向时，通过既有受管平仓流程退出，避免费差仍大但方向反转时继续持有。

## [3.111.0-rc345] - 2026-09-29（未发布）

### Fixed
- 双永续策略恢复已有运行态后，只有两腿均有仓且方向相反时才允许启动；单腿或同向仓位保持阻断，避免恢复后裸露敞口无人管理。

## [3.111.0-rc344] - 2026-09-29（未发布）

### Fixed
- 双永续策略重启时，仅在支持按 ClientOrderID 查询的交易所明确证明订单已终态且零成交、提交前后仓位一致时自动清除未决意图；成交、缺单、查单不支持或任何证据不一致仍拒绝启动。运行态 schema 升至 3。

## [3.111.0-rc343] - 2026-09-29（未发布）

### Fixed
- 资金费双永续策略的每条腿在交易所下单前持久化并传递唯一 ClientOrderID 与交易对/方向/数量；旧版已解决状态可迁移，缺少订单身份的旧未决意图继续拒绝启动。

## [3.111.0-rc342] - 2026-09-29（未发布）

### Fixed
- 下单价格锁续租失败时立即取消受锁保护的执行上下文，并禁止后续重试提交；已发请求仍按不确定结果核验，避免失锁后释放潜在成交占用。

## [3.111.0-rc341] - 2026-09-29（未发布）

### Fixed
- 提现状态更新仅允许从 processing 单向进入 pending/completed/failed；完成必须带可核验流水号，缺失或状态已变化的记录明确报错，防止覆盖未决核账锁。

## [3.111.0-rc340] - 2026-09-29（未发布）

### Fixed
- 自动与手动提现按账户作用域/交易所互斥未决划转，并在原子预留后重新读取账户资金证据；余额校验失败时释放预留，不调用划转。

## [3.111.0-rc339] - 2026-09-29（未发布）

### Fixed
- 已保存交易之外补查到的成交手续费在完成经济对账前持久化封锁新开仓，避免风控净盈亏因未入账费用而偏乐观。

## [3.111.0-rc338] - 2026-09-29（未发布）

### Fixed
- 限制全局同时运行的参数优化任务为一个，并将优化 worker 控制在可用 CPU 的一半以内；繁忙时 API 返回 429，避免优化并发挤占交易运行时资源。

## [3.111.0-rc337] - 2026-09-29（未发布）

### Fixed
- 非流式风控成交来源返回查询区间外的记录时拒绝发布日盈亏，防止旧日或未来成交污染当前风险指标。

## [3.111.0-rc336] - 2026-09-29（未发布）

### Fixed
- 非流式成交源与多 Bot 未实现盈亏汇总在浮点数溢出时拒绝发布风控指标，避免非有限总额绕过阈值比较。

## [3.111.0-rc335] - 2026-09-29（未发布）

### Fixed
- 连亏统计对零手续费历史成交不再要求计价币标签：盈亏正负与计价币无关；非零手续费仍必须证明与盈亏同币，避免把未知手续费单位带入净盈亏符号。

## [3.111.0-rc334] - 2026-09-29（未发布）

### Fixed
- 风控日盈亏固定按 USDT 阈值口径核验：成交记录持久化盈亏计价币，拒绝混币累计、非 USDT 盈亏及未换算手续费；未实现盈亏也按 Bot 报价资产核验。历史未知计价币不猜测回填，健康状态失败关闭。

## [3.111.0-rc333] - 2026-09-29（未发布）

### Fixed
- 风控成交历史使用 SQL 流式查询完整累计今日已实现盈亏，并按最新优先扫描连亏至首笔盈利，避免高频账户达到有界查询条数后长期无法获得有效指标。

## [3.111.0-rc332] - 2026-09-29（未发布）

### Fixed
- 风控成交历史达到查询条数上限时将该轮指标判为不可用，避免把可能截断的已实现盈亏或连亏计数作为完整结果发布。

## [3.111.0-rc331] - 2026-09-29（未发布）

### Fixed
- 敞口标记报价失效或过期时，立即封锁开仓并核实撤销本执行器自有开仓单；报价恢复且撤单核实完成前保持门控。

## [3.111.0-rc330] - 2026-09-29（未发布）

### Fixed
- 串行化并发报价/限额更新触发的敞口超限门控迁移，避免同一超限事件启动重复的自有开仓撤销核验流程。

## [3.111.0-rc329] - 2026-09-29（未发布）

### Fixed
- 每个有效行情事件均更新共享执行器敞口标记价；标记价上升导致持仓与在途开仓预计名义敞口超限时，立即封锁新开仓并核实撤销本 Bot 开仓委托。

## [3.111.0-rc328] - 2026-09-29（未发布）

### Fixed
- 手動暫停只阻止新增開倉，不再跳過既有持倉的網格風控、止損和保護性平倉核驗。

## [3.111.0-rc327] - 2026-09-29（未发布）

### Fixed
- 多策略啟動及狀態恢復期間先封鎖共用開倉入口，全部策略成功啟動後才解除本次門控，避免後續策略恢復失敗時前序策略提前下單。

## [3.111.0-rc326] - 2026-09-29（未发布）

### Fixed
- 特殊策略風控更新失敗時回滾 Bot 設定並封鎖新增開倉；成功重試後只解除本次不確定性封鎖。

## [3.111.0-rc325] - 2026-09-29（未发布）

### Fixed
- 特殊策略風控熱更新改走其實際運行時回調並受已核實 Bot 預算封頂；沒有風控應用能力的運行時拒絕回報成功。

## [3.111.0-rc324] - 2026-09-29（未发布）

### Fixed
- 通用開倉控制熱更新現在也受 Bot 啟動核實的名義資金上限約束；硬上限下沉至倉位風控發布入口，API 保存前同步封頂。

## [3.111.0-rc323] - 2026-09-29（未发布）

### Fixed
- 運行中 Bot 的風控 API 與配置熱更新現在受啟動時核實的資金名義上限約束，不允許只改高 Bot 級倉位限額便繞過資金上限。

## [3.111.0-rc322] - 2026-09-29（未发布）

### Fixed
- 同一凭據/市場帳戶的資金承諾按報價資產分開彙總，避免 USDT、USDC 等不同單位互相相加；運行中的候選 Bot 使用交易所報價資產，其他配置依已知交易對後綴判別，無法識別時拒絕核算。

## [3.111.0-rc321] - 2026-09-29（未发布）

### Fixed
- 多策略回測在標記權益觸及維持保證金時立即以不利滑點強制平倉並計入手續費；K 線估值採持倉方向的不利 OHLC 極值。已強平策略跳過後續行情/交易且不參與期末恢復性平倉；只有實際入帳成交才回調 `OnTrade`。結果與報告保留逐策略觸發價、實際成交價及成本明細，即使策略 ID 重複也不串寫事件。

## [3.111.0-rc320] - 2026-09-29（未发布）

### Fixed
- 多策略回測統一現金與帶符號持倉市值的權益口徑；買賣成交現金流按名義金額入帳、成交量完整統計、手續費每筆僅扣一次，完成交易歸集按數量分攤的進/出場費並以淨 PnL 計算勝率/盈虧因子，反手與單向超額平倉按實際成交量處理，期末權益覆蓋收官 K 線點。

## [3.111.0-rc319] - 2026-09-29（未发布）

### Fixed
- 网格回测不再把收盘回到原侧的影线触价臆测为成交；仅记录前收盘至本收盘净穿越且被当根 K 线范围覆盖的档位，降低 OHLC 模拟虚增交易机会的风险。

## [3.111.0-rc318] - 2026-09-29（未发布）

### Fixed
- 網格回測权益曲線改於每根 K 線撮合後記錄，末點納入當根成交/費用並與 FinalCapital 一致，walk-forward 折間複利不再漏掉測試窗最後一根 K 線交易。

## [3.111.0-rc317] - 2026-09-29（未发布）

### Fixed
- 每筆成交保留可稽核滑點損失，walk-forward 改由測試窗口逐筆成交記錄求和，不再信任回測器的滑點摘要欄位，並按資本縮放連續樣本外成交。

## [3.111.0-rc316] - 2026-09-29（未发布）

### Fixed
- walk-forward 每折由逐 K 線權益/成交/滑點證據重算訓練與測試指標，不再信任 runner 的預彙總指標；缺失、錯位或非法權益曲線拒絕出具樣本外結果。

## [3.111.0-rc315] - 2026-09-29（未发布）

### Fixed
- walk-forward 樣本外優化拒絕重複時間戳、nil/非法 OHLCV 及偏離中位採樣間距超過 1%（至少 1 秒容差）的 K 線序列，避免不等間隔觀測污染年化風險指標。

## [3.111.0-rc314] - 2026-09-29（未发布）

### Fixed
- 啟用資金費的多策略回測須證明事件序列覆蓋 K 線回測首尾；存在已聲明結算週期時，超過週期間隔的缺口會拒絕回測，避免殘缺成本序列照常產生結果。

## [3.111.0-rc313] - 2026-09-29（未发布）

### Fixed
- tick 回放資金費事件支援攜帶結算標記價並優先按該價入帳；缺少標記價沿用最後行情價，提供無效標記價時拒絕回放。

## [3.111.0-rc312] - 2026-09-29（未发布）

### Fixed
- 資金費 CSV/API 匯出若含結算標記價，現在按該價格計算結算名義值；缺少標記價的舊格式保留結算前最近 K 線價格回退，無效標記價拒絕載入。

## [3.111.0-rc311] - 2026-09-29（未发布）

### Fixed
- 回放引擎按資金費資料中的實際結算時間逐筆入帳，監控器亦採用下一個已知結算點；無事件序列時保留固定 8 小時費率回退。

## [3.111.0-rc310] - 2026-09-29（未发布）

### Fixed
- 資金費 CSV 依欄位名稱解析結算時間與實際費率，支援 Binance 動態結算間隔欄位；不再把間隔小時數誤讀成費率，未知多欄結構在嚴格回測中拒絕載入。

## [3.111.0-rc309] - 2026-09-29（未发布）

### Fixed
- 多策略回測資金費按結算前最後可用價格計算名義值，避免沿用平均開倉價；結算前先處理資金費，避免引用當根尚未完成 K 線的收盤價。

## [3.111.0-rc308] - 2026-09-29（未发布）

### Fixed
- 修正多策略回測資金費方向：多頭支付正費率、空頭收取正費率，負費率時反向結算；回測餘額及資金費統計均使用帶方向的成本。

## [3.111.0-rc307] - 2026-09-29（未发布）

### Security
- 回測啟用資金費時改為嚴格載入完整可解析樣本，且 `Run()` 再次校驗直接注入的資金費序列；缺資料、壞行/壞文件、非有限費率、無序或重複時間均停止回測，不再靜默按零資金費產生結果。

## [3.111.0-rc306] - 2026-09-29（未发布）

### Security
- 標準 Bot 明確要求啟用敞口預留簿；缺失時物理執行器拒絕新增開倉，限額設定不再靜默成功，減倉仍可執行。

## [3.111.0-rc305] - 2026-09-29（未发布）

### Security
- 多策略回测在初始化、加载数据及运行前验证资本、手续费、杠杆、滑点和成交量限制；拒绝负手续费/返利及非有限或不可能的撮合参数，nil 配置不再触发 panic。

## [3.111.0-rc304] - 2026-09-29（未发布）

### Security
- 資金費套利啟動時核對現貨、合約及反向槓桿腿基礎幣/報價幣；預算僅按 USDT 錢包核實，非 USDT 或資產不匹配時拒絕啟動。

## [3.111.0-rc303] - 2026-09-29（未发布）

### Security
- 資金費策略的自動退出、人工平倉及停止前平倉納入同帳戶錢包協調；開倉失敗補償沿用既有鎖，避免同帳戶平倉與另一 Bot 開倉/劃轉交錯。

## [3.111.0-rc302] - 2026-09-29（未发布）

### Security
- 同账户 `funding_carry` Bot 的双腿開倉、資金劃轉及利潤歸集現按帳戶作用域串行協調並為長操作續租；不覆蓋普通 Bot 或外部帳戶操作。

## [3.111.0-rc301] - 2026-09-29（未发布）

### Security
- 增加舊版網格 v1 快照升級失敗關閉回歸；舊快照無法證明不存在未決手續費補查，不得自動視為 v2 空倉狀態。

## [3.111.0-rc300] - 2026-09-29（未发布）

### Security
- 補查在途標記寫入失敗時不再啟動成交手續費 REST 查詢；新增失敗寫入後重試及重啟 pending 快照阻斷回歸。

## [3.111.0-rc299] - 2026-09-29（未发布）

### Security
- 網格異步成交手續費補查改為先持久化在途標記再發起 REST 查詢；未完成補查的快照不能走空倉啟動捷徑，補查完成後再持久化清除。

## [3.111.0-rc298] - 2026-09-29（未发布）

### Security
- 同账户预算聚合统一去除 Bot ID 首尾空白，并为未指定交易所的旧 Bot 按当前交易所生成规范身份，避免身份冲突漏检或同一 Bot 重复计入。

## [3.111.0-rc297] - 2026-09-29（未发布）

### Security
- 同账户资金预算聚合遇到重复 Bot ID 时拒绝启动，避免静默去重造成账户承诺少算。

## [3.111.0-rc296] - 2026-09-29（未发布）

### Security
- 資金費期現自動劃轉時保留同帳戶其他 Bot 的現貨/合約配置資金，利潤歸集不得低於全帳戶合約預算或本策略實際持倉名義值，避免本 Bot 搬用其他 Bot 的預算。

## [3.111.0-rc295] - 2026-09-29（未发布）

### Security
- 資金費期現反向開倉前核實槓桿錢包 USDT 足以覆蓋單腿名義資金；啟用反向策略時，啟動預算也按同帳戶 spot_margin 錢包聚合，餘額不足或不可讀時不借幣。

## [3.111.0-rc294] - 2026-09-29（未发布）

### Security
- 啟動預算按交易所憑據與市場類型聚合同帳戶配置承諾：期現及雙永續策略按每條腿各半計入，普通 Bot 全額計入；餘額讀取失敗或配置承諾超額時拒絕啟動。

## [3.111.0-rc293] - 2026-09-29（未发布）

### Security
- 資金費期現利潤歸集不再假設固定 5 倍槓桿；至少保留本策略持倉全額名義價值與安全緩衝，餘額、持倉方向或價格資料無效時停止劃轉。

## [3.111.0-rc292] - 2026-09-29（未发布）

### Security
- 資金費期現每次開倉前核實合約保證金與現貨腿的 USDT 餘額；自動劃轉預留現貨買單本金、計價幣手續費及配置保留額，並在劃轉後重新核對兩邊餘額。

## [3.111.0-rc291] - 2026-09-29（未发布）

### Security
- 雙永續資金費差啟動前核對兩腿交易所回報的基礎資產必須一致；無法識別或跨資產的腿拒絕啟動，避免將非對沖交易當作價差套利。

## [3.111.0-rc290] - 2026-09-29（未发布）

### Security
- 雙永續資金費差開倉數量按較高腿價格計算並向下取整，確保價格基差不會令任一腿名義價值超過預算的一半。

## [3.111.0-rc289] - 2026-09-29（未发布）

### Security
- 雙永續資金費差 Bot 啟動前必須核實兩腿均為 USDT 合約並讀取兩邊可用餘額；總名義預算按較低腿餘額的兩倍封頂，不假設槓桿，任何餘額缺失或無效均拒絕啟動。

## [3.111.0-rc288] - 2026-09-29（未发布）

### Security
- Bot 啟動前無法刷新主配置、讀取/解析單 Bot 配置快照，或待啟動 Bot 已不存在於最新配置時拒絕啟動，避免使用過期 Bot 清單計算同帳戶資金預算。

## [3.111.0-rc287] - 2026-09-29（未发布）

### Fixed
- 动态分配目标与现有权重一致时不再执行边界夹紧，确保无样本回退不会改变当前资金分配。

## [3.111.0-rc286] - 2026-09-29（未发布）

### Security
- 动态资金分配在所有策略尚无成交样本时保持现有权重；未实现的 Sharpe 与最大回撤字段不再按零值计分，避免自动把资金权重错误推向均分。

## [3.111.0-rc285] - 2026-09-29（未发布）

### Fixed
- SQLite/MySQL 存储服务启动时幂等创建执行意图日志表；迁移失败则拒绝初始化，避免 Bot 因缺表而启动后持续封锁开仓。

## [3.111.0-rc284] - 2026-09-29（未发布）

### Security
- 標準單交易所運行時每次 Bot 啟動前按憑據、環境和市場類型彙總已配置 Bot 預算，超過已驗證可用餘額時封鎖開倉；資金費雙腿策略的跨帳戶/跨市場預算尚未接入此檢查。

## [3.111.0-rc283] - 2026-09-29（未发布）

### Security
- 將已核實的 Bot 資金預算接入每個倉位風控的總名義價值上限，覆蓋網格與多策略待成交/已成交敞口；餘額不可核實時在首筆開倉前封鎖整個 Bot。

## [3.111.0-rc282] - 2026-09-29（未发布）

### Security
- 策略运行时资金预算现受交易所已确认的可用计价币余额约束；余额或计价币无法核实时预算归零并封锁该 Bot 新开仓，不再依赖 5000 USDT 默认值放行。

## [3.111.0-rc281] - 2026-09-29（未发布）

### Security
- 移除资金历史接口生成的虚构余额与盈亏曲线；可信持久化账本接入前明确不可用，全局仪表盘仅隐藏历史曲线而不影响其他数据。

## [3.111.0-rc280] - 2026-09-29（未发布）

### Security
- 策略资金上限、预留保证金与资金锁定尚未接入实时风控前统一拒绝写入；再平衡仅允许预览，避免返回虚假的成功状态。

### Fixed
- 再平衡拒绝未知模式和非法权重，零权重时使用均分预览，避免除零与无效金额。

## [3.111.0-rc279] - 2026-09-29（未发布）

### Security
- SaaS 實例操作現在必須使用有效用戶身份並嚴格核對實例所有權；未配置實例服務時安全拒絕，全局實例指標僅限管理員。
- SaaS 收費實例在訂閱支付履約未接通前不再創建，移除 `demo_user` 回退；實例日誌查詢行數限制在 1–1000。

## [3.111.0-rc278] - 2026-09-29（未发布）

### Security
- 策略市场在授权支付与授权存储未接通前不再虚报购买成功；未授权的付费策略不能通过启用或配置接口打开，未实现的批量更新明确返回不可用。

### Fixed
- 移除策略详情中未经核验的胜率、平均收益、最大回撤、夏普比率与交易笔数样例，避免被误读为真实实盘/回测结果。

## [3.111.0-rc277] - 2026-09-29（未发布）

### Security
- Stripe 訂閱建立、改套餐、取消與續訂在真實供應商履約尚未接通前一律拒絕；未驗簽或未處理的 Stripe webhook 不再回報成功。
- 訂閱 API 移除 demo 用戶回退，要求有效用戶身份並對未初始化服務安全回應。

## [3.111.0-rc276] - 2026-09-29（未发布）

### Security
- 加密货币支付在实际收款地址、实时报价与订阅履约尚未配置前一律拒绝创建或确认付款；Coinbase webhook 强制验签，交易哈希以本人、支付方式与状态条件持久化，管理确认要求管理员会话。
- 支付服务未初始化、免登录本地身份或缺少有效用户身份时拒绝支付操作；移除 demo 用户回退及跳过所有权校验的行为。

## [3.111.0-rc275] - 2026-09-29（未发布）

### Fixed
- 盈利总览和策略可提现额仅汇总当前账户、逐币种核实过成交与资金费覆盖的 USDT 永续已实现盈亏；已完成提取作为新核算水位，未决/自动提取流阻断可提现额，历史或账目无法核实时不展示未经验证的金额。

## [3.111.0-rc274] - 2026-09-29（未发布）

### Fixed
- 提取详情改为读取当前账户的持久化记录；取消接口不再虚报取消成功，pending 转账必须走流水核账。

## [3.111.0-rc273] - 2026-09-29（未发布）

### Fixed
- 启动空仓核验、意图恢复与 Exposure Seed 共用下单协调屏障，避免快照期间并发提交造成空仓账本失真。

## [3.111.0-rc272] - 2026-09-29（未发布）

### Fixed
- 重启恢复对未结算的零成交撤单/过期意图重新查验交易所终态后才标记 settled；若查单发现成交、身份不符或查询失败，则持久保留核账阻断。

## [3.111.0-rc271] - 2026-09-28（未发布）

### Fixed
- 启动恢复不再把 journal 缓存的零成交终态直接略过；会重新查询精确归属的交易所订单，发现迟到成交或核验失败时保留 `ErrOrderUnknown` 与开仓阻断。

## [3.111.0-rc270] - 2026-09-28（未发布）

### Fixed
- 零成交终态复核遇到暂时查询失败、订单暂不可见或仍未到终态时，在保持开仓阻断的前提下按退避间隔重试；超出调用期限仍无法核实时保留持久核账锁。

## [3.111.0-rc269] - 2026-09-28（未发布）

### Fixed
- 零成交终态结算只接受 CANCELED/CANCELLED、EXPIRED 或 REJECTED；矛盾的 `FILLED` 零成交回报保持待核账。

## [3.111.0-rc268] - 2026-09-28（未发布）

### Fixed
- 零成交执行意图使用专用结算路径，并要求交易所终态查询及合并后的 journal 成交量均为零；迟到成交不再被误结算。

## [3.111.0-rc267] - 2026-09-28（未发布）

### Fixed
- 核验零成交终态时接受交易所按既有规则返回的 broker 前缀订单 ID，同时仍要求精确匹配规范 ID、订单号、交易对和终态。

## [3.111.0-rc266] - 2026-09-28（未发布）

### Fixed
- 网格空状态启动核验额外要求所有恢复槽位均为 `FREE`；异常残留的 `PENDING/LOCKED` 槽位不再被误判为空账户。

## [3.111.0-rc265] - 2026-09-28（未发布）

### Fixed
- 网格槽位已持久化确认的零成交撤单/过期/拒绝终态后，异步向交易所复核并结算对应执行意图；复核失败保留核账记录和开仓阻断，不影响有成交的未完成恢复路径。

## [3.111.0-rc264] - 2026-09-28（未发布）

### Fixed
- 启动时按 Bot/账户/交易所/市场/交易对严格校验并加载网格槽位快照；仅快照自身也证明无持仓、活动订单、未结费用或成本时，才允许进入原有交易所空账户核验流程。非空快照仍封锁开仓，尚未实现与交易所仓位/挂单及执行意图的完整恢复核对。

## [3.111.0-rc263] - 2026-09-28（未发布）

### Fixed
- 网格订单更新后持久化完整槽位成本、费用与累计成交游标；快照异常会保持开仓阻断。该快照尚不用于自动恢复或结算执行意图。

## [3.111.0-rc262] - 2026-09-28（未发布）

### Fixed
- 網格已實現成交寫入失敗時，將完整幂等成交憑據持久化到執行意圖，啟動時按運行範圍與成交身份校驗後重放；重放或 journal 結算未確認時仍阻斷新開倉。

## [3.111.0-rc261] - 2026-09-28（未发布）

### Fixed
- 舊版已完成提現的收益檢查點改用交易所完成確認時間，而非更早建立預留的時間；缺少可信完成時間時拒絕再次提現，避免重複計入確認前收益。

## [3.111.0-rc260] - 2026-09-28（未发布）

### Fixed
- 統一 MySQL 資金與提現整合測試的 DSN 環境變數；會刪除資料表欄位的遷移測試另要求明確 destructive-schema opt-in，避免誤改共用資料庫。

## [3.111.0-rc259] - 2026-09-28（未发布）

### Fixed
- 自動與手動提现將同一交易所已完成的無賬戶作用域舊轉帳作為全局收益核算起點；結果未明或缺少可信時間的記錄仍阻斷提现，僅附核賬流水參考且人工確認未發生的失敗記錄可排除。

## [3.111.0-rc258] - 2026-09-28（未发布）

### Fixed
- 自動與手動提現在轉帳前核對運行中交易所實例的憑據作用域與收益賬本；key 輪換或賬戶切換後舊規則不得使用新賬戶餘額提取舊作用域利潤。

## [3.111.0-rc257] - 2026-09-28（未发布）

### Fixed
- 資金費覆蓋水位首次初始化不再回補 API key 新作用域建立前的 30 天舊收益；後續同步沿用該作用域最早核驗時間並按交易所保留窗口前移，避免換 key 後將已提取歷史利潤再次計入。

## [3.111.0-rc256] - 2026-09-28（未发布）

### Added
- 新增隔离 MySQL 集成回归：覆盖资金费账本并发幂等、身份冲突拒绝及提现覆盖水位读写与区间边界。

## [3.111.0-rc255] - 2026-09-28（未发布）

### Fixed
- 提现前将账户资金费、已实现盈亏和手续费流水与请求交易对精确核对；无法归属或属于其他交易对时拒绝划转，避免单交易对盈利掩盖其他交易对亏损。启用自动提现规则也必须绑定交易对及账户作用域。

## [3.111.0-rc254] - 2026-09-28（未发布）

### Fixed
- 手動內部劃轉若交易所未返回可核驗的流水號，按結果未核實保留預留並禁止重複提交，不再回報提取完成。

## [3.111.0-rc253] - 2026-09-28（未发布）

### Fixed
- Binance 通用划转响应必须包含正数 transfer ID；缺失 ID 被 SDK 解码为 `0` 时不再伪装成非空成功回执，避免未核实划转记为完成。

## [3.111.0-rc252] - 2026-09-28（未发布）

### Fixed
- 成交历史同步遇到超出请求截止时间的交易所记录时停止并拒绝推进完整性水位，避免分页未完成却把不完整成交历史用于提现利润核算。

## [3.111.0-rc251] - 2026-09-28（未发布）

### Fixed
- 批量替换自动提现规则时，若同一收益流存在未核实的手动转账则拒绝启用自动规则，并保留原有规则，避免绕过单条规则更新路径的保护。

## [3.111.0-rc250] - 2026-09-28（未发布）

### Fixed
- OKX 内部划转适配器将系统通用 `UMFUTURE ↔ SPOT` 标签映射到 OKX `TRADING ↔ FUNDING` 账户，避免自动/手动划转预留后才因账户类型不支持而进入错误的待核账状态。

## [3.111.0-rc249] - 2026-09-28（未发布）

### Fixed
- 自动提现遇到交易所返回空 transfer ID 即使无 error 也按结果未核实处理，保留预留与 claim 并阻止自动重试，避免把无回执转账记成已完成。

## [3.111.0-rc248] - 2026-09-28（未发布）

### Fixed
- 自动提现 claim 超时恢复可释放已有明确终态转账记录的陈旧 claim；完成记录仍计入已预留金额，避免状态写回崩溃造成永久锁定或重复划转。

## [3.111.0-rc247] - 2026-09-28（未发布）

### Fixed
- 自动提现规则 claim 增加租约时间与转账预留令牌 fencing；进程崩溃留下且无预留记录的过期 claim 可恢复，失去 claim 的旧执行器不能再发起转账，历史无时间戳 claim 保持人工核账保护。

## [3.111.0-rc246] - 2026-09-28（未发布）

### Fixed
- 逐笔成交存储层只接受规范的 BUY/SELL 方向，避免其他写入调用方绕过同步入口校验并写入无法正确统计的账本记录。

## [3.111.0-rc245] - 2026-09-28（未发布）

### Fixed
- 订单成交进入账本前校验并规范买卖方向；受管订单成交方向与父订单冲突时拒绝写入，避免错误方向污染交易统计与盈亏账本。

## [3.111.0-rc244] - 2026-09-28（未发布）

### Fixed
- 提现前的账户现金流校验改为对已知类型使用显式 allowlist，未识别收入类型不再被静默忽略，避免未来交易所类型变更绕过提现安全门。

## [3.111.0-rc243] - 2026-09-28（未发布）

### Fixed
- 配对成交 Bot 归属回填增加 symbol 精确匹配，避免不同交易对复用订单号时跨币种串账；SQLite 和 MySQL 8.0.46 回归通过。

## [3.111.0-rc242] - 2026-09-28（未发布）

### Fixed
- 配对成交 Bot 归属回填拒绝同作用域重复订单的冲突 Bot 身份，以及买卖两腿归属不一致的记录，避免用任意 `LIMIT 1` 结果污染历史账本；通过 MySQL 8.0.46 回归验证。

## [3.111.0-rc241] - 2026-09-28（未发布）

### Fixed
- 配对成交 Bot 归属回填要求交易所、账户、市场类型和凭据作用域一致，防止不同账户或市场复用订单号时发生账本串归属。

## [3.111.0-rc240] - 2026-09-28（未发布）

### Fixed
- SQLite/MySQL 均先迁移 `orders` 再回填配对成交 `bot_id`，并在每次启动重试；回填失败会阻止存储初始化继续。新增回归验证旧记录归属恢复、重复回填安全、已有归属不覆盖及无匹配记录保持未归属。

## [3.111.0-rc239] - 2026-09-28（未发布）

### Fixed
- 进程退出时为跨交易所资金费价差策略接入专用停机流程：先停止并等待策略循环，再分别平掉并核验两条腿；任一腿残留或仓位快照为 nil 都报告未核实，不误报退出平仓成功。

## [3.111.0-rc238] - 2026-09-28（未发布）

### Fixed
- 进程退出平仓将交易所 `nil, nil` 持仓响应视为未核实，不再当成明确空仓；只有非 nil 的显式空快照才能证明已平。

## [3.111.0-rc237] - 2026-09-28（未发布）

### Fixed
- 熔断与紧急中心的 Bot 撤单现在只处理本执行器拥有的开仓单，并验证交易所终态；撤单失败、未知或无法核实会返回错误，不再把本地批量撤单请求当成成功。

所有重要的專案更新都會記錄在此檔案中。

## [3.111.0-rc236] - 2026-09-28（未发布）

### Fixed
- 手动利润划转必须指定精确交易所/交易对，并通过逐笔已实现盈亏、资金费与成交覆盖、账户流水、实时 USDT 可转余额及最大划转额校验；以账户级事务预留抵御并发重复请求，并与自动划转共享预留统计。仅支持合约到账户的 USDT 内部划转，钱包提现明确拒绝。
- 修复自动规则处理使用过期启用状态快照时仍可认领已禁用规则的问题；禁用规则不再允许新 claim。
- 手动内部划转费用估算改为真实的零手续费/即时到账，不再套用虚构链上提现费率。

## [3.111.0-rc235] - 2026-09-28（未发布）

### Fixed
- 盈利汇总不再吞掉资金费统计错误并以 0 伪装成功；交易所实现盈亏改为按当前交易所凭据作用域直接聚合，不再跨账户混算或被 1 万笔上限截断；无可验证作用域时不返回该指标。

## [3.111.0-rc234] - 2026-09-28（未发布）

### Fixed
- 修复 MySQL 初始化时先于 `orders` 表执行配对成交 `bot_id` 回填，导致回填失败并被降级为警告的问题；现在在订单表迁移完成后执行。

## [3.111.0-rc233] - 2026-09-28（未发布）

### Fixed
- 修复 MySQL 全新初始化时 reconciliation_history 复合索引超过 InnoDB 3072 字节键长限制的问题；账户作用域使用有界前缀索引，查询仍校验完整值。

## [3.111.0-rc232] - 2026-09-28（未发布）

### Fixed
- 修复 MySQL 全新初始化配对成交表时重复声明 `bot_id`、`market_type`、`account_scope` 导致服务启动失败的问题；MySQL bot_id 索引迁移改为存在性检查后再创建。
- 新增可通过 `QUANTMESH_MYSQL_TEST_DSN` 启用的 MySQL 8.0 存储迁移/并发规则集成测试。

## [3.111.0-rc231] - 2026-09-28（未发布）

### Fixed
- 自动利润划转规则写入改为 SQLite/MySQL 对应 upsert 方言，并通过事务化账户锁串行化全量替换、单条 upsert 与删除，避免 MySQL 并发检查绕过同收益流唯一约束。

## [3.111.0-rc230] - 2026-09-28（未发布）

### Fixed
- 自动利润划转前读取覆盖本次核算区间的完整 Binance USDT 账户流水；保险清算、未分配账户费用/利息、流水证据缺失/过期或范围不足时，在预留和转账前拒绝执行。

## [3.111.0-rc229] - 2026-09-28（未发布）

### Fixed
- 自动利润划转规则在 API 和存储层拒绝同账户作用域/交易所/交易对的重复启用配置，冲突通过 HTTP 400 返回；单条规则 upsert 同时校验规则 ID 的账户归属，阻止跨账户篡改。

## [3.111.0-rc228] - 2026-09-28（未发布）

### Fixed
- 自动利润划转调度拒绝同一账户作用域/交易所/交易对的多条启用规则，避免不同频率或规则 ID 对同一成交利润重复核算和划转。

## [3.111.0-rc227] - 2026-09-28（未发布）

### Fixed
- 自动利润划转同时受 Binance 新鲜 USDT 可用余额与交易所 `maxWithdrawAmount` 限制；转出上限缺失、异常或超出可用余额时 fail closed。

## [3.111.0-rc226] - 2026-09-28（未发布）

### Fixed
- 自动利润划转前读取 Binance 未缓存的单 USDT 合约账户可用余额；账户币种/模式无法确认、余额读取失败或待转金额高于可用余额时，在创建划转预留及发起转账前拒绝执行。

## [3.111.0-rc225] - 2026-09-28（未发布）

### Fixed
- Binance 资金费/收入同步逐条严格验证金额、流水 ID、币种、收入类型和时间范围；nil 响应、解析异常或响应越界时整批失败，不再将无效金额默认为 0 并推进覆盖水位。

## [3.111.0-rc224] - 2026-09-28（未发布）

### Fixed
- 自动提现改用完整覆盖的交易所逐笔实现盈亏减 USDT 手续费，再叠加已覆盖的 USDT 资金费；成交历史覆盖不足、存在未知盈亏或非 USDT 手续费时拒绝划款；订单成交历史回补窗口扩为近 30 天。

## [3.111.0-rc223] - 2026-09-28（未发布）

### Fixed
- 逐笔成交账本明确区分交易所确认的零实现盈亏与未提供盈亏；Binance/Bybit 历史记录及 Binance 实时订单成交捕获保留该字段状态，不再把缺失值伪装成零。

## [3.111.0-rc222] - 2026-09-28（未发布）

### Fixed
- 自动利润划转按精确交易对校验资金费同步覆盖，只将已核实区间内的 USDT 成交净利与 USDT 资金费净额合算；资金费/手续费存在未知币种、缺覆盖或历史窗口超出覆盖时拒绝划转。
- Binance 资金费成功回补后持久化最近覆盖区间；仅有真实收入历史实现的交易所可标记覆盖，单页达到上限、记录字段越界或部分持久化失败均不刷新水位。
- 自动划转窗口截止到最近一次已完整同步的时刻，避免把尚未同步的尾部现金流当作零；日/周规则在失败后每 5 分钟重试，而非错过整周期。

## [3.111.0-rc221] - 2026-09-28（未发布）

### Fixed
- 资金费流水增加稳定身份键和唯一约束，重复回补仅接受账务字段一致的记录；无法核验流水身份或发现同身份金额冲突时不再静默写入。
- 资金费历史回补在启动约 1 分钟后立即执行，不再等到首个 6 小时定时周期；逐条记录存储失败会输出可定位日志。

## [3.111.0-rc220] - 2026-09-28（未发布）

### Fixed
- 自动利润划转的已实现净利查询改为严格 `(since, end]` 窗口；恰好落在上次成功截止点的成交不会在下一周期重复计入。

## [3.111.0-rc219] - 2026-09-28（未发布）

### Fixed
- 撤单操作增加按订单身份的进程内协调，确保 NopLock/单实例模式下不同执行器也不会并发向交易所重复撤同一订单。

## [3.111.0-rc218] - 2026-09-28（未发布）

### Fixed
- 撤单锁服务故障或订单已被其他执行者锁定时 fail closed，禁止绕过锁直连交易所；撤单锁释放使用独立有界清理上下文，并拒绝无效订单 ID。

## [3.111.0-rc217] - 2026-09-28（未发布）

### Fixed
- 对未接入受管订单意图与风险准入的旧期现套利开关，在 futures Bot 启动时明确拒绝；避免界面显示已启用但下单适配器始终返回未实现。

## [3.111.0-rc216] - 2026-09-28（未发布）

### Fixed
- 受管手动/异步平仓的撤单改为经统一执行器；缺少受管取消能力时拒绝直连交易所，保留未知状态。

## [3.111.0-rc215] - 2026-09-28（未发布）

### Fixed
- FIX 新单改走统一订单执行器，纳入开仓门控、持久意图和风险准入；拒绝重复 ClOrdID，持久化失败不再静默忽略。
- FIX 改单在无法核实旧单终态及竞态成交量前 fail closed，不撤旧单、不提交替代单；市场单不再被错误要求提供价格。

## [3.111.0-rc214] - 2026-09-28（未发布）

### Fixed
- 对账、标准下单和跨所资金费差策略共享进程内交易所/交易对协调锁；跨进程仍由配置的分布式锁协调，取消等待可及时释放本地屏障。

## [3.111.0-rc213] - 2026-09-28（未发布）

### Fixed
- 跨交易所永续资金费差策略在两腿持仓/挂单核验、初始所有权落盘及成对开平仓期间持有共享协调锁；续租或释放失败保留待核状态。

## [3.111.0-rc212] - 2026-09-28（未发布）

### Fixed
- 持仓/挂单快照与标准订单提交共用交易所-交易对分布式协调锁；对账期间新开/平仓等待，排空已准入提交后再取快照并同步，历史写库移出锁定窗口。

## [3.111.0-rc211] - 2026-09-28（未发布）

### Fixed
- 持仓对账现确认并使用交易所未完成挂单快照；本地或交易所仍有可成交委托时跳过仓位槽位同步，避免单次仓位快照覆盖在途订单敞口。

## [3.111.0-rc210] - 2026-09-28（未发布）

### Fixed
- 持仓对账拒绝 nil、畸形、非有限数值及重复交易对的快照，避免把无法核实的数据当作空仓并清除本地仓位。

## [3.111.0-rc209] - 2026-09-28（未发布）

### Fixed
- 持仓对账查询继承生命周期超时与取消；限流等待可取消，取消后仍使用有界清理上下文释放分布式锁。

## [3.111.0-rc208] - 2026-09-28（未发布）

### Fixed
- 网格成交手续费统一以计价币记账，避免将已折算金额标注为原手续费币种而污染费用与净收益口径。

## [3.111.0-rc207] - 2026-09-28（未发布）

### Fixed
- 订单终态成交的逐笔账本异步核实期间立即暂停新增开仓；仅完整成交明细持久化成功后恢复，重复且已核实的回报可正确解除对应阻断。

## [3.111.0-rc206] - 2026-09-28（未发布）

### Fixed
- 補強 SpotShort 借幣崩潰窗口回歸：驗證交易所借幣前 prepared intent 已持久化、寫入失敗時不借幣，以及借幣成功但 transfer ID 寫入失敗時保留舊 intent、禁止賣出並阻斷重啟。

## [3.111.0-rc205] - 2026-09-28（未发布）

### Fixed
- 資金費策略停機平倉可組合授權期貨、現貨與保證金執行器，同時仍逐執行器限制平倉權限；人工平倉在停機屏障後拒絕進入。
- 策略停止逾時會保留失敗狀態，避免重複停止將未完成退出誤報為成功。

## [3.111.0-rc204] - 2026-09-28（未发布）

### Fixed
- 資金費套利支持策略自身的限額資金縮放、UTC 定時/週期開倉門控制及熱更新，不再因配置這些規則而拒絕啟動。
- Bot 人工平倉可路由到期現策略所有權流程：與再平衡串行，先核驗三條腿，再完成全倉配對退出並記錄結果；不支持的部分比例/執行方式明確拒絕。
- 開倉控制的狀態、配置、暫停/恢復 API 支持策略管理器，並保留目標匹配失敗時的單次錯誤響應。

## [3.111.0-rc203] - 2026-09-28（未发布）

### Fixed
- 開倉控制 API 的運行時不可用分支新增持久化回歸斷言，確保配置在未實際套用時不會寫入。

## [3.111.0-rc202] - 2026-09-28（未发布）

### Fixed
- 無 Bot 執行時管理器的測試/嵌入環境保留原有離線保存行為；僅在管理器已註冊且 Bot 正運行時，提前拒絕無法應用的限倉配置。

## [3.111.0-rc201] - 2026-09-28（未发布）

### Fixed
- 運行中 Bot 若沒有可應用限倉變更的控制器，開倉控制 API 會在寫入配置前拒絕請求，避免回報「已保存但未生效」並導致重啟後無法啟動。

## [3.111.0-rc200] - 2026-09-28（未发布）

### Fixed
- 資金費套利啟動時拒絕尚未由策略自有敞口控制器執行的限倉、定時與週期開倉規則，避免配置成功卻實際不生效。

## [3.111.0-rc199] - 2026-09-28（未发布）

### Fixed
- 特化策略 Bot 的暂停/恢复直接作用于共享开仓门，仓位状态明确标记策略自管且估值不可用；启动时持久化暂停配置也会生效。
- 特化策略运行时拒绝走单腿通用手动平仓接口，避免空仓位管理器导致误报或错误下单。

## [3.111.0-rc198] - 2026-09-28（未发布）

### Fixed
- 資金費期現運行時接入共用停機屏障：排空期貨/現貨/槓桿下單，按 Bot 自有 intent 撤單，並由策略執行雙腿有所有權核驗的退出；共享所有權時拒絕錯誤套用單腿進程平倉。
- 資金費策略停止平倉接受停機協調器的 context deadline，避免平倉流程脫離整體停機預算。

## [3.111.0-rc197] - 2026-09-28（未发布）

### Fixed
- 永續腿 IOC 未成交或部分成交時，期現策略立即按記錄所有權補償平倉；借幣賣單部分成交時先歸還未使用借幣，再按實際負債建立對沖。
- GTC 委託等待超時後經共用執行器撤單並查證終態；查不到終態時鎖定策略，不把未確認委託當作已結束。
- 共用訂單執行器撤單支援傳遞呼叫 context deadline，期現策略撤單也納入執行器控制。

## [3.111.0-rc196] - 2026-09-28（未发布）

### Fixed
- 資金費期現策略在持倉/負債核對失敗時，同步封鎖三條交易腿的共用開倉門；未知執行結果和所有權異常均阻止後續新增風險。

## [3.111.0-rc195] - 2026-09-28（未发布）

### Fixed
- 資金費期現策略的現貨、永續合約及槓桿下單改走共用訂單執行器和持久化 intent journal；僅在策略狀態已持久化並核驗交易所終態後結算 intent。
- 永續開倉使用帶 0.3% 價格邊界的 IOC 限價單，避免共用執行器拒絕未設名義邊界的市價開倉。
- 已由策略持久化敞口快照核算的終態訂單可標記 settled 並安全跨重啟恢復；未結算或結果不明的訂單仍阻止恢復和新增開倉。

## [3.111.0-rc194] - 2026-09-28（未发布）

### Fixed
- 資金費策略自動劃轉遇到餘額查詢失敗、可用資金不足或劃轉結果不明時停止開倉；成功劃轉後再次核對合約餘額足夠才繼續。

## [3.111.0-rc193] - 2026-09-28（未发布）

### Fixed
- 資金費期現策略恢復時允許已持久化且可核實的單腿殘留進入自動收尾，不再把已知的不平衡腿誤判成外部倉位；持倉中偵測到腿不平衡時立即執行有所有權校驗的平倉。
- 資金費期現停止平倉可在明確可重試錯誤後再次調用；現貨餘額小於策略記賬或賣單部分成交時保留殘餘記錄並報錯。
- 反向策略在合約腿已平但負債仍存在時仍可單獨完成買回與還幣；新增測試確保買回不足時絕不提前還幣。

## [3.111.0-rc192] - 2026-09-28（未发布）

### Fixed
- 資金費期現策略改為必須使用持久化策略狀態；開/平倉前記錄意圖，啟動恢復時核對現貨、合約、槓桿負債與掛單，不明狀態拒絕自動交易。
- 反向套利按已記錄合約數量平倉，只有買回足額借幣並核實還款後才清除倉位記錄；現貨腿餘額不足或平倉部分成交時保留剩餘所有權並返回錯誤。
- 資金費期現運行時啟動失敗會清理已啟動的價格監控與交易所訂單流。

## [3.111.0-rc191] - 2026-09-28（未发布）

### Fixed
- 資金費期現策略停止時等待運行循環退出；啟動及同步階段拒絕接管未歸屬倉位/借幣，僅依策略記賬數量平倉並驗證成交結果。
- 現貨餘額、期貨倉位或保證金快照無效/不匹配時鎖定自動交易，避免把用戶資產或其他策略的敞口當作本策略倉位。

## [3.111.0-rc190] - 2026-09-28（未发布）

### Fixed
- 跨所資金費差策略持久化雙腿敞口及每次下單前的 intent；重啟必須逐腿與交易所倉位/掛單核對，不支持存儲、結果未核實或記賬不符時拒絕交易。
- 持久化狀態命名空間按 Bot、雙腿和 API 憑據生成不可逆摘要，避免不同賬戶之間串用倉位記賬，且不保存/輸出憑據明文。

## [3.111.0-rc189] - 2026-09-28（未发布）

### Fixed
- 跨所資金費差策略啟動前要求兩腿合約均無持倉與掛單；運行中核對實際敞口與策略記賬，只按可驗證的自有數量平倉，歸屬不明或雙向持倉時鎖定自動交易。

## [3.111.0-rc188] - 2026-09-28（未发布）

### Fixed
- 資金費率期現策略停止時先取消並等待交易循環結束，再限時平倉；超時不與在途下單並發，平倉錯誤會返回上層而非吞掉。

## [3.111.0-rc187] - 2026-09-28（未发布）

### Fixed
- 跨所資金費差策略停止時先取消並等待交易循環結束，再在有界超時內執行平倉；循環未退出時保留倉位並返回錯誤，避免停止與雙腿下單併發。

## [3.111.0-rc186] - 2026-09-28（未发布）

### Fixed
- 自带 systemd unit 与普通/HA Docker Compose 的交易服务停止宽限统一提升至 6 分钟，覆盖应用 5 分钟停机预算及收尾时间。

## [3.111.0-rc185] - 2026-09-28（未发布）

### Fixed
- Bot 级 `close_on_stop` 现在继承进程共享的退出 deadline；进程停机预算覆盖 seal、撤单、账户级和 Bot 级平仓。

## [3.111.0-rc184] - 2026-09-28（未发布）

### Fixed
- 进程退出准备与账户级平仓共用 5 分钟总截止时间，避免 Bot/账户数量增加导致逐项 30 秒超时累积；超时仍标记未核实并禁止盲目追加平仓。

## [3.111.0-rc183] - 2026-09-28（未发布）

### Fixed
- CD 无 `v` 前缀稳定版本触发规则改用 GitHub glob 匹配三段 SemVer，并与 Docker 稳定版识别规则统一。

## [3.111.0-rc182] - 2026-09-28（未发布）

### Security
- CD 手工版本输入改为环境变量并在写入 Actions outputs 前校验、规范化，降低 shell 注入和输出污染风险，且兼容带 `v` 前缀输入。

## [3.111.0-rc181] - 2026-09-28（未发布）

### Fixed
- GitHub Release 根据 SemVer 自动标记预发布版本，并拒绝格式无效的版本号，避免 RC 被显示为正式发行版。

## [3.111.0-rc180] - 2026-09-28（未发布）

### Fixed
- Bitget Classic USDT 单资产合约账户新增双次快照与账单分页证据；未知账单类型、非 USDT/联合保证金、券抵扣和体验金余额不进入权益核账。

## [3.111.0-rc179] - 2026-09-28（未发布）

### Fixed
- 信号策略忽略成交量倒退的过期回报；累计量倒退的终态转为待核，不再清除活动订单和已记账仓位。

## [3.111.0-rc178] - 2026-09-28（未发布）

### Fixed
- 信号策略发现累计成交超过委托量或平仓成交超过本地策略库存时，保留订单并要求核账，不再静默截断或清理异常成交。

## [3.111.0-rc177] - 2026-09-28（未发布）

### Fixed
- 全局权益降级读取现在要求账户明确标记为 USDT，并拒绝负数或非有限余额，避免未知币种数值污染风控高水位。

## [3.111.0-rc176] - 2026-09-28（未发布）

### Fixed
- Bybit 现货账户改用全币种余额接口按 quote/base 币种取值，不再把账户级估值字段裸加为 USDT 持仓；钱包余额和可转余额分别解析校验。

## [3.111.0-rc175] - 2026-09-28（未发布）

### Fixed
- CoinEx、Bitrue、Bitfinex 现货账户余额仅使用配置计价币并校验异常数值，BalanceAsset 透传至统一账户模型；CoinEx/Bitrue 可用余额查询同步采用实际 quote asset。

## [3.111.0-rc174] - 2026-09-28（未发布）

### Fixed
- Bybit 统一账户快照明确标记为 USD 估值并严格验证数值；持仓查询失败不再静默返回空仓，避免错误快照进入资金核算。

## [3.111.0-rc173] - 2026-09-28（未发布）

### Fixed
- Gate 与 OKX 现货账户余额改为仅统计配置计价币并严格拒绝非法/重复余额行，不再混加不同资产的原始数量；余额计价资产通过 wrapper 明确传递。

## [3.111.0-rc172] - 2026-09-28（未发布）

### Fixed
- 策略资金界面改为显示 API 已验证的计价资产；跨所估值不完整时不再以 USDT 展示，并禁用不安全的权重修改与再平衡操作。

## [3.111.0-rc171] - 2026-09-28（未发布）

### Fixed
- Bitget 现货余额仅按配置计价币统计，避免混加 BTC、USDT、USDC 等币种的原始数量；金额无效时拒绝提供账户快照。
- 资金分配明细不再把未知计价单位标成 USDT；未核验单位的余额和分配金额显示为不可用。

## [3.111.0-rc170] - 2026-09-28（未发布）

### Fixed
- 账户余额新增明确计价资产；跨交易所资本合计要求各账户资产与适配器报价资产一致且彼此相同，否则拒绝资金决策。尚未核实计价币的适配器不会被默认为 USDT。
- Binance 现货余额仅统计配置计价币 free+locked，不再把 BTC、USDT、USDC 等不同币种的原始数量直接相加；配置计价币余额格式异常时失败关闭。
- Binance 现货杠杆账户总资产/净权益改用交易所 BTC 估值字段和 BTC/计价币价格换算；可用余额仍只取配置计价币，避免跨资产裸加并纳入借款负债。合约账户模式在当前账户读取接口中不可证明，故不冒充为某个 quote asset。

## [3.111.0-rc169] - 2026-09-28（未发布）

### Fixed
- 资金概览遇到账户余额读取失败、空快照或无效值时，不再展示部分账户之和或据此计算分配；资金分配更新、策略资金详情和再平衡要求所有账户快照完整。

## [3.111.0-rc168] - 2026-09-28（未发布）

### Fixed
- 单交易对盈亏摘要同时按 exchange 与 market_type 隔离；存在多个交易所/市场账本时，未完整指定范围的查询会失败，不再合并。

## [3.111.0-rc167] - 2026-09-28（未发布）

### Fixed
- 单交易对盈亏查询按 market_type 隔离；同名交易对跨现货/合约时要求调用方指定市场，拒绝混算不同计价口径。

## [3.111.0-rc166] - 2026-09-28（未发布）

### Fixed
- Binance Spot Margin 账户风险余额纳入累计利息，借币仓位按本金加利息计算；可用余额仅使用配置计价币且不重复累加，异常余额响应失败关闭。

## [3.111.0-rc165] - 2026-09-28（未发布）

### Fixed
- SpotShort 存在未解决的借贷意图时，在借币 API 之前失败关闭，避免开仓门控只拦卖单却再次新增借款负债。

## [3.111.0-rc164] - 2026-09-28（未发布）

### Added
- 提现记录增加交易所账户作用域和规则 claim 关联；新增受保护的人工核账 API/UI，要求流水参考、核对依据和明确确认，并在同一数据库事务中更新结果与释放匹配 claim。

### Fixed
- 自动/手动划转先记为 processing，结果未知后转 pending；仅允许核账 pending 或已停滞十分钟的 processing，避免执行中误释放锁。

## [3.111.0-rc163] - 2026-09-28（未发布）

### Fixed
- 自动提取规则增加数据库原子 claim，跨进程同规则只允许一个执行者；划转结果未知时保留 claim，并禁止修改/删除该规则，避免多副本重复转账。

## [3.111.0-rc162] - 2026-09-28（未发布）

### Fixed
- 同一进程内同一自动提取规则的计算、预留与划转串行化；并发调度不能同时基于未写入预留的旧余额重复发起转账。

## [3.111.0-rc161] - 2026-09-28（未发布）

### Fixed
- 自动划转去重改为数据库按规则和时间无上限汇总所有未失败/未取消记录；存储后端不支持精确汇总时停止自动划转，避免历史记录超过分页上限后重复转账。

## [3.111.0-rc160] - 2026-09-28（未发布）

### Fixed
- 自动利润提取规则绑定交易所与不可逆账户作用域摘要，查询仅采用精确账户作用域的 futures 净利润；缺少账户作用域的历史规则停止自动划转，需重新保存确认。

## [3.111.0-rc159] - 2026-09-28（未发布）

### Fixed
- 自动利润提取只采用精确账户、交易所、futures 市场范围内的已实现净利润，并按配置交易对过滤；未知账户/市场旧记录不再进入自动转账额度。

## [3.111.0-rc158] - 2026-09-28（未发布）

### Fixed
- 自动提取规则拒绝超过 100% 的比例、非法频率/金额及尚未实现的钱包目的地；API 保存和后台执行双重校验，避免规则配置与真实内部划转行为不一致。

## [3.111.0-rc157] - 2026-09-28（未发布）

### Fixed
- 自动/手动资金划转返回错误时不再将记录标记为失败并允许重试；保留 pending 与错误说明、向调用方返回待核实状态，避免交易所已执行但响应超时造成重复划转。
- 手动提取记录 ID 改用 128 位随机 ID，避免并发请求产生主键冲突；未配置账户标识时按 `default` 写入，与历史查询保持一致。

## [3.111.0-rc156] - 2026-09-28（未发布）

### Fixed
- 行情 WebSocket 超过 15 秒无有效推送时通过独立开仓门控阻断新增风险并撤销本 Bot 开仓委托；行情恢复仅解除行情过期来源，不影响人工暂停和其他风控。

## [3.111.0-rc155] - 2026-09-28（未发布）

### Fixed
- 全局熔断与紧急中心平仓按完整账户/市场/交易对作用域串行执行；同一作用域一旦某 Bot 结果不确定便停止后续 Bot 平仓，独立账户仍可并行处理。

## [3.111.0-rc154] - 2026-09-28（未发布）

### Fixed
- 进程退出平仓按完整账户作用域汇总 Bot 所有权库存，通过各 Bot 的持久意图执行器分别撤单和平仓；核对剩余敞口归属，发生不确定结果时锁定整个作用域并阻止其他平仓路径重试。

## [3.111.0-rc153] - 2026-09-28（未发布）

### Fixed
- 单 Bot 手动全平改走 Bot 所有权执行器和持久化订单意图；执行前核对交易所总敞口与该 Bot 已记账库存，执行后复核残余持仓及挂单。移除 API 使用的无归属账户直下单入口。

## [3.111.0-rc152] - 2026-09-28（未发布）

### Fixed
- 多个 Bot 共用同一账户/交易对净仓时，拒绝无法按策略归属成交的账户级手动全平请求；避免将一个 Bot 的减仓错误记到其他 Bot 名下。

## [3.111.0-rc151] - 2026-09-28（未发布）

### Fixed
- 生产全局熔断权益采样强制要求现金流完整对账及持久化；不支持完整钱包/流水证据的账户不再以未经调整的权益参与回撤判断，避免充值提现被误算为交易盈亏。

## [3.111.0-rc150] - 2026-09-28（未发布）

### Fixed
- 对账历史新增市场类型、账户范围和 Bot 身份；保存、列表、聚合、计数及启动恢复统一按完整作用域查询，历史净收益使用相同作用域。
- SQLite/MySQL 迁移为旧历史记录保留空归属，不推测回填；API 单独标记旧未归属历史，避免把不同市场、账户或 Bot 的记录当成当前对账数据。

## [3.111.0-rc149] - 2026-09-28（未发布）

### Fixed
- 对账数量与实际盈亏按交易所、市场类型、交易对、Bot 和账户范围精确隔离；缺少账户范围或存在无法归属的旧成交时失败关闭，不再展示跨市场混合数字。
- 对账持仓只汇总当前交易所和交易对；历史表尚无市场/账户范围维度时不再把其数量冒充为当前市场的历史条数，并显式标记范围未验证。

## [3.111.0-rc148] - 2026-09-28（未发布）

### Fixed
- SpotShort 借币前先持久化带稳定 ClientOrderID 的借币意图；借币/卖出结果不确定时保留意图并阻止重启，不再因下单错误盲目还币，避免卖单可能已被接受时造成裸卖或账实错位。
- SpotShort 旧版运行态 v3 无损迁移到 v4；读取价格在借币前完成，缺少有效成交 ID 或订单回执时保持待核状态。

## [3.111.0-rc147] - 2026-09-28（未发布）

### Fixed
- SpotShort 无法取得有效当前仓位证据时拒绝处理 hedge signal，避免把查询失败、nil 或无效数据当成零仓位并重复借币开仓。

## [3.111.0-rc146] - 2026-09-28（未发布）

### Fixed
- 订单成交历史同步加入 Bybit 合约与现货分页适配；不支持分页历史的交易所明确报错，不再把未同步误报为成功。
- 分页读取按交易所游标推进，不假设不同页的成交时间顺序；Bybit 历史同步遵循接口每页上限。

## [3.111.0-rc145] - 2026-09-27（未发布）

### Fixed
- 非 Binance 交易所缺少成交历史分页能力时，订单同步明确返回不支持错误，避免手动同步 API 将未写入成交账本误报为成功。

## [3.111.0-rc144] - 2026-09-27（未发布）

### Test
- 更新手续费补查回归断言：第三方币种在缺少历史折算证据时必须保持未知且不计入计价币费用。

## [3.111.0-rc143] - 2026-09-27（未发布）

### Fixed
- 网格手续费核算不再把未换算的第三方资产费用当成计价币；缺少可信历史折算时暂停新增开仓并阻断虚假的已实现利润记账。
- 手续费补查仅累计计价币、基础币成交价折算或具有可信历史折算标记的费用；其余保留未核账状态。

## [3.111.0-rc142] - 2026-09-27（未发布）

### Fixed
- Binance 现货实时成交推送的第三方币种手续费改用成交分钟历史 K 线折算；不再用最新 ticker 冒充成交时点价格，历史行情不可用时保留原币种并告警。

## [3.111.0-rc141] - 2026-09-27（未发布）

### Fixed
- 策略费用换算保留负手续费返佣的符号，使计价币及基础币返佣按负成本参与净收益计算；非有限值和未支持币种仍失败关闭。

## [3.111.0-rc140] - 2026-09-27（未发布）

### Fixed
- Binance 现货第三方手续费币种按成交分钟历史 K 线折算并记录汇率证据；缺失任何成交历史价格时，日报拒绝给出完整净损益。

## [3.111.0-rc139] - 2026-09-27（未发布）

### Fixed
- 现货基础币手续费按每笔真实成交价折算为计价币；不把成交价套用到第三方费用币种或合约手续费。

## [3.111.0-rc138] - 2026-09-27（未发布）

### Test
- 增加 MySQL 旧快照表迁移及真实库存数量/市价读写集成测试，需通过隔离临时 schema 执行。

## [3.111.0-rc137] - 2026-09-27（未发布）

### Fixed
- 现货日报校验日界线账户库存变化是否与成交数量及基础币手续费一致；无法解释的充值、提币或缺失成交时拒绝报出可靠损益。

## [3.111.0-rc136] - 2026-09-27（未发布）

### Fixed
- Binance 现货小时/日终快照记录账户基础币 free+locked 库存和市场价格；日报用有时间戳的真实余额计算日界线库存价值，不再用累计订单量推测现货库存。

## [3.111.0-rc135] - 2026-09-27（未发布）

### Fixed
- 日终小时快照聚合改用下一自然日边界，夏令时切换日不再固定按 24 小时截断。

## [3.111.0-rc134] - 2026-09-27（未发布）

### Test
- 更新成交账本经济字段校验用例，区分有限负手续费返佣与无效非有限手续费。

## [3.111.0-rc133] - 2026-09-27（未发布）

### Fixed
- 成交账本接受并保留交易所返回的负手续费返佣，避免合法返佣导致成交入账失败。

## [3.111.0-rc132] - 2026-09-27（未发布）

### Fixed
- 修正逐笔成交重复写入补全计价币金额时缺少账户作用域参数的问题。

## [3.111.0-rc131] - 2026-09-27（未发布）

### Fixed
- 交易所 realized 盈亏排行的成交均价也使用原始计价币成交额，避免与日报成交额口径不一致。

## [3.111.0-rc130] - 2026-09-27（未发布）

### Fixed
- 日报成交额优先使用交易所逐笔成交回报的计价币金额，保留真实成交金额精度；旧账本或未提供该字段的交易所仍按价格乘数量回退。

## [3.111.0-rc129] - 2026-09-27（未发布）

### Fixed
- 日报日期范围按配置时区的下一自然日边界计算，正确处理夏令时切换造成的 23/25 小时日。

## [3.111.0-rc128] - 2026-09-27（未发布）

### Fixed
- 扩充隔离 MySQL 集成测试，覆盖实际逐笔成交的范围聚合、手续费币种分组和订单 realized PnL 排名 SQL。

## [3.111.0-rc127] - 2026-09-27（未发布）

### Fixed
- Binance 合约历史成交严格解析价格、数量、计价成交额、手续费、已实现盈亏及身份字段；无效数值或缺失关键字段时终止同步，不再静默忽略解析错误。
- 日报交易所盈亏 Top 排名改为基于逐笔成交按订单汇总，覆盖部分成交订单，不再依赖单条订单汇总值。
- 现货日报只有在自然日边界前后均有新鲜持仓价值快照时才计算现金流加持仓变化；缺失或过期快照不再当作零库存。

## [3.111.0-rc126] - 2026-09-27（未发布）

### Fixed
- 日报买卖量、成交额、手续费及合约已实现盈亏改由逐笔成交账本严格按账户/市场/交易对聚合；合约 PnL 不再将名义成交额误作现金流。
- 日报检测手续费与资金费计价币；未归一化的其他币种不再直接混加，相关净收益请求失败关闭。
- 运行时状态暴露交易对计价资产，前端对合约和现货展示各自正确的净交易盈亏计算依据。

## [3.111.0-rc125] - 2026-09-27（未发布）

### Fixed
- 新增隔离 MySQL schema 集成测试，执行成交账本与覆盖水位迁移并验证持久化读写；测试必须显式提供一次性 schema 的 DSN，否则安全跳过。

## [3.111.0-rc124] - 2026-09-27（未发布）

### Fixed
- 持久化 Binance 成交历史覆盖水位，重启后从已核验区间重叠续跑；每次历史请求限制在 24 小时内，长停机积压不会一次请求超出交易所时间窗口。
- 日盈亏拆解仅在账户级成交账本覆盖完整自然日时返回；未覆盖和 Bot 级归属不完整时明确失败关闭，不展示貌似完整的零值或收益。

## [3.111.0-rc123] - 2026-09-27（未发布）

### Fixed
- 修正 Binance 合约/现货历史分页参数：首请求限定时间窗口，后续仅使用成交 ID 游标，并在本地截断窗口外记录；检测非单调分页结果，避免漏账后错误推进水位。

## [3.111.0-rc122] - 2026-09-27（未发布）

### Fixed
- Binance 合约/现货统一接入按成交 ID 分页的账户历史补偿；现货 Bot 也会在运行期间每 5 分钟回补近期成交，并与实时账本幂等合并。
- Binance 现货历史成交解析校验成交 ID、交易对、价格、数量和手续费字段，异常数据不推进同步水位。

## [3.111.0-rc121] - 2026-09-27（未发布）

### Fixed
- Binance 合约 Bot 运行时启动 5 分钟成交历史后台补偿，按成交 ID 分页并与 WebSocket 实时成交账本幂等合并；服务随 Bot 上下文停止。

## [3.111.0-rc120] - 2026-09-27（未发布）

### Fixed
- Bot 已验证归属的终态订单自动查询逐笔成交，校验稳定成交 ID 和成交量后幂等写入执行账本；核验失败独立阻止该 Bot 新开仓并重试，成功后只解除对应订单封锁。
- Binance 合约/现货实现按订单获取真实成交明细；读不到完整明细或达到分页上限时明确报错，不返回伪成功空列表。
- 增加成交数量完整性、重复 ID、查询失败和终态识别回归测试；其他交易所的空实现仍会触发失败关闭。

## [3.111.0-rc119] - 2026-09-27（未发布）

### Fixed
- Binance 手动历史同步按成交 ID 完整分页，并将逐笔成交写入账户凭据/市场/交易对隔离的幂等执行账本；成交 ID 重放仅接受经济字段一致记录，身份冲突、翻页不完整或入库失败会中止且不推进同步水位。
- 新增 SQLite/MySQL `order_fills` 表与重复写入/冲突校验测试；尚未覆盖其他交易所自动采集、历史全量回补与日报切换到逐笔账本。

## [3.111.0-rc118] - 2026-09-27（未发布）

### Fixed
- 订单同步的已存在订单查询改为完整凭据/市场/交易对作用域，不再用最近 1,000 笔跨账户结果去重；作用域查询失败时中止同步，避免重复导入。

## [3.111.0-rc117] - 2026-09-27（未发布）

### Fixed
- 日盈亏订单现金流、日初库存和交易所已实现盈亏改为按凭据作用域/市场/交易对 SQL 聚合，不再受 10,000 条分页上限影响；手动同步在无法确认运行账户归属时拒绝写入。
- 旧订单继续保持未分类，新增超过 10,000 笔聚合及跨作用域隔离回归测试。

## [3.111.0-rc116] - 2026-09-27（未发布）

### Fixed
- 资金费记录新增市场类型与不可逆凭据作用域，查询按账户、交易所、市场、交易对和时间精确隔离；多计价资产时拒绝混加成单一金额，并为历史记录保持未归属语义。

## [3.111.0-rc115] - 2026-09-27（未发布）

### Fixed
- 日盈亏拆解的成交汇总与盈利/亏损榜统一按交易所、市场、交易对、账户、凭据作用域和 Bot 精确过滤；历史未归属成交不会混入当前账户统计。
- 缺少活动账户凭据作用域或市场类型时，日盈亏拆解返回服务不可用，不再执行可能跨账户/市场的宽范围汇总。
- SQLite/MySQL 成交记录补齐凭据作用域持久化与兼容迁移，适配器写入不可逆摘要；增加旧记录迁移、维度隔离和失败返回回归测试。

## [3.111.0-rc114] - 2026-09-27（未发布）

### Fixed
- 日盈亏拆解 API 不再吞掉数据库错误并返回 HTTP 200 零值报告；关键数据读取失败时明确返回服务错误，缺少作用域/市场维度查询能力时拒绝不安全回退。

## [3.111.0-rc113] - 2026-09-27（未发布）

### Fixed
- 已知终态订单的成交账本故障与物理 UNKNOWN 订单状态分离：紧急平仓核验可继续，经济对账锁持久化并阻止新开仓；重启仍保留待核状态。

## [3.111.0-rc112] - 2026-09-27（未发布）

### Fixed
- 零成交的平仓撤单不再因成交账本未配置而误触发账本对账锁。

## [3.111.0-rc111] - 2026-09-27（未发布）

### Fixed
- 跨交易所统计查询仅对与当前服务端账户作用域相同的交易所使用作用域快照，其他交易所继续按历史数据路径读取，避免错套账户身份。

## [3.111.0-rc110] - 2026-09-27（未发布）

### Fixed
- 按交易对的小时权益、日快照和相关统计读取也改用凭据作用域 + 市场类型隔离，避免共享短账户标签的不同凭据混合回撤与盈亏数据；旧数据保留为未归属记录。
- 旧权益/快照记录迁入唯一键时使用独立 `legacy:` 命名空间，避免不同历史账户因空作用域发生重复键，并保持旧标签查询兼容。

## [3.111.0-rc109] - 2026-09-27（未发布）

## [3.111.0-rc108] - 2026-09-27（未发布）

### Fixed
- 账户权益历史身份从短 API Key 前缀升级为不可逆凭据作用域摘要，采样去重、数据库唯一键及统计曲线查询均按作用域和市场类型隔离；旧记录保留为无作用域历史，不会错误归属到当前账户。

## [3.111.0-rc107] - 2026-09-27（未发布）

### Fixed
- 账户权益采样/存储/查询增加 market_type 维度；现货与合约同名账户不再去重、覆盖或互相污染曲线，旧记录迁移为未分类并仅用于未分类查询。

## [3.111.0-rc106] - 2026-09-27（未发布）

### Fixed
- Binance 现货账户净值按各非零币种余额及直接 USDT 行情完整折算（含冻结余额）；任一资产缺行情/数据非法时拒绝样本，其他未实现完整估值的现货账户不再把异币数量和冒充 USDT 权益。

## [3.111.0-rc105] - 2026-09-27（未发布）

### Fixed
- 普通 hold-out、贝叶斯和遗传优化统一排除非有限分数；无有效候选时明确返回错误，避免正无穷结果胜出或非法分数进入 API 结果。

## [3.111.0-rc104] - 2026-09-27（未发布）

### Fixed
- 优化器拒绝非有限配置/样本外分数，并拒绝转换后为零长度的 walk-forward 窗口，避免异常分数胜出或极小步长导致窗口循环无法推进。

## [3.111.0-rc103] - 2026-09-27（未发布）

### Fixed
- 百分比资金分配限额必须基于有效账户余额；纯百分比配置可正确限额，余额缺失/非法时拒绝预留；实际有效上限带时间戳提供给风控，缺失或过期样本封锁开仓。

## [3.111.0-rc102] - 2026-09-27（未发布）

### Fixed
- 全局资金分配超限熔断接入 Bot 当前分配状态；超限时触发熔断，状态缺失/比例限额无法精确估值时封锁新开仓，核实恢复后仅解除本来源阻断。

## [3.111.0-rc101] - 2026-09-27（未发布）

### Fixed
- 熔断器不再把无法读取的 Bot 浮动盈亏或缺失成交历史当作零；日亏损/连亏触发依赖的数据不可用时封锁开仓但不自动撤单或平仓。

## [3.111.0-rc100] - 2026-09-27（未发布）

### Fixed
- DCA 与马丁格尔策略在运行态存储缺失时拒绝启动；运行中保存状态不再将缺失存储当作成功，避免无持久恢复能力仍继续运行。

## [3.111.0-rc99] - 2026-09-27（未发布）

### Fixed
- Combo 缺少回撤高水位檢查點時先封锁開倉；仅全新且无既有仓位、委托或交易历史的组合可创建并持久化初始基线，老组合检查点缺失时拒绝启动。

## [3.111.0-rc98] - 2026-09-27（未发布）

### Fixed
- Combo 回撤高水位改为 Bot/策略/交易对校验的版本化持久状态；重启恢复历史峰值，持久化失败时阻止开仓并保留待核状态。

## [3.111.0-rc97] - 2026-09-27（未发布）

### Fixed
- 意图日志恢复仅自动略过身份一致、零成交且权威终态为 CANCELED/EXPIRED/REJECTED 的委托；部分/全部成交、UNKNOWN、准备中或身份不匹配的意图仍保持核账封锁。

## [3.111.0-rc96] - 2026-09-27（未发布）

### Fixed
- 核实型清仓拒绝过滤持仓查询中的空条目或 NaN/Inf 数量，避免 malformed 响应被误判为已平仓。

## [3.111.0-rc95] - 2026-09-27（未发布）

### Fixed
- SPM 退出撤单改为执行器按 Bot 已归属委托逐笔撤单和核验；执行器不支持归属核验或终态未知时拒绝交易对级全撤并保持开仓封锁。

## [3.111.0-rc94] - 2026-09-27（未发布）

### Fixed
- 启动敞口核验遇到交易所持仓响应中的 nil 条目时拒绝按空仓初始化，并保持开仓门控封锁。

## [3.111.0-rc93] - 2026-09-27（未发布）

### Fixed
- Combo 生产构造现在向每个内置子策略注入 Bot 运行态存储，并按 Combo/子策略命名空间隔离检查点；缺少存储能力、空名或重复子策略名时拒绝配置，不再让子策略恢复静默跳过或互相覆盖。

## [3.111.0-rc92] - 2026-09-27（未发布）

### Fixed
- ComboStrategy 不再吞掉子策略启动/恢复错误；失败时停止失败子策略、逆序回滚此前成功启动的子策略并向父级返回错误，避免恢复失败仍被报告为组合策略启动成功。

## [3.111.0-rc91] - 2026-09-27（未发布）

### Fixed
- 期货 Long/Short 对冲策略查询当前仓位失败、返回 nil/错误结构或非有限数量时，不再把未知状态当作零仓位继续追目标加仓；该次信号停止并记录错误。

## [3.111.0-rc90] - 2026-09-27（未发布）

### Fixed
- 开仓限额热更新后若当前已成交+在途敞口超过新限额，立即封锁共享开仓门并异步撤销本执行器拥有的开仓单；仅撤单 ACK 不解除封锁，终态需写回额度账本，超限持仓须降至新上限内才恢复开仓。

## [3.111.0-rc89] - 2026-09-27（未发布）

### Fixed
- ExposureBook 启动核验现在持有独立 OpeningGate 封锁，只有权威空仓/无活动委托检查及账本初始化全部成功后才解除；失败路径不会出现门控已放行但账本未就绪的分裂状态。

## [3.111.0-rc88] - 2026-09-27（未发布）

### Fixed
- ExposureBook 首次启动仅在交易所权威确认该交易对无持仓、无活动委托后才可初始化；查询失败或发现遗留风险时拒绝 Seed 并保持开仓封锁。

## [3.111.0-rc87] - 2026-09-27（未发布）

### Fixed
- SpotShort 借币 API 结果不确定、或借币后的操作失败且补偿还币失败时，异步策略路径现同步封锁 Bot 共享开仓并发布需核账风险事件，不再只写日志后继续承担新风险。

## [3.111.0-rc86] - 2026-09-27（未发布）

### Fixed
- Binance 现货杠杆补齐按订单查询 `margin/myTrades` 成交明细，分页并校验交易 ID，映射逐笔手续费及基础币费用数量，支持 SpotShort 安全恢复核账。

## [3.111.0-rc85] - 2026-09-27（未发布）

### Fixed
- SpotShort 启动时核实交易所订单及完整逐笔成交记录；逐笔基础币手续费与订单累计成交量一致后，才按净到账数量偿还借币。成交历史不支持、缺失或不一致时拒绝启动，不根据订单累计数量猜测还币金额。

## [3.111.0-rc84] - 2026-09-27（未发布）

### Fixed
- SpotLong 启动恢复时逐笔向交易所查询已持久化活动订单，并把权威状态/累计成交量应用到账本；订单历史不可查询、返回未知结构或应用失败时阻止策略启动及新开仓。

## [3.111.0-rc83] - 2026-09-27（未发布）

### Fixed
- SpotLong 现持久化并恢复活动买卖委托、按累计成交回报维护订单游标，并在存在未终结委托时暂停新增对冲单；交易所持仓读取错误/无数据不再被当作零仓位继续下单。

## [3.111.0-rc82] - 2026-09-27（未发布）

### Fixed
- SpotShort 买回单现按累计成交增量偿还借币，覆盖部分成交、重复回报和终态撤单；还币请求前持久化“不确定结果”标志，接口超时/状态落盘失败后阻止自动重试及重启开仓，等待交易所核账。

## [3.111.0-rc81] - 2026-09-27（未发布）

### Fixed
- SpotShort 将待还借币订单纳入版本化运行态持久化；启动时校验账户/策略/交易对身份并恢复待还状态，存储缺失、读取失败或状态无效时拒绝启动，防止重启后遗失债务跟踪。

## [3.111.0-rc80] - 2026-09-27（未发布）

### Changed
- CI 增加严格前端类型检查及完整前端验证；CD 发布任务先对同一提交运行 Go 与前端完整验证，且校验 tag、后端源码版本、前端包版本一致后才构建/发布。

## [3.111.0-rc79] - 2026-09-27（未发布）

### Fixed
- SpotShort 构造器拒绝把 typed-nil 原始交易所误识别为可用的借还币接口，并初始化待还订单映射。

## [3.111.0-rc78] - 2026-09-27（未发布）

### Fixed
- SpotShort 买回单成交后，归还借币失败或还币执行器缺失现在会返回错误并保留待还债务记录，触发 Bot 共享开仓阻断而不再假报成功。

## [3.111.0-rc77] - 2026-09-27（未发布）

### Fixed
- 开仓状态现在明确报告策略启动/恢复失败和策略成交账未核实两类共享门控原因，并优先显示需要人工核账的安全原因。

## [3.111.0-rc76] - 2026-09-27（未发布）

### Fixed
- 交易所策略订单回报改为串行同步记账；持久化失败或缺失策略路由会立即阻断 Bot 新开仓并发布待核事件，避免异步回调吞错及同一回报队列乱序写状态。

### Known limitations
- 全账户经济仓位核对、未知订单自动结算/解除和进程重启端到端验收仍未完成。

## [3.111.0-rc75] - 2026-09-27（未发布）

### Fixed
- 策略订单回报持久化失败或已归属订单路由到缺失策略时，错误现可传播到 Bot 运行时；运行时封锁共享开仓门控并发布待核风险事件。

### Known limitations
- 交易所总仓位自动核账、未知订单经济结算/解除流程与跨进程重启端到端验证仍未完成。

## [3.111.0-rc74] - 2026-09-27（未发布）

### Fixed
- 任一已启用策略启动或恢复失败时，立即通过 Bot 共享开仓门控阻止网格及其他策略新增风险；保留具体启动错误供诊断。

### Known limitations
- 自动核对策略恢复状态与交易所仓位/活动订单、修复孤立意图和实盘重启端到端验证仍未完成。

## [3.111.0-rc73] - 2026-09-27（未发布）

### Fixed
- 趋势、均值回归、动量策略在下单前持久化客户端意图，在成交回报后持久化净持仓/手续费/游标；启动时校验身份并恢复，状态写入失败时禁止提交订单，回报后写入失败则将订单标记待对账。
- 三类信号策略按最新行情更新净未实现盈亏，计入剩余开仓手续费。

### Known limitations
- 活动委托重连/轮询的端到端恢复、未提交到交易所的崩溃窗口意图清理、跨策略交易所总仓位核对、历史手续费补录及 MySQL 实库复验仍未完成。

## [3.111.0-rc72] - 2026-09-27（未发布）

### Fixed
- DCA 与马丁策略在委托受理及成交/平仓回报时持久化分层库存、成交游标、手续费、活动订单与统计，启动时校验身份、版本及库存总账；状态读取异常阻止启动，保存异常阻止后续新决策。
- 马丁反向加仓不再把请求数量/预算预置成已成交库存；DCA/马丁对外未实现盈亏扣除剩余开仓手续费。
- `StrategyManager.StartAll` 改为同步启动并传播具体策略启动错误，出现失败时回滚已启动策略，避免把恢复失败隐藏在后台 goroutine。

### Known limitations
- 恢复的活动订单仍需订单流/轮询持续提供权威更新；Bot 多策略净仓与交易所 aggregate position 的跨策略核对、历史费用补录、其他策略重启恢复及实盘 E2E 尚未完成。

## [3.111.0-rc71] - 2026-09-27（未发布）

### Added
- 新增按 Bot 与策略隔离、带 schema 版本的策略运行态存储表及 SQLite/MySQL upsert 接口；本版本仅完成存储底座，策略快照写入、启动恢复与交易所对账仍未接入。

## [3.111.0-rc70] - 2026-09-27（未发布）

### Fixed
- 趋势/动量/均值回归信号策略把开仓手续费随持仓携带、平仓按比例扣除开仓费及已折算平仓费；下单确认缺少费用字段时不直接结算成交，未知费币保留对账状态。

## [3.111.0-rc69] - 2026-09-27（未发布）

### Fixed
- 马丁待成交层不再把委托数量/预算金额预填入持仓账；改为独立保存请求量，真实持仓数量和成本只由成交增量建立。

## [3.111.0-rc68] - 2026-09-27（未发布）

### Fixed
- 马丁策略按成交增量累计计价币入场手续费，并在平仓时按减仓比例分摊入场费、扣除已折算平仓费；未知币种费用不推进成交进度。

## [3.111.0-rc67] - 2026-09-27（未发布）

### Fixed
- DCA 无法折算手续费时，若执行器缺少持久对账锁能力也明确报错，不再静默留下不可恢复的待核状态。

## [3.111.0-rc66] - 2026-09-27（未发布）

### Fixed
- DCA 手续费统一折算到计价币后才进入开仓成本/平仓净盈亏；计价币与基础币可明确折算，未知第三币种或无效金额不推进成交游标并触发对账保护。

## [3.111.0-rc65] - 2026-09-27（未发布）

### Test
- DCA 成交账本测试替身改为按 execution key 去重，使策略回归真实覆盖幂等写入和失败重试语义。

## [3.111.0-rc64] - 2026-09-27（未发布）

### Fixed
- DCA 不再用不含累计成交和手续费字段的下单确认直接结算 `FILLED` 平仓；等待权威订单更新后再记账。

## [3.111.0-rc63] - 2026-09-27（未发布）

### Fixed
- DCA 即时平仓回执改为使用交易所返回的真实成交数量、均价和费用，不再将请求数量/限价合成为 `FILLED` 实际成交。

## [3.111.0-rc62] - 2026-09-27（未发布）

### Fixed
- 增加网格账本缺少幂等写入能力时必须失败的直接回归测试，防止未来重新引入非幂等降级。

## [3.111.0-rc61] - 2026-09-27（未发布）

### Fixed
- 网格平仓账本强制幂等写入；幂等存储缺失、实际开仓均价缺失或成交经济数据无效时，保留对账阻断，不再用槽位委托价推测已实现盈亏。

## [3.111.0-rc60] - 2026-09-27（未发布）

### Fixed
- DCA 平仓账本不再降级到非幂等保存；存储不支持幂等写入时拒绝确认成交，避免不确定提交后的重试重复入账。

## [3.111.0-rc59] - 2026-09-27（未发布）

### Fixed
- Binance Margin 新建订单回执在零成交时不再把委托价填作成交均价，统一保持无均价状态。

## [3.111.0-rc58] - 2026-09-27（未发布）

### Fixed
- Binance 现货下单回执和 Coins.ph 现货下单/查单不再以委托价推测累计成交均价；缺失累计成交额时保留无效均价供待核保护处理。

## [3.111.0-rc57] - 2026-09-27（未发布）

### Fixed
- Binance Margin 查单和挂单列表同样改用累计成交额/成交量计算均价，不再以委托价代替成交均价。

## [3.111.0-rc56] - 2026-09-27（未发布）

### Fixed
- Binance 现货部分成交均价改为累计成交额/累计成交量；WS 最近一笔成交价和 REST 委托价不再冒充累计成交均价，缺失时进入上层待核保护。

## [3.111.0-rc55] - 2026-09-27（未发布）

### Fixed
- 网格新增累计成交缺少有效成交均价时，不再回退到委托价/普通价格；订单和槽位保留 UNKNOWN 并封锁新开仓，后续有效均价回报才可继续结算。

## [3.111.0-rc54] - 2026-09-27（未发布）

### Fixed
- 旧版运行时成交存储接口在存储不可用时不再返回假成功，防止调用方推进本地成交状态却漏记账。

## [3.111.0-rc53] - 2026-09-27（未发布）

### Fixed
- 运行时交易存储适配器转发成交幂等写入并补齐 Bot/account/market 归属；幂等后端缺失时明确失败，不再让网格和 DCA 静默退回非幂等保存。

## [3.111.0-rc52] - 2026-09-27（未发布）

### Fixed
- 网格配对成交也接入执行幂等键，以自有 Bot/交易所/市场/订单及累计成交量区分部分成交，统一复用账本冲突校验。

## [3.111.0-rc51] - 2026-09-27（未发布）

### Fixed
- 配对成交表新增可空成交幂等键及唯一约束；DCA 平仓以 Bot/交易所/市场/订单/累计成交量生成稳定键，重复确认同一账目、冲突经济数据拒绝覆盖。

## [3.111.0-rc50] - 2026-09-27（未发布）

### Fixed
- DCA 平仓成交先写入交易账本再推进成交游标、库存和策略收益；账本失败时保留待处理回报供重试，并尽可能持久化执行意图对账锁。

## [3.111.0-rc49] - 2026-09-27（未发布）

### Fixed
- 网格成交账本写入失败时独立暂停新开仓，并将对应自有执行意图持久化为待经济对账，重启后继续阻止开仓；交易记录自动补偿、完整费用账及人工/历史记录恢复仍待完成。

## [3.111.0-rc48] - 2026-09-27（未发布）

### Fixed
- 策略不再把缺失累计成交量的 `FILLED` 推送按委托量记账，也不再以委托价代替缺失的成交均价；相关策略保留待核订单/库存，马丁平仓盈亏只按实际成交量及成交均价更新，不在下单时预记收益。

## [3.111.0-rc47] - 2026-09-27（未发布）

### Fixed
- 手动暂停/恢复开仓先精确持久化目标 Bot；恢复后的配置写入失败时重新封锁运行时开仓，避免重启状态与当前 gate 不一致。

## [3.111.0-rc46] - 2026-09-27（未发布）

### Fixed
- walk-forward 测试窗口步长限制为与测试窗口等长，避免汇总 Sharpe/波动率将有空档的不同长度收益期误当成等间隔数据。

## [3.111.0-rc45] - 2026-09-27（未发布）

### Fixed
- 账户级权益改为按交易所/账户/时间单独采样和持久化，每个账户不再随 symbol runtime 数量重复写入权益值；日净值读取优先使用账户级数据。

## [3.111.0-rc44] - 2026-09-27（未发布）

### Fixed
- 日快照和小时权益记录增加市场类型隔离，旧 SQLite 快照表事务式迁移并保留为未分类；MySQL 唯一键升级为含市场维度。
- 快照采集、回撤聚合、PnL 与每日拆解查询按市场读取，避免现货与合约的未实现盈亏及回撤互相覆盖。

## [3.111.0-rc43] - 2026-09-27（未发布）

### Fixed
- 成交账本增加市场类型维度；盈亏时间范围按现货/合约拆分，历史上无法确认市场类型的记录明确归为“未分类”，不再混入任一市场。
- DCA 与网格成交写入传递运行时市场类型；未实现盈亏快照尚无市场维度时，不重复附加到多个市场行。

## [3.111.0-rc42] - 2026-09-27（未发布）

### Fixed
- 移除随机策略曲线后，改在 DCA 决策依据中保留真实止盈/止损价格；均值回归区间位置钳制到有效范围，避免越界数据破坏指标展示。

## [3.111.0-rc41] - 2026-09-27（未发布）

### Fixed
- 移除 DCA、趋势、均值回归、网格策略面板中随机生成的“价格历史”曲线，防止模拟数据被误认为真实市场走势；修复策略列表内 Hook 调用及价格图 tooltip 的条件 Hook 问题。

## [3.111.0-rc40] - 2026-09-27（未发布）

### Fixed
- 恢复 Dashboard 资金释放动作所需的 API 导入，保持严格类型检查下操作函数可用。

## [3.111.0-rc39] - 2026-09-27（未发布）

### Fixed
- 多市场同名交易对不再把按 symbol 汇总的 PnL 重复展示到现货和合约卡片；策略可视化按实际数据字段校验后再进入专属组件。

## [3.111.0-rc38] - 2026-09-27（未发布）

### Fixed
- 配置数值输入使用 Chakra NumberInputField 支持的字号属性，网格层数/挂单限制只接受有限数值；多处 API 可选字段补齐空值保护。

## [3.111.0-rc37] - 2026-09-27（未发布）

### Fixed
- 恢复 K 线自动刷新定时器，按库要求传递秒级 UTC 时间，并在 API 历史窗口不含缓存尾部时安全重置图表数据。

## [3.111.0-rc36] - 2026-09-27（未发布）

### Fixed
- 修正配置方向/手续费输入类型、Dashboard 待处理订单计数，以及订单列表空筛选值和 Chakra Toast 参数的类型边界。

## [3.111.0-rc35] - 2026-09-27（未发布）

### Fixed
- Bot 回测面板对最大仓位值增加有限数值校验，避免动态配置对象进入 UI 渲染。

## [3.111.0-rc34] - 2026-09-27（未发布）

### Fixed
- Bot 回测配置中的动态数值字段仅渲染有效有限数值，避免未知响应对象进入 React 节点。

## [3.111.0-rc33] - 2026-09-27（未发布）

### Fixed
- Bot 详情页暂停开仓请求补齐手动暂停原因，订单来源匹配使用 API 类型定义，并收紧策略配置面板的 Bot/配置类型边界。

## [3.111.0-rc32] - 2026-09-27（未发布）

### Fixed
- AI 提现策略编辑对缺失的定时/本金保护对象补齐完整默认字段，消除更新后必填布尔字段变成 undefined 的类型漏洞。
- 策略参数数值输入仅接受 number/string；无效服务端参数不再作为任意对象传入输入组件。回测方向和结果数据增加运行时类型保护，优化结果加载标志固定为 boolean。

## [3.111.0-rc31] - 2026-09-27（未发布）

### Fixed
- 开仓状态 API 报告真正被执行器采用的数量、仓位名义价值、层数限额及 Bot 风控覆盖标志；开启覆盖时页面说明此处编辑备用限额，并显示实际生效值。
- 修正开仓金额标签和提示，按仓位名义价值解释，不再误称保证金占用。

## [3.111.0-rc30] - 2026-09-27（未发布）

### Fixed
- 开仓状态/配置查询及暂停/恢复统一解析 Bot 目标；未指定 Bot 但配置多义、Bot ID 不存在、交易对不匹配、运行态身份不符均返回明确错误，不再回退其他 Bot 或空 200。
- 未运行 Bot 的配置读取保留明确的 bot_stopped 降级状态；查询参数、配置或运行依赖不可用时返回单一 JSON 错误响应。

## [3.111.0-rc29] - 2026-09-24（未发布）

### Fixed
- 开仓配置保存严格解析 Bot 归属与交易对，显式 ID 不再回退其他 Bot，同交易对多 Bot 无 ID 请求拒绝；服务端校验必填限额、周期溢出及定时规则。
- 在配置锁内复制、校验并持久化，失败不污染已发布配置；持久化后以不可变控制快照更新运行态，准确报告 persisted/applied，不再写失败却返回成功。完整生命周期与多窗口冲突整改仍未完成。

## [3.111.0-rc28] - 2026-09-24（未发布）

### Fixed
- 开仓控制保留数值编辑文本；保存前严格校验限额、整数层数、正整数周期及 UTC 定时规则，清空限额不再自动写成无限额，非法周期不再静默替换默认值。
- 定时规则编辑采用类型约束与不可变更新，不再修改共享旧状态对象；新增中英文输入校验提示。完整实盘整改仍在进行。

## [3.111.0-rc27] - 2026-09-24（未发布）

### Fixed
- 风控草稿按 Bot 与加载代次管理，轮询只更新仓位、不覆盖未保存配置；旧 Bot、旧代次和乱序返回不再更新当前页面。
- 保存绑定目标 Bot 和编辑修订号，失败保留草稿，保存期间的新编辑不被成功回执清除；屏蔽旧轮询、重复保存和过期保存回执。服务端多窗口冲突与完整浏览器 E2E 仍待完成。

## [3.111.0-rc26] - 2026-09-24（未发布）

### Fixed
- 风控表单使用独立数值草稿类型，明确区分 API 数字比例与百分数编辑字符串；修复 0.5% 等小比例字符串被按大小猜测成 50% 的风险，保留小数编辑显示。
- 保存前严格校验有限非负数、比例范围和整数计数，不再 parseFloat 截断非法文本、空值补零或 parseInt 截断层数；未提供字段不隐式写零。类型诊断由 118 降至 105，完整门禁及实盘整改仍未完成。

## [3.111.0-rc25] - 2026-09-24（未发布）

### Fixed
- 独立优化 API 历史加载传递任务上下文，停止、阶段转换和最终结果发布统一加锁；接受停止后进入 stopping，工作方确认后 stopped，迟到成功不再覆盖停止，已完成任务不被迟到停止改写。
- 查询接口在锁内复制任务快照，修复读取状态与后台更新的数据竞争；任务 ID 改用随机值避免毫秒级创建碰撞。内存任务持久化、全局预算与完整 UI 状态验收仍需继续处理。

## [3.111.0-rc24] - 2026-09-24（未发布）

### Fixed
- 独立网格、贝叶斯和遗传优化改用带上下文的训练/验证评估，取消返回错误而非普通失败样本或部分成功排名；旧评估接口保留兼容。
- 滚动验证传递上下文到单次网格回测，候选评估后与测试窗口返回后复验取消，不继续选择取消时的部分赢家。内部同步统计/排序及原始实盘整改仍未全部完成。

## [3.111.0-rc23] - 2026-09-24（未发布）

### Fixed
- 网格、DCA、马丁与指标单次回测新增上下文入口，逐 K 线及网格逐档计算响应取消，指标回调返回后复验取消再执行模拟交易；通用优化器六类策略传递同一任务上下文。
- 保留旧无上下文接口，返回前复验取消，避免把取消期间计算出的结果报告成功。统计计算等内部同步工作仍不能即时打断，其他优化入口与全范围实盘整改继续保留。

## [3.111.0-rc22] - 2026-09-24（未发布）

### Fixed
- Binance 公开数据初始化新增上下文入口，时钟同步和合约信息请求随任务取消，取消不回退为可用适配器；旧构造入口兼容保留并拆分到独立文件。
- 历史 K 线加载即使配置凭据也使用公开 REST 构造入口，不为回测登记交易 WebSocket 全局网络。同步缓存、单次回测中断和其他实盘整改仍未完成。

## [3.111.0-rc21] - 2026-09-24（未发布）

### Fixed
- 通用优化任务历史加载贯穿父上下文，分页网络超时从父上下文派生，页间限流等待可取消；检测到取消不返回部分数据，写缓存前检查取消，旧无上下文接口保留兼容入口。
- 历史分页拒绝空指针和无法推进的返回页，避免崩溃或重复拉取。适配器构造、同步缓存 IO 和单次回测的即时中断仍需继续检查，未完成实盘放行。

## [3.111.0-rc20] - 2026-09-24（未发布）

### Fixed
- 通用优化任务在创建异步协程前登记可取消运行状态，创建失败释放登记，随机任务 ID 避免毫秒并发碰撞。删除先取消并等待实际退出，等待失败保留任务供重试，删除期间阻止同 ID 重启。
- 删除接口设置有界等待，改由管理器统一清理；结果读取/删除及启动校验任务 ID，防止路径逃逸。历史加载和单次回测仍未贯穿取消，可靠终态持久化与全局任务预算继续整改。

## [3.111.0-rc19] - 2026-09-24（未发布）

### Fixed
- 通用优化器显式区分成功执行与未执行/失败的组合，取消后返回取消错误，不将未执行零收益纳入排名；全部失败不再报告成功空结果。
- 进度回调串行按完成顺序通知，结果区分完成数与失败数；无法 JSON 保存的非有限指标不参与排名。任务管理器停止链路、底层回测中断与其他实盘整改仍未完成。

## [3.111.0-rc18] - 2026-09-24（未发布）

### Fixed
- 通用多策略搜索新增组合数量、参数维度和总参数项数预算，在枚举、运行和任务入库前校验；任务创建只计算组合数，不为统计进度先分配全部组合。
- 通用范围拒绝倒置、零步长、非有限值和无法推进的步长，不再偷偷变成默认单值；去除十亿分位舍入，保留微小参数精度，已取消任务在枚举前退出。全局并发/计算预算、运行中取消及其余实盘整改仍未完成。

## [3.111.0-rc17] - 2026-09-24（未发布）

### Fixed
- 网格优化穷举在创建任务和分配组合前校验 100,000 个原始候选上限；单轴和组合乘积均受控，不对贝叶斯/遗传搜索错误套用笛卡尔积上限。
- 拒绝非有限数值、无法前进的浮点步长和缺失的数量/网格步长；网格整数枚举使用有界索引，避免最大整数端点递增溢出。通用多策略枚举及其他实盘整改仍待继续完成。

## [3.111.0-rc16] - 2026-09-24（未发布）

### Fixed
- 优化器数值表单保留小数编辑状态，提交前严格转换有限数值；拒绝空值、非法范围、零步长、分数网格数与非法迭代数，不再静默替换默认值或四舍五入用户参数。完整类型检查及其余实盘整改仍未完成。

## [3.111.0-rc15] - 2026-09-24（未发布）

### Fixed
- 新增覆盖全部 src TypeScript/TSX（含测试）的严格 tsconfig、yarn typecheck 与串联类型/测试/构建的 yarn verify；新增 JSON/Markdown 类型诊断报告工具，编译器失败保持非零退出，不通过排除源码或放宽 strict 隐藏错误。
- 拆分超长 API 文件为通用接口、Bot/策略配置接口和共享鉴权传输，保留原导入入口；修复提现策略、K 线响应、资金详情和预测准确率等类型缺失，以及 AI 配置重复字段、无效泛型调用和浏览器计时器类型。
- 修复回测对比渲染中 direction 的声明遮蔽与先使用后初始化；模板卡片补齐翻译 hook，删除不存在的 API 导入和重复 HStack 导入；浏览器开发环境判断使用 Vite 环境变量。
- 完整检查仍有未修类型错误，新增验证命令尚不通过；类型门禁、浏览器 E2E 和原始实盘整改目标继续保留，未发布。

## [3.111.0-rc14] - 2026-09-24（未发布）

### Fixed
- 执行额度状态按已成交与在途合计判断数量/名义额度耗尽，并区分“无新批次额度”和“已有批次仍可追加”；旧 should_stop_opening 字段同步数量/名义额度耗尽状态。
- Bot 概览和风控面板展示共享执行账本的已成交、在途/UNKNOWN、投影数量、名义敞口、批次数及限额；未恢复、报价不可用和缺失账本显示明确警告，不把已成交为零当作可开仓。
- 修复 Bot 概览仍将名义仓位上限标在杠杆保证金旁的问题，复用经过测试的名义价值/保证金分离组件。新增文案采用独立国际化资源，支持简中/繁中/英文，其他语言暂回退英文。
- 数据就绪不等于最终交易许可或盈利验证，持久经济恢复及其他原始整改仍未完成。

## [3.111.0-rc13] - 2026-09-24（未发布）

### Fixed
- 生产共享物理执行器绑定额度账本，只有经持久日志、旧历史、交易所持仓及挂单核实为空的 owner 才初始化；未恢复的旧账户保持未就绪，不因进程重启或终态订单默认空仓。
- 网格及共用执行器的策略合并计算持仓、在途和 UNKNOWN 占用，Bot 限仓热更新同步物理额度。每次提交及重报价读取原子价格/接收时间证据，包含首笔、同价和无效报价；过期或无效数据不得沿用旧有效估值放行。状态 API 增加 execution_exposure。
- 受管 Bot 手动平仓通过显式权限按本 Bot 已核实、未被其他平仓占用的同方向库存分配，可跨策略但不可跨 Bot 或冒充开仓；权限写入持久意图，普通策略不得申请。遗留账户级直接平仓后账本要求重新核账，不以旧库存继续准入。
- 存量订单/经济批次持久恢复、手工平仓完整策略/费用入账、下调限额后的存量撤单协调及全路径执行校准仍未完成，本版本不作实盘放行。

## [3.111.0-rc12] - 2026-09-24（未发布）

### Fixed
- 网格开仓、正常平仓、逐槽位止损和市价余量补平携带稳定 ExposureKey，以原库存槽位和 LONG/SHORT 经济方向标识，不随工作委托价格或 CID 改变。
- 单向 SHORT 旧槽位止损请求不再携带默认 LONG 的 PositionSide，避免下游额度归属校验冲突；现货平仓也显式携带经济方向。
- 增加真实网格调整生成订单、批次额度生命周期及限价部分成交后市价补平的回归。生产硬额度绑定、完整持仓归属与重启恢复仍未完成，未实盘放行。

## [3.111.0-rc11] - 2026-09-24（未发布）

### Fixed
- 额度账本在平仓提交前按策略、方向及持仓批次原子预留可平数量，拒绝跨归属、未成交开仓作为库存及并发重复平仓；不依赖开仓限额或报价新鲜度阻止正常减仓。
- 通用平仓固定使用准入时分配的批次，不在成交回报时抢占其他指定批次平仓的库存；部分成交减少对应预留，撤单请求不释放，明确终态才释放余量，未知平仓核实前禁止同策略同方向追加平仓。
- 此为生产接入前的额度组件修复，不代表在途硬额度、持久恢复或实盘验收已经完成。

## [3.111.0-rc10] - 2026-09-24（未发布）

### Fixed
- 波动率周期改为已闭合小时 K 线，按 N 小时的 N 个简单收益率计算标准差；实时 tick 不再推进小时样本、连续确认或制造预热完成。
- 运行时绑定当前交易所/交易对历史加载器，启动及整点更新使用连续、已闭合的一小时证据；未闭合/未来/缺口/冲突历史、加载失败或过期报价保持独立保护。重复刷新幂等，历史回写不得静默改变已接受价格。
- 历史加载与行情新鲜度分别核实，加载任务受运行时取消约束；状态 API 展示统计模型、所需小时条数、历史截止及报价时间和数据就绪原因。
- 修复 Bybit/OKX 现货与合约历史接口对 1h 周期的转换，增加本地 HTTP、小时重放、重启统计一致性、行情频率不变性和边界取消回归。
- 小时统计不替代逐 tick 止损或持仓硬额度；预设阈值的样本外校准、完整财务与策略恢复及发布验收仍待完成，未实盘放行。

## [3.111.0-rc9] - 2026-09-24（未发布）

### Fixed
- Bot 波动率保护读取当前运行时不可变配置，不再误读第一个交易对或写回共享配置。动态调参关闭时仍监测保护，热更新立即重新评估。
- 生产运行时在同一行情派发策略前同步更新波动率准入；移除动态调参对单消费者价格队列的竞争订阅。波动率暂停使用独立来源，恢复不能覆盖手动/熔断或尚未核实的撤单限制。
- 修复区间连续确认逻辑、告警订阅并发及停止等待；趋势按分钟样本和配置时间窗判断，涵盖 LONG/SHORT/BOTH。恢复阈值、启动预热和过期数据保护生效，显式恢复也须通过当前证据检查。
- 波动率配置 API 支持嵌套增量更新、校验、持久化和统一 JSON 字段；增加价格序列、方向、配置重载、持仓保护和竞态测试。
- 本批不代表完整风控或盈利验收：通用 Bot 止损/止盈消费者、配置版本与完整 E2E、持久经济核账和波动率采样/实盘执行校准仍待完成。

## [3.111.0-rc8] - 2026-09-24（未发布）

### Fixed
- Bot V2/配置平仓管理器改由运行时持有，使用共享持久意图执行器提交稳定 CID；查询接口返回独立记录快照，不再每次请求创建无法查询的孤立后台任务。
- 平仓适配器保留实际累计成交量、均价、原始数量与归属，不再把委托数量当成交量。缺回执、身份冲突、无效累计成交或日志写失败保留 UNKNOWN；回报保存失败不再放行下游消费者。
- 部分成交限价单持续跟踪；超时先撤单并核实终态，再用真实剩余量补一次市价单，补单沿用原平仓记录累计进度。查询失败或撤单 ACK 未终结时不补单，不再启动脱离生命周期的递归重试。
- 停机取消并等待原平仓后台任务；配置退出平仓使用受限提交许可并等待核实结果，错误后不再盲目追加全平。HTTP 错误保留平仓记录身份与 UNKNOWN 状态，初次提交遵守请求取消。
- 完整经济持仓归属、已有保护单协调、逐笔费用/策略资本入账与重启恢复仍未闭合，本版本仍不作为实盘放行版本。

## [3.111.0-rc7] - 2026-09-24（未发布）

### Fixed
- 进程退出先封锁 Bot 启停入口和全部运行时提交，再等待已有开仓/平仓请求结束；普通策略平仓也不能在停机后穿透，仅退出协调器取得本执行器的减仓专用许可。
- `cancel_on_exit` 不再按账户交易对扫撤全部委托，只核实并撤销本执行器明确拥有的开仓与保护单；身份不符、撤单回执未终结、查询失败、新发现未入账成交或日志失败保留 UNKNOWN，并阻止同账户追加平仓。
- Bot 停止完成前保留注册归属，避免同交易对在旧 Bot 平仓期间被重新启动；停止回调幂等。退出持仓检查按多空毛敞口判断，不再将对冲相抵或微小残仓当作空仓。
- 此批不代表完整停机/财务验收：遗留直接交易所提交、部分平仓异步任务、经济状态重放及完整费用核账仍须接入统一生命周期，仍不得实盘放行。

## [3.111.0-rc6] - 2026-09-24（未发布）

### Fixed
- 共享执行器在交易所调用前同步保存完整归属的下单意图与每次尝试，回执/订单更新使用 CAS 保存；写入失败或提交结果不确定不盲重试，接单后保存失败保留 UNKNOWN 并阻断执行。
- 意图日志按完整账户身份、交易所、市场、交易对和 Bot 隔离，使用游标分页恢复，不再把跨账户的前 2,000 条活动订单当作策略路由；实时回报在槽位/策略消费者之前校验本 Bot 意图归属。
- 缺 CID 回报仅允许按已确认自有订单号匹配；身份矛盾与累计成交倒退保持阻断，迟到 NEW/接单回执不能覆盖已持久化的部分成交证据。
- 生产启动强制绑定日志，缺存储/缺表/恢复失败保持阻断；新建空日志不等于历史已结清。已有交易历史、持仓、委托及未结算意图需要完整恢复，不能通过普通手动恢复跳过。
- 新增显式 SQLite/MySQL 上下迁移；不会在正常启动时自动创建日志表，SQLite 意图写入使用 FULL 同步。尚未执行生产迁移，MySQL 实例、自动经济核账与所有遗留平仓入口仍待验收，本版本不能实盘放行。

## [3.111.0-rc5] - 2026-09-24（未发布）

### Fixed
- Bot 风控在启动时复制到真实执行配置，热更新通过独立不可变快照发布；控制器和状态接口读取执行限制，修复共享指针读写与网格风控更新竞态。
- 名义仓位限额与保证金展示分离，BOTH 网格同样执行 Bot 数量/名义价值/层数限制；配置更新使下一 tick 重新计算，手动暂停不再隐式启用 Bot 配置覆盖。
- 持仓状态与 Bot 限额按当前价格统计多空毛持仓，包含尚未整单完成的部分成交；无有效价格时仍检查数量/层数，已持仓金额无法核实时不放行新增风险，界面不将未知估值显示为零。
- 风控 API 合并 Bot/网格更新并一次保存，持久化不可用、Bot 不存在或写入失败明确返回未持久化，不再假报成功，也不回滚已应用的运行时限制。
- 本版本仍为整改中版本；在途硬额度、完整策略恢复/费用账本、全入口平仓协调、发布与盈利验证等边界仍未完成。

## [3.111.0-rc4] - 2026-09-24（未发布）

### Fixed
- 遗留账户级手工平仓 API 不再以交易所接单 ACK 统计成功，统一使用逐单终态、撤单确认和最终残仓核验；失败或不确定结果不返回“平仓完成”，不扫撤其他委托。
- 手工平仓请求互斥，核验期间阻止同账户运行时新增开仓并排空已准入请求；提交后未核实状态传播到同账户其他 Bot，拒绝后续手工、Bot 平仓及退出路径的盲重试。
- 此批尚未解决账户级平仓与策略账本归属、已有保护单协调、重启后的 UNKNOWN 恢复、其他风控配置及发布问题，仍不能实盘放行。

## [3.111.0-rc3] - 2026-09-24（未发布）

### Fixed
- 进程级退出平仓核验失败显式返回错误，不再把全部查询失败、无效数量或缺失结果当作仓位已归零；保留多空毛敞口和微小残仓。
- 退出限价/市价单分别使用稳定 CID，校验订单身份、原始数量、累计成交及终态；撤单 ACK 未得到终态证明时不允许补单，提交结果不确定不盲目更换订单。
- 退出平仓收尾不再扫撤账户交易对的其他委托；轮询遵守父级截止时间。提交后未核实的结果独立保留，禁止同账户其他退出路径盲重试，不把待对账标成平仓成功；账户去重使用完整身份摘要而非凭据短前缀。
- 新额度核算组件在 FILLED 缺少总量时用已核实原始量或请求量验证，数量矛盾保留占用并阻止新增风险；回执映射不再用成交量伪造订单原始量，早到 WS 接受证据与 REST 拒单冲突时不再次提交。
- 额度核算及上述修复仍属于整改中版本。额度生产启动/旧状态导入、全局退出停机协调与所有 API/策略平仓归属尚未统一，不能据此宣称完整实盘放行。

## [3.111.0-rc2] - 2026-09-24（未发布）

### Fixed
- 实盘准备度整改：资金费率与顺势偏好不再解除硬暂停或仓位限制。
- 成交记账整改：按累计成交额差计算新增成交成本，保持成交进度单调，并修正 SHORT 已实现盈亏方向。
- 订单标识整改：超长非网格 ClientOrderID 用完整内容摘要保留区分能力，不再直接截掉尾部。
- 信号策略按成交增量更新仓位，部分成交后撤单不再丢仓；DCA 在真实成交后记录收益和实际回报手续费，不在提交平仓单时预记收益。
- 本地开发免登录限制为直接回环请求，拒绝带代理来源头的绕过，开启该模式时禁止公开地址监听；初始化配置的认证依赖出错时拒绝写入，不再记录 Cookie 值。
- 多连接断线计时按流实例隔离，主动停止仅注销本流，不再清除其他流的故障；会话 Cookie 尊重 HTTPS Secure 标志。
- 成交历史读取保留数据库主键，防止同一订单多次部分成交被风控去重丢弃；订单收益聚合改为累加。
- Bot 开仓暂停接入共享下单执行器，覆盖非网格策略与批量下单；期货 ReduceOnly、显式现货持仓腿的平仓不受开仓暂停影响。
- 触发价改为仅拦截新开仓，不再跳过已有持仓的止损、止盈与平仓单维护（含 BOTH 网格）。
- 行情/深度风控用独立开仓门控拦截新增风险，不再停止向策略和网格派发行情；市况恢复与手动恢复不能相互解除对方的暂停。
- 不确定下单结果只回查、不盲目重发；UNKNOWN 单独传递并保留网格槽位、多策略资金预留及 CID 路由，阻止新风险和重复的不确定平仓，触发核实告警。
- 暂停后的残余撤单改为等待在途准入完成，并只撤本执行器拥有的开仓意图；保留 BOTH 保护单、手工单和其他 Bot 的订单，撤单回执必须继续查终态。
- 部分成交的 BOTH 开仓余单也纳入撤单；UNKNOWN 平仓不回滚成可重发状态，不用单次仓位快照覆盖，也不未经核实直接市价补平。持久化与重启补偿仍在整改。
- 下单回执与回查统一保留交易所实际成交进度、数量与均价；运行时仓位状态展示包含独立风控暂停原因，尚无行情时不再生成 NaN 数量。
- 撤单核实失败保留独立开仓阻断，手动恢复和行情恢复不能越过；独立执行器默认具备 UNKNOWN 门控，返回有效订单同时报错时保留订单归属并等待核实。
- 趋势/均值回归/动量在 UNKNOWN 后保留动作与原始/返佣 CID，迟到的成交可绑定实际订单并更新仓位；回执中的部分成交也进入增量记账，无效新增成交的终态保留核实状态。多策略资金账先处理撤单/过期回报携带的成交，再释放未成交部分。
- 多策略资金预登记同时绑定原始与交易所返佣 CID，批量回执按同一意图识别成功，不再误释放带前缀的已受理订单；早到终态不会被迟到 REST 回执重新登记，回执携带的实际成交也转换资金占用。
- 核实型平仓先确认本 Bot 旧单终态并处理迟到成交；撤单回执或查不到订单不再被当作未成交后市价补平。并发平仓与网格调整互斥，失败保留待对账阻断；收尾只处理本次自有订单，不扫其他 Bot/手工单。
- Bot 核实型平仓的市价补单接入统一意图执行器，保留 CID、共享门控和 UNKNOWN 阻断；父级取消贯通锁等待、限流、下单、明确拒单后的退避、盘口与查单。网格/多策略适配器传递订单类型和有效期，不再将市价请求静默转成限价。完整成交账本与恢复闭环仍待验收。
- 核实平仓的限价/市价终态成交回填槽位增量账本，市价补单改为逐槽位登记 CID，不再按账户腿聚合后丢失本地归属；早到成交推送不被迟到回执重置，返佣别名统一匹配。拒绝无效终态数量或缺失实际成交均价；共享账户其他 Bot 的余仓不要求清零，净仓与本地分腿不一致时保留待对账阻断。持久化与费用完整性仍待完成。
- 内部止损、追踪止盈和关闭条件改为去重异步核验，在释放网格锁后执行，关闭回调只在成功核验后触发；失败保留独立开仓阻断，停止生命周期取消任务并禁止盲目追加 close_on_stop。状态 API 暴露任务进度，成功后的暂停须手动恢复，自动恢复不能解除。
- 回放端在 tick 结束后按确定性队列运行同一保护性核验流程，市价补单用当前行情撮合并回报累计成交均价/费用，不与下一 tick 争抢执行顺序；恢复 API 返回实际暂停状态，不把被独立风控拦截的请求报告为已恢复。
- 回撤核心每轮读取实际权益，不再从本地成交重构账户余额；完整现金流水可按入出金/划转与费用/资金费/利息分类，只有外部资本变动被剔除。缺页、未知分类、凭据冲突、迟到更正、陈旧数据与账户范围变化须对账，不能静默重建基准。
- 高水位、净外部现金流、累计流水凭据和采样游标在发布指标前原子保存，使用版本比较拒绝陈旧写入；新增 SQLite/MySQL 可回滚迁移，SQLite 重启、并发写冲突与故障回归已覆盖。现金流调整后的曲线是固定基准的绝对权益曲线，不声称是份额化时间加权收益率。
- 账户指标与数据健康状态原子发布，自动喂数启用后拒绝外部 API 覆盖；健康状态 API 区分不可用、未做现金流调整和未持久化。启用回撤风控时，数据未核实会独立阻止新开仓，并保持持仓保护，不以未调整余额变化触发强平。**Binance USDT 单资产已接入钱包核账；其他交易所、现货/多资产估值及稳定账户范围仍待接齐，该版本仍不得实盘放行。**
- Binance USDT 单资产合约权益绕过账户缓存读取，使用全类型分页流水、类型与交易编号联合身份、精确十进制及采样稳定性校验。按账户保存钱包基准、交易所时间游标与完整流水凭据；所有新增流水须精确解释钱包余额变化，核账与 CAS 保存成功后才发布已调整权益。漏项、迟到更正、重复身份冲突、账户变更、取消和存储失败保持开仓限制；JSON/SQLite 重启继承原高水位，旧核账模式转换需显式确认，不能静默重建基准。

### 验证状态
- 本版本仍在整改与回归中，尚未通过完整实盘放行验收；逐项进度见 `docs/audits/2026-09-24-remediation-progress.md`。

## [3.111.0-rc1] - 2026-09-17

依据 `docs/audits/2026-09-17-full-audit.md` 的整改，分六轮提交（R1–R4 缺陷修复，R5–R6 盈利能力与回测新功能）。中途的 `3.110.0-rc4` 未发布，已并入本版本。

### Security
- **示例配置泄露凭据**：`docs/config/examples/config.minimal.yaml`（自 2026-04-11 起提交）含三个交易所的真实 API Key/Secret/Passphrase，已清空。根因是 `cfgmgr.generateMinimalConfig` 把运行中配置的凭据、Web API Key、DSN 密码原样写入仓库内的示例文件；现改为交易所凭据与 Web API Key 一律留空、DSN 密码替换为占位符，并加回归测试。**已提交历史中仍可见，涉及的密钥必须到交易所后台吊销并重新生成。**

### Added — 回放校准
- **回放引擎注入点**：`replay.Config` 新增 `Setup`、`OnTick`、`OrderCleaner`；新增 `SimFundingMonitor`（按已结算费率，无未来数据）；回放按模拟时间运行订单清理器（回测任务参数 `order_cleaner` 默认开启），修复单边行情中挂单攒满后网格停摆导致的结果失真。`safety.OrderCleaner` 新增 `CleanupOnce`/`CleanupInterval`，原接口不变。
- **校准工具** `tools/replaycompare`：加载 Binance 公开 1m K 线与资金费率，无未来数据地驱动行情识别，按功能开关矩阵输出 JSON + Markdown 报告。
- **Web 回测接入新功能**：`engine=replay` 的回测任务支持 `regime_filter`、`adaptive_interval`、`upper_bound_freeze`、`inventory_skew`、`fee_aware_spread` 参数，可传布尔值或与配置文件同名字段的对象；资金费定价可用 `funding_pricing: true` 或 `funding_rate` 对象开启，另支持 `funding_series`、`funding_constant_rate`、`max_position_layers`。此前这些功能在 Web 回测中始终不生效。行情识别所用 K 线由任务 K 线聚合；没有资金费率序列时按固定费率计算。预热不足、使用固定费率等情况会在结果的 `replay_metrics.features.notes` 中说明。注入逻辑移到 `backtest/replay/features.go`，与校准工具共用。
- **校准报告** `docs/reports/2026-09-17-replay-calibration.{md,json}`（BTCUSDT/ETHUSDT 89 天，以上涨行情为主，样本有限）：费率感知利差维持默认开启；自适应间隔、上沿冻结、库存偏斜、资金费定价建议按行情开启；单独开启行情识别与全部开启暂不建议。默认值未修改。

### Fixed — 测试网试跑
- **新库首次写订单报 ON CONFLICT 错误**：GORM AutoMigrate 与存储层共用同一 SQLite 文件时会重建 `orders` 表并丢失唯一索引；现在建表时即创建与 upsert 一致的唯一索引，GORM 初始化后立即 `EnsureOrdersSchema`，SQLite 写入遇到该错误时修复索引后重试一次。MySQL `orders` 表补建唯一键（此前 `ON DUPLICATE KEY UPDATE` 实际每次插入新行）。
- **退出时重复平仓**：`system.close_positions_on_exit` 与 Bot 级 `close_on_stop` 同时开启时，每个交易对只由一方平仓一次；Bot 级平仓前重新查询交易所持仓，已为 0 则跳过。
- **`make dev-stop` 残留后端进程**：开发脚本改为先编译到 `.dev/quantmesh-dev` 再运行并按进程组管理，停止脚本依次按 PID、进程组、仓库专属命令行、开发端口查找并优雅停止；不再误杀调用方 shell。
- **退出时可能卡住**：原来 K 线收集器、事件中心、分布式锁、数据库关闭等清理放在打印「系统已安全退出」之后执行，既不限时也不打日志，而且后续 SIGINT/SIGTERM 被程序接管后不再生效。现在这些清理在最终日志之前执行，每步限时并有总时长上限，超时的步骤会记录名称和 goroutine 栈，最后显式退出进程；优雅关闭期间（首个信号 2s 后）再次收到退出信号时强制退出。另外修复了日志存储关闭顺序：原来退出时固定报「批量写入日志失败: sql: database is closed」并丢掉最后一批日志，最终日志也写不进 logs.db。
- **`restart.sh --prod` 误杀无关进程**：原来按 `pgrep -f quantmesh` 匹配并直接 `kill -9`，现在只停止本仓库 `./quantmesh` 二进制（核对可执行文件路径，PID 文件中的 PID 也要核对），按 SIGINT → 等待 → SIGTERM → SIGKILL 顺序停止；端口被其他进程占用时只提示。
- **`start.sh` 与 `stop.sh --prod` 误杀无关进程**：原来按 `pgrep -f quantmesh` / `pgrep -x quantmesh` 匹配并 `kill -9`（只等 2s），端口占用者也直接杀掉。现在与 `restart.sh` 共用 `scripts/local/lib/process.sh`：只停止本仓库二进制，SIGINT → 等待 `PROD_STOP_TIMEOUT`（默认 30s）→ SIGTERM → 3s → SIGKILL；端口被其他进程占用时报告并以非零状态退出，不杀。新增 `scripts/local/tests/process_match_test.sh`。
- **风控误触发后停盘不恢复**：原来价格低于 1m 均线 0.04%、成交量达到均量 4.1 倍就触发主动风控；单交易对 Bot 沿用全局 `recovery_threshold=3`，恢复条件永远不满足，当小时剩余时间一直停止交易。现在触发要求跌幅 ≥ max(`min_price_drop_pct`（默认 0.5%，只监控 1 个交易对时 ×`single_symbol_drop_factor`=2），`volatility_multiplier`(3) × 收益率标准差) 且量比 > `volume_multiplier`，K 线过期（`stale_bars`=3）时不触发；监控 ≥2 个交易对时「集体异动」至少需要 2 个（`min_panic_symbols`，默认仍为全部）；恢复阈值按监控数夹紧，价格低于均线不超过 `recovery_max_drop_pct`（0.1%）即视为恢复，价格回到均线上方时不再要求缩量。K 线缓存按开盘时间合并，不再把未收盘 K 线计入均线。新键均有默认值，旧键含义不变，见 `docs/CONFIGURATION_GUIDE.md`。
- **退出平仓单挂在市价外侧**：`system.close_positions_on_exit` 原来按可能过期的价格挂 GTC 限价单（试跑中 SELL 76363.90，市价约 76348），等 2s 就退出。现在按对平仓方最不利的参考价穿价 0.3% 下 IOC ReduceOnly 单，核实订单状态和持仓，未成交部分撤单后以市价 ReduceOnly 补平，最后撤销该交易对剩余挂单，撤单失败记 ERROR 并列出订单号。
- **`scripts/deploy.sh` 按进程名误杀**：原来用 `pgrep -f quantmesh` 匹配，3s 后 `kill -9`。现在只停止可执行文件为 `${SCRIPT_DIR}/quantmesh` 或 `--target` 路径的进程，按 SIGINT → 30s → SIGTERM → 3s → SIGKILL 停止。
- **Bot 级全平仓不核实成交**：`close_on_stop` 全平以及熔断器、复合风控、紧急中心的「平掉所有仓位」原来只提交限价单就返回，可能留下挂单或持仓。现在改用 `LiquidateAllVerified`：先下穿价限价单，按注入时钟等待成交，撤掉未成交部分，多腿、空腿分别以市价 ReduceOnly 补平剩余（数量不超过本 Bot 的持仓），最后撤销该交易对的剩余挂单；有残留时返回错误并列出数量和订单号。`AdjustOrders` 内持锁的止损路径仍用原来的 `LiquidateAll`。

### Added — 后续
- **按 Bot 覆盖新配置**：Bot 级 `trading_overrides` 可覆盖 `fee_aware_spread`、`post_only_reprice_max_attempts`、`regime_filter`、`adaptive_interval`、`upper_bound_freeze`、`inventory_skew`、`funding_rate.pricing_enabled`/`pre_settlement_pause_minutes`；合并后校验，非法覆盖仅该 Bot 拒绝启动；创建/更新 Bot 接口接受并校验该字段。修改后需重启 Bot 生效。
- **接通 Bot 配置**：`auto_rebuild` 在 Bot 启动后运行、停止时回收；`slot_filter` 启动时生效；`close_on_stop_config`（平仓方式/比例/超时）在 `close_on_stop=true` 时用于停止平仓。三者启动时校验，`auto_rebuild.require_trend_confirm` 未实现，设为 true 拒绝启动。
- **回放引擎时钟注入**：`position.Clock` / `SetClock`，仓位管理器内保证金锁、冷却、去抖、缓存、撤单等待等全部按注入时钟；回放使用模拟时钟，不再真实等待，回测任务 `enforce_margin` 默认开启。订单号生成改为逻辑秒单调递增，同一秒超过 999 单也不重复。

### Fixed — 后续
- **OKX/Bybit 现货链路**：方向/类型/状态显式映射、交易对归一化、按步长取整与最小下单校验、OKX 现货私有 WS 断线重连、市价单按基础币计量、撤单错误汇总。
- **现货手续费记账**：部分成交手续费不再丢失且不重复计；Bybit 手续费补查此前因类型断言错误从未生效，已修复；现货买单按基础币扣费时持仓按实际到手数量记账；Binance 现货手续费换算为计价币；异步补查结果按槽位周期校验，过期结果写入更正事件。
- **配置转换丢字段**：`BotConfigFile` 补 `SpotInventoryPolicy`/`FundingPerpSpread`/`UseSpotMargin`/`CreatedAt`；`SymbolConfig` 补 `CloseOnStopConfig`/`SlotFilter`/`AutoRebuild`/`SmartOrder`/`UseSpotMargin`；现货杠杆配置转换后不再被识别为合约；Web 更新 Bot 与启动读取配置时不再清空 `Enabled`。新增反射往返测试防回归。
- **止损口径继承**：Bot 级 `stop_loss_basis` 为空时继承全局值（此前按 `bots` 启动不继承）。
- **自动重建**：未取得有效价格或间隔 ≤0 时不再按 0 价重建网格锚点。

### Changed — 后续
- `storage/sql_storage.go`（3049 行）按领域拆分为 8 个文件，纯移动无逻辑变化。
- 依赖真实网络的 OKX/Bybit 旧测试改为设置 `QUANTMESH_NETWORK_TESTS=1` 时才运行。

### Added — R5 盈利能力（除费率感知利差外默认关闭）
- **费率感知最小利差**（默认开启）：启动时拉取 maker/taker 费率并按配置间隔刷新，平仓利差不低于 `开仓价 × (2×费率 + safety_margin_ratio)`，低于下限自动抬高并告警一次。配置 `trading.fee_aware_spread.{enabled, safety_margin_ratio=0.0002}`。**行为变化**：拉取失败时按 `fee_rate` 同时作 maker/taker，间隔偏小的配置会被抬高。
- **PostOnly 重定价**：被拒后向远离盘口方向移一个 tick 重挂（`trading.post_only_reprice_max_attempts=3`），网格单不再降级为 GTC 吃单；平仓单连续被撤时平仓价逐步外移。
- **止损口径与平仓价**：`grid_risk_control.stop_loss_basis: position|equity`（默认 position）；`LiquidateAll` 使用盘口价，让价不超过现价 ±1%。
- **AdjustOrders 去抖**：账户信息 5 秒缓存，价格未跨越 0.1×间距、无订单事件且距上次不足 1 秒时跳过全量重算；止损/回撤止盈/关闭条件每个 tick 照常检查。
- **K 线行情识别**：新包 `strategy/regime`（Wilder ADX/ATR、EMA 斜率、滞回与驻留），`trading.regime_filter.*`；逆势腿缩窗、顺势腿冻结边界，数据未就绪或过期时保持原行为。开启后替代旧的 50ms tick 趋势过滤。
- **ATR 自适应间隔**：`trading.adaptive_interval.*`，每根收盘 K 线重算并量化到基准间隔整数倍，保持锚点对齐。
- **上沿冻结**：`trading.upper_bound_freeze.{enabled, atr_multiplier=3}`，按 EMA ± k×ATR 自动给出价格上/下限，与手动 `price_low/price_high` 取更严格者。
- **库存偏斜**：`trading.inventory_skew.{enabled, strength=0.5}`，持仓越多开仓窗口越小、开仓价越远、平仓利差越窄（不低于费率下限），SHORT/BOTH 按腿生效。
- **资金费进定价**：`funding_rate.pricing_enabled`、`funding_rate.pre_settlement_pause_minutes`，付费一方按距结算时长外移开/平仓价（有上限），可在结算前暂停开仓。

### Added — R6 回测与调参
- **回放回测引擎** `backtest/replay`：直接驱动实盘 `SuperPositionManager`，价格严格穿越才成交（可选排队模型）、PostOnly 交叉拒单并重定价、按参与率部分成交、maker/taker 分开计费、可选 8 小时资金费；优先 aggTrade，缺失时按 K 线路径。`POST /api/backtest/tasks` 新增可选字段 `engine: legacy|replay`，默认仍为 legacy。
- **Walk-forward 调参**：`OptimConfig.WalkForward{enabled, train_days=60, test_days=15, step_days}`，只用测试窗口指标汇总；评分新增「每格净利/手续费」项。当前仅接入网格搜索优化器。

### Fixed — R6
- legacy 网格回测未指定区间时不再使用回测期内未来的最高/最低价，改为起点开盘价 ± `auto_range_ratio`（默认 10%）。

### Fixed — R1 止血
- **SHORT 方向链路**：单向 SHORT 未实现盈亏符号修正（开仓价优先取均价）；`LiquidateAll` 做空改为 `BUY reduceOnly`，按方向撤开仓单，下单失败的槽位回滚为 FREE；风控撤单改为方向感知的 `CancelAllOpenOrders`；资金费率偏向新增 `GetSellBias`，趋势过滤对做空按「上涨不利」镜像；做空「秒成交/秒撤单」判定按开仓腿/平仓腿识别。（A1–A4、A6）
- **对账器**：SHORT 按绝对值比较交易所持仓；BOTH 模式（仅有净持仓）跳过自动清零/裁剪并告警；方向不符时跳过同步。（A5）
- **Web 平仓接口**：去掉硬编码 `SELL 100`，按本 Bot 净持仓（合约以交易所持仓封顶）和比例计算方向与数量；`CloseAllPositions` 不再用「成本价值 ÷ 现价」估算数量；`GetLatestPrice` 接通底层交易所；平仓价格精度取交易所真实精度，平仓单不再使用 PostOnly。（B1、B2）
- **利润提取**：`immediate` 规则只提取上次成功提取之后的增量利润并扣除已提取额，不再每 5 分钟重复划转累计利润；`MaxWithdrawAmount` 生效；daily/weekly 改为定时到目标时刻并按周期去重，不再受进程启动分钟数影响。（D1、D2）
- **Redis 分布式锁**：`lockKeys` 加互斥锁，修复并发下单时 `concurrent map writes` 致进程崩溃；下单锁 TTL 10 秒并在持锁期间自动续期；拿锁出错 fail-closed。（E1）
- **下单空指针**：锁未获取时返回 `order.ErrLockNotAcquired` 而非 `(nil, nil)`，批量下单与适配器不再产生 nil 订单；重试用尽的歧义失败按 ClientOrderID 回查挂单。（E2、E5 部分）
- **Binance 主网/测试网**：不再在运行期改写进程全局 `futures.UseTestnet`，REST 按实例设置地址，公开 K 线不再影响运行中的测试网 Bot；同一进程混用主网与测试网合约交易适配器会明确报错。listenKey 断线或保活失败时重新申请后再重连（指数退避），Stop 后可再次 Start；遇到 `-1021` 自动重同步服务器时间。（X1、X2、X6）

### Fixed — R2 风控生效
- **熔断器接入真实数据**：新增 `risk/metrics_feeder.go`，每 60 秒按配置时区计算单日净盈亏（已实现 − 手续费 + 浮盈亏）、相对权益高水位的回撤（划转不计为回撤）、连续亏损笔数并喂给熔断器；WS 断线/认证失败订阅事件总线（交易所层尚未发布该事件）。（C1）
- **熔断恢复**：`pause_duration=0` 表示不自动恢复；自动恢复前要求指标回到阈值内，恢复时重置计数，避免「触发→平仓→恢复→重建仓」循环；熔断器与复合风控共用 `OpeningPauseCoordinator`，一方恢复不会解除另一方的暂停。（C3）
- **暂停开仓真正生效**：`BotRuntime.PauseOpening/ResumeOpening` 调用仓位管理器的暂停并撤开仓单。（C2）
- **紧急中心/熔断平仓**：逐 Bot 并行、独立超时（≤0 用默认 30 秒）、汇总错误与 panic，状态区分 `completed/partial/failed`；`require_confirmation` 开启时执行接口需 `confirm=true` 与匹配的 `confirm_scenario`，否则返回 428。（B3、C4）
- **复合风控**：已接线（默认关闭），接入新闻与宏观因子，等级达 `stop_trading` 暂停全部 Bot 开仓；动态止损未实现，开启时启动告警且不再显示为已启用。（C4）
- **深度风控**：触发状态按交易对独立，触发期间冻结基线，恢复需达到基线比例且不低于最小深度。（C5）
- **告警**：熔断器、复合风控、Watchdog 告警接入通知服务；价格监控新增 `IsStale`，`Stop()` 不再与发送协程竞争关闭 channel。（C6）
- **Binance 撤单**：批量撤单/全部撤单汇总并返回错误，`-2011` 视为成功，识别批量响应中未确认的订单并逐个补撤。（B4）
- **资金分配**：预留按 ClientOrderID 记账，撤单/拒单/过期/失败精确退还，开仓成交转为持仓占用、平仓成交按比例释放，平仓单不受额度拦截；`MaxAmount` 不再被余额百分比单向压低；策略层资金在开仓成交时不再释放，开/平仓判断改用 `ReduceOnly`/`PositionSide`/显式登记方向，不再按策略名猜。（D3、D4、D5、S9）
- **并发与卡死**：`TrendDetector` 递归读锁死锁修复，EMA 改为真正的指数平均，`currentTrend` 加锁；WS 成交/撤单回调不再持槽位锁发 REST（杠杆 5 分钟缓存）；reduce-only 被拒不再清空本地持仓，改为冷却后由对账判断；撤单回调按开/平仓腿区分 SHORT/BOTH。（E3、E4、E6、S6、S11 部分）

### Fixed — R3 策略包
- **DCA**：瀑布保护暂停期间仍执行止盈止损；「尾单止盈」只平最后一层并重算均价，不再全仓清算。（S1、S2）
- **DCA/马丁订单状态**：限价单下单后记为 pending，按 FILLED/PARTIALLY_FILLED 回报的实际成交量入账；开仓单撤/拒/过期回滚，平仓单撤/拒/过期退出 closing 状态，策略不再永久卡死；平仓前先撤未成交开仓单。马丁数量低于精度暂停时也保留止损。（S3）
- **组合策略**：市况门控只限制开新仓，持仓中的子策略照常执行止盈止损；`GetInfo` 递归读锁修复；实现 `MaxExposure`/`MaxDrawdown`（需配置 `TotalCapital`），`HedgeEnabled`/`HedgeRatio` 未实现并在启动时告警；马丁订单显式携带持仓方向，做空子策略开仓单正确计入资金占用。（S4、S9 余项）
- **趋势跟踪**：震荡判定不再跳过止损止盈。（S5）
- **资金费套利**：平仓只卖出策略自己记账的现货数量，不再卖出用户账户里的全部余额；修复数量取整把 0.5 截成 0.49999。（S7）
- **现货借币做空**：借币后取价或卖出失败会自动还币。（S8）
- **动态调整器**：所有分支统一使用带默认值的参数边界，不再写入 0；资金利用率取自真实资金分配，无数据时拒绝调整窗口；波动率暂停在回到正常区间时恢复，且只解除自己设置的暂停；参数写入改走仓位管理器的加锁更新。（S10、S11 余项）
- **开仓暂停来源**：开仓控制器的限仓/定时/周期规则只解除自己设置的暂停，永远不会解除熔断器、复合风控、手动或波动率暂停。
- `GetStatistics` 返回副本。（S11 余项）

### Fixed — R4 交易所层
- **Binance 合约**：最小名义金额按 exchangeInfo 每个交易对读取，不足时返回错误而不是静默放大数量（reduceOnly 豁免）；市价单用最新价估算名义金额，不再算出 NaN；账户处于对冲（双向）持仓模式时拒绝下单并中止 Bot 启动。（X3、X4、X5）
- **按 ClientOrderID 查单**：新增可选接口 `OrderByClientIDQuerier`（Binance 已实现），下单歧义失败时先直接查单，已完全成交的订单也能找回。（E5）
- **撤单错误**：执行器批量撤单汇总并返回真实失败；现货杠杆适配器补上走杠杆接口的批量撤单（原先实际调用现货接口，杠杆订单根本没撤掉却被当成成功）；现货/杠杆撤单错误汇总。
- **连线事件**：Binance 合约用户数据流上报断线、重连成功、认证失败事件，接入熔断器；WS 管理器 Stop/Start 后回调不再重复注册，外部 ctx 取消后可再次 Start。
- **OKX / Bybit 合约**：OKX 合约面值 `ctVal` 换算（下单张数、持仓与成交回报换回币数）；方向/订单类型/状态双向显式映射，未知值报错；OKX 推送交易对归一化为配置名；私有 WS 断线指数退避重连，登录确认后再订阅；OKX 解析 `fillFee` 并实现成交明细查询；数量向下取整、价格按买卖方向取整，低于最小下单量报错；对冲持仓模式拒绝下单；Bybit 订单推送只收 linear 品类。（OKX/Bybit 现货链路未改）

- 版本号同步前后端到 `3.111.0-rc1`。

## [3.110.0-rc3] - 2026-08-26

### Removed
- **移除 aipipe 错误上报集成**：不再维护该功能。删除 `notify/aipipe` 包、`web/api_aipipe.go` 及三个 `/api/aipipe/*` 路由，清理 `main.go`、`main_helpers.go`、`web/logger_middleware.go`、`mcp/*` 与前端 `GlobalSettings` / `globalSettings.ts` / i18n 中的全部引用，并从 `go.mod` / `go.sum` 移除 `github.com/redacted/aipipe-go-sdk` 依赖。
  - **logger 错误钩子已迁移，PostHog / Sentry 上报未受影响**：`logger.SetErrorHook` 是「后注册覆盖前注册」的单槽机制，先前由 `bootstrapAipipe` 统一安装一个 hook，在其中同时转发给 aipipe 和 observability。直接删除 `bootstrapAipipe` 会连带静默切断 PostHog / Sentry 的 ERROR/FATAL 上报，故已将 hook 安装迁入 `bootstrapObservability`（两者在 `main.go` 的两处调用点均相邻，时序安全）。
  - **`maskAPIKey` 已迁移**：该函数原定义在 `web/api_aipipe.go`，被 `api_mcp.go` 与 `api_observability.go` 依赖，随文件删除会导致编译失败，现迁至 `web/api_observability.go`。
  - **`aipipe_api_key` 仍保留在 MCP 敏感字段脱敏列表中**：功能虽已移除，但既有部署的 `system_settings` 表里仍残留该行；若将其一并移出列表，MCP 会开始明文返回这个残留的 API Key。
  - 遗留的 `aipipe_*` system_settings 行不会自动清理，属无害孤儿数据，如需清除请手工删除。

### Changed
- **清理仓库中的本机绝对路径**：`backtest/run_eth_backtest.go` 的插件路径改为读取 `QUANTMESH_PLUGIN_PATH` 环境变量并回退到相对路径；`docs/SECURITY_ALERT.md`、`docs/reports/*`、`plugin/快速开始.md` 中的示例路径改为通用占位符。
- **前端构建产物移出 git 跟踪**：`dist/` 与 `webui/dev-dist/` 共 214 个文件（其 sourcemap 会把构建机的本机绝对路径打进 bundle），已用 `git rm --cached` 移出跟踪并加入 `.gitignore`，本地磁盘文件保留未删。这两个目录与 `go:embed` 所需的 `web/dist/` 无关，代码与构建配置中均无引用。
- 版本号同步前后端到 `3.110.0-rc3`。

---

## [3.110.0-rc2] - 2026-08-26

### Fixed
- **DashScope 新加坡端點的 `{WorkspaceId}` 佔位符後端無兜底**：`defaultOpenAICompatibleBaseURL` 在 `base_url` 為空時會回傳含 `{WorkspaceId}` 的預設端點，先前只有 AI 配置向導做前端校驗，走非向導路徑（直接呼叫 API、改配置檔、或使用者照抄官方文件沒替換）會拼出非法網域，底層只拋出一句看不出根因的 DNS 錯誤。現補上兩層攔截：
  - `ai/service/transport_openai.go` 在發請求前校驗解析後的 `base_url`，偵測到任何未替換的 `{Xxx}` 模板佔位符即返回點名該佔位符的錯誤。此處為統一收口，同時涵蓋「沒填 base_url 落到預設值」與「填了但沒替換」兩種情形，且不限於 DashScope。
  - `ai/factory.go` 對 `dashscope_sg` 增加與 `poe` / 自訂中轉站同級的 `base_url` 必填校驗，在建立 client 時就報錯，而非等到第一次請求。

- **MCP「今日盈亏」在伺服器時區與配置時區不一致時查錯日期**：`mcp/tools_pnl.go` 用本機 `time.Now()` 構造日期串，而 `GetDailyTradesSummary` 是按「配置時區」對 `created_at` 分桶的。伺服器跑 UTC、配置寫 `Asia/Shanghai` 時，每天有 8 小時窗口（配置時區 00:00~08:00）會回傳前一天的數據。改用 `utils.NowConfiguredTimezone()`，與 `main.go` 既有的時間處理約定一致。此問題由 `TestSQLStoragePositionTradeMetricsAndAggregateQueries` 在 UTC 16:00 後跨日時暴露——該測試同樣用 UTC 日期去對配置時區的分桶，屬每天固定失敗 8 小時的時間炸彈，一併修正。

### Added
- `ai/service/transport_placeholder_test.go`、`ai/factory_test.go`：佔位符攔截與 provider `base_url` 必填規則的回歸測試，並覆蓋「已替換的 base_url 必須照常放行」以確保攔截沒有誤傷正常路徑。
- `storage/daily_summary_timezone_test.go`：時區邊界回歸測試。顯式構造落在跨日邊界上的時間戳（2026-08-25 16:30 UTC == 2026-08-26 00:30 Asia/Shanghai），任何時刻跑都能穩定復現，不像原測試那樣只在特定時段才暴露問題。

### Changed
- 版本号同步前后端到 `3.110.0-rc2`（純 bugfix，僅遞增 rc 號）。

---

## [3.110.0-rc1] - 2026-08-25

### Added
- **AI 配置向导支持多供应商上游**：首次使用向导的 AI 环境设置从仅支持 Gemini 改为支持 Google Gemini、OpenAI、Claude/Anthropic Messages、阿里云百炼 DashScope（北京/新加坡）、Kimi/Moonshot（中国站/国际站）、DeepSeek 和自定义 OpenAI 兼容中转站；支持 provider、model、base_url、api_key 一起透传到后端异步生成任务，并对 DashScope 新加坡 `{WorkspaceId}` 占位符做前端校验。

### Changed
- **AI provider 后端路由泛化**：新增 `service.NormalizeProvider` 统一归一化 provider 别名（含 `anthropic`→`claude`、空值→`gemini`）；DeepSeek、DashScope、Kimi 与自定义中转站统一走 OpenAI 兼容 transport，补齐各 provider 默认模型和默认 Base URL；配置页 AI provider 下拉同步扩展，不再把新上游误回退到 Gemini。
- 版本号同步前后端到 `3.110.0-rc1`。

---

## [3.109.0-rc2] - 2026-08-25

### Fixed
- **下單數量因浮點誤差憑空少一個步長（資金損失）**：`roundToStepSize` 直接用 `math.Floor(qty/step)*step`，而 `0.3/0.1` 在雙精度下等於 `2.9999999999999996`，Floor 後變成 2，實際只下 0.2——少了 33%。同一份實現被複製到 Binance 合約、Binance 現貨、Coins.ph、Bitkub 四個適配器。價格側同理：`8.70/0.01 = 869.9999999999999` 讓限價買單被壓到 8.69，賣單 `0.07` 被抬到 0.08，網格每一檔都系統性偏移一個 tick。
- **統一取整實現**：新增 `utils.FloorToStep` / `CeilToStep` / `RoundToStep` / `FloorToDecimals` / `RoundToDecimals`，先消除 IEEE754 表示誤差再取整，容差按數值量級縮放（相對 1e-13，約數百個 ULP），既吸收表示誤差又不會把該截斷的值誤判為已對齊。四個適配器改為共用該實現。
- **下單數量取整方向不一致**：`futures_long` / `futures_short` / `spot_long` / `spot_short` 的 `roundQuantity` 用的是四捨五入，會向上取整，而適配器層與 `ExchangeOrderExecutor` 都是向下取整。現貨賣出沒有 `ReduceOnly` 兜底，向上取整會直接超出持有量被交易所拒單。四處統一改為向下取整。
- **網格錨點 `anchorPrice` 存在數據競態**：該欄位被 34 處讀寫，`ShiftGrid`/`rebuild` 持 `spm.mu` 寫入，但 `findNearestGridPrice`（決定每一檔掛單價格）與 `GridAutoRebuilder` 的定時 goroutine 在鎖外讀取。改為以 atomic 存儲 float64 bits，讀路徑無鎖（避免在深層調用鏈上與 `spm.mu` 形成死鎖），寫路徑保留 `spm.mu` 保證讀-改-寫原子性。
- **`web` 層 Bot 管理提供者存在數據競態**：`botManagerProvider` 是裸全局變量，`postBotStart` 在新起的 goroutine 裡讀取，與 `RegisterBotManagerProvider` 的寫入構成競態。改為 RWMutex 保護的訪問器。
- **平倉重試讀取未加鎖的字段**：`ClosePositionManager.watchTimeout` 在 goroutine 內讀 `record.TargetQty`/`FilledQty`，而 `UpdateRecord` 持 `record.mu` 併發改寫，可能按錯誤的剩餘量下單。改為在鎖內取值後再傳入 goroutine。
- **查詢結果被靜默截斷**：14 處 `rows.Scan` 出錯直接 `continue`、12 個檔案缺 `rows.Err()` 檢查，資料庫中途出錯仍返回 `nil` error。影響盈亏報表、每日統計、資金費、權益曲线、風控歷史、Bot 狀態、審計日志、系統設置與 WebAuthn 憑證列表。金額與統計路徑改為返回錯誤；WebAuthn/會话等「跳過單條壞資料」屬刻意韌性的路徑保留跳過但補上日志，並一律補齊 `rows.Err()`。
- **`DeleteSessionsForUser` 可能靜默殘留有效會话**：遍歷會话列表出錯時無任何記錄，用戶以為已登出全部設備。改為記錄告警。
- **`trades` 表遷移可能誤判欄位**：讀取 `PRAGMA table_info` 時 Scan 出錯直接跳過，會讓遷移誤以為欄位不存在而重複 `ALTER TABLE`，或跳過必要遷移。改為返回錯誤。
- 網格重建日志把「舊錨點 -> 新錨點」打成了同一個值（賦值在前、打印在後），改為在賦值前保存舊值。
- `TestNewExchangeForPublicKlines_Binance` 會真打幣安線上 API，且靠比對錯誤字串跳過網路失敗，但幣安返回的 `<APIError> rsp={"error":403}` 不含 `Forbidden` 字樣導致漏判成真失敗。改為沿用既有的 `QUANTMESH_LIVE_EXCHANGE_TESTS=1` 開關門控。
- `TestCapitalOverviewAggregatesExchangeBalancesAndCache` 整體賦值複製了含 `sync.RWMutex` 的緩存結構體（`go vet copylocks`），改為只備份資料欄位。

### Added
- `utils/rounding_test.go`：取整回歸測試，含性質測試（向下取整永不超過原值）。
- `exchange/binance/adapter_rounding_regression_test.go`：適配器層取整回歸測試，覆蓋丟量與 tick 漂移。
- `position/anchor_price_race_test.go`：`anchorPrice` 併發讀寫與 `ShiftGrid` 讀-改-寫原子性測試（`-race` 下修復前必然報 DATA RACE）。

### Changed
- 版本号同步前后端到 `3.109.0-rc2`（純 bugfix，僅遞增 rc 號，不提升正式版本位）。

---

## [3.109.0-rc1] - 2026-06-21

### Added
- **MCP 智能能力增强**：新增 `qm_capability_map`、`qm_tool_help`、`qm_health_report`、`qm_find_entities` 四个只读工具，让 agent 可以自发现工具目录、查看单工具 schema、生成综合健康报告，并跨 Bot/持仓/订单/设置/日志检索关键对象；设置搜索结果继续对 token、secret、password、webhook 等敏感字段脱敏。
- **左侧菜单搜索**：桌面展开和移动抽屉模式显示菜单搜索框，收起模式提供搜索图标一键展开并聚焦；命中菜单后直接跳转目标页面并清空搜索。
- 新增 `PRODUCT_OVERVIEW.md`，记录当前产品定位、核心功能、技术栈、部署方式与待办。

### Changed
- 版本号同步前后端到 `3.109.0-rc1`。

---

## [3.108.1-rc26] - 2026-06-21

### Fixed
- **MySQL/MariaDB 模式下页面巡检暴露的 6 个接口 500**：补齐历史 `orders` 表迁移缺失列（`account`、`bot_id`、`exchange`、`filled_qty`、`realized_pnl` 等）并追加索引；补齐旧 `statistics` 表缺失的 `total_trades` / `total_volume` / `total_pnl` 列，并兼容旧 GORM 字段回填，同时保留 `/api/statistics/daily` 对旧库异常的 `trades` 实时聚合降级；盈利汇总/趋势与日统计相关 SQL 在 MySQL 下改用 `DATE_ADD` 做时区日期聚合；`backtest_tasks.interval` 与 `optim_tasks.interval` 统一按 MySQL 保留字转义，避免 MariaDB 1064。

### Changed
- 版本号同步前后端到 `3.108.1-rc26`。

---

## [3.108.1-rc25] - 2026-06-21

### Fixed
- **WebAuthn rpOrigin 端口写死导致 SSH 隧道走不同端口被拒（"The relying party ID is not a registrable domain suffix of, nor equal to the current domain"）**：之前 `main.go` 把 `rpOrigin` 写成 `http://localhost:<cfg.Web.Port>`（典型 28888），但用户通过 SSH 隧道访问时浏览器看到的 origin 是 `http://localhost:28889`（隧道为避开本机 28888 缓存改的端口），WebAuthn 严格要求请求 origin 与 RPOrigins 之一精确匹配，于是注册被拒。改为：`web/webauthn_manager.go` 的 `NewWebAuthnManager` 签名改成接受 `rpOrigins []string`；`main.go` 构造允许列表时若 rpID == `localhost`，自动追加 `http://localhost:{8080,28888,28889,3000,5173}` 五个常见端口；另外 `cfg.Web.WebAuthn.AllowedOrigins []string` 新配置项允许 yaml 显式补充任意 origin（反向代理、自签名 HTTPS 域名等）。日志从 `rpOrigin=...` 改为 `rpOrigins=[...]` 便于排查。

### Added
- **恢复码生成后加「下载为 .txt」按钮 + 「复制」按钮**：用户提出"恢复码最好是直接可以下载"。`Profile.tsx` 在已生成的恢复码下方加两个按钮：下载触发浏览器 Blob 下载 `quantmesh-recovery-code-<UTC-timestamp>.txt`（内容含恢复码 + 保管须知三行 + 生成时间），复制走 `navigator.clipboard.writeText` 并 toast 反馈。24 个语言文件加 `profile.recoveryCodeDownload` / `recoveryCodeCopy` / `recoveryCodeCopied` / `recoveryCodeCopyFailed` / `recoveryCodeFileTitle` / `recoveryCodeFileHint` / `recoveryCodeFileGenerated` 共 7 个 key（zh-CN/zh-TW/en-US 真翻译，其余英文）。

### Changed
- 版本号同步前后端到 `3.108.1-rc25`。

---

## [3.108.1-rc24] - 2026-06-21

### Fixed
- **MySQL 模式再补 3 张表迁移：`positions` + `fix_session_states` + `fix_order_links`**：rc22 audit 时只扫了 `createTables` 路径，但 `fix_*` 两张表在 `storage/sql_fix.go` 的独立 `migrateFixTables` 里（且用了 SQLite-only 的 `pragma_table_info`，不能直接复用），导致 FIX 管理页打开报 `Error 1146`；`positions` 在 createTables 里但 rc22 漏挂调用。新增 `migratePositionsTableMySQL`（`storage/sql_bot_state.go`）和 `migrateFixTablesMySQL`（`storage/sql_fix.go`，建 fix_session_states + fix_order_links 两张表，保留字反引号，UNIQUE/索引齐全），在 `NewStorage` mysql 分支注册。q3 上线后这两个页面的 1146 全部消失。
- **「服务未就绪」类错误改为给可操作指引（按用户要求："缺 key 要明说，不缺 key 就是 bug"）**：
  - 新闻分析点「手动触发分析」时如果 `newsMonitorProvider == nil`，过去 toast 只显示 `HTTP 503: 新聞監控未初始化` 一行裸消息，用户不知道是去配 NewsAPI Key 还是后端挂了。后端 (`web/api_news.go`) 加 `code: news_monitor_unavailable`，前端 (`webui/src/components/NewsAnalysis.tsx`) 按 code 走友好文案：列出三个可能原因（NewsAPI Key 未配 / 监控未开启 / 服务初始化失败）和对应的解决路径。
  - 资金管理页面 `capitalDataSource == nil` 时过去 toast 只显示后端原始 message `资金數據源未就绪`。后端 (`web/api_capital.go`) 加 `code: capital_data_source_unavailable`，前端 (`webui/src/components/CapitalManagement.tsx`) 按 code 提示用户去【全局设置】→【交易所配置】配 API Key。
  - `webui/src/services/api.ts` 的 `fetchWithAuth` 扩展为解析后端 `code` 字段并挂到 `Error.code` 上，供任何组件按 code 渲染指引。
- **24 个语言文件同步新增 `capitalManagement.dataSourceUnavailableHint` 和 `newsAnalysis.newsMonitorUnavailableHint`**，zh-CN/zh-TW/en-US 真翻译，其余英文。

### Known Issues
- **rc23 的 GitHub Release 资源损坏：** rc23 push tag 之前曾因本地 cwd 误切到 `webui/` 导致 git add main.go 失败，但 tag 创建+push 仍走完了，错指向 rc22 commit，触发了一次老 CD，最终覆盖了真 rc23 CD 的 tarball assets。结果是 `v3.108.1-rc23` release 里的二进制 Version 字符串为 `3.108.1-rc22`、不含 ProfitManagement mock 删除修复。**请使用 rc24（包含 rc23 的所有修复）**。本仓库账号无 admin 权限删除 rc23 release，发布者可手动删除。

### Changed
- 版本号同步前后端到 `3.108.1-rc24`。

---

## [3.108.1-rc23] - 2026-06-21

### Fixed
- **盈利管理页切交易所始终显示同一组假数据**：`ProfitManagement.tsx` 历史上塞了一组 `MOCK_SUMMARY`/`MOCK_STRATEGY_PROFITS`/`MOCK_TREND`/`MOCK_WITHDRAW_HISTORY` 写死的占位（净盈利 1234.56、毛利润 1280.00 等），`fetchData()` 调真实 API 时只要任一接口出错就**默默 fall back 到 mock**，导致全新实例（没交易所 key/没 bot/没交易）看到的永远是同一组虚假数据，且切交易所 tab 不会变。违反"React 禁止硬编码"原则。删除 4 个 MOCK 常量；`catch` 改成 `setSummary(null)` + `setStrategyProfits([])` + `setTrend([])` + 各 `[]`，并 toast 出错给用户（i18n key `profitManagement.fetchFailed`，24 语言文件同步加，zh-CN/zh-TW/en-US 真翻译）。UI 端已有 null/[] 空态分支，不需要额外改。

### Removed
- 清理 `StrategyMarket.tsx` 的死代码 `MOCK_STRATEGIES`（46-119 行，从未被引用）。`catch` 早已 `setStrategies([])` 走空态。

### Changed
- 版本号同步前后端到 `3.108.1-rc23`。

---

## [3.108.1-rc22] - 2026-06-21

### Fixed
- **MySQL 模式一次性补齐 17 张 SQLite-only 表迁移**：rc18/rc21 修了 `kline_files/protected_kline_files/system_settings` 三张，但 audit 后发现 SQLite `createTables` 里建的、MySQL 路径未覆盖的表还有 17 张。任何相关功能首次写入都会撞 `Error 1146 (42S02): Table 'quantmesh.<xxx>' doesn't exist`。本次集中补齐：`reconciliation_history`、`risk_check_history`、`funding_rates`、`ai_prompts`、`basis_data`、`profit_withdraw_rules`、`profit_withdraw_records`、`inspection_reports`、`funding_payments`、`market_interpret_tasks`、`hourly_equity_records`、`daily_snapshots`、`backtest_tasks`、`optim_tasks`、`news_analysis_history`、`price_history`、`prediction_verification`。各表对应 `migrate*TableMySQL` 函数放在 `storage/sql_bot_state.go`，在 `NewStorage` 的 mysql 分支用 slice 按 SQLite 顺序统一调用。规则：`utf8mb4_unicode_ci` / `InnoDB` / `IF NOT EXISTS` / `REAL`→`DOUBLE` / `INTEGER PK`→`BIGINT AUTO_INCREMENT` / bool→`TINYINT` / `TEXT PK`→`VARCHAR(128~255)` / 保留字 `key`/`value`/`type`/`interval` 用反引号 / SQLite 后续 ALTER 加的列（如 `hourly_equity_records.account_equity`、`daily_snapshots.account_equity`、`profit_withdraw_rules.last_triggered_at`）直接合入建表一次到位。

### Changed
- 版本号同步前后端到 `3.108.1-rc22`。

---

## [3.108.1-rc21] - 2026-06-21

### Fixed
- **MySQL 模式下 `system_settings` 表缺失迁移**：与 rc18 修的 `kline_files` 同类 bug——SQLite 分支由 `migrateSystemSettingsTable` 自动建表，MySQL 分支漏了对应的 `migrateSystemSettingsTableMySQL`。任何写系统设置的入口（典型如 `/global-settings` 保存 MCP 开关）都会撞到 `Error 1146 (42S02): Table 'quantmesh.system_settings' doesn't exist` 返回 HTTP 500。新增 `migrateSystemSettingsTableMySQL`（`storage/sql_bot_state.go`），与已有 `migrateKlineFilesTableMySQL` 同风格——`utf8mb4_unicode_ci`、`InnoDB`、`IF NOT EXISTS`、保留字 `key`/`value`/`type` 用反引号、UNIQUE 索引保证 key 唯一。在 `NewStorage` 的 mysql 分支按序调用。

### Changed
- 版本号同步前后端到 `3.108.1-rc21`。

---

## [3.108.1-rc20] - 2026-06-21

### Changed
- **WebAuthn 非安全上下文提示加上跳过指引**：rc19 文案只告诉用户「请改用 https:// 或 localhost」，但用户在远程机上没法立即就配证书/隧道，需要先有路用起来。文案改成分场景：首次设置场景额外提示「如果暂不需要指纹，请直接点下方『稍后注册』用密码登录即可」；登录场景额外提示「请直接在上方输入密码登录即可」。24 个语言文件 zh-CN/zh-TW/en-US 真翻译，其余英文 placeholder。

---

## [3.108.1-rc19] - 2026-06-21

### Fixed
- **WebAuthn 注册/登录在非安全上下文下报「Cannot read properties of undefined (reading 'create')」改为明确提示**：通过 `http://<远程主机>:port` 访问时，浏览器按 Web 标准把 `navigator.credentials` 设为 `undefined`（WebAuthn 仅在 HTTPS 或 `localhost`/`127.0.0.1` 才暴露），过去用户点「注册指纹」/「指纹登录」会拿到一条没法理解的 JS 错误。现在在 `webui/src/components/FirstTimeSetup.tsx` 和 `webui/src/components/Login.tsx` 调用 `navigator.credentials.create/.get` 前先检测 `window.isSecureContext` 与 API 可用性，若不满足直接 `setError(t('...webauthnNotSecureContext'))` 并跳出，文案给出可执行指引（HTTPS / `http://localhost` / SSH 隧道命令）。同步在 24 个语言文件加 `firstTimeSetup.webauthnNotSecureContext` 与 `login.webauthnNotSecureContext`（zh-CN/zh-TW/en-US 真翻译，其余按现有惯例填英文）。
- **全局设置页 `/global-settings` 报「useFormControlStyles returned is 'undefined'」加载白屏**：`webui/src/components/GlobalSettings.tsx` 中 MCP token 与 snippet 两段用 `<Box>` 直接包裹 `<FormLabel>` / `<FormHelperText>`，而 Chakra 的这些组件依赖父级 `<FormControl>` 提供的 React Context；找不到时 `useFormControlStyles()` 抛 ContextError，被 rc17 新加的 ErrorBoundary 兜住显示「页面加载出错了」。把这两处外层 `<Box>` 换成 `<FormControl>` 即可（Chakra v2 的 FormControl 默认就是个带 context 的 div，结构 100% 兼容）。

### Changed
- 版本号同步前后端到 `3.108.1-rc19`。

---

## [3.108.1-rc18] - 2026-06-21

### Fixed
- **MySQL/MariaDB 模式下 `kline_files` 与 `protected_kline_files` 表缺失迁移**：之前 `storage/sql_storage.go` 的 SQLite 分支会自动建出这两张 K 线文件管理表，而 MySQL 分支漏了对应的 `migrate*MySQL` 函数，导致 K 线采集器启动后持续刷 `Error 1146 (42S02): Table 'quantmesh.kline_files' doesn't exist`，K 线文件入库全废。新增 `migrateKlineFilesTableMySQL` 与 `migrateProtectedKlineFilesTableMySQL`（`storage/sql_bot_state.go`），与已有 `migrateBotStatesTableMySQL` 等同风格——`utf8mb4_unicode_ci`、`InnoDB`、`IF NOT EXISTS`、保留字 `interval` 用反引号、索引分开 CREATE 以兼容旧版。在 `NewStorage` 的 mysql 分支中按序调用。q3 实盘部署一启动就复现，rc18 升级后该路径全绿。

### Changed
- 版本号同步前后端到 `3.108.1-rc18`。

---

## [3.108.1-rc17] - 2026-06-17

### Fixed
- **登录后白屏 → 显示可读错误**：WebUI 此前没有任何 React 错误边界，登录后只要有一个组件渲染抛错（常见于配置未初始化/数据缺失），整棵组件树被卸载，用户看到一片白屏（曾被误判为「没有 dashboard / 只能改 yaml」）。新增应用级 `ErrorBoundary`（`webui/src/components/ErrorBoundary.tsx`，在 `main.tsx` 包裹根组件），渲染异常时显示标题、说明、刷新按钮与可展开的错误详情（并打到 console），文案走 i18n（`error.render_crash_*`，已补 zh-CN/zh-TW/en-US，其余语言回退）。错误边界刻意只用内联样式、不依赖 Chakra，避免主题层自身出错时连错误界面也崩。

### Changed
- 版本号同步前后端到 `3.108.1-rc17`。

---

## [3.108.1-rc16] - 2026-06-16

### Fixed
- **OKX K线 WebSocket 连错端点导致拿不到 K 线**：OKX 已将 candle 频道迁移到 business 端点，而 `exchange/okx/kline_websocket.go` 仍连 `/ws/v5/public`，订阅 `candle1m` 报 `Wrong URL or channel:candle1m ... doesn't exist`，K 线 WS 流收不到任何数据。新增 `MainnetBusinessWsURL`/`TestnetBusinessWsURL`（`/ws/v5/business`）并改用之。
- **OKX 现货订单 WebSocket 订阅早于登录确认**：`spot_order_websocket.go` 过去 `login()` 发送即返回（不等响应）随即订阅 orders 频道，被 OKX 以 `Please log in` 拒绝且不补订，导致订单流可能根本未订阅（且刷 ERROR）。改为先起读循环、等登录成功信号（带 10s 超时与 stop 中断）后再订阅。

### Changed
- 版本号同步前后端到 `3.108.1-rc16`。

---

## [3.108.1-rc15] - 2026-06-16

### Fixed
- **K 线采集器自动跳过已下架交易对**：`monitor/kline_collector.go` 的 tick/分钟/小时三个采集循环在拉取某交易对的 K 线或盘口深度时，若交易所返回"已下架/不存在"（如 bitget `code=40309 The symbol has been removed`、MATIC→POL 改名后 `MATICUSDT` 仍在内置 `majorSymbols` 列表里），过去会每轮重试并刷屏 WARN。现新增 `deadSymbols` 标记：命中下架特征（`has been removed`/`40309`/`delisted`/`symbol not found`/`does not exist`/`instrument not found`/`invalid symbol`）即把该 `exchange:symbol` 标记为 dead，只告警一次，后续所有采集循环自动跳过。对任何交易所今后下架的符号都一劳永逸，无需手改配置。重启后重新评估（已下架标记不持久化）。

### Changed
- 版本号同步前后端到 `3.108.1-rc15`。

---

## [3.108.1-rc14] - 2026-06-16

### Fixed
- **疑似 CPU 100% busy-loop 根因修复（读已关闭 channel）**：`strategy/dynamic_adjuster.go`、`strategy/trend_detector.go` 的 `watchPriceChanges` 在读取 `PriceMonitor.Subscribe()` 返回的价格 channel 时**漏判 `ok`**。当 `PriceMonitor.Stop()`（运行中重配/某交易对重启等竞态）关闭该 channel、而对应策略的 `ctx` 尚未取消时，`<-priceCh` 会瞬间无限返回零值，goroutine 在 `addPrice(0)`/`updateTrend(0)` 上 100% 空转——与社区 issue「跑一天偶发 CPU 占满、重启又正常」高度吻合。现两处均补齐 `ok` 检查，channel 关闭即 `return`（对齐 `symbol_manager.go` 中已有的正确写法）。同类的事件总线消费方（`spot_long`/`futures_long`/`futures_short`/`spot_short`/`hedge_coordinator`）经核对均已正确判 `ok`，无需改动。

### Changed
- 版本号同步前后端到 `3.108.1-rc14`。

---

## [3.108.1-rc13] - 2026-06-16

### Added
- **按需 goroutine 栈快照诊断**（排查偶发 CPU 100% busy-loop）：进程启动后注册 `SIGUSR1`/`SIGUSR2` 处理器，CPU 异常飙满时执行 `kill -USR1 <pid>` 即可把全部 goroutine 栈写入 `logs/goroutine_dump_<时间戳>.txt`，并在日志中按相同栈聚合打印 Top 榜——正在空转的 goroutine 会以"同一栈帧重复成百上千份"的形态当场现形。处理器只读、零侵入，平时完全静默。见 `monitor/stackdump.go`。

### Fixed
- **KuCoin ping ticker 零值保护**：`ping()`/K 线 `ping()` 的心跳间隔直接取自 KuCoin token 接口返回的 `PingInterval`，若接口返回 0 或解析失败会触发 `time.NewTicker(0)` panic。现增加 `<= 0` 回退到默认 18 秒。
- **初始价格轮询零值保护**：`symbol_manager`、`funding_carry_runtime`、`funding_perp_spread_runtime` 中等待初始价格的轮询若 `PricePollInterval` 为 0（配置未经校验路径），`time.Sleep(0)` 会退化为 CPU 空转。现增加 `<= 0` 回退到 500ms。

### Changed
- 版本号同步前后端到 `3.108.1-rc13`。

---

## [3.108.1-rc12] - 2026-06-05

### Added
- **MCP 对账与诊断工具完善**：新增 `qm_reconciliation_latest`、`qm_reconciliation_history`、`qm_order_pnl_audit`、`qm_system_metrics_latest`、`qm_risk_events`、`qm_risk_checks`、`qm_daily_snapshots`，方便外部 agent 核对 Bot 对账记录、持仓差异、订单 realized_pnl 完整性、系统健康、风控历史与权益快照。

### Fixed
- **MCP 服务开关接入鉴权**：`mcp_enabled=false` 现在会阻止 `/mcp` token 鉴权通过，避免设置页关闭后仍可被有效 token 调用。

### Changed
- 版本号同步前后端到 `3.108.1-rc12`。

---

## [3.108.1-rc11] - 2026-06-05

### Added
- **Huobi REST 客户端单元测试补强**：新增 Huobi 合约/现货 mock transport 测试，覆盖签名查询参数、合约信息、下单/撤单/订单查询、账户/持仓、资金费率、K 线、merged 行情、深度、线性永续与现货划转，以及现货 v2/legacy 响应解析和公开接口错误分支。

### Changed
- Go 全仓语句覆盖率从 `33.0%` 提升到 `33.2%`；继续向 40% 推进。
- 版本号同步前后端到 `3.108.1-rc11`。

---

## [3.108.1-rc10] - 2026-06-04

### Added
- **交易所 REST 客户端单元测试继续推进**：新增 Gate.io、MEXC、Bitget、BitMEX、Phemex REST client mock HTTP 测试，覆盖签名请求头、订单/账户/持仓/行情/K 线/盘口/划转成功路径，以及 API 错误、空结果、JSON 解析和自定义数字解码分支。

### Changed
- Go 全仓语句覆盖率从 `32.4%` 提升到 `33.0%`；距离 40% 仍有差距，后续主要提升空间在剩余交易所 adapter / WebSocket、`main.go` 长启动流程和 Web 大 handler 的依赖注入拆分。
- 版本号同步前后端到 `3.108.1-rc10`。

---

## [3.108.1-rc9] - 2026-06-04

### Added
- **单元测试覆盖继续推进**：新增 `position.SuperPositionManager` 状态/槽位/网格/PnL/盘口优化单元测试，补齐主包 Web 适配器、`web/api_setup` 初始化流程、`web/api` provider/系统指标基础设施、`storage.SQLStorage` 读写聚合，以及 `config` 配置转换/加载保存/脱敏路径测试。
- **单元测试覆盖再推进一轮**：补齐 `ai/providers` 队列 provider、`ai/processor` 任务处理器生命周期、`backtest/optimrun` 优化任务管理器、`backtest` 报告生成/对比报告、`web` 日志存储适配器与 helper、许可证 CLI 工具，以及 WhiteBIT / Bitfinex REST 客户端 mock HTTP 路径测试。

### Changed
- Go 全仓语句覆盖率从 `30.0%` 提升到 `32.4%`；本轮未达到 40%，主要受 `main.go` 长启动流程、交易所 REST/WS 适配器和 Web 大 handler 的外部依赖耦合限制，继续提升需要更大规模的 mock/依赖注入拆分。
- 版本号同步前后端到 `3.108.1-rc9`。

---

## [3.108.1-rc8] - 2026-06-04

### Added
- **单元测试覆盖推进到 30%**：新增 `monitor` 新闻风险规则、`notify/aipipe` 配置与静默路径、`arbitrage` 期现对冲、`backtest` tick 撮合 / K 线内回测 / 风控模拟器等单元测试。

### Changed
- Go 全仓语句覆盖率提升到 `30.0%`。
- 版本号同步前后端到 `3.108.1-rc8`。

---

## [3.108.1-rc7] - 2026-06-04

### Added
- **单元测试覆盖推进到 25%**：新增 `backtest` 信号总线与缓存管理、`ai` 配置应用与风险评估、`web` 路由 smoke、`monitor` 看门狗 / 内存管理 / 阈值判断，以及 `notify` 通知构造与消息格式化的单元测试。

### Changed
- Go 全仓语句覆盖率提升到 `25.0%`。
- 版本号同步前后端到 `3.108.1-rc7`。

---

## [3.108.1-rc6] - 2026-06-03

### Added
- **单元测试覆盖推进到 22% 以上**：新增 `agent` 状态机/LLM 请求/工具调用、`agent/tools` 参数校验与建议、`ai/service` 异步任务生命周期与 AIService provider wrapper、`event` 事件消息/去重/价格波动发布，以及 Bitkub / Coins.ph 现货适配器纯逻辑单元测试。

### Changed
- Go 全仓语句覆盖率提升到 `22.1%`。
- 版本号同步前后端到 `3.108.1-rc6`。

---

## [3.108.1-rc5] - 2026-06-03

### Added
- **单元测试覆盖推进到 20% 以上**：新增 `storage` 导出 CSV/JSON/ZIP 与审计日志过滤、`agent` 文件管理器上传/生成/清理、`ai/service` provider 兜底与代理初始化，以及 `backtest` Binance 历史数据下载器 URL/时间解析/本地数据扫描的单元测试。

### Changed
- Go 全仓语句覆盖率提升到 `20.1%`。
- 版本号同步前后端到 `3.108.1-rc5`。

---

## [3.108.1-rc4] - 2026-06-03

### Added
- **单元测试覆盖继续推进**：新增 `agent/types` 安全等级映射、`database` 表名/工厂错误分支、`ai/service` transport 选择与代码块修剪、`plugin` 许可证生成解析/验证/加解密，以及 `profit` 利润提取执行频率判断的单元测试。

### Changed
- 版本号同步前后端到 `3.108.1-rc4`。

---

## [3.108.1-rc3] - 2026-06-03

### Added
- **单元测试覆盖继续推进**：新增 `inspector` 调度器、`arbitrage` 仓位聚合、`saas` 套餐/计费/扩缩容判断，以及 `web` i18n middleware 与参数解析 helper 的单元测试。

### Changed
- 版本号同步前后端到 `3.108.1-rc3`。

---

## [3.108.1-rc2] - 2026-06-03

### Added
- **单元测试覆盖继续增强**：新增 `i18n` 初始化/回退、`lock` 空锁与工厂错误分支、`logger` 日志级别/翻译/错误 hook，以及 `metrics` 基础收集器与 Prometheus recorder smoke 测试。

### Changed
- **测试副作用继续收敛**：`TaskManager` 支持显式设置结果/报告输出目录，Web 回测任务测试改用临时目录，避免异步任务在仓库 `web/backtest` 下遗留结果与报告文件。
- 版本号同步前后端到 `3.108.1-rc2`。

---

## [3.108.1-rc1] - 2026-06-03

### Added
- **单元测试覆盖增强**：新增 `indicators` 技术指标基础计算、波动率指标，以及 `macro` 宏观事件影响分类器的单元测试，覆盖此前 0 覆盖的纯逻辑包。

### Changed
- **CI 测试门禁**：GitHub Actions 新增独立 Test job，PR / push 阶段执行 `go test ./...`、Go 覆盖率摘要与 WebUI `yarn test`。
- **本地测试脚本**：`scripts/tests/run_tests.sh` 从仅跑部分 Go 包扩展为后端全仓单测 + 覆盖率摘要 + 前端 Vitest 单测。
- **测试副作用收敛**：回测报告生成测试改用临时目录，避免单测在仓库 `backtest/reports` 下遗留报告文件。
- 版本号同步前后端到 `3.108.1-rc1`。

---

## [3.108.0] - 2026-06-01

### Added
- **AI 多 Provider 協議支援（OpenAI 相容 / Claude 原生 / Gemini）**
  - 新建協議無關執行層 `ai/service/transport*.go`：統一中立請求/回應抽象 `chatRequest/chatResult` + `providerTransport` 介面，每家協議一個轉接器（`transport_gemini.go` / `transport_openai.go` / `transport_claude.go`）。
  - `transport_openai.go` 涵蓋 OpenAI 相容協議（OpenAI / DeepSeek / Moonshot / 智譜 / Ollama / OneAPI 中轉 / Poe 等），支援自訂 `base_url`；`transport_claude.go` 走 Anthropic 原生 `/v1/messages`。
  - 所有 provider 統一走非同步任務佇列 + 輪詢，共享重試 / 逾時 / token 統計 / 前端輪詢可觀測性（`ai/providers/queue_provider.go` 泛化原 Gemini 佇列 provider）。
  - `AIRequest` 新增中性欄位 `Provider` / `APIKey` / `BaseURL`，`GeminiAPIKey` 作向後相容回退；token 統計對所有 provider 自動生效。
- 前端 AI 設定區支援「協議族」選擇（OpenAI 相容 / Claude / Gemini）+ 自訂 `base_url` / `model`，文案全部走 i18n。

### Changed
- 工廠 `ai/factory.go` 所有 provider 分支統一回傳非同步佇列用戶端；`poe` 歸入 OpenAI 相容協議（填 `base_url` 即可，保留列舉字串向後相容）。
- 業務點 `web/api_market_intel_digest.go` / `api_market_interpret.go` / `api_ai_config_gen.go` / `main.go`(inspector) / `monitor/gemini_news_analyzer.go` 切換到 `config.ResolveGlobalAI` / `ResolveInspectorAI` + `ai.NewAIClient`，不再硬綁 Gemini。
- 憑證測試介面 `POST /api/config/test-gemini` 泛化支援 `provider` / `api_key` / `base_url` / `model`（端點名與 `gemini_api_key` 欄位保留向後相容）。
- i18n key `error.gemini_api_key_not_configured` → `error.ai_api_key_not_configured`。
- 版本號同步前後端到 `3.108.0`。

### Removed
- 刪除舊的同步直連 provider 實作 `ai/providers/{openai,claude,poe,gemini}.go`，消除兩份協議程式碼漂移，協議實作統一收斂到 transport 層。

---

## [3.107.0-rc1] - 2026-05-31

### Added
- **PostHog / Sentry 可观测性上报集成**
  - 新增 `notify/observability` 包：通过 PostHog Capture API 与 Sentry Envelope 接口异步上报运行时错误，无额外 SDK 依赖。
  - 触发点与 aipipe 对齐：`logger.Error/Fatal`、Gin HTTP 5xx、HTTP handler panic。
  - 配置存储复用 `system_settings`：`posthog_project_api_key` / `posthog_host` / `posthog_enabled` / `sentry_dsn` / `sentry_enabled` / `observability_environment`。
  - HTTP API：`GET/PUT /api/observability/config`、`POST /api/observability/test`，密钥与 DSN 响应始终脱敏。
  - WebUI 全局设置页新增 PostHog / Sentry 区块，支持环境名、启用开关、测试事件、清除密钥/DSN。
- 新增根目录 `AGENTS.md` 补充规则：本项目 commit message 必须使用繁体中文。

### Changed
- 版本号同步前后端到 `3.107.0-rc1`。
- 更新遥测说明文档，区分默认关闭的前端粗粒度像素统计与用户主动配置的可观测性错误上报。

---

## [3.106.0-rc1] - 2026-05-29

### Added
- **集成 aipipe-go-sdk（17push 错误上报）**
  - 新增 `notify/aipipe` 包：封装 SDK 单例，支持配置热重载、连通性测试、显式禁用（无 key 时全程 no-op）。
  - 触发点：`logger.Error/Fatal`（通过新增的 `logger.SetErrorHook` 钩子，无循环依赖）、Gin 5xx 响应、HTTP handler panic（新增 `GinRecoveryMiddleware` 替换 `gin.Recovery`，捕获后既写本地日志又上报）。
  - 自防回环：上报路径内部错误使用 `aipipe.WithSuppress` 屏蔽，避免「ERROR → 上报失败 → 又是 ERROR → 再上报」死循环。
  - HTTP API：`GET/PUT /api/aipipe/config`、`POST /api/aipipe/test`。Key 在响应中始终脱敏（前 12 + 末 4），仅在 PUT 时才上传明文。
  - 配置存储复用 `system_settings`：`aipipe_api_key` / `aipipe_endpoint` / `aipipe_enabled`。
  - 进程退出钩子在 `logger.Close()` 之后调 `aipipe.Close()`，把内存里未发送的事件落盘续传。
- **内嵌 MCP（Model Context Protocol）服务**
  - 新增 `mcp` 包：自实现 streamable HTTP / JSON-RPC 2.0 server（无新依赖），符合 MCP 2025-06-18 规范，支持 `initialize`、`tools/list`、`tools/call`、`ping` 与批量请求。
  - 11 个内置工具：`qm_server_info`、`qm_list_positions`、`qm_position_summary`、`qm_list_bots`、`qm_get_bot`、`qm_pnl_today`、`qm_pnl_range`、`qm_tail_logs`、`qm_list_backtests`、`qm_get_backtest`、`qm_list_settings`、`qm_get_setting`、`qm_funding_rate_latest`、`qm_funding_payments_sum`、`qm_list_orders`。
  - 写操作（`qm_bot_set_enabled`、`qm_set_setting`）默认关闭，仅当 `mcp_allow_write=true` 时注册；每个写工具都强制要求 `confirm: true` 参数，防止 agent 一时手抖。
  - 鉴权：独立 `mcp_token`（不复用 web session），支持 `Authorization: Bearer`、`X-MCP-Token`、`?token=` 三种来源；token 在 system_settings 中存储，可一键轮换/吊销，吊销立即失效。
  - 敏感字段（含 `api_key` / `secret` / `password` / `token` / `webauthn` / `webhook` 的 key）通过 MCP 查询时一律脱敏；写工具拒绝修改任何敏感 key。
  - HTTP API：`GET/PUT /api/mcp/config`、`POST /api/mcp/token/rotate`、`DELETE /api/mcp/token`、`GET /api/mcp/client-snippet?style=claude|cursor|generic` 返回可直接粘贴到 agent 客户端的 JSON。
  - MCP 协议端点挂在 `/mcp`（不走 `/api` 前缀，方便 agent 客户端直连）；通过代理 handler 解耦初始化时序，启动早期会返回 503 而不是 404。
- **WebUI 全局设置页**
  - 新增 `webui/src/components/GlobalSettings.tsx` + 路由 `/global-settings` + 侧栏入口（系统设置组）。
  - aipipe 区块：API Key（保留留空策略）、Endpoint、启用开关、测试连接、清除 Key；i18n 完整覆盖 zh-CN / en-US。
  - MCP 区块：服务开关、写权限开关（带高亮警告）、Token 生成/轮换/清除（新 token 仅展示一次）、客户端配置 JSON 切换（Claude Desktop / Cursor / 通用）、一键复制。

### Changed
- 版本号同步前后端到 `3.106.0-rc1`（前端原为 `3.105.0-rc43`，已对齐）。
- `logger` 新增 `SetErrorHook` 公开接口，供外部 sink 接收 ERROR/FATAL；hook 调用在 goroutine 内带 panic recover。

### Files Added
- `notify/aipipe/reporter.go`、`mcp/{protocol,server,providers,register,schema_helpers,tools_*}.go`、`web/{api_aipipe,api_mcp}.go`、`main_mcp_bridge.go`、`webui/src/components/GlobalSettings.tsx`、`webui/src/services/globalSettings.ts`。

---

## [3.105.0-rc46] - 2026-05-29

### Refactor
- **`position/super_position_manager.go` 拆分**：原文件 4916 行嚴重超過全局規則 §10 約定的 3000 行硬上限（超 164%），按業務職責拆分為 3 個新文件：
  - `position/super_position_manager_adjust.go`（1180 行）：`AdjustOrders`（網格訂單調整主循環，1164 行單函數）—— 處理風控止損、止盈回撤、關閉條件、保證金檢查、買單/平倉單生成、批量下單與槽位狀態同步。
  - `position/super_position_manager_order_events.go`（455 行）：`OnOrderUpdate`（訂單事件回呼）—— WebSocket 推送的訂單成交/取消/拒絕統一處理流，包括加權平均買入價計算、PnL 與手續費攤銷、SaveTrade 持久化、ReduceOnly 冷卻、槽位釋放。
  - `position/super_position_manager_reconcile.go`（1165 行）：對賬恢復 + 持倉同步 + 緊急平倉 + 網格移位 + 持倉打印的完整族 —— `RestoreReconciliationStats`、`UpdateSlotOrderStatus`、`CancelAllBuyOrders`、`CancelExcessOpenOrders`、`LiquidateAll`、`SetGridRiskControl`、`ShiftGrid`、`CancelAllOrders`、`getExistingPosition`、`ForceSyncPositions`、`trimExcessPositions`、`fillDeficitPositions`、`initializeSellSlotsFromPosition`、`initializeBuySlotsFromPosition`、`PrintPositions`。
  - 拆分後 `position/super_position_manager.go` 行數降至 2161 行，符合 ≤3000 行硬上限。函數體與類型語意保持不變，僅進行物理分文件；同 package 內所有 `SuperPositionManager` 方法接收器與類型常量（`InventorySlot`、`OrderRequest`、`OrderStatus*`、`PositionStatus*`、`SlotStatus*`、`PositionLeg*`、`FilterSlotsByMaxOpenOrders`、`bothSideIsOpen`）自動可達。
- **三個超大文件全部拆完**：本次與 rc44 / rc45 共同完成全局規則 §10 要求的所有 3 個 3000 行以上文件拆分。原始 `main.go` 4114 行 / `web/api.go` 6570 行 / `storage/sql_storage.go` 5571 行 / `position/super_position_manager.go` 4916 行 —— 全部降至 ≤3000 行。
- **驗證**：`go build ./...`、`go vet ./...` 與全倉 `go test -short ./...`（48 個包）全部通過。

---

## [3.105.0-rc45] - 2026-05-28

### Refactor
- **`storage/sql_storage.go` 拆分**：原文件 5571 行嚴重超過全局規則 §10 約定的 3000 行硬上限（超 186%），按業務領域拆分為 11 個新文件：
  - `storage/sql_funding.go`（229 行）：`SaveFundingRate`、`GetLatestFundingRate`、`GetFundingRateHistory`、`SaveFundingPayment`、`GetFundingPayments`、`GetFundingPaymentsSum`、`GetDailyFundingPayments` + `abs` helper。
  - `storage/sql_reconciliation.go`（183 行）：`SaveReconciliationHistory`、`QueryReconciliationHistory`、`GetLatestReconciliationHistory`、`GetReconciliationCount`。
  - `storage/sql_risk.go`（217 行）：`SaveBotRiskControlEvent`、`QueryBotRiskControlEvents`、`CountBotRiskControlEvents`、`SaveRiskCheck`、`QueryRiskCheckHistory`、`CleanupRiskCheckHistory`。
  - `storage/sql_fix.go`（316 行）：FIX 协议会话状态/订单映射的全套 Upsert/Get/List + `migrateFixTables` + `scanFixOrderLinkRow`/`toNullableTime`/`fromNullableTime` helper。
  - `storage/sql_bot_state.go`（276 行）：`migrateBotStatesTable`(SQLite) + 5 個 MySQL 关联迁移（SystemMetrics、BotRiskControlEvents、PairedTrades、PairedTradesBotID、BotStatesMySQL）+ `GetBotState`/`SetBotState`/`ListBotStates`。
  - `storage/sql_profit_withdraw.go`（347 行）：自动提取规则 + 提取記錄的全套 CRUD（List/Replace/Upsert/Delete + SaveWithdrawRecord/UpdateStatus/GetRecords）。
  - `storage/sql_price_prediction.go`（279 行）：價格歷史 + 預测驗证 + 准确率统计（按窗口/方向分組）。
  - `storage/sql_ai_basis_news.go`（373 行）：AI prompt 模板 + Basis 价差數據 + News 分析历史 + Inspection 报告。
  - `storage/sql_equity_kline.go`（224 行）：HourlyEquityRecord + DailySnapshot + K線文件保護。
  - `storage/sql_pnl.go`（221 行）：`GetPnLBySymbol`、`GetPnLByTimeRange`、`GetActualProfitBySymbol`、`GetTotalBuySellQty`（配對成交 PnL 查詢）。
  - `storage/sql_config_migration.go`（74 行）：`migrateConfigTables`（config_entries / config_history 表迁移）。
  - 拆分後 `storage/sql_storage.go` 行數降至 2953 行，符合 ≤3000 行硬上限。函數體與 SQL 語句保持不變，僅進行物理分文件；同 package 內 `SQLStorage` 方法接收器与所有 helper（`tradesTbl`、`pairedTradesTableMySQL`、`backfillTradesBotIDFromOrders`）自动可达，无需任何 export 改动。
- **驗證**：`go build ./...`、`go vet ./...` 與 `go test -short ./storage/` 全部通過。

### Notes
- `position/super_position_manager.go`（4916 行）仍超 3000 行上限，將在後續 rc 中拆分。

---

## [3.105.0-rc44] - 2026-05-28

### Refactor
- **`web/api.go` 拆分**：原文件 6570 行嚴重超過全局規則 §10 約定的 3000 行硬上限（超 218%），按業務主題拆分為 12 個新文件：
  - `web/api_ai_task_manager.go`（101 行）：`AITaskStatus`/`AITask`/`AITaskManager` 及其方法。
  - `web/api_logs.go`（264 行）：`LogStorageProvider`/`logStorageAdapter`/`LogRecordResponse` + `getLogs`、`cleanLogs`、`getLogStats`、`vacuumLogs`。
  - `web/api_reconciliation.go`（398 行）：對賬狀態、歷史與聚合 API + `ReconciliationStatus`/`ReconciliationHistoryInfo`/`ReconciliationAggregatedData`。
  - `web/api_pnl.go`（631 行）：盈虧 5 個 handler + `PnLSummaryResponse`/`PnLBySymbolResponse`/`ExchangePnLResponse`/`SymbolPnLInfo` + `maxPnLExchangeQueryRange`。
  - `web/api_funding.go`（177 行）：`FundingMonitorProvider` + 資金費率 current / history handler。
  - `web/api_datasource.go`（756 行）：`DataSourceProvider` + 內置 `builtinDataSourceProvider`（RSS、Polymarket Gamma、Fear & Greed 抓取）+ 反射 `dataSourceAdapter` + 字段反射 helper。
  - `web/api_market_intelligence.go`（146 行）：`getMarketIntelligence` 聚合 handler + `min` helper。
  - `web/api_ai_analysis.go`（464 行）：6 個 AI Provider 接口 + 對應 Set / Get / Trigger handler + `aiXXXAdapter` 適配器族。
  - `web/api_allocation.go`（159 行）：`getAllocationStatus`/`getAllocationStatusBySymbol`（通過反射讀取運行時 `allocationManager`）。
  - `web/api_ai_config_gen.go`（387 行）：`SymbolCapitalRequest`、`generateAIConfig`（Gemini 異步任務）、`TaskProvider`/`getAITasks`/`getAITaskStats`/`getAITaskStatus`、`applyAIConfig`。
  - `web/api_price_stability.go`（198 行）：`getPriceStability`（價格波動率/標準差/收益率波動率計算）。
  - `web/api_basis_monitor.go`（137 行）：`BasisMonitorProvider` + `getBasisCurrent`/`getBasisHistory`/`getBasisStatistics`。
  - 拆分後 `web/api.go` 行數降至 2913 行，符合 ≤3000 行硬上限。函數體與類型語意保持不變，僅進行物理分文件；同 package 內所有引用關係自動可達，無需任何 export / re-export 改動。
  - 路由註冊 (`web/server.go`)、調用點 (`main.go`、`main_adapters_*.go`) 全部不需要改動，handler / Set\* / Pick\* 等對外符號名稱完全保留。
- **驗證**：`go build ./...`、`go vet ./...` 與全倉 `go test -short ./...`（40 個包）全部通過。

### Notes
- `storage/sql_storage.go`（5571 行）、`position/super_position_manager.go`（4916 行）仍超 3000 行上限，將在後續 rc 中分別拆分。

---

## [3.105.0-rc43] - 2026-05-28

### Fixed
- **多家交易所 WebSocket 並發寫競態（高風險）**：`bitmex`、`bitrue`、`bitget`、`bybit`、`gate`、`huobi`、`kraken`、`kucoin`、`okx` 共 18 個 `WebSocketManager` / `KlineWebSocketManager` / `SpotKlineWebSocketManager` / `SpotOrderWebSocketManager` 結構體缺乏寫互斥：心跳 goroutine 與業務方法（登錄、訂閱、下單、回 pong）同時對同一個 `*websocket.Conn` 調用 `WriteMessage`/`WriteJSON`，違反 `gorilla/websocket` 文檔「不允許並發寫入」的約束，實盤高頻下可能導致幀交錯、連接被服務端踢開、最壞情況下觸發庫內部 panic。本次為每個受影響結構體新增 `writeMu sync.Mutex`（雙連接的 Bitget 分別新增 `privateWriteMu`/`publicWriteMu`），所有寫 `conn` 的路徑統一通過該互斥串行化。
- **`go vet ./...` 與 9 個受影響交易所單元測試全部通過**，未引入新的回歸。

### Refactor
- **`main.go` 拆分**：原文件 4114 行超過全局規則 §10 約定的 3000 行硬上限，按業務主題拆分為：
  - `main_adapters_web.go`：`capitalDataSourceAdapter`、`webAuthnLoggerAdapter`、`reconciliationStorageAdapter`、`allocationManagerProviderAdapter`、`planManagerProviderAdapter`、`polymarketSignalAdapter`、`reconciliationRestoreAdapter`、`tradeStorageAdapter`、`snapshotRuntimeAdapter` + helper `buildBinanceConfigForBacktest`。
  - `main_adapters_bot.go`：`convertStrategies`、`getStrategyDisplayName`、`botManagerProviderAdapter`、`botExtendedProviderAdapter`、`attachBotLastStartFailure`、`attachBotRiskFields`。
  - `main_adapters_position.go`：`loggerAdapter`、`positionExchangeAdapter`、`exchangeProviderAdapter`、`exchangeExecutorAdapter`。
  - `main_helpers.go`：`startFundingIncomeSync`、`registerWebSymbolProvidersForRuntime`、`runSymbolStatusUpdateLoop`、`unregisterWebSymbolProvidersForRuntime`、`closeAllPositions`、`closeAllPositionsWithResult`。
  - 拆分後 `main.go` 行數降至 2753 行，符合 ≤3000 行硬上限。函數體與類型語意保持不變。

### Notes
- `storage/sql_storage.go`（5571 行）、`position/super_position_manager.go`（4916 行）仍超 3000 行上限，將在後續 rc 中分別拆分。

---

## [3.105.0-rc42] - 2026-05-23

### Fixed
- **整站配置迁移包**：新增 `GET /api/export/config-migration` 导出完整配置迁移 JSON，包含当前运行时配置、YAML 视图、主库 `app_config` 原始 JSON 与全部 `bot_configs` 文档，便于旧站完整搬迁到新站。
- **迁移导入闭环**：新增 `POST /api/config/import-migration`，导入时优先使用迁移包中的数据库 `app_config` 写入新站主库，并同步运行时配置；同时逐条写入 `bot_configs`，若本地 Bot 文件配置管理器存在也同步落盘。
- **迁移文档**：新增 `docs/CONFIG_MIGRATION.md`，记录导出、导入、导入后检查、回滚与敏感信息处理注意事项。
- **迁移安全提示**：迁移包用于搬站，包含未脱敏配置与密钥，必须按密钥文件管理，不应提交到版本库或公开分享。

---

## [3.105.0-rc41] - 2026-05-23

### Fixed
- **策略生命周期防护**：网格策略停止或未完成 manager 初始化时会忽略价格/订单回调，避免停止后的行情继续触发调单，或异常配置下出现空指针 panic；马丁格尔与趋势跟踪策略的 `Start(ctx)` 会接入新的运行 context，停止时取消当前 context，提升停止/重启一致性。
- **配置写入可靠性**：磁盘 YAML 配置与 Bot 配置改为同目录临时文件写入、同步、再原子替换，并使用 `0600` 权限降低配置中密钥泄露风险。
- **回归测试**：补充网格策略停止态/空 manager 回调测试、马丁/趋势生命周期测试，以及配置原子写入权限与临时文件清理测试。

---

## [3.105.0-rc40] - 2026-05-23

### Fixed
- **API 版本可观测性**：后端统一规范化版本号输出，空白版本会回退为 `unknown`；所有 `/api` 响应在保留 `X-App-Version` 的同时增加 `X-Server-Version` 响应头，便于代理、前端和排障脚本识别服务端版本。
- **回归测试**：补充 `/api/version` 与版本响应头测试，覆盖空白版本兜底和响应头去空白行为。

---

## [3.105.0-rc39] - 2026-05-20

### Fixed
- **Agent 参数工具容错**：`set_parameter`、`validate_parameters`、`suggest_parameters` 对必填参数和对象参数做显式校验，避免 LLM/前端传入缺失或错误类型参数时触发 panic。
- **参数建议稳定性**：参数优化器在未注入 market data 依赖时会使用默认市场数据服务，并对空市场数据结果安全返回，降低 Agent 工具链运行期空指针风险。
- **回归测试**：补充 Agent 参数工具异常输入测试，覆盖缺失参数、错误参数对象和默认优化器依赖路径。

---

## [3.105.0-rc38] - 2026-05-20

### Fixed
- **PostgreSQL/Supabase 配置存储**：新增基于 GORM 的配置中心实现，`database.type: postgres/postgresql` 可使用 Postgres/Supabase DSN 初始化 `config_entries` 与 `config_history`，避免原配置中心只识别 SQLite/MySQL。
- **远端 SQL 默认值**：`storage.type` 未填但主库配置为 MySQL/PostgreSQL 时会跟随主库类型；PostgreSQL/Supabase 与 MySQL 一样允许 `storage.path` 留空并使用 `database.dsn`，避免被错误补成 SQLite 文件路径。
- **启动引导**：未指定 YAML 时可通过 `QUANTMESH_DATABASE_DSN=postgresql://...` 读取 PostgreSQL/Supabase `app_config` 快照，迁移模式也不会把远端 SQL 的空 `storage.path` 覆盖成本地 SQLite。
- **前端与状态可观测性**：数据存储设置增加 PostgreSQL/Supabase 选项与 DSN 提示，服务状态接口按 Postgres DSN 判定配置完整性。
- **部署文档**：HA 与通用配置示例补齐 `storage.type: postgres` / 远端 SQL 留空 `path` 的写法，减少 Supabase/PostgreSQL 部署时的配置误导。

---

## [3.105.0-rc37] - 2026-05-19

### Fixed
- **密码找回闭环**：新增一次性恢复码机制，已登录用户可生成恢复码；忘记密码时可用恢复码重置密码，恢复码只明文展示一次，落库仅保存哈希。
- **认证风险收敛**：恢复码使用后会自动失效，并在密码恢复成功后清理该用户旧会话，降低遗失密码后的会话残留风险。
- **前端易用性**：登录页增加忘记密码入口，个人资料页增加恢复码生成与保存提示，相关文案走 i18n。

---

## [3.105.0-rc36] - 2026-05-19

### Fixed
- **WebAuthn 免密登录闭环**：指纹/Passkey 登录完成接口不再要求额外输入密码，前端移除二次密码弹窗，避免“看起来是指纹登录、实际还要密码”的误导。
- **凭证持久化可靠性**：WebAuthn 新凭证改为保存完整 credential 记录，并兼容读取旧版仅保存公钥的记录，避免重启或长期使用后公钥解析失败导致免密登录不可用。
- **登录会话与响应兼容**：WebAuthn 临时 challenge 会话改用加密随机 key，登录响应统一支持 base64url 与旧数组格式，降低并发登录、浏览器差异和重放窗口带来的认证风险。

---

## [3.105.0-rc35] - 2026-05-19

### Fixed
- **市场情报链路落地**：Polymarket Gamma 客户端解析真实 `outcomePrices` / `yes_probability`，并把概率透出给市场情报 API 与 AI 提示词，避免模型只靠题目和成交量猜概率。
- **AI 输出与凭据防护**：Polymarket 信号分析增加并发保护、防御性缓存拷贝和 signal/strength/confidence/probability 边界归一化；异步 Gemini 任务入库前脱敏 API key，真实 key 仅通过运行期内存引用取回。
- **NewsAPI 与长期任务稳定性**：NewsAPI 查询统一限长、去重、压缩空白并修复旧监控路径的非法 `language=zh,en`；宏观事件拉取器补齐空 context、无效间隔、Stop 后重启和 Gamma 响应体限流保护。

---

## [3.105.0-rc34] - 2026-05-19

### Fixed
- **多交易所订单链路安全性**：修复 BitMEX、Phemex 字符串型订单 ID 被错误转成 rune 的撤单/查单问题，修复 AscendEX、Poloniex 撤单/查单误传交易对而非订单 ID 的问题；Deribit、MEXC、BingX、WOO X、Crypto.com、BTCC、CoinEx、Bitrue、XT.COM 等批量撤单/全撤不再吞掉单笔失败，避免上层误判为全部成功。
- **Polymarket 情报质量**：Gamma 客户端解析并透出 `outcomePrices` / `yes_probability`，AI Polymarket 信号提示词改为使用真实 Yes 概率，避免模型只靠题目和成交量猜概率。
- **AI 情报输出防护**：Polymarket 信号分析增加并发保护、防御性缓存拷贝，以及 signal/strength/confidence/probability 的边界归一化，降低异常 LLM 输出污染市场判断的风险。
- **NewsAPI 长期运行稳定性**：NewsAPI 查询统一去重、压缩空白、限制关键词数和查询长度，修复旧监控路径使用 `language=zh,en` 导致请求失败的问题，并限制错误/响应体读取大小。
- **Gemini 调用成本与质量**：异步 Gemini 任务不再把完整 prompt 同时作为 `system_instruction` 重复提交，改用简短系统指令，减少无效 token 消耗并降低提示词自我干扰。
- **Gemini 密钥落库防护**：异步 AI 任务请求入库前会脱敏 `gemini_api_key`，运行期通过内存引用取回真实 key，降低任务表或本地数据库泄露后的凭据风险。
- **宏观事件拉取器生命周期**：Polymarket 宏观事件定时拉取支持空 context 兜底、无效间隔兜底、Stop 后重建停止通道，并限制 Gamma 响应体大小，降低长期 goroutine 静默失效或 panic 风险。

---

## [3.105.0-rc33] - 2026-05-19

### Fixed
- **信号策略自动下单**：趋势跟踪、均值回归、动量策略从 signal-only 补齐为自动交易模式，信号触发后通过策略执行器下单，并在成交回报后确认/清理本地仓位，避免未成交订单污染策略状态。
- **买卖方向与平仓保护**：三类策略统一按多头逻辑执行，开仓使用 `BUY`，平仓使用 `SELL`；合约市场平仓会带 `ReduceOnly`，降低误把平仓变成反向开仓的风险。
- **策略订单可观测性**：三类策略会记录待成交订单、pending action、单笔金额和真实统计，前端/API 可看到自动交易状态与当前挂起动作。

---

## [3.105.0-rc32] - 2026-05-19

### Fixed
- **策略运行态不再误报**：策略状态接口优先读取策略真实运行态，网格、DCA、马丁、组合以及信号型策略会在 Start/Stop 后同步运行状态，避免 UI/API 把“已启用但未运行”的策略误显示为运行中。
- **策略管理器锁安全**：策略广播与启动路径不再在持读锁时再次读取策略启用状态，降低长期运行中状态变更与行情回调交错造成锁等待卡住的风险。
- **信号型策略长期运行安全**：当时尚未自动执行的趋势跟踪、均值回归、动量策略明确标记为 signal-only，不再暗示会自动下单；均值回归和趋势策略的可视化/信号路径拆除嵌套锁，避免行情触发特定分支后策略卡死。

---

## [3.105.0-rc31] - 2026-05-19

### Fixed
- **多交易所公開 K 線入口**：`NewExchangeForPublicKlines` 不再只支持 Binance，已覆盖工厂声明的 Bitget、Bybit、Gate、OKX、Huobi、KuCoin、Kraken、Bitfinex、MEXC、BingX、Deribit、BitMEX、Phemex、WOO X、CoinEx、Bitrue、XT.COM、BTCC、AscendEX、Poloniex、Crypto.com、WhiteBIT、Bitkub、Coins.ph 等接入，未启动 Bot 时也能优先尝试对应交易所的公开行情/K 线适配器。
- **交易所 live 检查**：新增默认跳过的 `TestLivePublicExchangeMarketData`，设置 `QUANTMESH_LIVE_EXCHANGE_TESTS=1` 后可逐个调用已接入交易所公开行情接口，便于持续排查实际 API 可用性。

---

## [3.105.0-rc30] - 2026-05-19

### Fixed
- **风控 API 参数硬校验**：Bot 风控更新会拒绝负仓位、负挂单数、负距离以及超过 100% 的止损/止盈/追踪比例，避免异常前端输入或脚本调用直接污染运行时风控。
- **网格风控 Patch 语义**：`grid_risk_control` 部分更新不再把未传字段清零，避免只切换开关时误清空止损、止盈、追踪止盈和层数限制。
- **动态止损 API 不再假成功**：手动调整动态止损接口在未实现前返回 `501`，并校验 Bot ID 与止损比例范围，避免前端误以为止损已经更新。
- **前端错误文案与日志**：认证与初始化服务移除调试日志，错误兜底文案改走 i18n，提升 API 对接失败时的可读性。

---

## [3.105.0-rc29] - 2026-05-19

### Fixed
- **资金分配硬防护**：固定资金池总额超过账户资金时按比例缩放，权重策略不再获得负资金；负权重、负固定池、负预留和负释放统一归零或无操作，避免异常配置导致可用资金被反向放大。
- **止损平仓执行性**：DCA 与马丁策略的止损平仓单不再强制 `PostOnly`，继续保持 `ReduceOnly`，降低止损单因 maker-only 限制被拒或长期不成交的风险。

---

## [3.105.0-rc28] - 2026-05-19

### Fixed
- **组合策略定时器兜底**：自适应权重再平衡间隔为 0 或负数时使用 1 小时默认值，避免配置覆盖默认值后触发 `time.NewTicker` panic。

---

## [3.105.0-rc27] - 2026-05-19

### Fixed
- **定时风控兜底**：订单清理与深度监控在间隔配置为 0 或负数时会使用安全默认值，避免上游配置漏填导致 `time.NewTicker` panic；空 context 会兜底为后台 context。

---

## [3.105.0-rc26] - 2026-05-19

### Fixed
- **长期任务生命周期**：订单同步、资金费率监控、复合风控和开仓控制器支持更安全的停止/重启；context 取消后会回落运行状态，Stop 后重建停止通道，避免定时 goroutine 静默退出或因重复停止/重启导致任务失效。

---

## [3.105.0-rc25] - 2026-05-19

### Fixed
- **订单轮询生命周期自愈**：轮询启动时允许空 context 安全兜底；后台轮询因 context 取消退出后会自动标记为停止，避免服务已退出但 `isRunning` 仍为 true 导致无法重启。

---

## [3.105.0-rc24] - 2026-05-19

### Fixed
- **订单轮询回账可靠性**：订单状态轮询现在能正确读取 `int64` 订单 ID 和指针槽位，避免本地活跃订单无法被轮询；轮询服务支持停止后安全重启，并对 0 或负数轮询间隔使用默认值，降低外部成交/撤单漏回账风险。

---

## [3.105.0-rc23] - 2026-05-19

### Fixed
- **动态止损配置兜底**：波动率检查与盈利追踪启用但间隔配置为 0 或负数时，会使用安全默认间隔，不再因 `time.NewTicker(0)` 导致进程 panic；Bot 提供者为空时会跳过检查，避免风控模块因依赖缺失崩溃。

---

## [3.105.0-rc22] - 2026-05-19

### Fixed
- **动态止损生命周期**：`Stop()` 后再次 `Start()` 会创建新的停止通道，避免复用已关闭通道导致检查器立即退出；活跃止损槽位查询改为返回防御性拷贝，避免外部调用方篡改内部止损状态。

---

## [3.105.0-rc21] - 2026-05-19

### Fixed
- **全局熔断状态机**：熔断已触发时会忽略重复触发，避免后台检查或人工操作反复执行撤单/平仓；恢复逻辑不再持有状态锁调用外部 Bot，并尊重 `manual_required`，避免手动恢复场景被自动恢复绕过。

---

## [3.105.0-rc20] - 2026-05-19

### Fixed
- **紧急减仓兜底**：紧急中心的 `reduce_position` 不再返回“待实现”但标记成功；当前缺少按比例减仓接口时，会保守执行全平保护并在结果中明确说明，避免大额亏损场景误以为风险已经降下来。

---

## [3.105.0-rc19] - 2026-05-19

### Fixed
- **DCA / 马丁平仓状态机**：平仓单发出后不再立即清空内部仓位，而是进入 closing 状态；只有收到平仓成交回报后才清理层级/持仓状态，平仓取消则保留原仓位并允许下一轮重新平仓，避免限价平仓未成交时策略误判空仓并再次开仓。

---

## [3.105.0-rc18] - 2026-05-19

### Fixed
- **DCA 暂停恢复**：限时瀑布保护暂停到期后会自动恢复，不再因 `isPaused` 提前返回而永久停止加仓/开仓；无到期时间的手动或精度保护暂停仍保持暂停。
- **DCA / 马丁下单跳过保护**：当执行器因分布式锁等原因返回空订单并跳过下单时，策略不再解引用空订单，也不会把未成交请求写入仓位层级状态，避免多实例长期运行时 panic 或状态漂移。

---

## [3.105.0-rc17] - 2026-05-19

### Fixed
- **多策略卖开空资金审核**：`MultiStrategyExecutor` 不再把所有 **SELL** 都视为减仓；在 **SHORT / BOTH** 或策略名包含 short 的场景下，卖单会按开仓委托预估并预留策略资金，避免空头策略、双向网格长期运行时绕过资金池限制。
- **对冲策略归零**：`HedgeCoordinator` 与现货/合约对冲策略现在会发送并执行目标仓位为 **0** 的对冲信号，避免主策略低于触发层数或完全平仓后，对冲腿残留旧仓位。

---

## [3.105.0-rc16] - 2026-05-19

### Fixed
- **BOTH 雙向網格智能掛單**：`SmartOrderManager` 現在會把 **賣開空 SELL** 也識別為開倉委託，並按空側距離規則撤銷過遠/方向異常的掛單，避免雙向網格長期運行時只管理買開多、忽略空側開倉單。

---

## [3.105.0-rc15] - 2026-05-19

### Fixed
- **交易方向一致性**：`SymbolConfig.GetDirection()` 與舊版單交易對配置遷移現在保留 **`BOTH`**，避免雙向網格被狀態接口或配置轉換誤顯示/誤歸一為 **`LONG`**。
- **BOTH 雙向網格開倉配額**：同一輪同時生成買開多與賣開空時，新增總量保護，避免突破 `order_cleanup_threshold`；補充多腿/空腿平倉方向測試，確認多腿平倉為 **ReduceOnly SELL**、空腿平倉為 **ReduceOnly BUY**。

---

## [3.105.0-rc14] - 2026-05-19

### Fixed
- **Web 公開行情 API 穩定性**：`/api/market/ticker`、`/api/config/param-advisor` 與 `/api/optimizer/price` 的外部行情請求改用共享 HTTP client，增加 **8 秒超時**、請求上下文取消、HTTP 狀態碼校驗、響應體大小限制與統一 JSON 解析，避免交易所公共 API 卡住時拖慢 Web 入口。

---

## [3.105.0-rc13] - 2026-05-03

### Fixed
- **Bitget V2 收尾**：資金費率改為 **`GET /api/v2/mix/market/current-fund-rate`**（路徑與官方遷移表一致）；`productType` 使用適配器實際 **`usdt-futures` / `coin-futures` 等**，不再硬編碼。
- **Bitget 實時费率拉取**：**`GET /api/v2/common/trade-rate`** 改為官方 **Base64 HMAC** 簽名；**`businessType=mix`**（合約）；按 **`code=00000`** 解析 **`data`**。
- **`live_server/bitget`**：合約 **`productType` 查詢參數** 統一為小寫 **`usdt-futures`**（與主程序適配器一致）。
- **CHANGELOG**：舊條目內 Bitget 劃轉路徑更新為 V2。

---

## [3.105.0-rc12] - 2026-05-03

### Fixed
- **Bitget**：V1 REST 已下線（錯誤碼 **30032**）。合約訂單簿改為 **GET `/api/v2/mix/market/merge-depth`**；內部劃轉改為 **POST `/api/v2/spot/wallet/transfer`**，帳戶類型 **mix_usdt/mix_usdc** 改為官方 V2 的 **usdt_futures/usdc_futures**。

---

## [3.105.0-rc11] - 2026-04-21

### Fixed
- **配置**：`storage.type: mysql` 且 **`path` 留空**（依 `database.dsn`）時，預設 **`storage.enabled: true`**，避免誤以為未啟用存儲。
- **文檔**：`docs/config/examples/config-mysql8-example.yaml` 中 **`storage.type` 誤寫為 `database`**，已改為 **`mysql`** 並註明與 `database.dsn` 的關係。

---

## [3.105.0-rc10] - 2026-04-21

### Fixed
- **日志庫 SQLite**：連接 DSN 增加 **`_busy_timeout=15000`**；**`batchInsert`** 對 `database is locked` / busy 類錯誤做短重試，減輕高併發下「批量写入日志失败: database is locked」。

---

## [3.105.0-rc9] - 2026-04-21

### Fixed
- **`VolatilityAlertService.Stop`**：改為指針接收者並調用 **`cancel`**，避免按值傳遞複製 **`sync.RWMutex`**（`go vet` 報錯）。
- **`GetStatistics`**：在已持有讀鎖時不再調用 **`GetUnacknowledgedAlerts`**（會再次 **`RLock`**），消除同 goroutine 死鎖風險。
- **`DynamicAdjuster.Stop`**：停止時調用波動預警服務的 **`Stop`**，釋放上下文。

---

## [3.105.0-rc8] - 2026-04-21

### Fixed
- **收益統計日曆**：後端未返回某日記錄時（當日無成交等）改為顯示 **+0.00** 與 **0.0%** 等零值，不再整月顯示「無數據」；當月日期格均可點擊進入單日詳情。

---

## [3.105.0-rc7] - 2026-04-17

### Changed
- **訂單管理**：歷史訂單預設時間範圍由最近 **24 小時** 改為 **72 小時**；**`GET /api/orders/history`** 在未帶時間參數時預設同為最近 **72 小時**。

---

## [3.105.0-rc6] - 2026-04-15

### Fixed
- **體系外持久化**：**`storage.SaveAppConfigSnapshot`** 在寫入 **`app_config`** 後同步 **`cfg.Bots` → `bot_configs`**；**`SaveAppConfigSnapshotWithBotSource`** 可單獨指定 **`bot_config_history.source`**（與 **`app_config_history`** 的 `file_config_update` 區分審計）。**`main.go` 首次快照**、**`--migrate-app-config`**（原本已在一事務內寫入 YAML 目錄 Bot，行為不變）與 Web **`UpdateConfigWithBotHistorySource`** 路徑一致。
- **Web**：移除重複的 **`sync*`** 輔助函數，改由 **`persistAppConfigToDB`** 統一觸發存儲層同步。

### Added
- **`storage` 單元測試**：`TestSaveAppConfigSnapshotSyncsBotConfigs`。

---

## [3.105.0-rc5] - 2026-04-15

### Fixed
- **主庫 `app_config` 與 `bot_configs` 一致性**：除 **`PUT /api/bots/:id/strategy`** 外，補齊僅寫入主快照而未同步 Bot 文檔表的路徑——**創建/刪除 Bot、對沖組、批量 funding_carry、整體配置 JSON/YAML、AI 應用配置、新人風控一鍵加固、運行中風控持久化、開倉管理持久化** 等；刪除 Bot/組時 **`removeBotConfigSnapshotBestEffort`** 清理 `bot_configs` 行。

---

## [3.105.0-rc4] - 2026-04-15

### Fixed
- **`PUT /api/bots/:id/strategy`**：先前僅 **`fileConfigManager.UpdateConfig`** 寫入 **`app_config`**，未同步 **`bot_configs`**，導致主庫快照與 Bot 文檔表不一致（例如方向改為 LONG 後，啟動仍讀舊 **`bot_configs`**）。保存主快照後即 **`syncBotConfigSnapshotFromMainBot`** 寫入 **`bot_configs`**。
- **`ConvertFromBotConfig` / `ConvertToBotConfig`**：補齊 **`Grid.AutoRebuild`** 往返，避免同步時丟失自動重建配置。

---

## [3.105.0-rc3] - 2026-04-15

### Fixed
- **Web i18n（zh-TW）**：補齊 **`botCreate.direction` / `directionHint`**、**`backtest` 網格方向說明**（與 zh-CN / en-US 語義一致，繁體文案）。

---

## [3.105.0-rc2] - 2026-04-15

### Fixed
- **`POST /api/bots/create`**：`1b` 對主配置快照中**任意**同腿 Bot 一律 `BotsConflict` 拒絕，導致「僅有已停止 Bot」時仍 **409**；**2** 僅在 `cfg.Bots` 內找到運行中 ID 才擋，運行中 Bot **未寫回快照**時漏擋。改為：**1b** 在運行時可確認該 Bot **未在跑**（或已停用）時不阻擋；**2** 用 **`ListBots` + `GetBot`/最小腿信息** 做 `BotsConflict`。
- **Web i18n（en-US）**：`botCreate.directionHint` 與中文語義對齊（單向淨持倉 BOTH、現貨降級說明）。

---

## [3.105.0-rc1] - 2026-04-15

### Added
- **單向淨持倉雙向網格（`direction: BOTH`）**：合約網格下方買開多、上方賣開空，槽位 **`PositionLeg`** 區分多/空腿；平倉仍 **`reduce_only`**。新增可選 **`short_open_window_size`**（未設時繼承 `sell_window_size` / `buy_window_size`）。現貨選 BOTH 時啟動時自動降級為 LONG。`SuperPositionManager` 新增 **`adjustOrdersBoth`**、PnL/全平/撤開倉單等路徑已適配。

---

## [3.104.0-rc8] - 2026-04-15

### Fixed
- **`PUT /api/v2/bots/:id/risk-control`**：先前僅在 Bot **運行中**（內存實例存在）時可更新，已停止時一律 **404**，與 **GET**（可從主庫/快照讀）不一致。改為 Bot 未運行時與 **`resolveBotConfigFileFromUnifiedOrMain`** 一致載入配置、寫入 **`bot_configs`**（若可用）並同步 **`app_config` 快照**，並補單元測試。

---

## [3.104.0-rc7] - 2026-04-15

### Fixed
- **Web 保存主配置**：`FileConfigManager.UpdateConfig` 原在持有全局配置寫鎖時同步調用 `notifyNewsMonitorRuntimeSync` → `NewsMonitor.ApplyRuntimeConfig` → `stopInternalLocked` 會 **`<-analysisLoopDone` 阻塞數秒～十餘秒**，導致 `PUT /api/bots/:id/strategy` 等寫庫 API 整體變慢（journal 出現 `[GIN_SLOW]` 10～17s）。改為 **先釋放鎖再同步新聞監控**，避免拖住所有依賴配置鎖的請求。

---

## [3.104.0-rc6] - 2026-04-15

### Fixed
- **期權對沖 API**（`GET/POST /api/v2/bots/:id/option-hedge/*`）：先前僅用 `LoadBotConfig` 讀本地 `bots/<id>/config.yaml`，主庫 **`bot_configs`** 已有快照、但無磁盤文件時會載入失敗並回 **404**。改為與 **`loadBotConfigUnified`** 一致（主庫 → 本地 YAML → **`GetLatestConfig` 中對應 Bot**），並補單元測試。

---

## [3.104.0-rc5] - 2026-04-15

### Fixed
- **GET /api/exchanges**：先前僅讀啟動時的 `globalConfig`，Web 保存 `app_config` 後 `FileConfigManager` 已更新但 `globalConfig` 未同步，導致新建 Bot 下拉里看不到剛配置的交易所（如 Bitget）。改為優先使用 `GetConfig()`（與 `/api/config/json` 一致）。

---

## [3.104.0-rc4] - 2026-04-15

### Fixed
- **MEXC / AscendEX WebSocket**：外層重連時每次 `go heartbeat()` 未隨連線結束，導致多個 ping 协程泄漏；改為每條連線 **`hbStop` + `heartbeat(hbStop)`**，`readMessages` 返回後 `close(hbStop)` 並關閉連線；**`connect`** 增加 **`ctx.Done()`** 退出。
- **Coins.ph 價格 WebSocket**：讀取失敗即退出、無自動重連；改為 **`runPriceLoop`**（退避重連、每連線獨立 keep-alive）、**`StartPriceStream`** 重複調用時 **`priceCancel`** 取消上一路。
- **Bitfinex WebSocket**：重連前未釋放舊連線；讀錯後 **`w.conn` 仍非 nil** 時 **`StartPriceStream`** 僅訂閱導致無法恢復。新增 **`closeConn()`**，**`handleMessages`** 讀取前取鎖內連線副本、錯誤時先 **`closeConn()`** 再 **`reconnect`**；**`authenticate` / `subscribeTicker`** 經鎖取 `conn` 寫入。
- **Kraken Futures WebSocket**：同上 **`closeConn()`** 與讀取路徑；**`ping`** 改為 **`startPingLoop` + `pingWorker`**（`pingCancel` 與連線綁定），避免重連疊加多個 ping 协程。

---

## [3.104.0-rc3] - 2026-04-15

### Fixed
- **Bybit 公共行情 WebSocket**：與已修復之 OKX 類似，舊實作在單次 `readPriceMessages` 断線後不重連，導致 `lastPrice` 可長期卡死；重複啟動價格流時未取消上一路。改為 **`runPublicPriceLoop`**（可取消、断線重連、讀取超時），**`handlePriceMessage`** 校驗 **`topic`** 為 `tickers.{symbol}`；**`Stop`** 時一併取消公共行情协程。補 **`TestHandlePriceMessageFiltersTopic`**。

---

## [3.104.0-rc2] - 2026-04-15

### Fixed
- **OKX 公共行情 WebSocket**：`tickers` 断線後自動重連（含讀取超時），避免 `last` 長期卡死在舊價；重複 `StartPriceStream` 時取消上一路协程，避免多連接競寫 `lastPrice`；解析推送時按 **`instId`** 過濾，避免多標的批次推送時誤用 `data[0]`。補 **`TestHandlePriceMessageFiltersByInstId`**。
- **Gate.io 現貨訂單 WebSocket**：與 K 線流一致每 **15s** 發送 **`spot.ping`**，降低長連線被服務端斷開（如 **1006 abnormal closure**）後頻繁重連的情況。

---

## [3.104.0-rc1] - 2026-04-13

### Added
- **OKX 現貨網格庫存策略 `spot_inventory_policy`**：預設 **`conservative`**（啟動／對賬不自動將交易所基礎幣收編為網格庫存）；可選 **`adopt_all`**（重啟後一次性接管基礎幣餘額至賣單槽位）。現貨買單按 **quote 可用餘額** 裁剪；統一將 OKX **`51008`** 歸入餘額不足語義。Web 創建／Bot 詳情策略面板可編輯，**中／英** 文案；補 **`safety` 對賬** 與既有單元測試。

---

## [3.103.0-rc5] - 2026-04-13

### Changed
- **持倉安全檢查失敗提示**：餘額不足時除原有說明外，附 **當前可用餘額**、**滿足 N 倉估算所需可用餘額**（依每倉金額與杠杆）、以及 **合約名義約** 便於對照；補充單元測試。

---

## [3.103.0-rc4] - 2026-04-13

### Fixed
- **Bot 啟動仍用舊交易參數**：`StartBot` 在刷新主庫 `app_config` 後仍沿用調用入口傳入的舊 `botCfg`，導致持倉安全檢查等使用過期的 `order_quantity` 等。啟動前改為 **`resolveLatestStartConfig`**：對齊 `bm.cfg.Bots` 最新快照，並在存在 `bot_configs` 時以 Bot 專屬快照覆蓋；補充單元測試。

---

## [3.103.0-rc3] - 2026-04-13

### Fixed
- **開倉管理誤顯「Bot 未運行」**：運行中 Bot 使用 **UUID 主鍵** 時，`/api/opening-control/*` 仍用 `exchange:symbol:market_type` 推導舊式鍵查找運行時，導致與 Bot 詳情「運行中」不一致。現支援查詢參數 **`bot_id`**（前端在 Bot 工作區自動帶上 URL 中的 Bot ID），並在持久化時優先按 **`bot_id`** 寫回 `cfg.Bots`；補充 **`SymbolManagerProvider.GetByBotID`** 與單元測試 **`TestOpeningControlRuntimeMatchesQuery`**。

---

## [3.103.0-rc2] - 2026-04-13

### Removed
- **PostHog / 第三方後端遙測**：移除 `posthog-js` 與前端初始化；`utils/telemetry.go` 導出函數改為空實現；安裝腳本不再向分析端點發送請求；刪除 PostHog 相關腳本與冗餘 TELEMETRY_* 文檔，保留簡要說明於 `docs/TELEMETRY_GUIDE.md`。

---

## [3.103.0-rc1] - 2026-04-13

### Added
- **Bot 詳情「概覽」交易所帳戶餘額**：新增 **`GET /api/bots/:id/account-balances`**，依 Bot 的交易所／交易對／市場類型查詢：現貨返回標的 **基礎幣／計價幣可用餘額**，合約返回 **錢包／可用／保證金**（計價）；**資金費期現套利** 分現貨腿與合約腿；**雙永续跨所** 分腿展示。前端概覽頂部區塊約 **20 秒** 輪詢，並補 **中／英** 文案。

---

## [3.102.0-rc14] - 2026-04-13

### Fixed
- **Bot 詳情「實時日誌」不刷新**：`BotDetail` 新增 5 秒輪詢（靜默刷新），避免頁面停留在首次拉取結果造成長時間顯示 0 條。

---

## [3.102.0-rc13] - 2026-04-13

### Changed
- **下單失敗日誌**：`[Gate Spot]` 批量下單警告與 `ExchangeOrderExecutor` 批量下單 **ERROR** 一併輸出 **`qty`（基礎幣數量）**，後者另附 **`名义≈USDT`**（`price×qty`，便於對照配置的每單 USDT 金額）。

---

## [3.102.0-rc12] - 2026-04-13

### Fixed
- **Gate 現貨交易對列表為空**：`/api/v4/spot/currency_pairs` 回傳 **`quote` 為大寫 `USDT`**、可交易狀態在 **`trade_status`**（如 `tradable`），舊邏輯誤用 **`usdt` + `tradeable` 布爾**，導致篩選結果永遠為空；已改為 **`EqualFold` + `trade_status`** 解析。

---

## [3.102.0-rc11] - 2026-04-13

### Added
- **Gemini 用量持久化**：新增主庫表 **`gemini_usage`**，每次 `geminiusage.Record` 異步寫入；**`GET /api/ai/gemini/usage`** 支援 **`limit` / `offset` / `start_time` / `end_time`**（RFC3339），優先讀庫並返回 **`total` / `source`**。
- **Gemini 用量主頁**：前端路由 **`/gemini-usage`**（側欄「全局 · AI」），頂欄改為鏈接至該頁；原下拉浮層組件已移除。

---

## [3.102.0-rc10] - 2026-04-13

### Fixed
- **新聞監控配置保存後仍按舊任務運行**：`FileConfigManager.UpdateConfig` 成功寫入主庫後觸發 **`NewsMonitor.ApplyRuntimeConfig`**，替換運行時 `*Config` 指針並重啟/停止定時收集與分析；同步重啟 **價格歷史記錄器**、**預測驗證器**，並在重新啟用時向各 **`RiskMonitor`** 重新注入 **`SetNewsMonitor`**。
- **差異預覽**：`news_monitor` 節任意字段變更標記 **`requires_restart`**（與運行時同步並行，便於 UI 提示兜底）。

---

## [3.102.0-rc9] - 2026-04-12

### Fixed
- **Bot 對賬頁「預計盈利」異常偏大**：後端已支援 `bot_id` 僅統計該 Bot 配對成交；前端 **`Reconciliation`** 在 **`/api/reconciliation/status` / `history` / `aggregated`** 請求中帶上 **`bot_id`**（並納入 `useEffect` 依賴），換 Bot 時會重新拉數。

---

## [3.102.0-rc8] - 2026-04-12

### Changed
- **Bot 詳情實時日誌**：`fetchLogs` 僅依賴 **`bot_id`**（及級別/條數），移除對 `symbol` 的前置判斷與無關 `useCallback` 依賴，與「只按 `bot_id` 精準篩選」一致。

---

## [3.102.0-rc7] - 2026-04-12

### Fixed
- **Bot 詳情「實時日誌」長期 0 條**：`/api/logs` 對 `exchange` / `market_type` / `keyword` 皆為 **message 子串 AND**；OKX 日誌常為 **BTC-USDT**（不含 **BTCUSDT**）、正文未必含英文 **spot**，與 **bot_id** 聯用時被篩成空。詳情頁改為 **僅傳 `bot_id`（+ 可選級別）**；並更新中/英/繁說明文案。

---

## [3.102.0-rc6] - 2026-04-12

### Fixed
- **OKX 現貨/合約訂單 WebSocket**：`state` 為 **`canceled` / `filled` / `partially_filled` / `live`**（小寫+下劃線），與 SPM 內 **`CANCELED` / `FILLED` 等**不一致，導致 **`OnOrderUpdate` 無法進入對應分支**；撤單後槽位長期 **`CANCEL_REQUESTED` + `LOCKED`**，風控解除後也不會重新掛單。新增 **`normalizeOrderStatus`** 在處理前歸一化。

---

## [3.102.0-rc5] - 2026-04-12

### Changed
- **Bot 日誌方向修正**：以 **寫入時帶 `bot_id`** 為準——**`ExchangeOrderExecutor`** 構造參數注入 **`botID`**，內部訂單/撤單相關日誌統一 **`logger.WithBotID` + `*Ctx`**，使 SQLite **`logs.bot_id`** 有值；**Bot 詳情「實時日誌」** 恢復請求 **`bot_id` 精確篩選**（不再靠去掉 `bot_id` 查詢湊合）。
- **Cursor 規則**：新增 **`.cursor/rules/logging-bot-id.mdc`**，約束「禁止用查詢去掉 `bot_id` 替代寫入」。

---

## [3.102.0-rc4] - 2026-04-12

### Fixed
- **Bot 詳情「實時日誌」為空**：曾暫時去掉前端 **`bot_id` 精確匹配**（見 rc5 已改為寫入側注入並恢復查詢）。訂單執行器失敗日誌補上 **交易對符號**，便於命中 `keyword`。

---

## [3.102.0-rc3] - 2026-04-12

### Fixed
- **OKX clOrdId**：API v5 要求 **僅字母數字**、長度 ≤32；原 `GenerateOrderID` 含下劃線（含緊湊格式 `c…_B_…`）觸發 **51000 Parameter clOrdId error**。對 **`exchangeName == okx`** 改用 **`GenerateOrderIDWithSourceOKX`**（無下劃線；止損為末尾 **`SL`**），並擴展 **`ParseOrderID` / `ParseOrderSource`** 解析該格式。
- **OKX K線 WebSocket**：忽略非 JSON 帧（如純文本 **ping/pong**），避免 `invalid character 'p' looking for beginning of value` 告警。

---

## [3.102.0-rc2] - 2026-04-12

### Fixed
- **OKX 現貨下單**：依 `instruments` 的 **tickSz / lotSz / minSz** 對 **px、sz** 做對齊與最小量校驗（公開接口顯示 BTC-USDT 現貨 **minSz=0.00001** 與 **lotSz** 不同）；限價使用適配器 **priceDecimals** 格式化，避免與 **sz** 精度不一致；REST 外層錯誤時附帶 **data** 原文便於排查。
- **訂單執行器**：重試耗盡後的失敗日誌由 **WARN** 改為 **ERROR**（與嚴重度一致）。

---

## [3.102.0-rc1] - 2026-04-12

### Added
- **網格配對成交表 `trades.bot_id`**：SQLite / MySQL `qm_paired_trades` 遷移新增欄位與索引；寫入時由運行時 Bot 注入；可選從 `orders` 回填歷史列。
- **統計 API**：`GET /api/statistics`、`GET /api/statistics/daily` 支援可選查詢參數 **`bot_id`**；帶 `bot_id` 時僅聚合該 Bot 的配對成交與訂單已實現盈虧，且不採用全局 `statistics` 日表、不展示賬戶級資金費序列。
- **`GET /api/statistics/daily/breakdown`**：支援 **`bot_id`**；`GetDailyTradesSummary` 等存儲層方法同步支援 Bot 維度。
- **Web UI**：Bot 路由下統計與日盈虧拆解請求附帶 **`bot_id`**；統計頁增加說明文案（中/英）。

---

## [3.101.0-rc12] - 2026-04-12

### Added
- **SQLite 應用日誌表 `logs`**：新增 **`bot_id` 列**（可空）及索引；啟動時自動 `ALTER TABLE` 遷移舊庫。
- **`logger.WithBotID` / `InfoCtx` 等**：寫入日誌庫時可帶 **bot_id**；`startSymbolRuntime`、資金費套利／雙永续運行時主路徑已接入。
- **API `/api/logs` 響應** 增加 **`bot_id` 欄位**（與查詢參數一致時按列精確篩選）。

---

## [3.101.0-rc11] - 2026-04-12

### Added
- **`GET /api/logs`**：支援可選查詢參數 **`exchange`、`symbol`、`market_type`、`bot_id`**（對 `message` 子串匹配，與 `keyword` 等條件為 **AND**）；日誌表仍無獨立欄位，僅縮小文本結果集。
- **Web UI Bot 詳情「實時日誌」**：請求帶上 **`bot_id`、交易所、`market_type`**，與 `keyword`（交易對）一併縮小，避免多 Bot / 多所日誌混在一起。

---

## [3.101.0-rc10] - 2026-04-12

### Fixed
- **Web API `PickPriceProvider`**：`priceProviders` 映射缺失時，改從 **SymbolManager**（`GetEx` + `List` 匹配配置）解析运行時 `PriceMonitor`，避免回退到默認所價格源；**`registerWebSymbolProvidersForRuntime`** 在「已註冊 Status」提前返回時仍 **Upsert** 價格/持倉適配器，修復僅有 Status 無 Price 映射時日誌出現 `no provider found for key=okx:...` 並誤用默認 Provider 的問題。
- **對账恢複**：`RestoreReconciliationStats` 對 `*storage.ReconciliationHistory` 改為 **循環解引用** 至 struct，避免多層指針時誤報「對账記錄類型錯误」。

---

## [3.101.0-rc9] - 2026-04-12

### Fixed
- **Web UI**：儀表板、Bot 詳情、訂單／持倉／統計／槽位等 API 請求補上 **`market_type` 查詢參數**（與當前選中或 Bot 的 `exchange` / `symbol` 對齊），避免後端 `resolveSymbolKey` 落到預設交易對而出現錯誤 Provider 或日誌警告。

---

## [3.101.0-rc8] - 2026-04-12

### Fixed
- **OKX 訂單簿**：`GetOrderBook` 對 `request()` 已剝離的 `data` 誤解為帶 `data` 鍵的對象，實際為數組，導致 `json: cannot unmarshal array into Go struct`；深度監控與依賴訂單簿的邏輯無法解析（`exchange/okx/client.go`）。新增回歸測試 `TestOrderBookDataArrayUnmarshal`。

---

## [3.101.0-rc7] - 2026-04-12

### Added
- **Bot 啟動**：`StartBot` 前先按與 main 相同順序刷新內存主配置（命令行 YAML 若存在 → `app_config` 覆蓋 → 環境變量覆蓋），持倉安全檢查使用主庫中最新的 `fee_rate`。
- **手續費**：預設在啟動前調用交易所接口（Binance / Bitget）拉取 **Taker** 並寫入內存 `exchanges.<name>.fee_rate`（可用 `timing.skip_exchange_fee_on_bot_start: true` 關閉）；邏輯抽至 `feerate` 包並與 Web「拉取費率」接口共用。
- **定時同步**：`timing.fee_rate_refresh_minutes`（>0 時）按間隔刷新主配置並拉取各交易所 Taker 至內存（不強制寫回數據庫）。

### Changed
- `NewSymbolManager` / `NewBotManager` 增加參數 `primaryYAMLPath`（無則傳空字串）。

---

## [3.101.0-rc6] - 2026-04-12

### Fixed
- **Bot 獨立配置 API（`/api/bots/:id/config-file` 等）**：改為優先讀寫主庫 **`bot_configs` 文檔表**（與主配置 `app_config` 同庫），不再依賴可寫入的 `bots/<id>/config.yaml` 目錄；唯讀檔案系統（如容器根目錄）下可正常保存。
- **storage**：新增 `GetBotConfigDocument`、`SaveBotConfigSnapshot`、`DeleteBotConfigSnapshot`；單元測試 `TestSaveBotConfigSnapshotRoundTrip`。

### Changed
- **Web 文案**：Bot 風控「啟動前持倉安全」按鈕改為「保存」，說明改為主庫文檔表（zh-CN / en-US / zh-TW）。

---

## [3.101.0-rc5] - 2026-04-12

### Changed
- **Web Bot 專屬配置**：將「持倉安全檢查（position_safety_check）」自「交易參數」分頁移至「風險控制」分頁，並新增區塊標題「啟動與資金風控」。
### Added
- **Web Bot 詳情 → 風控**：新增「啟動前持倉安全檢查」卡片（讀寫 Bot 獨立設定檔 `advanced.position_safety_check`）；運行中 Bot 僅可檢視、停止後可儲存，並提供前往 Bot 專屬配置頁的連結。

---

## [3.101.0-rc4] - 2026-04-12

### Changed
- **Web 全局配置頁（/config）**：頂部增加說明——「交易參數」分頁僅在 **Bot 專屬配置**（`/bots/:botId/config`），避免與全局標籤混淆。

---

## [3.101.0-rc3] - 2026-04-12

### Added
- **Web 配置頁**：「交易參數」分頁新增 **持倉安全檢查（position_safety_check）** 表單欄位（與交易對管理頁一致），並附 zh-CN / en-US / zh-TW 文案。

---

## [3.101.0-rc2] - 2026-04-12

### Changed
- **持倉安全檢查預設值**：`position_safety_check` 預設由 100 改為 **5**（`config.DefaultPositionSafetyCheck`）；Web、API 回退與一鍵加固邏輯與之對齊；新手體檢「資金護城河」分級改為以 50／20 為界。

---

## [3.101.0-rc1] - 2026-04-12

### Added
- **Huobi（HTX）**：`InternalTransfer` 走現貨 `POST /v2/account/transfer`（`spot` ↔ `linear-swap`，全倉 `margin-account: USDT`）。
- **Kraken**：`InternalTransfer` 現貨→期貨 `POST /0/private/WalletTransfer`；期貨→現貨 `POST /derivatives/api/v3/withdrawal`。
- **劃轉映射單元測試**：`exchange/huobi`、`exchange/kraken` 與 KuCoin/Gate 風格一致之帳戶標籤（`UMFUTURE`/`SPOT`/`MAIN`）。

---

## [3.100.0-rc1] - 2026-04-12

### Added
- **Kraken / Deribit / MEXC / Huobi / Bitfinex**：`GetSpotPrice` 與 `GetOrderBook`（公共 REST／JSON-RPC）；對應 wrapper 轉為通用 `OrderBook`。
- **KuCoin 合約**：`InternalTransfer`（`POST /api/v3/transfer-out`、`POST /api/v1/transfer-in`，主帳 ↔ 合約）及劃轉方向單元測試。
- **長尾所**：`GetSpotPrice` 委託 `GetLatestPrice`（BingX、BitMEX、CoinEx、XT、WOO X、Phemex、Poloniex、Bitrue、AscendEX、BTCC、Crypto.com）。

### Fixed
- **Bybit / Binance / Bitget / OKX**：合約信息拉取失敗時從交易對符号推斷 base/quote，避免測試或離線環境下 `GetBaseAsset` 為空。
- **公開 K 線工廠測試**：遇 `Forbidden` 時跳過（與離線／沙箱環境一致）。

---

## [3.99.0-rc1] - 2026-04-12

### Added
- **Gate.io / Bybit / Bitget**：`InternalTransfer` 實作（Gate `POST /wallet/transfers`；Bybit `POST /v5/asset/transfer`；Bitget `POST /api/v2/spot/wallet/transfer`），並附帳戶標籤映射單元測試。
- **KuCoin 合約**：`GetSpotPrice` / `GetOrderBook` 走公共 ticker 與 level2 深度；`wrapper_kucoin` 轉為通用 `OrderBook`。
- **WhiteBIT**：`GetOrderFills`（`/api/v4/trade-account/order` 成交明细）與 wrapper 轉換；K 線流明確回傳不支援錯誤。

---

## [3.98.0-rc1] - 2026-04-12

### Added
- **OKX / Bybit / Gate.io / Bitget 現貨**：實作訂單流與 K 線 WebSocket（OKX 私有 `orders` SPOT + 公共 `candle`；Bybit 私有 `order` + 現貨公共 `kline`；Gate `spot.orders` + `spot.candlesticks`；Bitget 私有 `SPOT orders` + 公共 `SPOT candle`）。
- **現貨成交 REST**：上述四家 `GetOrderFills`（REST）及對應 `wrapper_*_spot` 轉換為通用 `OrderFill`。
- **OKX 內部轉帳**：`InternalTransfer` 支援資金帳戶與交易帳戶互轉（`/api/v5/asset/transfer`），合約與現貨適配器共用邏輯。

---

## [3.97.0-rc1] - 2026-04-12

### Added
- **Bybit / Gate.io / Bitget 現貨**：實作公共 WebSocket 價格流（Bybit `v5/public/spot` tickers；Gate `spot.tickers`；Bitget `SPOT` ticker）。
- **幣安現貨**：實作 User Data Stream 訂單流（`executionReport`）與現貨 K 線 combined stream；`GetLatestPrice` 優先讀取 miniTicker 緩存。

---

## [3.96.0-rc2] - 2026-04-12

### Fixed
- **OKX 現貨價格流**：實作 `StartPriceStream`（公共 WS `tickers`），此前 `3.96.0-rc1` 變更日誌已列但程式仍回傳「暂未實現」。

### Tests
- `exchange/okx`：`symbolToSpotInstId` 單元測試。

---

## [3.96.0-rc1] - 2026-04-12

### Added
- **Web 控制台**：全局設定「交易所 API」分頁中，未填寫 API Key / Secret（且無測試網、非零手續費等）的交易所預設摺疊為單行，點擊展開；展開後可收合。已填寫憑證的交易所仍完整顯示。

### Tests
- `exchangeConfigUi`：`isExchangeApiSlotVisuallyEmpty` 單元測試。

---

## [3.95.0-rc3] - 2026-04-12

### Fixed
- **Agent 聊天**：刪除當前會話後不再自動建立新會話，避免側邊欄仍顯示一條「空聊天」而誤以為刪除失敗；無活躍會話時輸入框提示先點「新建聊天」。刪除請求非成功狀態時改為提示失敗。

---

## [3.95.0-rc2] - 2026-04-12

### Added
- **Gemini 流式**：`agent/llm` 的 `GenerateStream` 在讀完 SSE 後依末帧（及中間帧）的 `usageMetadata` 寫入用量日誌，來源標記為 `agent_llm_stream`。

### Tests
- `agent/llm`：`streamChunkUsage` 根級與候選補全單元測試。

---

## [3.95.0-rc1] - 2026-04-12

### Added
- **Gemini 用量**：後端在每次 `AIService.GenerateContent` 與 Agent `GeminiClient` 非流式調用成功後，記錄時間、模型、來源、輸入/輸出 token、耗時（進程內環形緩衝，約 300 條）。
- **API**：`GET /api/ai/gemini/usage`（需登入），回傳 `entries` 與緩衝區內 `summary` 聚合。
- **Web 控制台**：頂欄全局「Gemini 用量」下拉選單，展示上述記錄（中英繁文案）。

### Tests
- `ai/geminiusage`：環形緩衝順序與聚合單元測試。

---

## [3.94.1-rc4] - 2026-04-12

### Fixed
- **Web 控制台**：`GlobalDashboard` 為 `findBotIdForSymbol` 增加顯式別名 `normalizeExchange`（等同 `normalizeExchangeName`），避免生產包中仍出現 `ReferenceError: normalizeExchange is not defined`。

---

## [3.94.1-rc3] - 2026-04-12

### Fixed
- **Web 控制台**：`GlobalDashboard` 交易所卡片誤傳未定義的 `normalizeExchange`，改為傳入 `normalizeExchangeName`，修復首頁白屏與 `ReferenceError`。
- **開發環境**：`yarn dev` 下不再註冊 Service Worker（`/sw.js` 不存在會被 Vite 回成 HTML，導致 MIME 錯誤與控制台刷屏）。

---

## [3.94.1-rc2] - 2026-04-12

### Fixed
- **Web 控制台**：修復部分環境（含 Cursor 內嵌瀏覽器）下首頁 `/` **白屏**：`PageWrapper` 不再使用 `motion` 的 `initial opacity:0` 進場動畫；移除包裹 `Routes` 的 `AnimatePresence`（與 RR6 組合易導致首屏不可見）。
- **語言選擇器**：當 `i18n.language` 為瀏覽器簡碼（如 `en`）與下拉選項（`en-US`）不一致時，對齊到已列舉值，避免 Chakra `Select` 異常。

---

## [3.94.1-rc1] - 2026-04-12

### Changed
- **Web 控制台**：全局 `/config` 與 **Bot 詳情** 主分頁在**窄屏**（小於 `md`）下，**未選中**分頁僅顯示圖標（`Tooltip` 顯示完整標題），**當前選中**分頁顯示圖標與完整文案；分頁列可橫向滾動，避免標籤文字豎排換行。Bot **訂單**分頁在未選中且窄屏時，未平倉單數量以圖標角標顯示。

---

## [3.94.0-rc1] - 2026-04-12

### Added
- **Web 控制台**：`/config` 全局設置中 **Gemini API Key** 與 **各交易所 API** 下方新增「測試」按鈕；**Gemini** 以輕量問答驗證金鑰與回傳格式；**交易所** 以臨時憑證呼叫 `GetAccount` 讀取帳戶權益（僅讀取、不下單）。
- **API**：`POST /api/config/test-gemini`、`POST /api/config/test-exchange`（需登入）。

### Tests
- `web`：`defaultTestSymbolAndMarket` 單元測試（Bitkub/Coins.ph 等現貨預設 symbol）。

---

## [3.93.0-rc1] - 2026-04-12

### Changed
- **Web 控制台**：`/config` 全局設置將 **交易所 API**、**AI 助手**（Gemini / 上游 / AI 配置助手）、**新聞分析**（NewsAPI、新聞用 AI Provider、資產列表等）拆分為獨立分頁；文案區分「全局 AI 配置助手」與「新聞分析專用」密鑰語義。

---

## [3.92.0-rc2] - 2026-04-12

### Fixed
- **收益統計 / 按日帳戶淨值曲線**：日統計 API 在 `daily_snapshots` 未帶 `account_equity` 時，改從 **hourly_equity_records** 按日取最後一條非空權益回填，便於畫出藍色淨值線。
- **Web**：淨值圖表改為 **灰色虛線始終表示本地累計盈虧**，**藍線僅表示交易所帳戶權益**（避免無淨值數據時藍線與圖例語義不符）。

---

## [3.92.0-rc1] - 2026-04-12

### Added
- **Web 控制台**：Bot 詳情「實時日誌」預設拉取 **500** 條（可選 200 / 500 / 1000 / 2000），支援按 **DEBUG / INFO / WARN / ERROR / FATAL** 篩選，並顯示符合條件總數與本頁條數說明。
- **API**：`GET /api/logs` 單次 `limit` 上限由 1000 提升至 **2000**（與 `storage.LogStorage.GetLogs` 一致）。

---

## [3.91.0-rc1] - 2026-04-12

### Added
- **Web 控制台**：全局看板「交易所概览」中的交易对卡片支持点击跳转到对应 Bot 详情页（`/bots/:botId`）；启动/停止与一键平仓按钮仍会优先响应且不会误触跳转。

### Tests
- `webui`：`findBotIdForSymbol`（按交易所+交易对+市场类型解析 `bot_id`）单元测试。

---

## [3.90.0-rc6] - 2026-04-11

### Fixed
- **Web 控制台**：语言选择器使用主题 `xs` 字号与正文字重（`fontWeight: normal`），避免较粗/视觉偏大、与正文不一致。

---

## [3.90.0-rc5] - 2026-04-11

### Fixed
- **Web 控制台**：`/config` 配置页在 `BrowserRouter` 下误用 `useBlocker`（仅支持 data router）导致运行时抛错白屏；已移除并对未保存提示保留 `beforeunload`。
- **Web 控制台**：窄屏顶栏中间状态区与品牌/操作区挤压换行错位；顶栏改为响应式 Grid，全局状态条使用 `Wrap` + `whiteSpace="nowrap"`。

### Tests
- `webui`：`reactRouterDataApi` 约定说明单测。

---

## [3.90.0-rc4] - 2026-04-11

### Changed
- **倉庫佈局**：`ARCHITECTURE.md`、`CONTRIBUTING.md`、`SECURITY_ALERT.md`、`K线文件统一管理功能说明.md`、`test_new_features.md` 移至 `docs/`，根目錄首屏更易聚焦 `README.md`；各語言 README 與內部鏈接已同步。

---

## [3.90.0-rc3] - 2026-04-11

### Changed
- **倉庫佈局**：根目錄示例與場景 **YAML** 統一移至 `docs/config/examples/`；`Dockerfile`、發佈打包、`install.sh`、`.gitignore` 與文檔中路徑已同步。
- **工具**：`analyze_market_data.go` 移至 `tools/`，默認讀當前目錄 `config.yaml`（可設 `QUANTMESH_CONFIG_YAML`）；`cfgmgr` 生成簡化 YAML 的路徑改為 `docs/config/examples/config.minimal.yaml`。

---

## [3.90.0-rc2] - 2026-04-11

### Changed
- **文檔**：主 `README.md` 改為用戶/營銷視角（價值表、適合人群、快速開始）；強化 Star 提示。
- **倉庫佈局**：根目錄 `dev.sh` / `start.sh` / `stop.sh` / `restart.sh` / `restart_api.sh` 移至 `scripts/local/`，根目錄更易掃到說明與核心檔案；`Makefile` 與文檔中路徑已同步。

---

## [3.90.0-rc1] - 2026-04-11

### Added
- **Web 控制台**：側欄左下角開源更新提示；後台請求 GitHub `releases/latest` 與本地 `/api/version` 比對，若有新版本可一鍵在新分頁打開倉庫（`VITE_GITHUB_REPO` / `VITE_DISABLE_OPEN_SOURCE_UPDATE` 可選）。

### Tests
- `webui`：`semverCompare` 單元測試。

---

## [3.89.0-rc2] - 2026-04-08

### Changed
- **部署腳本**：`scripts/deploy-git.sh` 新建 systemd 單元時 `ExecStart` 改為無參數（與主庫 `app_config` SSOT 一致），不再默認附加 `config.yaml`。
- **配置**：`SaveConfig` / `SaveConfigWithoutValidation` 註釋標明僅供 CLI/遷移/工具，Web 保存走數據庫。

---

## [3.89.0-rc1] - 2026-04-08

### Added
- **市場情報**：恐慌貪婪指數區塊置頂；RSS 區提供「AI 新聞簡報」按鈕（`GET /api/market-intelligence/news-digest`，後端 Gemini + 15 分鐘服務端緩存，需全局 Gemini API Key）。
- **市場情報客戶端緩存**：按數據源分層 TTL（如恐慌指數 10 分鐘、RSS/Reddit 2 分鐘等），「全部」視圖並行拉取各來源並合併；宏觀事件緩存獨立鍵。
- **配置頁**：新增「宏觀事件（Gamma）」卡片，可開啟 `macro_event.enabled` 與調整 `fetch_interval`（保存後需重啟進程）。

### Tests
- `webui`：`marketIntelligenceCache` 單測更新（分源 TTL、合併）。

---

## [3.88.0-rc7] - 2026-04-08

### Added
- **市場情報頁**：`sessionStorage` 短期客戶端緩存（默認 90 秒，介於 1～2 分鐘），相同搜索條件下刷新或返回頁面可減少重複請求；手動「刷新」與提交搜索仍強制拉取接口。宏觀事件/impact 與主列表共用 TTL。

### Tests
- `webui`：`marketIntelligenceCache` 單測。

---

## [3.88.0-rc6] - 2026-04-08

### Fixed
- **SQLite `order_placed` / SaveOrder**：`ON CONFLICT(exchange, account, symbol, order_id)` 必須與複合 UNIQUE 索引列完全一致。舊庫可能僅有 `(exchange, order_id)` 唯一約束，或同名 `idx_orders_exchange_account_symbol_order_id` 列序錯誤；`IF NOT EXISTS` 不會覆寫已定義索引。遷移時用 `PRAGMA index_info` 校驗，不符則 `DROP` 並重建。初始 `createTables` 不再在尚無 `account` 等列的舊表上提前建複合索引。修復校驗時未關閉首個 `Query` 結果集導致的 SQLite 單連接死鎖。

### Tests
- `storage`：`TestSaveOrderWrongCompositeIndexRepaired`。

---

## [3.88.0-rc5] - 2026-04-08

### Added
- **Web 配置頁**：偵測表單或 YAML 編輯器未保存變更時顯示頂部提醒、將「保存更改」按鈕高亮為橙色；離開頁面（路由或關閉分頁）時提示確認。

### Tests
- `webui`：`mergeFeeRateInputsIntoConfig` 單測。

---

## [3.88.0-rc4] - 2026-04-08

### Fixed
- **市場情報 HTTP 500**：`stripHTMLTags` 曾使用含 `\1` 回溯引用的正則；Go `regexp`（RE2）不支持該語法，`MustCompile` 在處理 RSS 描述等路徑時 panic，導致聚合接口返回 500。改為分別匹配 `<script>` / `<style>`，並用 `(?is)` 支持跨行內容。

### Tests
- `web`：`stripHTMLTags` 單測（含多行 script）。

---

## [3.88.0-rc3] - 2026-04-08

### Fixed
- **全局持倉**：定時刷新（每 10s）時合併已加載的開/平倉委託緩存，並用規範化行鍵（exchange/symbol 小寫）避免展開行與委託列表被清空或展開態丟失。

### Tests
- `webui`：`positionRowKey` / `mergePositionRowsForRefresh` 單測。

---

## [3.88.0-rc2] - 2026-04-08

### Fixed
- **CI / 倉庫完整性**：補提交 `ai/polymarket_signal.go`、`polymarket/` 與 Web 內置數據源 Gamma 相關改動，修復 `main.go` 引用 `PolymarketSignalAnalyzer` 時遠端編譯 `undefined` 的問題。

---

## [3.88.0-rc1] - 2026-04-08

### Added
- **配置界面 Polymarket 一鍵預填**：全域「市場風控」與單 Bot「AI 策略」中新增開關；開啟時合併 `docs/config/examples/config.example.yaml` 對應的 `ai.modules.polymarket_signal` 預設（Gamma URL、間隔、關鍵詞、信號閾值等），並補齊 `macro_event.gamma_api_url` / `fetch_interval`（不自動開啟 `macro_event.enabled`）。

### Tests
- `webui`：`polymarketConfigDefaults` 合併邏輯單測。

---

## [3.87.0-rc2] - 2026-04-08

### Fixed
- **Polymarket / Gamma 缺省值**：`ApplyGammaRelatedDefaults` 在舊庫存 `app_config` 缺字段時補齊 Gamma URL、分析間隔與 `signal_generation` 閾值；`LoadConfigFromBytes` 與 YAML/JSON 路徑一致應用缺省。

### Tests
- `config`：`ApplyGammaRelatedDefaults` 單測。

---

## [3.87.0-rc1] - 2026-04-08

### Added
- **Polymarket 市場情报**：內置數據源從 Gamma REST（`https://gamma-api.polymarket.com`）拉取活躍預測市場，無需登錄 token；支援 `macro_event.gamma_api_url` / `ai.modules.polymarket_signal.api_url` 覆寫；`ApplyDataSourcePolymarketConfig` 在路由初始化時應用。
- **Polymarket + LLM 信號**：新增 `ai.PolymarketSignalAnalyzer`，在 `ai.modules.polymarket_signal.enabled` 且 AI 上游有效時註冊 Web API，定時拉取 Gamma 並用 LLM 輸出綜合信號與市場級解讀；註冊不依賴「當前有無運行中的交易對」。
- **`polymarket` 包**：`FetchActiveMarkets` 供 Web 與 AI 共用。

### Tests
- `polymarket`：Gamma 解析與關鍵詞過濾單測。
- `ai`：`parsePolymarketJSON` 單測。

---

## [3.86.0-rc2] - 2026-04-08

### Fixed
- **每日統計 API**：合併日期鍵時納入資金費、交易所已實現盈虧與日快照；僅有資金費/交易所數據而無網格成交時仍返回當日記錄，避免統計頁日曆「中間缺一日」。
- **統計日曆**：月份過濾改用 `YYYY-MM-DD` 字串解析，避免 `new Date('YYYY-MM-DD')` 在部分時區導致月份錯位。

### Tests
- `web`：`collectDailyStatDateKeysInRange` 單測。
- `webui`：`calendarMonthMatchesDateStr` 單測。

---

## [3.86.0-rc1] - 2026-04-08

### Added
- **統計淨值曲線**：小時任務調用交易所 `GetAccount` 採樣帳戶權益（USDT）寫入 `hourly_equity_records` / `daily_snapshots`；`/api/statistics/daily` 返回 `account_equity` 與 `market_type`；Web 曲線實心藍線為交易所帳戶權益、灰虚線為本地累計盈虧對照；每日明細表可選展示「帳戶權益」列。

### Tests
- `webui`：`buildDailyEquityChartPoints` 含 `account_equity` 映射單測。

---

## [3.85.0-rc1] - 2026-04-08

### Added
- **Bot 策略与实盘对齐**：`ApplyBotStrategiesToLocalConfig` 将 `SymbolConfig.strategies` 合并到运行时的 `localCfg.Strategies`（`trend_following`→`trend`、`grid+trend` 展开为 grid+trend 双策略、快慢线参数别名）；纯网格单策略仍走 legacy SPM；`ShouldSkipInitialGridAdjustOrders` 在非网格多策略启动时跳过首轮网格挂单。
- **Web Bot 详情**：策略参数面板按类型分支——网格类显示网格/智能挂单/三级火箭；趋势/动量/均值回归/DCA/马丁及 `grid+trend` 显示可编辑专属参数并写入 `strategies[].config`。

### Tests
- `config`：`ApplyBotStrategiesToLocalConfig` / `ShouldSkipInitialGridAdjustOrders` 单测。
- `web`：`UpdateBotStrategyRequest` 嵌套 `strategies[].config` JSON 解析单测。

---

## [3.84.0-rc3] - 2026-04-08

### Added
- **Bot 詳情（雙永续）**：`funding_perp_spread` Bot 展示兩腿 U 本位永續行情（標記價、最新價、24h 高低）、中間價基差；概覽「當前價」改為兩腿標記價中間價；隱藏不適用的網格強平估算；`parseFundingPerpSpread` 單測。

---

## [3.84.0-rc2] - 2026-04-08

### Added
- **Web 創建 Bot**：策略類型新增「雙永续跨所資金费」；表單填寫腿 A/B 交易所與合約、`funding_perp_spread` 閾值與分配資金；`CreateBotRequest` 類型擴展。

---

## [3.84.0-rc1] - 2026-04-08

### Added
- **雙永续跨所資金費差套利**：新 `market_type`：`funding_perp_spread`；配置 `funding_perp_spread` 兩腿（各所合約符號）；策略 `FundingPerpSpreadStrategy` 對比兩腿資金費率，高費率腿做空、低費率腿做多；運行時 `startFundingPerpSpreadSymbolRuntime`；Bot 衝突檢測改為 `BotsConflict`（期貨腿重疊 + 資金費期現套利規則）；API 創建 Bot 支援兩腿與單策略 `funding_perp_spread` 校驗。

---

## [3.83.0-rc2] - 2026-04-08

### Added
- **Kraken GetFundingInfo**：`GetPerpetualTicker` 取費率與標記/指數價；下次結算 REST 無欄位，按每整點 UTC（與官方 hourly historical funding 一致），並在 `exchange` 增加 `EstimateNextFundingKrakenHourlyUTC` 供共用說明與單測。
- **WhiteBIT GetFundingInfo**：`GetFuturesMarketByTicker` 讀取 `next_funding_rate_timestamp`、`funding_rate`、`index_price` / `last_price`；解析失敗時回退原 `GetFundingRate` + 8h 估算。

---

## [3.83.0-rc1] - 2026-04-08

### Added
- **KuCoin GetFundingInfo**：透過期貨公開接口 `GET /api/v1/contracts/{symbol}` 解析 `nextFundingRateDateTime`、標記/指數價與 `fundingFeeRate`；`BTC-USDT` 映射為合約代碼 `XBTUSDTM`；失敗時仍回退 `GetFundingRate` + UTC 8h 估算。

---

## [3.82.0-rc2] - 2026-04-08

### Added
- **交易所 GetFundingInfo**：除幣安外，為 OKX、Huobi、Bybit、Gate、Bitget 在適配層實現完整資金費詳情（費率 + 下次結算時間 + 標記/指數價，依各所公開 API）；其餘合約所透過 `GetFundingRate` + `GetLatestPrice` 與 UTC 8h 估算結算時間後備；新增 `exchange/funding_estimate.go` 共用邏輯與單測。

---

## [3.82.0-rc1] - 2026-04-08

### Added
- **Bot 詳情 / 風控**：持久化「開倉暫停 / 恢復」事件（含原因與來源：配置層、開倉控制器、自動恢復計時器等），SQLite/MySQL 表 `bot_risk_control_events`；API `GET/GET export /api/v2/bots/:id/risk-control/events`；前端「風控」標籤頁內「風控記錄」分頁列表與 CSV 下載。

---

## [3.81.2-rc2] - 2026-04-07

### Changed
- **Web**：Bot 详情风控面板顶部增加说明，链向全局「市场风控」；微调「独立风控」开关的文案，避免与全市场 K 线/深度配置混淆。

---

## [3.81.2-rc1] - 2026-04-07

### Added
- **Web**：全局「设置」(`/config`) 新增「市场风控」标签页，完整暴露 `risk_control`（K 线监控交易对、周期、成交量倍数、均线窗口、恢复阈值、最大杠杆）与 `depth_monitor`（深度监控）表单；单 Bot 配置页「风险控制」中重复的引擎项改为说明并链向全局，避免与 Bot 详情「独立风控」语义混淆。

---

## [3.81.1-rc1] - 2026-04-07

### Fixed
- **Web**：收益统计区间下拉增加「最近 365 天」，与后端拉取的一年数据对齐。

---

## [3.81.0] - 2026-04-07

### Added
- **Web**：收益统计页（全局与单 Bot `/bots/:id/statistics`）新增「按日累计净值曲线」：折线为后端「累计盈亏」，柱状为当日「盈亏 + 资金费」；「最近 7/30/90 天」筛选同时作用于曲线与下方每日明细表。

---

## [3.80.0] - 2026-04-07

### Added（Funding Carry Pro 五大增強特性）
- **結算時間感知**：`IExchange` 接口新增 `GetFundingInfo` 方法，策略自動追蹤 `nextSettlement` 時間，結算臨近時暫停開倉（可配 `settlement_buffer_min`），結算後自動觸發利潤歸集。
- **資金自動劃轉**：開倉前 `ensureFuturesMargin` 自動從現貨劃轉 USDT 到合約帳戶；結算後 `harvestProfit` 自動歸集合約盈餘到現貨帳戶。可配 `auto_transfer_enabled`、`transfer_reserve_spot`、`profit_harvest_enabled`、`profit_harvest_min`。
- **負費率反向套利**：當費率持續為負時自動借幣賣出現貨 + 合約做多，收取負費率。需 `ISpotMarginExchange`（目前僅 Binance）。可配 `reverse_enabled`、`reverse_min_funding_rate`、`reverse_exit_funding_rate`、`margin_interest_max`。
- **多幣種並行**：每個 `funding_carry` Bot 獨立同步資金費收入（不再依賴全局 `firstRuntime`）；新增 `POST /api/funding-carry/batch-create` 批量創建 API，支援多幣種均分資金。
- **歷史收益面板**：新增 `GET /api/funding-carry/dashboard` 和 `GET /api/funding-carry/income-history` API；前端 `FundingCarryDashboard.tsx` 組件含總收益卡片、每日收益圖表（柱狀 + 累計折線）、各幣種狀態表格；側邊欄新增入口。

### Changed
- `FundingCarryStrategy` 構造函數新增 `marginEx exchange.ISpotMarginExchange` 參數（可 nil）。
- 策略持倉狀態從單一 `spotQty/futQty` 擴展為含 `direction`（Forward/Reverse/None）、`marginDebt` 的完整狀態機。
- `funding_carry_runtime.go` 啟動時嘗試建立 `spot_margin` 連線，失敗不阻塞但禁用反向。

---

## [3.79.14-rc2] - 2026-04-07

### Fixed（資金費套利策略生產級加固）
- **開倉原子性**：現貨限價單先下 → 輪詢等待成交確認 → 再用實際成交數量開合約空；任一步驟失敗自動撤單回滾，杜絕單腿裸多/裸空。
- **停止時平倉**：`Stop()` 先嘗試雙腿平倉（合約市價平空 + 現貨激進限價賣出），失敗則發 `risk_triggered` 通知。
- **事件通知**：開倉成功 → `position_opened`；平倉 → `position_closed`；下單失敗/腿不對齊/連續錯誤 → `order_failed` / `risk_triggered`，經 `EventCenter` → Telegram/Webhook。
- **持倉同步**：每次 tick 從交易所拉真實持倉（`GetPositions` + `GetBalance`），不再依賴內存布爾值；重啟後狀態自動恢復。
- **平倉滑價**：現貨賣出由 0.3% 調為 1%（激進限價），合約始終市價平空。
- **腿不平衡檢測**：tick 中自動比對 spotQty vs futQty，異常時發 `risk_triggered` 告警。
- **連續錯誤告警**：tick 連續 5 次失敗自動發 critical 級通知。

---

## [3.79.14] - 2026-04-07

### Added
- **資金費率套利 Bot（funding_carry）**：獨立 `market_type` 與單策略 `funding_carry`；與同交易所同幣種其它 Bot 互斥；幣安雙市場預檢 API `POST /api/bots/preflight-funding`；運行時雙連線（UM 合約 + 現貨）與 `FundingCarryStrategy`。
- **Web**：Bot 創建向導與 `CreateBotRequest` 類型支援 `funding_carry`；`preflightFundingCarry` 客戶端封裝；中英文 `error.funding_carry_single_strategy` / `error.bot_symbol_market_conflict`。

### Fixed
- **`config/config_test.go`**：移除未使用 import，恢復 `go test ./config/...` 可編譯。

---

## [3.79.13] - 2026-04-06

### Added
- **Web Bot 工作区导航**：在 Bot 模式侧边栏与移动端底部栏增加「机器人详情」入口，指向 `/bots/:botId`（策略/风控等 BotDetail 页），与「交易面板」`/dashboard` 并列，避免从列表进入详情后无法在交易子页返回该页；路径高亮使用 `isBotWorkspaceRoot` 避免与 `/dashboard` 冲突。

---

## [3.79.12] - 2026-04-05

### Changed
- **README**：改寫語氣，減少套話式排版與營銷腔；收斂大表與 emoji 標題；保留核心事實與鏈接；頁腳版本與 `main.go` 對齊為 **3.79.12**；版權年份 2026。
- **docs(i18n)**：`docs/i18n/README.en.md` 與根目錄中文版結構與語氣對齊；移除舊版大表與 AI 營銷條目；版本與版權年同步。
- **存儲命名**：`storage/sqlite.go` 更名為 `storage/sql_storage.go`（實際為 SQLite/MySQL 共用的 `database/sql` 實現）；類型 `SQLiteStorage`、構造函數 `NewSQLiteStorage` 分別更名為 `SQLStorage`、`NewSQLStorage`。文檔中舊路徑已同步替換。

---

## [3.79.11] - 2026-04-05

### Fixed
- **订单管理「历史订单」时间筛选**：原先用 `created_at`（下单时间）过滤，网格单常早挂单、晚成交，选「最近 24 小时」时列表与统计易显示为 0。已改为按 `updated_at` 筛选并与 `total_count` 时间范围一致；「今日订单数」按更新日期统计。Web 订单页增加简短说明文案（i18n）。

---

## [3.79.10] - 2026-04-04

### Added
- **Bot 風控頁展示觸發原因**：API 增加 `risk_trigger_message`（K 線風控與深度風控 lastMsg 合併）；`/api/bots/:id/risk-control` 返回 `pause_opening_reason`。Web 風控標籤頂部展示市場/深度說明與暫停開倉原因；Bot 詳情每 15s 刷新以同步狀態。

---

## [3.79.9] - 2026-04-04

### Fixed
- **Web `/api/status` 與 Bot 詳情不一致**：進程啟動後再通過 UI/API 啟動的 Bot 此前未掛接 `statusBySymbol`，導致儀表盤顯示「幣種未運行」而 Bot 頁為「运行中」。現於 `StartBot` 成功後注册 Web 狀態與 provider，於 `StopBot` 時注销；服務啟動時若已在 `StartBot` 中注册則跳過重複注册，並修正 `SetStatusProvider` 使用含 `market_type` 的鍵。

---

## [3.79.8] - 2026-04-04

### Release
- **穩定版**：與 **`3.79.8-rc26`** 代碼一致；主配置以主庫 **`app_config`** 為權威來源；文檔、Web 多語言與 **`ghostsworm/quantmesh`** 鏈接已對齊。細項見下方 **3.79.8-rc\*** 歷史條目。

---

## [3.79.8-rc26] - 2026-04-03

### Docs / scripts
- **主倉庫鏈接**：**`plugin/`**、**`docs/reports/IMPLEMENTATION_SUMMARY.md`**、**`docs/i18n/README.{pt,es,fr}.md`**、**`docs/PRODUCTION_DEPLOYMENT.md`**、**`scripts/create_plugin.sh`** 等處的 clone / Issues 統一為 **`ghostsworm/quantmesh`**，目錄名 **`quantmesh`**（移除過時的 **`quantmesh_market_maker`** / 錯誤 org）。
- **路徑拼寫**：示例與部署腳本中的 **`/root/quntmesh`** 更正為 **`/root/quantmesh`**（**`docs/SSH_TUNNEL_ACCESS.md`**、**`docs/CONFIG_TIERED_LIMITS.md`**、**`scripts/DEPLOY_GIT_README.md`**、**`scripts/deploy-git.sh`**、**`scripts/emergency_security_check.sh`**）；**`CHANGELOG`** 舊條目改為說明歷史誤拼 **`quntmesh`** 的遷移語義。

---

## [3.79.8-rc25] - 2026-04-03

### Docs / i18n
- **`rdocs/articles/zh/07-常见问题.md`**：GitHub Issues 鏈接改為 **`ghostsworm/quantmesh`**。
- **Web UI 多語言**：移除已下線「磁盤備份 / 配置歷史 API」相關且無代碼引用的 **`configuration.backupManagement*`**、**`loadBackupListFailed`**、**`globalTabs.history`**、**`configHistory`** 等鍵（24 個 locale JSON），避免與 **`app_config` SSOT** 敘事混淆。

---

## [3.79.8-rc24] - 2026-04-03

### Docs
- **`rdocs/`**（快速入門、FAQ、部署指南、測試網/槓桿率等）：與 **`app_config` + `--migrate-app-config` / 首參 YAML** 敘事對齊；倉庫克隆地址改為 **`ghostsworm/quantmesh`**。
- **`plugin/*.md`、`scripts/*README.md`、`docs/ARCHITECTURE.md`、`docs/SECURITY_ALERT.md`、`docs/HIGH_AVAILABILITY.md`**：去掉不存在的 **`--config` / `--check-config` / `--standby`** 示例；**`rdocs/CHANGELOG.md`** 頂部增加歷史條目免責說明。

---

## [3.79.8-rc23] - 2026-04-03

### Docs
- **`API_REFERENCE.md`**（及 **`docs/i18n/en`**、**`docs/i18n/zh-TW`**）：刪除已下線的 **`/api/config/backups`**、**`/api/config/history*`**、**`/api/export/config/history/*`**；補齊現有 **`/api/config/*`**（param-advisor、security、test-notification 等）與 **`/api/export/backtest-reports`**；註明主配置 **`app_config`**。
- **`docs/reports/CONFIG_TEST_REPORT.md`**：與上述 API/前端變更對齊，標註過時項。

---

## [3.79.8-rc22] - 2026-04-03

### Docs
- **第二輪掃描 `docs/`**：補齊運維/故障/內存/MySQL/PWA/許可/WebAuthn 等零散文檔中仍以 **`config.yaml` 為唯一敘事** 的段落；`OPERATIONS_SUMMARY`、`PRODUCTION_DEPLOYMENT`（多實例）、`CICD_GUIDE`、`HA_QUICKSTART`、`DISTRIBUTED_LOCK`、`CONFIG_TIERED_LIMITS`、`SECURITY_FIX_SETUP_AUTH`、`reports/*` 等與 **`app_config` SSOT** 對齊；Docker 示例補 **首參**或 **migrate** 說明；刪除/替換不存在的 **`--config` / `--check-config` / `--port`** 旗標示例。

---

## [3.79.8-rc21] - 2026-04-03

### Docs
- **`docs/` 全量清查**：與 **zh / en** 基準對齊——`README.*`、`config-database-design.md`、`CONFIGURATION_REDUNDANCY_*`、`BACKUP_RECOVERY`、`PRODUCTION_DEPLOYMENT`、`guides/README_SCRIPTS`、`AI_UPSTREAM_PROFILES`、新聞監控文檔等統一為 **主庫 `app_config` + 導入 YAML / `--migrate-app-config`** 敘事；移除已刪模組（如 `config/backup.go`）引用；修正不存在的 `--config` / `--check-config` 示例。

---

## [3.79.8-rc20] - 2026-04-03

### Breaking
- **主配置持久化**：移除磁盤 **`config.yaml` 作為權威來源**、**`backups/`**、**`config_history.db`** 及相關 REST（`/api/config/backups`、`/api/config/history*`、`GET /api/export/config/history/:version` 等）。主配置僅經 **`app_config` / `app_config_history`**（主庫）持久化；Web 仍支援 **YAML 編輯**（序列化自內存，不落盤為固定文件名）。
- **啟動參數**：未傳命令行 YAML 路徑時，僅從主庫或引導加載；**不再自動寫入最小 `config.yaml`**。可選第一參數為一次性 YAML 路徑；`--migrate-app-config` 需 **`QUANTMESH_IMPORT_YAML`**、命令行路徑或當前目錄存在 **`config.yaml`**。

### Added
- **`storage.SaveAppConfigSnapshotFromJSON`**：寫入含擴展鍵（如 `security`）的完整 JSON 快照。

### Docs
- **`README.md` / `docs/config-database-design.md` / `rdocs/部署指南.md`**：改為「範例 YAML + 環境變量 + 主庫 `app_config`」敘事；systemd / supervisor 示例不再強制 `config.yaml` 參數。

---

## [3.79.8-rc19] - 2026-04-03

### Changed
- **啟動 / 無 config.yaml**：`LoadConfigFromAppConfigDBIfExists` 在本地 SQLite 無有效 `app_config` 快照時，若已設置 **`QUANTMESH_DATABASE_DSN`**（MySQL），會再從 **MySQL `app_config`** 加載，便於純 RDS 部署、不再依賴 `./data/quantmesh.db` 做啟動引導

---

## [3.79.8-rc18] - 2026-04-03

### Added
- **API / Bot 列表與詳情**：響應增加 **`testnet`**，取值與當前 `exchanges[exchange].testnet` 一致（無交易所條目時回退 Bot 記錄）；`Config.EffectiveTestnetForExchange` 統一邏輯
- **Web / Bot 列表與詳情**：展示 **測試網 / 實盤** 標籤；i18n 鍵 `botList.envTestnet`、`botList.envLive`（全語言）

---

## [3.79.8-rc17] - 2026-04-03

### Fixed
- **Web / 創建 Bot**：啟動時將主進程已加載的配置注入 `FileConfigManager`，使 `GET /api/config/json` 含完整交易所密鑰（例如僅存於 `app_config` 時），`/bots/create` 可正常拉取交易對列表
- **Web / 創建 Bot**：`exchanges` 鍵名不區分大小寫匹配；拉取失敗或缺少 API Key 時顯示明確提示（i18n zh-CN / en-US）

---

## [3.79.8-rc16] - 2026-04-03

### Fixed
- **Binance 合約/現貨**：自動將常見拼寫錯誤 **`USTD` → `USDT`**（如 `BTCUSTD` → `BTCUSDT`），避免 WebSocket 訂閱無效交易對導致「等待首個價格超時（10秒）」

---

## [3.79.8-rc15] - 2026-04-03

### Changed
- **`restart.sh`**：默認改為**開發模式**（`go run` + `webui` Vite 熱更新）；生產模式需顯式傳 **`--prod` / `-p`**，可選 `config.yaml`；無 `--prod` 時若誤傳配置文件路徑會提示並忽略

---

## [3.79.8-rc14] - 2026-04-03

### Fixed
- **Web / 全局看板**：`setLoading(false)` 移入 `finally`，避免 try 內處理數據時拋錯導致永遠轉圈；`symbols` 缺省為空數組；`normalizeExchangeName` 防禦空值；`Promise.all` 增加 60s 總超時；輪詢 `useEffect` 改為僅掛載綁定（避免依賴 `toast` 反覆卸載 interval）；錯誤提示經 `toastRef`/`tRef` 保證最新 i18n

---

## [3.79.8-rc13] - 2026-04-03

### Changed
- **Web / 首次配置**：保存成功、失败及表单校验改用 Chakra **Toast**（右下角 `bottom-right`，与全站统一），并抽取 `DEFAULT_APP_TOAST_OPTIONS`

---

## [3.79.8-rc12] - 2026-04-03

### Added
- **Web / 首次配置 (`/config-setup`)**：交易对改为下拉选择，默认 **BTCUSDT**；主流币种带推荐价格间隔、订单金额、窗口等预设；最小订单价值支持小数（`step=0.01`）
- **Web**：`configSetupSymbolPresets` 与单元测试

---

## [3.79.8-rc11] - 2026-04-03

### Changed
- **启动脚本**：`start.sh` / `restart.sh` 不再强制要求磁盘上存在 `config.yaml`；缺失时与主程序一致，依赖 SQLite 主库 `app_config`（配合 `.env` 中 `QUANTMESH_SQLITE_PATH`）
- 新增仓库内 **`.env.example`**（本机 SQLite 默认值说明）

---

## [3.79.8-rc10] - 2026-04-03

### Fixed
- **Binance 合約 / 持倉安全檢查**：進一步處理 U 本位多資產下 **帳戶級 `availableBalance` 為 0** 但 **`totalMarginBalance` / `totalWalletBalance` 仍為正** 的情況，依序回退為保證金餘額、錢包餘額；若 WebSocket `v2/account.status` 合併後仍全 0，再請求 REST `/fapi/v2/account` 補全，避免誤判餘額為 0

---

## [3.79.8-rc9] - 2026-04-03

### Fixed
- **Binance 合約 / 持倉安全檢查**：U 本位**多資產保證金**模式下，僅累加各資產行的 `availableBalance`（USDT/USDC 等）可能為 0，但 REST/WS 帳戶根部的 `availableBalance` 仍正確；`GetAccount` 在資產行合計為 0 時回退帳戶級餘額，避免誤報「餘額 0」無法啟動 Bot

---

## [3.79.8-rc8] - 2026-04-03

### Fixed
- **Storage / MySQL / kline_files**：列名 `interval` 在 MySQL 中為保留字，對 `kline_files` 的 SQL **始終**使用反引號 `` `interval` ``（不再僅依 `dbType == "mysql"` 分支），避免 `Error 1064`（`near ', start_time, ...'`）及 K 線文件同步失敗

---

## [3.79.8-rc7] - 2026-04-03

### Added
- **API**：`GET /api/statistics/pnl/exchange` 對查詢區間設上限（90 天）；超出時將 `start_time` 截斷為 `end_time` 前 90 天，並在 JSON 中返回 `range_clamped`、`effective_start_time`、`effective_end_time`
- **i18n**：`error.invalid_time_range`（結束時間早於開始時間）

### Changed
- **Web UI**：全局儀表板與頂欄不再請求「自 2020 年 / 近 365 天」的按交易所盈亏，改為與後端一致的 **最近 90 天**（`constants/pnl.ts`）
- **Events**：`GetEventStats` 改為單次 SQL 聚合 severity 計數，減少往返；`/api/events/stats` 上下文超時由 10s 調整為 25s

---

## [3.79.8-rc6] - 2026-04-03

### Fixed
- **Storage / MySQL**：`system_settings` 與 `kline_files` 查詢中未對保留字 `key`、`value`、`type`、`interval` 加反引號，導致 MariaDB/MySQL 報 `Error 1064`（與 facev.app 日誌中「同步文件到數據庫失敗」「讀取 local_dev_mode 失敗」一致）；MySQL 路徑下改為正確引用列名
- **API**：補齊配置安全相關路由 `GET /api/config/security/status`、`POST /api/config/security/generate-key`（對應 Web UI 配置頁「安全」分頁與 `getSecurityStatus` / `generateMasterKey`），修復部署環境下 404

### Added
- **Web / 可觀測性**：Gin 中間件對單次請求處理耗時 ≥2s 額外輸出 `[GIN_SLOW]`（`logger.Warn` + Web 日志文件），便於對照瀏覽器 Network 中「等待服務器響應」與後端實際耗時

---

## [3.79.8-rc5] - 2026-04-03

### Changed
- **Web UI / i18n**：與 `zh-CN` 相同，將 `en-US` 靜態打入主包並加入 `resources`，離線（PWA）時中文、英文均可顯示；其餘語言仍按需加載，並以 `import.meta.glob` 排除 `zh-CN` / `en-US`，避免與靜態導入重複打入 lazy chunk

---

## [3.79.8-rc4] - 2026-04-03

### Changed
- **Web UI / PWA**：Workbox precache 排除動態語言包 chunk（`assets/xx-YY-*.js`），避免 Service Worker 安裝時批量預取所有語言；運行時仍按需加載當前語言（與 `i18n/config` 中 `resourcesToBackend` 一致）

---

## [3.79.8-rc3] - 2026-04-02

### Fixed
- **Storage / MySQL**：啟動時遷移 `system_metrics`、`daily_system_metrics`（原僅 SQLite `createTables` 會建表，MySQL 未建導致 `Table 'qt.system_metrics' doesn't exist`）；`SaveDailySystemMetrics` 在 MySQL 使用 `ON DUPLICATE KEY UPDATE` 替代 `INSERT OR REPLACE`

---

## [3.79.8-rc2] - 2026-04-02

### Fixed
- **Storage / MySQL**：網格買賣配對成交與 GORM `trades`（逐筆成交、`pn_l`）同庫時表名衝突，導致 `Unknown column 'pnl'`；MySQL 使用獨立表 `qm_paired_trades` 並補齊 `QueryDailyStatisticsByExchange`、`GetPnLBySymbol`、`GetPnLByTimeRange`、`GetActualProfitBySymbol`、`GetTotalBuySellQty` 等查詢走 `tradesTbl()`

---

## [3.79.8-rc1] - 2026-04-02

### Added
- **回測指標**：`CalculateMetrics` 依權益曲線採樣間隔推斷年化期數，修正波動率與夏普/索提諾的年化口徑；無成交紀錄時仍計算基於權益的收益與回撤類指標
- **網格優化器**：`OptimConfig` 支持 `validation_ratio`（時間序列末尾樣本外）、`fee_rate` / `slippage_ratio`；`OptimResult` 帶出 `hold_out_enabled`、`fee_rate_used`、`slippage_used` 與訓練/驗證指標；網格/贝叶斯/遗传均統一評估邏輯（GP/GA 用訓練集得分，最終最優按驗證集）
- **API**：`POST /api/optimizer/run` 校驗 `validation_ratio`

### Changed
- **GridStrategy**：`GetPositions` / `GetOrders` / `GetStatistics` 從 `SuperPositionManager` 聚合槽位與成交量

---

## [3.79.7-rc1] - 2026-04-02

### Added
- **配置 / AI**：支持多套「命名上游」`ai.upstreams` 与可选 `ai.default_upstream`；`news_monitor.ai_provider.upstream_ref`、`inspector.ai.upstream_ref`、各 `ai.modules.*.upstream_ref` 可引用命名上游；集中解析 `ResolveGlobalAI` / `ResolveInspectorAI` 等，Web 与智子巡检、市场解读等路径已接入；加密与导出脱敏覆盖 upstreams 内 api_key
- **Web UI**：配置页增加默认上游名与新闻分析 `upstream_ref` 表单项（中英 i18n）

### Changed
- **文档**：`docs/AI_UPSTREAM_PROFILES.md` 第 11 节与实现同步

---

## [3.79.6-rc21] - 2026-04-02

### Added
- **Web UI / Agent 聊天**：消息内图片支持点击全屏预览并用关闭按钮退出；生成视频支持放大模态播放、画中画按钮与下载（跨域失败时提示并新开标签页）

---

## [3.79.6-rc20] - 2026-04-02

### Changed
- **文档**：`docs/i18n/README.en.md` 与中文版结构对齐（三句话、对比表、简介与风险提示、完整特性与模组概览、Docker/源码快速开始、遥测与隐私、精简授权与联络）；移除过时 OpenSQT 起源与致谢段落；开发示例改为 `yarn dev`

---

## [3.79.6-rc19] - 2026-04-02

### Changed
- **文档**：根目录 `README.md` 强化价值主张（三句话、与常见方案对比表）、项目简介与风险提示措辞；去除授权段落重复句

---

## [3.79.6-rc18] - 2026-04-02

### Fixed
- **Web UI**：遥测开关读取 `localStorage` 时加入 try/catch，避免隐私模式或存储不可用导致整段初始化抛错；修正 PostHog 配置项注释

---

## [3.79.6-rc17] - 2026-03-29

### Added
- **统计**：在仓库主要 Markdown（README、docs、CONTRIBUTING 等）末尾增加阅读量像素；Web UI 在应用初始化时加载同源像素（与 `VITE_DISABLE_TELEMETRY` / `QUANTMESH_DISABLE_TELEMETRY` 一致，关闭遥测时亦不加载）

---

## [3.79.6-rc16] - 2026-03-26

### Changed
- **Web UI**：补全 Telegram Chat ID 说明文案的波兰语、泰语、乌克兰语、波斯语、乌尔都语、孟加拉语、他加禄语翻译（此前为英文占位）

---

## [3.79.6-rc15] - 2026-03-26

### Added
- **Web UI**：配置页 Telegram 区块在 Chat ID 输入框下增加多语言说明（如何发消息、`getUpdates` 取 `chat.id`、@userinfobot、群组 ID 等）

---

## [3.79.6-rc14] - 2026-03-26

### Fixed
- **通知**：Telegram 發送請求超時由 3 秒調整為 30 秒，避免跨網或官方 API 較慢時消息已送達但「測試連接」仍報 `context deadline exceeded`

---

## [3.79.6-rc13] - 2026-03-26

### Added
- **Web UI**：在 `/bots/:botId/config` 單 Bot 設置頁頂部增加說明條，提示當前僅配置該 Bot，並提供前往全局設置 `/config` 的鏈接；文案支持多語言

---

## [3.79.6-rc12] - 2026-03-26

### Fixed
- **Bot 啟動**：異步啟動失敗（如持倉安全檢查餘額不足）時，除飛書等通知外，`GET /api/bots/:id` 與列表接口返回 `last_start_error` / `last_start_error_at`；前端輪詢可立即結束並 Toast 展示原因，詳情頁頂部顯示錯誤條
- **日誌**：異步啟動失敗的應用日誌帶上交易對符號，便於「實時日誌」按關鍵字篩選命中

---

## [3.79.6-rc11] - 2026-03-24

### Changed
- **文檔**：根目錄 `README.md` 改為簡體中文；移除「專案來源／基於其他開源專案」之說明與 OpenSQT 致謝段落；繁體版移至 `docs/i18n/README.zh-TW.md`；同步多語 README 的語言導航連結

---

## [3.79.6-rc10] - 2026-03-24

### Fixed
- **存儲**：`storage.type: mysql` 時若 `storage.path` 誤填為 SQLite 路徑（如 `./data/quantmesh.db`），改為自動回退使用 `database.dsn`，避免將路徑當成 MySQL DSN 導致 `default addr for network './data' unknown`；服務狀態 API 同步按「有效 DSN」判斷是否已配置

---

## [3.79.6-rc9] - 2026-03-24

### Added
- **配置**：`ApplyDatabaseDSNFromEnv` — 啟動時在 `LoadDotEnvIfPresent` 之後應用 `QUANTMESH_DATABASE_DSN`（可選 `QUANTMESH_DATABASE_TYPE`）覆蓋 `database.dsn`，並在雙 sqlite 時同步 `storage.path`；自動生成的 `.env` 模板補充說明

---

## [3.79.6-rc8] - 2026-03-24

### Fixed
- **存儲**：`app_config` / `bot_configs` 文檔表缺失時自動幂等補建（`GetAppConfigDocument` 自癒、`MigrateYAMLToAppConfigDB` 前強制確保）；新增 `./quantmesh --repair-app-config-tables config.yaml` 與 `scripts/sql/sqlite_app_config_document_tables.sql` 便於線上手動修復

---

## [3.79.6-rc7] - 2026-03-23

### Fixed
- **測試**：NewsAPI 相關用例改為僅在 `NEWSAPI_INTEGRATION_TEST=1` 且設置 `NEWSAPI_TEST_KEY` 時執行，默認跳過；移除硬編碼 key，避免 CI/無外網環境隨機失敗

---

## [3.79.6-rc6] - 2026-03-23

### Fixed
- **Deribit**：`sendRequest` 改為官方要求的 `POST {base}/api/v2`（method 僅在 JSON-RPC 體內），避免錯誤拼成 `/api/v2/public/public/...` 導致 `11050 bad_request`
- **測試**：`TestSendRequestUsesSingleJSONRPCEndpoint` 用 httptest 鎖定路徑為 `/api/v2`

---

## [3.79.6-rc5] - 2026-03-23

### Fixed
- **交易所測試**：各 `client_test` 中數量精度改為「不得為負」（合約整數張時可為 0）；Kraken 測試用合法 base64 secret、`ContractInfo` 數值字段與 API 對齊；KuCoin/MEXC/Phemex 等適配器與前述輪次一致
- **Bitfinex**：`GetName` 顯示為 `Bitfinex`
- **CoinEx**：僅在 API 返回有效精度/幣種時覆蓋默認值
- **Deribit**：`NewAdapter` 不再強制先 `Authenticate`（公共 `get_instruments` 無需密鑰）
- **Huobi**：`contract_size` JSON 兼容數值；獲取合約失敗時從 `contractCode` 補全基礎/報價資產

---

## [3.79.6-rc4] - 2026-03-23

### Fixed
- **XT.COM**：`/v4/public/symbol` 的 `result` 為 `{ symbols: [...] }`，修正 `GetSymbol` 解析；適配器僅在 API 返回有效精度/幣種時覆蓋默認值

---

## [3.79.6-rc3] - 2026-03-23

### Fixed
- **測試**：`MockGridExchange` 實現 `position.IExchange` 全量存根，避免嵌入 nil 接口導致 `GetAccount` 等調用 panic（`TestGridStrategy_Delegation`）
- **測試**：`MockRiskExchange` 覆蓋 `GetName` / `StopKlineStream`，避免嵌入 nil `exchange.IExchange` 時 panic（`TestRiskMonitor_IsTriggered`）

---

## [3.79.6-rc2] - 2026-03-23

### Fixed
- **零參與自動遷移後二次啟動**：`config.yaml` 已歸檔且磁盤上無 YAML 時，啟動時先按 `QUANTMESH_SQLITE_PATH`（默認 `./data/quantmesh.db`）從主庫 `app_config` 加載配置，避免誤走「最小化向導」路徑
- **測試**：`MigrateYAMLToAppConfigDB` 簽名變更後更新 `storage` 單元測試

### Changed
- **.gitignore**：忽略 `config.yaml.migrated.*.bak` 歸檔文件

---

## [3.79.6-rc1] - 2026-03-23

### Added
- **主配置數據庫化（Phase A）**：主庫 SQLite/MySQL 新增 `app_config`、`app_config_history`、`bot_configs`、`bot_config_history` 表；`--migrate-app-config` 將 `config.yaml` 與 `bots/*/config.yaml` 寫入庫；啟動時若 `app_config` 有快照則優先 `LoadConfigFromJSON` 覆蓋（`QUANTMESH_USE_APP_CONFIG=0` 可禁用；重遷移需 `QUANTMESH_MIGRATE_APP_CONFIG_FORCE=1`）
- **config**：`DecryptSensitiveFields`、`LoadConfigFromJSON` 供 DB 快照與 YAML 共用解密與校驗

---

## [3.79.5-rc6] - 2026-03-23

### Added
- **文档**：新增 [主配置数据库化设计文档](docs/config-database-design.md)（`app_config` JSON 文档模型、数组与迁移策略、与 `system_settings` 过渡期关系）

---

## [3.79.5-rc5] - 2026-03-22

### Changed
- **i18n**：为 K 线周期选择器 `intervalSelector` 补全 21 种语言的翻译

---

## [3.79.5-rc4] - 2026-03-22

### Fixed
- **K线周期选择器选中态不明显**：K线深度页时间按钮（1m/5m/15m 等）选中后样式不够明显。现采用 Apple HIG 风格的 Segmented Control：胶囊轨道 + 白底阴影选中态，字重与颜色层次清晰可辨

---

## [3.79.5-rc3] - 2026-03-22

### Fixed
- **存储不可用时 Bot 无法启动**：当 storage 服务未初始化时，`isBotEnabledInDB` 直接返回「已禁用」且不读文件，导致 EnableBot 写入 `bot_states.json` 后 StartBot 仍拒绝启动。现改为 storage 为 nil 时也尝试 `isBotEnabledFromFile`，与 `saveBotStateToDB` 的写入逻辑对应。

---

## [3.79.5-rc2] - 2026-03-22

### Removed
- **CD 飞书通知**：移除 GitHub Actions CD workflow 中的 Release 成功后飞书 Webhook 通知

---

## [3.79.5-rc1] - 2026-03-22

### Added
- **Bot 列表按交易所、币种筛选**：`/bots` 列表页新增交易所、币种下拉筛选，可快速定位指定交易所或交易对的 Bot

---

## [3.79.4-rc2] - 2026-03-22

### Fixed
- **bots/create 返回 503**：當存儲服務（storageService）初始化失敗時，配置管理器（configManager）未設置到 Web，導致 `POST /api/bots/create` 返回 503。現改為在 Web 服務器啟動時即設置 configManager，與 storageService 脫鉤，避免該問題。

---

## [3.79.4-rc1] - 2026-03-22

### Added
- **K 線 API 無 Bot 支持**：`GET /api/klines` 在未啟動對應交易對 Bot 時，可通過 `exchange`+`symbol` 參數使用公開 API 拉取主流幣 K 線（如 Binance 無需 API 密鑰）
- **全局 K 線深度菜單**：側欄新增「K線深度」入口，全局模式下可先選幣種再查看 K 線圖表，無需進入某個 Bot

### Changed
- **exchange**：新增 `NewExchangeForPublicKlines`，支持 Binance 公開 K 線查詢
- **web**：`getKlines` 在 provider 為空時嘗試創建公開數據適配器

---

## [3.79.3-rc2] - 2026-03-22

### Changed
- **配置保存选项弹框逻辑**：仅在修改交易参数（网格、方向、手数等）时弹出「取消委托/平仓」选项；修改全局配置（交易所 key、app、ai 等）时直接保存，不再弹框
  - 通过 `previewConfig` 的 diff 判断变更路径，仅 `trading.*` 变更才展示保存选项模态框
  - 新增 `hasTradingParamChanges` 工具及单元测试

---

## [3.79.3-rc1] - 2026-03-22

### Added
- **價差監控 UI 啟用與配置**：價差監控可在頁面直接啟用，無需編輯 config.yaml
  - 新增 `GET/PUT /api/basis/config`，配置寫入數據庫並覆蓋 config.yaml
  - 支持動態啟停，無需重啟服務
  - 價差監控頁在服務未啟用時展示配置表單（啟用開關、檢查間隔、監控交易對），可一鍵保存並生效

### Changed
- **系統設置提供者接入**：存儲適配器現實現 SystemSettingsProvider，供價差監控等模組從數據庫讀寫配置
- **價差監控初始化**：改用 BasisMonitorController，啟動時合併數據庫與 config.yaml 的配置

---

## [3.79.2-rc4] - 2026-03-22

### Fixed
- **K线文件页面 503 错误**：当 K 线收集器未初始化时，`GET /api/kline-files` 不再返回 503
  - 新增 `monitor.ListKlineFilesFromDir`，在收集器未启动时从 `./data/kline` 目录扫描并返回文件列表
  - 下载接口在收集器为 nil 时使用默认目录 `./data/kline` 提供文件下载
  - 需 storage 服务可用；若两者皆未就绪则仍返回 503 并提示「K线收集器未初始化且存储服务未就绪」

---

## [3.79.2-rc1] - 2026-03-21

### Added
- **Bot 列表卡片显示创建与停止时间**：每个 Bot 卡片展示创建时间；若当前为已停止状态，则额外展示停止时间
  - 后端 `BotResponse` 新增 `stopped_at` 字段，从 `bot_states` 表或 `bot_states.json` 文件读取
  - `BotManager.GetStoppedAt` 支持数据库与文件 fallback

### Changed
- **Bot 列表页 Apple 风格重设计**：按苹果设计总监标准重构卡片与布局
  - 卡片：圆角 2xl、柔和阴影、悬停微动效
  - 时间信息：创建时间与停止时间独立展示，层次清晰
  - 总投入汇总区：圆角 xl、浅色背景
  - 强平价文案国际化（`botList.liquidationPrice`）

---

## [3.79.1-rc4] - 2026-03-21

### Fixed
- **配置界面无法添加 OKX 等交易所**：修复配置页交易所 API 选项卡仅显示 6 个交易所（binance/bitget/bybit/gate/edgex/bit）的问题
  - 新增 `webui/src/constants/exchanges.ts` 集中维护与后端 factory 一致的 25 个交易所列表
  - Configuration、SymbolManager 改用完整交易所列表，支持 OKX、Huobi、KuCoin、Kraken 等
  - 为 Bitget/OKX/KuCoin 在配置页增加 Passphrase 输入框
  - 补全 zh-CN、en-US 的交易所名称 i18n

---

## [3.79.1-rc3] - 2026-03-21

### Changed
- **配置页 UX 优化**：底部新增「保存更改」按钮，方便长页面快速保存；保存成功通知改为右上角可关闭的 toast

---

## [3.79.1-rc2] - 2026-03-21

### Fixed
- **市場情報 500 錯誤**：修復恐慌貪婪指數 API 解析失敗導致 HTTP 500
  - Alternative.me API 返回 `data` 為數組、`value`/`timestamp` 為字串，原代碼按單對象和數字解析導致 JSON 解碼失敗
  - 調整 `GetFearGreedIndex` 以正確解析實際 API 格式，新增單元測試驗證

---

## [3.79.0-rc1] - 2026-03-14

### Fixed
- **修復開倉管理雙重響應 Bug**：Bot 未運行時，`getOpeningControlStatus` API 不再同時返回 404 錯誤和降級數據
  - `getOpeningControlRuntimeAndController` 在找不到運行時時不再發送 HTTP 響應，僅返回 false
  - 允許調用者決定如何處理（例如從配置文件讀取降級數據）

### Added
- **震荡分析页面**：新增主菜单「震荡分析」页面，根据所选币种与时间范围（12h/24h/72h/7d）计算震荡强度指数与网格友好指数
  - 震荡强度指数（Shake Strength）：衡量价格偏离中线的程度，>1.5% 波动大、0.5%~1.5% 适合网格、<0.5% 太死水
  - 网格友好指数（Grid Friendly）：衡量上下面积对称性，≥0.7 优质震荡、0.4~0.7 一般、≤0.4 假震荡
  - 基于约 100 根 K 线计算，给出网格适合度建议与参考价格间隔
  - 支持 zh-CN、en-US、zh-TW 国际化

---

## [3.78.0-rc1] - 2026-03-14

### Added
- **存储类型选择（SQLite / MySQL）**：支持在设置中切换数据存储类型
  - 选择 SQLite 时显示「数据库文件路径」输入框
  - 选择 MySQL 时显示「MySQL 连接字符串 (DSN)」输入框
  - 线上环境推荐使用 MySQL，无需 SQLite 文件
  - MySQL 可留空 DSN 以使用 Database 配置中的 DSN

### Changed
- 服务状态页「数据存储」标签改为通用显示（不再硬编码 SQLite）
- 配置默认值：MySQL 类型时 storage.path 可留空

---

## [3.77.0-rc2] - 2026-03-13

### Added
- **做空网格 + Call 期权对冲**：期权对冲现支持做空网格场景
  - 适配器 `FetchPositions` 按网格方向拉取：LONG 拉 Put，SHORT 拉 Call
  - 覆盖率计算支持 Call 多头（delta 为正，对冲短仓）
  - 展期建议：做空时推荐 OTM Call（行权价高于现价），做多时推荐 OTM Put（行权价低于现价）
  - 配置支持 `option_hedge.direction` 或从 `grid.direction` 自动推断
  - 前端期权对冲面板根据方向显示「Put 保护」或「Call 保护」

---

## [3.77.0-rc1] - 2026-03-13

### Added
- **外部期权对冲模式（Put + 单向做多网格）**：支持用户在币安/Deribit 等平台买入看跌期权，在 QuantMesh 运行单向做多网格，实现保护性对冲
  - 新增 `option` 包：`OptionHedgePosition`、`CoverageSnapshot`、`RollSuggestion` 数据模型
  - 新增 Binance/Deribit 期权 API 适配器，统一拉取 Put 仓位
  - 新增覆盖率计算引擎（名义覆盖率、Delta 覆盖率、DTE 告警）
  - 新增展期建议引擎与执行记录 API
  - 新增 `GET/POST /api/v2/bots/:id/option-hedge/*` 接口
  - 风控配置新增 `option_hedge` 段：`target_coverage_ratio`、`min_coverage_ratio`、`dte_warning_days`
  - 前端 Bot 风控页新增「期权对冲」面板，支持同步仓位、查看覆盖率、加载展期建议、记录展期
  - 中英文 i18n 支持

---

## [3.76.0-rc27] - 2026-03-13

### Fixed
- **持倉安全性檢查失敗（API 空響應）**：當 Binance API 返回空響應（`<APIError> rsp= `）時，錯誤信息現附加排查建議（網絡/地區限制、API Key 與 testnet 不匹配、IP 白名單等）
- **常見問題文檔**：新增 Q22「持倉安全性检查失败，獲取帳戶信息失败」的故障排查說明

### Changed
- **safety 測試**：MockExchange 補全 `GetMarketType` 實現，新增 `TestAccountAPIErrorHint` 單元測試

---

## [3.76.0-rc26] - 2026-03-13

### Added
- **Bot 列表標籤與信息**：Bot 列表卡片新增創建時間、是否對沖、網格方向等標籤
  - 創建時間：顯示 Bot 創建時間（新建 Bot 自動記錄，舊 Bot 無則不顯示）
  - 對沖組：若 Bot 屬於對沖組，顯示「對沖組「組名」」標籤
  - 網格方向：顯示做多/做空/雙向標籤（LONG/SHORT/BOTH）
  - 後端 BotResponse 新增 `created_at`、`hedge_group_name`、`direction` 字段
  - BotConfig 新增 `created_at` 字段，創建 Bot 時自動寫入

---

## [3.76.0-rc25] - 2026-03-13

### Fixed
- **單 Bot 創建「該交易對已存在 Bot」**：僅當同交易對有**運行中**的 Bot 時拒絕創建；若僅有已停止的 Bot，允許創建新 Bot（同一交易對可存在多個 Bot 配置，僅一個可運行）
- 更新 `error.bot_symbol_conflict` 文案，明確為「已有 Bot 在運行時不能創建」
- 更新 `MigrateToBots` 註釋，說明允許多 Bot 配置、僅運行時衝突才拒絕

---

## [3.76.0-rc24] - 2026-03-13

### Fixed
- **對沖組創建「該交易對已存在 Bot」**：僅當同交易對有**運行中**的 Bot 時拒絕創建；若僅有已停止的 Bot，允許創建對沖組（會替換同 ID 的舊 Bot）

---

## [3.76.0-rc23] - 2026-03-13

### Added
- **已停止 Bot 的概覽持倉**：停止的 Bot 概覽頁仍顯示該交易對在交易所的持倉（當前價、未實現盈虧、持倉量、倉位價值），並備註「可能非本 Bot 開倉」
  - 後端新增 `GET /api/positions/exchange-summary`，不依賴運行中的 Bot，直接從交易所查詢持倉
  - 前端 BotDetail 概覽在 Bot 停止時調用該 API 展示持倉，每 10 秒刷新

---

## [3.76.0-rc22] - 2026-03-13

### Changed
- **風控表單佈局**：Bot 創建嚮導、回測參數中，將「止損比例」「止盈觸發比例」緊挨「啟用風控」放置，三者作為一組；「趨勢過濾」移至其後獨立顯示

---

## [3.76.0-rc21] - 2026-03-13

### Added
- **Bot 創建頁利潤間距**：bots/create 頁面新增利潤間距（profit_spread）表單欄位，可與價格間隔解耦配置；不填或填 0 時使用價格間隔

---

## [3.76.0-rc20] - 2026-03-13

### Added
- **現貨網格做空+合約做多對沖**：支援現貨網格做空 + 合約做多對沖
  - 新增 `FuturesLongStrategy`：訂閱 `target_futures_long` 信號，在合約側開多/平多以對沖現貨網格做空持倉
  - `HedgeCoordinator` 支援 `PrimaryLeg=spot` 且 `Direction=SHORT`：監聽現貨做空持倉，發送 `target_futures_long`
  - 新增模板 `spot_grid_short_futures_long_hedge`，創建時 BotIDs=[spotID, futuresID]，現貨腿啟用 UseSpotMargin
  - 前端：對沖策略選擇器新增 `futures_long` 選項，支援「現貨網格做空+合約做多對沖」創建流程

---

## [3.76.0-rc19] - 2026-03-13

### Added
- **現貨網格+合約對沖**：支援現貨網格做多 + 合約做空對沖
  - 新增 `FuturesShortStrategy`：訂閱 `target_futures_short` 信號，在合約側開空/平空以對沖現貨網格持倉
  - `HedgeCoordinator` 支援 `PrimaryLeg=spot`：監聽現貨腿持倉變化，向合約腿發送 `target_futures_short`
  - `HedgeConfig` 新增 `PrimaryLeg` 欄位（futures/spot）
  - 新增模板 `spot_grid_futures_hedge`，創建時 BotIDs=[spotID, futuresID]
  - 前端：對沖策略選擇器新增 `futures_short` 選項，支援「現貨網格+合約對沖」創建流程

---

## [3.76.0-rc18] - 2026-03-12

### Added
- **做空網格現貨做多對沖**：支援合約做空網格 + 現貨買入持倉對沖
  - 新增 `SpotLongStrategy`：訂閱 `target_spot_long` 信號，買入/賣出現貨以對沖做空網格的上漲風險
  - `HedgeCoordinator` 根據 `HedgeConfig.Direction`：LONG 發 `target_spot_short`，SHORT 發 `target_spot_long`
  - `HedgeConfig` 新增 `Direction` 欄位，從合約腿繼承
  - 前端：對沖策略選擇器新增 `spot_long` 選項，新增「網格+現貨做多對沖」模板
  - 選擇 `spot_long` 時自動將方向設為做空，並顯示對應參數配置

---

## [3.76.0-rc17] - 2026-03-12

### Changed
- **對沖 Bot 創建流程優化**：創建「網格+現貨做空對沖」時
  - 將「交易方向」（做多/做空/雙向）移至網格參數最前面，先選方向再配網格
  - 做空或雙向網格時：對沖參數標題改為「僅網格做多時生效」，並顯示橙色提示說明現貨做空對沖僅適用於做多網格
  - 雙向網格時：提示對沖行為可能不符合預期

---

## [3.76.0-rc16] - 2026-03-12

### Fixed
- **存儲初始化失敗 no such column: bot_id**：修復舊版 `risk_check_history` 表（無 bot_id 列）導致 SQLite 存儲初始化失敗
  - `createTables` 中移除對 `bot_id` 的 CREATE INDEX，改由 `migrateRiskCheckHistoryTable` 在添加列後創建，避免舊表時報錯
  - 修復後 `storageServiceProvider` 可正常設置，統計接口可查詢數據庫

---

## [3.76.0-rc15] - 2026-03-12

### Fixed
- **開倉管理 symbol_not_found**：Bot 未運行時開倉管理頁面報 404
  - 狀態/配置 API 現支援從配置文件讀取（Bots 或 Trading.Symbols），Bot 停止時可查看與編輯開倉控制配置
  - 配置更新時同時持久化到 Bots 與 Trading.Symbols，兼容新舊配置結構
  - 前端：Bot 未運行時顯示「Bot 未运行」提示並禁用暫停/恢復開關

---

## [3.76.0-rc14] - 2026-03-12

### Added
- **關閉條件**：當滿足條件時自動平倉並停止 Bot
  - 目標盈利率：盈利率達到設定值時平倉並停止
  - 虧損限制：虧損率達到設定值時平倉並停止
  - Bot 風控面板新增「關閉條件」區塊，可獨立啟用並配置
  - 觸發時發布事件、寫入停止原因（關閉條件觸發）

---

## [3.76.0-rc13] - 2026-03-12

### Changed
- **趋势过滤与风控解耦**：启用趋势过滤（下跌趋势暂停开仓）可与启用风控分开设置，修改时无依赖关系
  - Bot 创建向导、回测参数、配置页：趋势过滤开关独立于风控显示
  - 文案调整：启用风控提示改为「启用后可设置止损、止盈」；趋势检测改名为「趋势过滤」以便明确区分

---

## [3.76.0-rc12] - 2026-03-12

### Fixed
- **已停止 Bot 重啟後自動運行**：修復重大 bug，停止過的 Bot 在系統重啟後不再自動啟動
  - 存儲不可用或查詢失敗時保守返回「禁用」，避免誤啟動
  - 存儲未啟用時新增 `./data/bot_states.json` 文件 fallback，確保停止狀態持久化
  - MySQL 用戶：新增 `bot_states` 表遷移（此前僅 SQLite 有），`SetBotState` 支援 MySQL 語法

### Test
- **bot_manager_test.go**：新增 `TestBotManagerIsBotEnabledInDB_StorageUnavailable`、`TestBotManagerBotStateFileFallback`

---

## [3.76.0-rc11] - 2026-03-12

### Fixed
- **TestGetBackups panic**：當 backups 為 nil 時避免 type assertion panic

---

## [3.76.0-rc10] - 2026-03-12

### Changed
- **Binance 合約 GetAccount 優先 WebSocket**：賬戶查詢優先使用 WebSocket API（v2/account.status），失敗時回退 REST，進一步降低 REST 調用

---

## [3.76.0-rc9] - 2026-03-12

### Fixed
- **Binance API 限流優化**：GetAccount/GetPositions 等賬戶類 REST 調用加限流與緩存，降低 -1003 Too many requests 觸發
  - 合約適配器：GetAccount 加 200ms 限流、5 秒緩存，WebSocket ACCOUNT_UPDATE 時失效
  - 現貨/槓桿適配器：GetAccount、GetPositions、GetBalance 加限流
  - 資金概覽 API：3 秒內重複請求返回緩存

---

## [3.76.0-rc8] - 2026-03-12

### Fixed
- **Bot 列表页停止行为**：列表页点击停止时与 Bot 详情页保持一致，弹出确认对话框询问「仅停止」或「停止并平仓」，避免误操作

---

## [3.76.0-rc7] - 2026-03-12

### Fixed
- **创建对冲组 503**：`POST /api/bot-groups` 在 `configManager` 未初始化时返回 503；现改为检查 `fileConfigManager`（与配置读写一致），在 Web 服务就绪后即可创建对冲组

### Added
- **网格+现货做空对冲参数**：创建「网格+现货做空对冲」时，步骤 3 新增现货腿参数配置：做空名义敞口比例、触发对冲阈值、再平衡间隔，支持用户自定义对冲行为

### Test
- **web/api_bots_test.go**：新增 `TestPostBotGroupCreateWorksWithFileConfigManagerOnly`，验证仅 `fileConfigManager` 时创建对冲组成功

---

## [3.76.0-rc6] - 2026-03-12

### Added
- **对冲单腿主动处置**：`BotManager` 新增单腿运行超时自动暂停开仓机制（默认 30 秒），避免对冲组长时间半边裸奔
- **对冲风险事件增强**：单腿超时触发 `risk_triggered` 事件（`issue=single_leg_running`、`action=pause_opening`），便于告警系统联动

### Test
- **bot_manager_test.go**：新增 `TestBotManagerAutoPausesSingleLegAfterGrace`，验证单腿超时后自动暂停开仓

---

## [3.76.0-rc5] - 2026-03-12

### Added
- **FIX 配置化（P2）**：`config.fix.enabled` 开关（預設 true），关闭时所有 FIX API 返回 503；`config.fix.heartbeat_timeout_sec` 心跳超时秒数（預設 120），支持按环境调整

### Test
- **web/api_fix_test.go**：`TestFixDisabledReturns503` 验证 FIX 关闭时 503；`TestFixHeartbeatTimeoutConfig` 验证可配置超时生效

---

## [3.76.0-rc4] - 2026-03-12

### Added
- **FIX 登出 API**：`POST /api/fix/sessions/logout` 支持主动登出 FIX 会话，将 `is_logged_on=false` 并清空内存绑定
- **FIX 管理页**：Web UI 新增 FIX 管理（`/fix`），会话列表与订单列表双 Tab，支持查看会话状态、最后心跳、主动登出；订单列表展示 ClOrdID、交易对、方向、状态、内部订单映射
- **FIX 管理 i18n**：`fixManagement` 与 `sidebar.fixManagement` 文案已接入中英等多语言

---

## [3.76.0-rc3] - 2026-03-12

### Added
- **FIX 会话绑定持久化**：`fixLogonSession` 将 `bot_id` 写入 `FixSessionState`，进程重启后可从存储恢复绑定，`resolveFixExecutionContext` 优先使用存储字段
- **FIX 会话超时失活**：心跳超过 120 秒未更新则标记 `is_logged_on=false` 并拒单，返回 `session heartbeat timeout`
- **FIX 审计与指标**：登录/新单/撤单/改单/超时均记录 logger 与 Prometheus 指标（`quantmesh_fix_session_logon_total`、`quantmesh_fix_order_total`、`quantmesh_fix_session_timeout_total`）

### Test
- **web/api_fix_test.go**：`TestFixLogonAndHeartbeat` 增加 BotID 持久化断言；新增 `TestFixSessionTimeout` 验证超时拒单与会话失活

---

## [3.76.0-rc2] - 2026-03-12

### Added
- **FIX 执行链路（单会话单 Bot）**：新增 FIX 登录/心跳/新单/撤单/改单 API，支持会话绑定 `bot_id` 并直接路由到运行中 Bot 的交易所实例执行
- **FIX 会话绑定管理**：新增会话到 `bot_id` 的绑定管理逻辑，支持同会话后续报文走同一执行 Bot

### Test
- **web/api_fix_test.go**：新增 `TestFixLogonAndHeartbeat`，覆盖 FIX 会话登录绑定与心跳更新

---

## [3.76.0-rc1] - 2026-03-12

### Added
- **FIX 持久化基础能力**：新增 `fix_session_states` 与 `fix_order_links` 表，用于 FIX 会话序号恢复与主订单到内部订单映射，支持后续 Acceptor/Initiator 双模式接入
- **FIX 存储接口扩展**：`storage.Storage` 新增 FIX 会话与订单映射读写接口（upsert/query/list），便于协议层与 API 层复用
- **FIX 查询 API**：新增 `GET /api/fix/sessions` 与 `GET /api/fix/orders`，支持按会话与订单状态查看 FIX 运行轨迹

### Test
- **storage/sqlite_test.go**：新增 `TestFixSessionStateCRUD`、`TestFixOrderLinkCRUD`，覆盖 FIX 会话状态与订单映射的增改查列表

---

## [3.75.0-rc4] - 2026-03-12

### Added
- **对冲组一致性巡检与状态输出**：`GET /api/bot-groups` 与 `GET /api/bot-groups/:id` 返回新增 `consistency` 字段（`status`、`alert`、运行/停止腿列表），支持识别 `single_leg_running` 场景

### Fixed
- **单腿运行事件告警**：当对冲组从双腿变为单腿运行时，`BotManager` 自动发布告警事件并记录 warning 日志；双腿恢复后发布恢复事件，降低“半边仓位裸奔”风险

### Test
- **bot_manager_test.go**：新增 `TestBotManagerWarnsOnSingleLegRunning`，验证单腿告警与恢复事件
- **web/api_bots_test.go**：新增 `TestGetBotGroupByIDIncludesConsistency`，验证组详情返回一致性巡检结果

---

## [3.75.0-rc3] - 2026-03-12

### Fixed
- **风控历史归属增强**：`risk_check_history` 新增 `bot_id`、`exchange`、`market_type` 字段并补充索引，风控检查记录可明确归属到 Bot，避免多 Bot 同交易对时历史混淆
- **风险历史查询支持 Bot 过滤**：`GET /api/risk/history` 与导出 `GET /api/export/risk-checks` 新增 `bot_id` 过滤参数，支持按 Bot 精准查看风控轨迹

### Test
- **storage/sqlite_test.go**：新增 `TestQueryRiskCheckHistoryByBotID` 验证按 `bot_id` 过滤
- **web/api_risk_history_test.go**：新增 `TestGetRiskCheckHistoryWithBotIDFilter` 验证 API 过滤生效

---

## [3.75.0-rc2] - 2026-03-12

### Fixed
- **Bot 归属与隔离增强**：订单存储新增 `bot_id` 并改为按 `(exchange, order_id)` 做唯一约束，修复同 `order_id` 在不同交易所/不同 Bot 场景下互相覆盖的问题
- **BotManager 并发安全**：为运行时 `runtimes` 读写加锁，修复并发启停/查询时可能触发的 map 竞态与崩溃风险
- **Bot Group 删除安全**：删除组前先逐个停止组内 Bot，避免配置删除后出现“孤儿腿”继续交易

### Test
- **bot_manager_test.go**：新增 `TestBotManagerConcurrentAccessNoPanic`，覆盖并发读写稳定性
- **storage/sqlite_test.go**：新增 `TestSaveOrderKeepIsolationByExchangeAndBotID`，验证同 `order_id` 跨交易所/Bot 隔离
- **web/api_bots_test.go**：新增 `TestDeleteBotGroupStopsRunningBotsBeforeRemove`，验证删除组时先停机

---

## [3.75.0-rc1] - 2026-03-12

### Fixed
- **PostOnly/ReduceOnly 全覆蓋**：修復策略層與平倉路徑未正確傳遞 PostOnly/ReduceOnly 的問題
  - `strategy/martingale.go`：開倉/加倉/平倉單補全 PostOnly、平倉補全 ReduceOnly
  - `strategy/dca_enhanced.go`：開倉/加倉/平倉單補全 PostOnly、平倉補全 ReduceOnly
  - `strategy/spot_short.go`：賣出/買回單補全 PostOnly
  - `position/close_manager.go`：限價平倉單啟用 PostOnly
  - `position/exchange_wrapper.go`：移除 PostOnly 硬編碼，改為透傳 req.PostOnly

---

## [3.75.0] - 2026-03-12

### Added
- **Bot Detail 当前委托 Tab**：在机器人详情页新增「当前委托」标签页，直接从交易所实时查询该交易对的全部开放委托，并标注哪些是本机器人管理的委托（`is_mine`）vs 未知来源委托
- **一键清理交易所委托**：新增「一键清理全部委托」功能按钮，一次性取消该交易对在交易所上的所有挂单，方便在异常情况下快速清盘
- **后端 API**：新增 `GET /api/orders/exchange-open` 直接查交易所开放委托；`POST /api/orders/cancel-all-exchange` 一键取消全部

---

## [3.74.7] - 2026-03-12

### Added
- **VolatilityIndicator 波動率指標組件**：新增 K 線圖波動率面板，展示 24h ATR%、上行/下行偏差、多空偏向及波動強度（Calm/Normal/Active/Extreme）；支持 24 種語言國際化

### Fixed
- **平倉委託價格保護（LONG + SHORT 雙向）**：波動/滑點導致實際成交價偏離網格價時，平倉委託價格現統一以實際開倉均價為基準計算，防止虧損出場
  - LONG：賣出價 = `max(slotPrice, AvgBuyPrice) + spread`
  - SHORT：買回價 = `min(slotPrice, AvgOpenPrice) - spread`

---

## [3.74.6-rc4] - 2026-03-12

### Fixed
- **SHORT 方向平倉買單價格未保證低於實際開空均價**：SHORT 波動/滑點時，若實際賣出價低於網格檔位價，原邏輯仍用 `slotPrice - spread` 計算買回價，可能高於成本導致虧損；現改為以 `min(slotPrice, AvgOpenPrice) - spread` 為基準，與 LONG 方向修復對稱

### Test
- **position/super_position_manager_test.go**：新增 `TestCloseOrderPriceBelowAvgOpenPriceForShort` 驗證 SHORT 方向修復

## [3.74.6-rc3] - 2026-03-12

### Fixed
- **平倉賣單價格未保證高於實際買入價（LONG）**：波動/滑點時，若實際成交價高於網格檔位價，原邏輯僅用 `slotPrice + spread` 計算賣單價，可能低於成本導致虧損；現改為以 `max(slotPrice, AvgBuyPrice) + spread` 為基準，確保賣出價始終高於實際買入均價

### Test
- **position/super_position_manager_test.go**：新增 `TestCloseOrderPriceAboveAvgBuyPrice` 驗證修復

## [3.74.6-rc2] - 2026-03-12

### Fixed
- **Bot 風控更新 400 Bad Request**：網格風控 `stop_loss_ratio` 等比例欄位由 `DecimalNumberInput` 傳入 string（如 "15"）時未轉為 number，Go 後端無法 unmarshal；現抽取 `normalizeGridRiskControlPayload` 統一將 string 轉為 float64，並正確處理 % 與 0-1 比例

### Test
- **gridRiskControlPayload.test.ts**：新增 `toRatio`、`normalizeGridRiskControlPayload` 單元測試

## [3.74.6-rc1] - 2026-03-12

### Added
- **通知渠道獨立開關 UI**：配置頁面為 Telegram、Webhook、郵件、釘釘、企業微信、Slack 各渠道新增啟用/關閉開關，與飛書一致；支持 24 種語言的國際化文案

## [3.74.5-rc1] - 2026-03-12

### Added
- **Bot 詳情風控標籤 - 網格風控展示與編輯**：Bot Detail 風控標籤新增「網格風控」區塊，展示並可編輯 stop_loss_ratio、take_profit_trigger_ratio、trailing_take_profit_ratio、max_grid_layers、trend_filter_enabled；支持運行時熱更新並持久化到配置文件
- **網格風控觸發止損時發送通知**：`super_position_manager` 觸發硬止損時發布 `EventTypeStopLoss` 事件，會觸發飛書/郵件通知（需在 `notifications.rules.stop_loss` 啟用）

## [3.74.4-rc2] - 2026-03-12

### Fixed
- **線上更改配置時 HTTP 500「配置管理器未初始化」**：`previewConfigHandler`、`updateConfigHandler`、`restoreBackupHandler`、`restoreConfigHistoryHandler`、`updateConfigYAMLHandler` 錯誤地檢查 `configManager`（cfgmgr），而該變量僅在 configStorage 初始化後才注入；實際配置讀寫使用 `fileConfigManager`，現改為檢查 `fileConfigManager`，與 `getConfigHandler` 一致

## [3.74.4-rc1] - 2026-03-12

### Added
- **Bot 詳情頁面優化**：持倉數量、當前倉位、實際占用資金等移至概覽標籤；風控標籤「啟用 Bot 獨立風控」區塊預設展開；新增「止損、止盈」標籤匯總展示 stop_loss/take_profit 訂單；實時日誌標籤進入時自動加載最新 50 條

## [3.74.3-rc1] - 2026-03-12

### Added
- **ClientOrderID 編碼訂單來源**：止損平倉單的 ClientOrderID 追加 `_SL` 後綴，幣安等交易所會原樣存儲並返回，可從訂單歷史/WebSocket 中解析 order_source；`utils.ParseOrderSource` 支持從任意 ClientOrderID 解析；WebSocket 訂單更新與 strategyMap 未命中時自動從 ClientOrderID 回填 order_source

### Test
- **utils/orderid_test.go**：新增 TestGenerateOrderIDWithSource、TestParseOrderSource、TestParseOrderIDWithSLSuffix

## [3.74.2-rc3] - 2026-03-12

### Fixed
- **storage 構建失敗 no required module provides package github.com/lib/pq**：移除 PostgreSQL (lib/pq) 依賴，PostgreSQL 存儲類型暫不支持，配置時返回明確錯誤提示使用 sqlite 或 mysql

### Test
- **storage/sqlite_test.go**：新增 TestPostgresUnsupported 驗證 postgres 配置時錯誤訊息

## [3.74.2-rc2] - 2026-03-12

### Fixed
- **Binance API 限流導致 quantmesh panic 崩潰**：當 GetAccount 因限流（-1003 Too many requests）失敗時，accountResult 可能為 `(*T)(nil)` 轉 interface{}，對其 reflect.Elem() 後調用 FieldByName 會 panic；現增加 IsValid/IsNil/Kind 檢查，避免對 zero Value 做 reflect 操作
- **position/super_position_manager.go**：獲取 AccountLeverage 時增加 IsNil() 與 Struct 類型檢查，避免 API 失敗時 reflect panic

### Test
- **position/super_position_manager_test.go**：新增 TestAdjustOrders_GetAccountFails_NoPanic、TestAdjustOrders_GetAccountReturnsNil_NoPanic 驗證修復

## [3.74.2-rc1] - 2026-03-12

### Changed
- **Bot 詳情實時日誌優化**：時間列改為簡短格式（HH:mm:ss）節省空間；日誌內容懸停顯示完整 tooltip；雙擊行可複製整條日誌到剪貼板

## [3.74.1-rc3] - 2026-03-12

### Fixed
- **CI 構建失敗 undefined: RocketTieredGridConfig**：將 RocketTieredGridConfig、RocketTier 類型定義從 bot_config.go 移至 config.go，解決 linux/amd64 CGO 構建時符號未定義錯誤

## [3.74.1-rc2] - 2026-03-11

### Changed
- 版本號升級

## [3.74.1-rc1] - 2026-03-11

### Added
- **網格+現貨做空對沖 Bot**：合約網格做多 + 現貨借幣做空對沖策略
  - 合約腿：單邊做多網格；現貨腿：現貨借幣做空（Binance Spot Margin）
  - 倉位關係：現貨做空 ≈ 網格名義敞口 × ShortNotionalRatio（預設 25%）
  - 觸發：網格滿 N 格（HedgeTriggerLayers，預設 3）後才開現貨空倉
  - HedgeCoordinator 監聽 OrderFilled 事件，計算目標空倉並發送 EventTypeHedgeSignal
  - spot_short 策略訂閱對沖信號，執行借幣/賣出或買回/還幣
  - 前端：對沖策略選擇器新增 spot_short 選項，新增 grid_spot_short_hedge 模板
  - 配置：`config.HedgeConfig` 支援 ShortNotionalRatio、HedgeTriggerLayers；BotConfig 支援 UseSpotMargin

### Test
- **strategy/hedge_coordinator_test.go**：新增 GetTargetSpotPosition、getFloat64、getInt、getString 單元測試

## [3.74.0-rc8] - 2026-03-11

### Fixed
- **智能開倉掛單 max_open_orders 未生效**：設置 `smart_order.max_open_orders=3` 後仍出現 10 個開倉委託；現每次 AdjustOrders 與 SmartOrderManager 定期檢查時，若開倉單數超過上限則動態撤銷最遠的委託單（做多撤高價買單、做空撤低價賣單）
- **FilterSlotsByMaxOpenOrders 做空取錯槽位**：做空時原取高價（最遠）槽位，現改為取低價（最接近當前價）槽位
- **SmartOrder 配置未傳遞到運行時**：SymbolConfig 新增 SmartOrder 欄位，BotConfigToSymbolConfig 與 symbol_manager 正確傳遞 SmartOrder 到 Trading 配置，確保 Bot 創建時設定的智能掛單參數生效
- **grid_auto_rebuild 日誌格式錯誤**：fmt.Sprintf 參數順序與格式符不匹配導致編譯失敗

## [3.74.0-rc7] - 2026-03-11

### Fixed
- **order_placed 仍報「ON CONFLICT clause does not match any PRIMARY KEY or UNIQUE constraint」**：根因是 createTables 曾創建 `CREATE INDEX idx_orders_order_id`（非 UNIQUE），遷移時因索引已存在而跳過創建唯一索引；現遷移會檢測並刪除非唯一/partial 索引後重建，createTables 改為直接創建 `CREATE UNIQUE INDEX`

### Test
- **storage/sqlite_test.go**：新增 `TestSaveOrderWithNonUniqueIndexMigration`，驗證非唯一索引遷移場景

## [3.74.0-rc6] - 2026-03-11

### Changed
- 版本號升級，用於發佈標籤

## [3.74.0-rc5] - 2026-03-11

### Fixed
- **Bot 啟動失敗「ON CONFLICT clause does not match any PRIMARY KEY or UNIQUE constraint」**：`order_placed` 等事件寫入 orders 表時，舊版遷移創建的 partial unique index 無法被 `ON CONFLICT(order_id)` 匹配；現遷移改為創建完整唯一索引，並在啟動時檢測並替換已有的 partial 索引，確保 SaveOrder upsert 正常

### Test
- **storage/sqlite_test.go**：新增 `TestSaveOrderUpsert`、`TestSaveOrderWithPartialIndexMigration`，驗證訂單 upsert 與 partial 索引遷移

## [3.74.0-rc4] - 2026-03-11

### Fixed
- **Bot Detail 保存參數時 500「配置管理器未初始化」**：`GET /api/config/json` 錯誤地檢查 `configManager`（cfgmgr），而該變量僅在 configStorage 初始化後才注入；實際配置數據來自 `fileConfigManager`，現改為檢查 `fileConfigManager`，與 `getConfigHandler` 一致

## [3.74.0-rc3] - 2026-03-11

### Fixed
- **Bot Detail 啟動失敗（bot_disabled_in_database）**：用戶通過 Web UI 停止後再次點擊啟動時，後端因數據庫中禁用標記導致 StartBot 失敗，但 API 已返回 202，前端輪詢 60 秒無果；現在 postBotStart 中先調用 EnableBot 清除禁用標記再異步啟動，確保啟動流程正常

### Test
- **api_bots_test.go**：新增 `TestPostBotStartCallsEnableBotBeforeStart`，驗證 postBotStart 在啟動前會調用 EnableBot

## [3.74.0-rc2] - 2026-03-11

### Fixed
- **MySQL 配置存儲初始化失敗導致 panic**：當 MySQL 連接失敗（如 Error 1449 definer 不存在）時，原邏輯會導致 nil 指針 panic；現增加防禦性 nil 檢查，並在 MySQL 失敗時自動回退到 SQLite，確保服務可正常啟動

### Test
- **config_mysql_test.go**：新增 `TestMySQLConfigStorage_InitializeConfigs_NilDB`，驗證 db 為 nil 時返回錯誤而非 panic

## [3.74.0] - 2026-03-11

### Added
- **全局持倉管理頁**：全局側邊欄新增「全局持倉」入口（`/global-positions`），匯總展示所有 Bot 的持倉情況、未實現盈虧；支持展開查看每個持倉的開倉委託與平倉委託；頂部卡片顯示總浮盈、總倉位價值、持倉對數；每 10 秒自動刷新
- **分批止盈止損規則**：每個持倉提供「止盈止損」入口，可同時設置多條條件規則；每條規則可配置觸發價格、委託價格（留空則市價）、賣出比例（全倉/1/2/1/3/1/4）、方向（止盈/止損）、平倉方式（限價/市價）；規則以 localStorage 持久化，前端每 5 秒輪詢當前價格，觸發後自動調用 closePositionsV2 執行平倉
- **後端部分平倉支持**：`ClosePositionConfig` 與 `ClosePositionsV2Request` 新增 `quantity_ratio` 參數（0~1），支持按比例平倉
- **positions/summary/all 補充 bot_id**：全局持倉彙總 API 響應中補充 `bot_id` 字段，方便前端直接跳轉至對應 Bot 看板

## [3.73.3] - 2026-03-11

### Added
- **訂單管理總價格與資金占用**：待成交與歷史訂單表格新增「總價格」（價格×數量）與「資金占用」（名義價值÷槓桿，即實際保證金）列；後端 API 返回 `leverage` 供前端計算；資金占用列標題帶 tooltip 說明

### Fixed
- **訂單管理「取消全部」報交易所不存在**：當無運行中的 bot 時，`exchangeGetterFunc` 返回 nil 導致「交易所 binance 不存在」。現改為優先從運行中 bot 獲取交易所，若無則從 `globalConfig` 按需創建，支持在 bot 未運行時也能取消訂單；批量/單筆取消 API 新增 `market_type` 參數

## [3.73.2] - 2026-03-11

### Fixed
- **智能掛單開關刷新後還原**：啟用 smartOrderEnabled 後刷新頁面又變關閉；根因是策略更新 API 未將新配置推送到運行中的 Bot，且 UpdateRuntimeTradingParams 僅在交易參數變更時才同步 Config。現策略更新後立即調用 UpdateTradingParams 推送配置，且運行時始終同步 Config（含 smart_order、風控等），確保刷新後正確顯示
- **智能掛單配置未多語系化**：補全 botDetail.strategy 下 smartOrderConfig、smartOrderDescription、smartOrderEnabled、maxOpenOrders、maxOpenOrdersHint、openOrderDistance、openOrderDistanceHint、smartOrderEffect 的 zh-CN / en-US 翻譯；保存策略後自動刷新 Bot 詳情

## [3.71.7] - 2026-03-09

### Fixed
- **對账歷史卡片與列表不一致**：對账頁面頂部「對账歷史」卡片原顯示運行時對账次數（重啟後歸零），與下方列表（數據庫記錄）不一致；現改為顯示數據庫中的對账歷史記錄數，與列表一致
- **對账 API 未傳 market_type**：對账狀態/歷史/聚合 API 請求現補充 `market_type` 參數，確保合約/現貨交易對能正確解析到對應的 PositionProvider，修復「本地持倉為 0 但對账記錄有差異」時 provider 錯配導致的顯示問題

## [3.71.3] - 2026-03-09

### Fixed
- **歷史訂單賣出單不顯示**：根因是 `orders` 表部分訂單 `exchange` 字段為空，前端篩選 binance 時被排除；`order_placed` 事件現補充 `exchange` 字段，新下單從創建時即正確寫入；線上已對 PAXGUSDT 等補全 `exchange='binance'`

## [3.71.0] - 2026-03-09

### Changed
- **前後端版本號同步**：main.go 與 package.json 統一為 3.71.0
- **Footer 版本號樣式**：版本號與版權聲明使用相同字體、顏色與字重
- **Footer 版本號 i18n**：版本資訊改為多語系 key `footer.versionInfo`，支援各語系

## [3.67.0-rc3] - 2026-03-09

### Fixed
- **Bot 啟動請求超時**：啟動 Bot 時需連接 WebSocket、獲取價格等耗時操作，同步阻塞導致請求超時（「Failed to load resource: the server」）；現改為異步啟動，POST 立即返回 202 Accepted，前端輪詢狀態直到運行或超時，避免長時間阻塞

## [3.67.0-rc2] - 2026-03-09

### Fixed
- **創建 Bot 後風控參數不可見**：創建 Bot 時填寫的網格風控（止損、止盈、趨勢檢測等）未寫入配置，導致建好後詳情頁看不到；現後端 `postBotCreate` 與 `postBotGroupCreate` 正確解析並保存 `grid_risk_control_*` 欄位到 BotConfig.GridRiskControl
- **Bot 詳情風控狀態未翻譯**：趨勢檢測、風控狀態的「啟用/禁用」顯示為 `COMMON.DISABLED` 等原始 key；為 `t('common.enabled')`、`t('common.disabled')` 增加 `defaultValue` 兜底，確保任何語言環境下均顯示正確譯文

## [3.67.0-rc1] - 2026-03-09

### Fixed
- **創建 Bot 頁價格/數量等無法輸入小數**：bots/create 頁面的價格間隔、訂單數量、買賣窗口、止損比例、止盈觸發比例等欄位改用 DecimalNumberInput，修復 Chakra NumberInput 輸入 "3." 時小數點丟失的問題；StrategyParamForm 策略參數的 number 類型同樣改用 DecimalNumberInput

## [3.65.0-rc10] - 2026-03-09

### Added
- **回測期末結算明細**：多策略回測報告新增「期末結算明細」章節，後端結構化欄位 `end_settlement`（liquidated、liquidation_price、liquidation_qty、liquidation_amount），一眼區分「估值收官」與「強平收官」；強平觸發時記錄價格/數量/金額供報告展示

## [3.65.0-rc9] - 2026-03-09

### Added
- **網格回測報告完整參數註明**：報告回測配置表現註明間距、格子數、單筆訂單大小、手續費率、風控-成交量倍數、風控-均線窗口、利潤間距（止盈）等；參數鍵轉為可讀中文標籤，手續費率以百分比顯示；網格策略（含風控對比）自動合併實際使用的參數

## [3.65.0-rc8] - 2026-03-09

### Added
- **回測報告做空持倉與期末净價值**：做空時持倉為負債（欠基幣），報告與前端現顯示「期末欠（基幣）」「倉位負債價值」；新增「期末净價值」（做多=USDT+持倉市值，做空=USDT-負債）；`computeEndPosition` 支援 SHORT 方向負持倉

## [3.65.0-rc6] - 2026-03-09

### Fixed
- **回測交易記錄時間戳穿越**：單策略交易記錄的 Timestamp 為毫秒，但 API 層用 `time.Unix` 當秒處理，導致頁面顯示「58116-06-07」等未來時間；修正為 `time.UnixMilli`，同步修正測試數據

## [3.65.0-rc4] - 2026-03-09

### Fixed
- **做空網格回測零交易**：`buildGridLevelsBySpacing` 從最低價往上構建檔位並受 `maxCount` 截斷，導致 SHORT 方向檔位全部集中在價格低位區間（如 60222–61552），而實際交易價格在 63000–67000，永遠不會上穿這些檔位開空。新增 `buildGridLevelsBySpacingFromHigh` 從最高價往下構建，確保做空檔位覆蓋高位區間；BOTH 方向不限制數量以覆蓋全區間
- **做空風控觸發方向反轉**：風控模擬器原固定以「價格低於均價 + 放量」觸發（針對做多），做空時應以「價格高於均價 + 放量」觸發（看漲對空頭不利）。`RiskSimulatorConfig` 新增 `Direction` 欄位，`Check` 方法根據方向翻轉觸發條件

## [3.65.0-rc3] - 2026-03-09

### Fixed
- **單向做空網格回測方向未生效**：前端 `normalizeParamsForApi` 僅保留數字參數，導致 `direction: "SHORT"` 被過濾；後端 `grid_adapter` 未支援 Direction、`gridParamsFromTask` 未傳遞。現前端保留字串/布林參數，後端新增 Direction 支援做空邏輯（價格上漲開空、下跌平空），報告正確顯示網格方向

## [3.65.0-rc2] - 2026-03-09

### Fixed
- **Bot 详情策略类型仅显示第一个**：列表页展示「网格 70% + DCA 30%」等多策略组合，详情页仅显示「网格交易策略」；现多策略时详情页以标签形式展示全部策略及权重，与列表一致

## [3.64.12] - 2026-03-09

### Added
- **回測風控對比顯示網格方向**：網格策略回測的風控對比區塊新增「網格方向」標示（開多/開空/雙向網格），便於區分不同方向的回測結果；前端與 Markdown 報告均支援

## [3.64.11-rc2] - 2026-03-09

### Added
- **回測交易記錄顯示交易後狀態**：每筆交易後記錄並展示當前持倉量、剩餘資金、持倉方向（LONG/SHORT/空）；線上查看、CSV/JSON 導出均含新欄位

## [3.64.11-rc1] - 2026-03-09

### Fixed
- **回測單向做多仍出現 SHORT 交易**：`shouldGenerateOrder` 原對所有方向均返回 true，未實際過濾；現 LONG 模式下無多頭持倉時不生成賣單、SHORT 模式下無空頭持倉時不生成買單；引擎層增加 PositionMode 防護，禁止平多後剩餘部分開空、平空後剩餘部分開多

## [3.64.10] - 2026-03-09

### Fixed
- **網格回測零交易**：原邏輯僅用相鄰 K 線收盤價判斷穿越，1 分鐘內很少波動 130+ USDT 導致零交易；現改為利用 K 線 High/Low 檢測檔位穿越，與實盤行為一致

## [3.64.9] - 2026-03-09

### Added
- **回测期末强制平仓**：多策略回测结束时强制平仓所有剩余仓位，确保最终权益为已实现盈亏；权益曲线追加平仓后终点；报告中明确标注「期末已强制平仓」；导出 CSV 时强制平仓交易标注为 `[期末强制平仓]`

## [3.64.8] - 2026-03-09

### Fixed
- **多策略回测交易导出 PnL 全为 0**：多策略模式导出时原使用 TickTrade（单笔成交），无 PnL 字段；现优先使用 CompletedTrades（成对平仓记录）导出，包含真实 PnL 与 Fee
- **策略权重显示 1% 而非 100%**：权重为 0-1 区间时现正确转为百分比显示（1 → 100%）；单策略时默认显示 100%
- **各策略胜率与总览不一致**：各策略表现表中的 WinRate、MaxDrawdown 原未从 RiskMetrics 同步，现正确填充
- **策略配置显示 map[]**：配置改为可读格式（如 grid_count=20, price_interval=0.5），空配置显示「（無）」

## [3.62.4-rc4] - 2026-03-08

### Fixed
- **回测交易记录下载无反应**：多策略/组合回测结果仅存于 `multi_result`，原导出接口只读 `Result.Trades` 导致 404；现支持单策略与多策略两种结果格式导出 CSV/JSON
- **各策略表现表格渲染异常**：多策略报告中表格行间多余空行导致 GFM 解析失败，表体显示为原始 markdown 文本；模板使用 `{{range .Strategies -}}` 去除空行
- **下载失败无提示**：导出失败时增加 toast 错误提示

## [3.62.4] - 2026-03-08

正式发布，整合 3.62.4-rc1 ~ rc3 的修复。

### Fixed
- **回测报告标签错误**：多策略回测结果中「手续费率」实际显示的是总手续费（USDT），标签改为「总手续费」
- **全面支持小数输入**：所有需小数的 NumberInput 改为 DecimalNumberInput
- **回测参数无法输入小数**：网格间距、单笔订单大小等支持小数点输入
- **Bot 详情跳转回测参数未完全填入**：grid_spacing、order_quantity、grid_count 正确预填

## [3.62.4-rc2] - 2026-03-08

### Fixed
- **全面支持小数输入**：所有需小数的 NumberInput 改为 DecimalNumberInput，确保能正常输入小数点
  - HybridStrategyConfig：子策略权重 (0–1)
  - OptimizerPage：初始资金、价格区间、订单量、lambda、最大迭代等
  - Configuration 网格风控：止损比例、止盈触发比例、追踪止盈比例
  - 保存前将百分比字符串转为数值

## [3.62.4-rc1] - 2026-03-08

### Fixed
- **回测参数无法输入小数**：网格间距、单笔订单大小等数字输入框无法输入小数点（如 3.5）
  - 后端为 grid_spacing、order_quantity 添加 Step: 0.01 支持小数
  - 前端 NumberInput 在 onChange 中保留字符串中间态（如 "3."），避免输入小数时丢失小数点
  - 提交前将字符串参数转为数字

## [3.62.3] - 2026-03-08

### Fixed
- **Bot 详情跳转回测参数未完全填入**：从 Bot 详情「前往回测」跳转时，URL 携带的 grid_spacing、order_quantity、grid_count 未正确填入表单
  - BotDetail.buildBacktestUrl 补充 grid_count 参数（来自 max_position_layers 或 buy_window_size + sell_window_size）
  - BacktestMenu 解析并应用 url grid_count 参数
  - loadConfigParams 改为合并而非覆盖，保留 URL 预填参数优先；API 返回的 price_interval 映射为 grid_spacing

## [3.62.1-rc1] - 2026-03-08

### Added
- **MySQL 8 支持**：新增 MySQL 8 数据库兼容性
  - 添加 MySQL 8 配置指南和验证报告
  - 更新 database/gorm.go 以支持 MySQL 8
  - 新增 docs/config/examples/config-mysql8-example.yaml 配置示例

### Fixed
- **登录认证流程**：修复登录页面 401 错误导致的刷新循环
- **回测系统**：改进回测报告生成器和任务管理器
- **应用安全**：添加运行时守卫 (appRuntimeGuards)
- **K线文件迁移**：优化 K线文件迁移逻辑

### Changed
- 清理旧的回测缓存文件
- 更新 WebUI 构建产物

## [3.61.3-rc1] - 2026-03-08

### Added
- **回测多策略组合**：新建回测时「多策略组合」可正常选中并保持
  - 修复切换多策略时只添加一个策略导致单选立刻回退到单策略的 bug，改为至少添加两个策略
- **多策略下每策略参数**：多策略模式下每个策略卡片内展示该策略参数（如网格的网格间距、格子数等）
  - 参数写入各策略的 config，与后端 TaskStrategy.Config 一致；单策略时仍使用底部全局参数表单

## [3.61.2-rc4] - 2026-03-08

### Fixed
- **登录页反复刷新**：为 `/login`、`/setup`、`/config-setup`、`/wizard` 增加运行时守卫，避免认证流程被 Service Worker 和后端探测抢跑干扰
  - 在登录类页面进入时主动注销已有 Service Worker，减少旧缓存和自动更新导致的反复 reload
  - 恢复 ConnectionStatusBanner 在认证流程页的首次后端探测延迟，避免与登录页初始化请求叠加
  - 开发环境禁用 PWA Service Worker，避免本地调试时登录页被 dev SW 反复接管
  - 新增 `appRuntimeGuards` 单元测试，覆盖认证路由识别与探测延迟逻辑

## [3.61.2-rc3] - 2026-03-07

### Fixed
- **回测页 i18n 不全**：修复 en-US/zh-CN 中重复的 `backtest` 键导致后者覆盖前者、BacktestMenu 翻译丢失的问题
  - 合并两处 backtest 对象，补全 BotBacktestDialog 所需键（executionCompleted、config、feeRate、fundingRate 等）
  - 为 de-DE 补全缺失的 backtest 键

## [3.61.2-rc2] - 2026-03-07

### Fixed
- **install.sh 静默模式**：修复 `select_language` 未正确接收 `--silent` 等参数的问题

### Changed
- 移除 footer 版本号显示

## [3.61.2] - 2026-03-07

### Changed
- **Bot 详情回测区重构**：移除弹窗式回测，改为跳转全局回测页并预填参数
  - 补全 botDetail 回测区 i18n（maxPositionValue、priceInterval、goToBacktest 等）
  - 展示更多参数：策略类型、利润间距、价格上下限
  - 点击「前往回测」跳转 `/backtest`，URL 携带 exchange、symbol、strategy、total_capital、grid_spacing、order_quantity 等
  - BacktestMenu 支持从 URL 参数预填表单

## [3.61.1-rc2] - 2026-03-07

### Fixed
- **停止并平仓顺序修复**：修复在停止 Bot 后再调用平仓接口导致 `Bot not found` 的问题
  - 调整 `Dashboard` 与 `BotDetail` 的流程为先平仓再停止，避免 runtime 被提前移除
- **策略运行态接口错误语义修复**：`/api/strategies/runtime` 在运行态不存在时不再返回 500
  - 对“未找到”场景返回 200 + 空策略列表，减少前端轮询期间的错误噪音

## [3.61.1-rc1] - 2026-03-07

### Added
- **install.sh 静默安装选项**：支持 `--silent` / `-s` / `--silent-upgrade` 参数
  - 跳过语言选择、配置确认等交互
  - 保留现有配置文件，升级二进制并自动重启服务
  - 适用于 CI/CD 或自动更新场景

## [3.61.0-rc4] - 2026-03-07

### Changed
- **版本号同步**：统一 main.go 与 webui/package.json 版本号
- **组件与 UI 改进**：Dashboard、Orders、Reconciliation、RiskMonitor、Logs、MarketIntelligence、KlineFilesManager、AITaskManager、Configuration、EventDetailModal、SystemMonitor 等组件优化

## [3.61.0-rc3] - 2026-03-07

### Fixed
- **Bot 详情页显示文案和判断逻辑**：修复显示"仓位价值"而非"实际占用资金"的问题
  - 修改 `GetPositionStatus` 返回 `total_actual_margin` 和 `leverage` 字段
  - 判断逻辑使用实际占用资金（保证金）而非仓位价值
  - Bot 详情页显示改为"当前实际占用资金"，仓位价值作为参考信息小字显示
  - 开仓管理表单标签改为"占用资金上限"，说明文字改为"限制实际占用资金（保证金）"

### Added
- **Bot 详情页新增回测 Tab**：在 Bot 详情页添加回测功能入口
  - 复用 `BotBacktestDialog` 组件，自动带入当前 Bot 的配置参数
  - 显示 Bot 的关键参数（占用资金上限、层数上限、价格间隔、每单金额）
  - 支持中英文翻译

## [3.61.0-rc1] - 2026-03-07

### Fixed
- **开仓管理资金限制逻辑**：修复限仓检查使用仓位价值而非实际占用资金的问题
  - 修改 `checkPositionLimit` 使用 `实际占用资金 = 仓位价值 / 杠杆倍数` 进行判断
  - 日志输出清晰显示实际占用资金、仓位价值和杠杆倍数
  - API 新增 `current_actual_margin_usdt` 和 `current_leverage` 字段
- **开仓管理层数配置丢失**：修复重启后 `MaxPositionLayers` 配置被重置为默认值的问题
  - 在 `normalizeSymbol` 中添加 `OpenPositionControl` 的继承和默认值处理
  - 未配置时从全局继承，全局未配置时默认为 8 层

## [3.60.0-rc5] - 2026-03-07

### Fixed
- **持仓对账以交易所为准**：当本地持仓 < 交易所持仓时，自动以交易所为准补齐本地持仓差额
  - 新增 `fillDeficitPositions`：将差额分配到距离当前价格最近的已填充槽位
  - 若本地无任何持仓槽位，触发完整持仓恢复（`initializeSellSlotsFromPosition`）
  - 不再仅记录警告并建议重启，实现真正的「以交易所为准」同步

## [3.60.0-rc3] - 2026-03-06

### Changed
- **i18n**：补全 `backtest.*` 等 56 个键的多语言翻译（24 种语言）

## [3.60.0-rc2] - 2026-03-06

### Added
- **停止确认对话框**：在 Bot 详情页和 Dashboard 点击「停止」时，弹出确认对话框
  - 可选「仅停止」或「停止并平仓」
  - 若选择平仓，支持市价/限价方式，限价可配置偏移、超时及超时自动重试为市价
  - 限价单提示「可能无法成交，需自行关注」

## [3.60.0-rc1] - 2026-03-06

### Added
- **Bot 列表卡片信息增强**：卡片展示间距（price_interval）、利润间距（profit_spread）、每单金额（order_quantity）、投入资金（total_allocated_capital）
- **总投入汇总**：Bot 列表顶部展示当前筛选下所有 Bot 的总投入金额

### Fixed
- **Bot 回测「无效的 Bot ID」**：修复路由参数名不一致（`:id` vs `botId`）导致 botID 为空的问题
- **回测弹窗关闭按钮**：回测运行中时「关闭」按钮不再禁用，可随时关闭弹窗

### Changed
- **i18n**：补全 `botList.priceInterval`、`profitSpread`、`orderQuantity`、`totalCapital`、`totalInvestment` 多语言（24 种语言）

## [3.59.0-rc3] - 2026-03-06

### Changed
- **Bot 唯一标识与同交易对多 Bot**：
  - 新创建的 Bot 使用 UUID 作为唯一 ID，URL 形如 `/bots/550e8400-e29b-41d4-a716-446655440000`
  - 允许同一交易对存在多个 Bot 配置（如旧的已停止 + 新建的），仅当有运行中的同交易对 Bot 时拒绝创建
  - 创建成功后直接跳转到新 Bot 详情页

### Fixed
- 修复「该交易对已存在 Bot」在旧 Bot 已停止时仍无法创建新 Bot 的问题
- **Bot 列表 UI**：已停止的 Bot 卡片使用灰色背景区分，运行中保持默认背景
- **i18n**：补全 `botList.backtest` 多语言翻译（24 种语言）

## [3.59.0-rc2] - 2026-03-06

### Added
- **Bot 创建向导增强**：
  - 第二步（交易对）、第三步（参数配置）展示当前标记价格与 24h 波峰/波谷，便于设置网格区间
  - 第四步（确认）展示完整参数：策略参数（网格数量、上下限、总金额等）、买单/卖单窗口
  - 新增 `GET /api/market/ticker` 市场行情 API（标记价、24h 高低），支持 Binance/Bitget/Bybit/OKX

## [3.59.0-rc1] - 2026-03-06

### Added
- **日志清理配置化**：系统级配置中新增 `log_cleanup` 设置
  - 可配置启用/禁用、执行时间（HH:MM）、保留天数、要清理的级别（默认 INFO/WARN）
  - 保留 ERROR/DEBUG 便于排查，清理后自动 VACUUM 回收空间
  - 在设置页「系统基础配置」中暴露，支持国际化

## [3.59.0] - 2026-03-05

### Added
- **Bot 回測系統**：實現完整的基於 paxg 專案專業級回測功能
  - **Tick 級別訂單撮合引擎**：實現基於價格路徑穿越檢測的訂單撮合（`backtest/tick_matcher.go`）
  - **多策略組合回測**：支援單 Bot 包含多個策略組合回測（`backtest/multi_strategy_engine.go`）
  - **歷史數據下載器**：整合幣安歷史數據下載器，支援從 data.binance.vision 下載 K 線與資金費率數據（`backtest/binance_downloader.go`）
  - **CSV 數據加載器**：支援 gzip 壓縮格式的 CSV 歷史數據加載（`backtest/data_loader.go`）
  - **策略實現**：實現 5 種回測策略（網格/DCA/馬丁格爾/趨勢/組合）（`backtest/strategies.go`）
  - **API 端點**：
    - `POST /api/v2/bots/:id/backtest` - 建立回測任務
    - `GET /api/v2/bot/backtest/:taskId` - 查詢任務狀態
    - `GET /api/v2/bot/backtest/:taskId/result` - 獲取回測結果
    - `DELETE /api/v2/bot/backtest/:taskId` - 刪除任務
    - `GET /api/v2/bots/:id/backtest/tasks` - 列出 Bot 的所有回測任務
    - `POST /api/v2/backtest/data/download` - 下載歷史數據
    - `GET /api/v2/backtest/data/info` - 獲取數據信息
    - `GET /api/v2/backtest/data/availability` - 檢查數據可用性
  - **UI 組件**：使用 Chakra UI 實現的 `BotBacktestDialog` 組件，支援實時進度顯示、權益曲線圖表、策略統計表格
  - **i18n**：補全中英文回測相關翻譯鍵

### Fixed
- **API 請求解析邏輯**：修復空請求體與無效 JSON 的區分邏輯
- **空策略列表檢查**：添加策略配置為空時的檢查與錯誤提示
- **進度回調不報告 100%**：修復回測完成時進度回調不報告最終進度的問題
- **除零保護**：添加 `CalculateEffectiveSpread` 函數的除零保護

## [3.58.0-rc4] - 2026-03-06

### Fixed
- **內存持續增長**：修復多處導致內存泄漏的問題
  - 事件處理循環：`Subscribe()` 在循環內每次調用會創建新 channel 導致嚴重泄漏，改為循環外訂閱一次
  - 程序退出時關閉 EventBus，釋放訂閱者 channel 與 dedup goroutine
  - SmartParamsService：價格/波動率緩存無過期淘汰，新增 `evictExpiredCache` 與訪問時刪除過期條目

## [3.58.0-rc3] - 2026-03-05

### Added
- **macro 包與相關文件**：修復 CI 構建，補齊 macro/、safety/factor_macro.go、web/api_macro.go
- **宏觀事件完善**：配置項、API 路由、前端 MarketIntelligence 組件與 i18n

## [3.58.0-rc2] - 2026-03-05

### Fixed
- **ReduceOnly 錯誤頻率優化**：降低「無持倉需清空槽位」重複告警
  - 新增槽位冷却期（2 分鐘）：同一槽位 ReduceOnly 失敗後短期內不再嘗試平倉，避免 5 分鐘內重複觸發
  - 解析失敗 fallback：`parseClientOrderID` 失敗時從 `ordersToPlace` 反推槽位價格並清空，避免因解析失敗導致槽位無法清空、持續重試
  - 日誌降級：ReduceOnly 錯誤從 ERROR 改為 WARN（系統會自動清空槽位，減少 AIPipe 告警噪音）

## [3.58.0-rc1] - 2026-03-04

### Added
- **宏觀事件預測市場信號**：接入 Polymarket Gamma REST API，追蹤戰爭、利率、匯率、監管、經濟衰退等宏觀事件
  - 新增 `macro` 包：`MacroEventFetcher` 定時拉取、`EventImpactClassifier` 事件分類與影響映射
  - 新增 `safety/factor_macro.go`：`MacroEventRiskFactor` 風控因子，可註冊到複合風控引擎
  - 配置 `macro_event`：啟用開關、拉取間隔、分類關鍵詞、過濾條件
  - API：`GET /api/macro/events`、`GET /api/macro/impact`
  - 市場情報頁新增「宏觀事件」標籤，展示預測概率與影響評估
  - `GetPolymarketMarkets` 優先使用 Gamma REST API（無需認證），回退 GraphQL

## [3.57.0-rc3] - 2026-03-04

### Fixed
- **啟動失敗錯誤提示**：BotList、BotDetail 的 handleStart 失敗時使用 API 返回的 errorKey 展示具體原因（如交易對衝突）
- **刪除按鈕**：對沖組內 Bot 懸停刪除按鈕時顯示 tooltip 提示「請先刪除對沖組」；點擊時 stopPropagation 避免觸發卡片導航
- **後端日誌**：Bot 創建/對沖組創建衝突、刪除被拒、刪除成功時增加 logger 記錄，便於排查

## [3.57.0-rc2] - 2026-03-04

### Fixed (P0)
- **衝突檢測區分**：創建 Bot 時，若交易對已被對沖組占用，返回明確錯誤 `error.bot_symbol_used_by_hedge_group` 並提示組名，不再僅顯示「交易對衝突」
- **創建對沖組衝突**：同邏輯，創建對沖組時若 futures/spot 已被另一對沖組占用，返回明確提示
- **BotList 對沖組標籤**：Bot 列表並行拉取 `getBotGroups`，對屬於對沖組的 Bot 顯示紫色「Hedge」badge
- **單個 Bot 刪除**：新增 `DELETE /api/bots/:id`，若 Bot 屬於對沖組則返回 403 禁止單獨刪除；前端 BotList 增加刪除按鈕與確認對話框
- **i18n**：所有 21 個 locale 補全 `error.bot_symbol_conflict`、`error.bot_symbol_used_by_hedge_group`、`error.bot_in_hedge_group_cannot_delete` 及 botList 刪除相關 key

## [3.57.0-rc1] - 2026-03-04

### Added
- **Bot 創建流程策略選擇重構**：Bot 創建嚮導從 3 步擴展為 5 步，支持策略選擇與配置
  - 後端：新增 `POST /api/bots/create` API，接受含策略配置的 BotConfig，替代前端直接改 config
  - 後端：config.go 新增 `BotGroup`/`HedgeConfig` 類型，Config 增加 `BotGroups` 字段
  - 後端：新增 BotGroup CRUD API（`POST/GET/DELETE /api/bot-groups`），支持跨市場對沖
  - 後端：新增 `strategy/hedge_coordinator.go` 和 `bot_group_manager.go`，實現對沖協調邏輯
  - 後端：`GET /api/strategies/templates` 返回預設組合模板（grid_trend/dca_martingale/futures_spot_hedge）
  - 前端：新增 `StrategyTypeSelector`、`StrategyPicker`、`StrategyParamForm` 組件
  - 前端：支持基礎策略、組合策略（多策略+權重）、對沖策略（合約+現貨 Bot 組）
  - i18n：所有 locale 新增策略選擇相關 key（~50 個）

## [3.56.3-rc2] - 2026-03-04

### Changed
- **啟動優化**：提前啟動 Web 服務（在事件中心後即啟動，不再等待 K 線收集器與插件），Web API 可更快就緒
- **K 線收集器按需創建**：僅為 Bots/Trading.Symbols 中實際使用的交易所創建適配器，減少無用交易所客戶端初始化
- **啟動耗時日誌**：新增 `⏱️ [啟動]` 階段耗時日誌（存儲、事件中心、Web API、K 線收集器、插件、總耗時），便於排查瓶頸

## [3.56.3-rc1] - 2026-03-03

### Added
- **盈亏诊断**：Statistics 页面新增「盈亏诊断」按钮，弹窗展示网格盈亏 vs 交易所盈亏对比、差异说明及订单统计；后端 `GET /api/statistics/pnl/diagnosis` 增强返回 `pnl_comparison`
- **待实现盈亏展示**：Statistics 汇总卡片与 Dashboard 总盈亏卡片增加「待实现盈亏」展示；后端 `GET /api/statistics` 新增 `unrealized_pnl` 字段
- **rdocs**：新增《网格盈亏与交易所盈亏的差异说明》，手续费文档增加相关链接

## [3.56.2-rc3] - 2026-03-03

### Fixed
- **i18n 补全**：补全 21 个 locale 的 525 个缺失键（aiInterpret、botRiskControl、backtest.paramHints、globalDashboard.closePositions/slotManager/smartOrder、newsAnalysis 等），en-US 补全 108 个键，zh-TW 补全 282 个键

## [3.56.2-rc2] - 2026-03-02

### Fixed
- **statistics.totalPnL 未翻译**：BotDetail 中 `t('statistics.totalPnl')` 改为 `t('statistics.totalPnL')`，与 locale 键一致
- **statistics 多语言补全**：21 个 locale 补全 `modeGlobal`、`modeSingleBot`、`exchangePnl`、`exchangePnlShort`、`exchangePnlTooltip` 等缺失键

## [3.56.2-rc1] - 2026-03-02

### Changed
- **restart_backend.sh → restart_api.sh**：重命名为 `restart_api.sh`，仅重启 API 后端，不编译前端（前端由 Vite 单独服务）；`start.sh` 新增 `--api-only` 选项

## [3.56.1-rc1] - 2026-03-02

### Added
- **保存配置前可选操作**：修改机器人/网格策略参数并保存时，弹出「保存前可选操作」对话框，支持勾选「撤回当前委托单」「平掉当前仓位」，按用户选择执行后再保存配置；确保撤单、平仓指令实际执行

## [3.56.0-rc2] - 2026-03-02

### Fixed
- **已停止 Bot 的仓位/风控**：后端 `getBotPositionStatus`、`getBotRiskControl` 支持已停止的 Bot，返回 200 而非 404；前端停止 Bot 时显示「停止交易的 Bot，没有仓位」，不再弹「获取仓位失败」toast

### Changed
- **策略参数提示**：改为「策略参数与资金分配在左侧菜单的策略配比中设置」
- **盈利管理、风控监控移至全局**：从 Bot 侧边栏移到全局菜单（`/risk`、`/profit-management`），旧链接 `/bots/:id/risk`、`/bots/:id/profit-management` 重定向到全局
- **Footer**：移除服务条款与隐私政策之间的竖线分隔符
- **新增**：`restart_backend.sh` 脚本，支持生产/开发模式快速重启后端

## [3.55.0-rc2] - 2026-03-01

### Changed
- **Bot 列表 UX 優化**：整張卡片可點擊進入詳情，Bot 名稱顯示為藍色鏈接樣式；啟動/停止按鈕點擊時不觸發導航

## [3.55.0-rc1] - 2026-02-15

### Added
- **Bot 概念重構**：系統從「交易對驅動」轉向「Bot 驅動」
  - 後端：新增 `BotConfig` 結構，`MigrateToBots()` 將舊 `symbols` 配置平滑遷移至 `bots`
  - 後端：新增 `BotRuntime`、`BotManager`，按 BotID 進行生命週期管理
  - 後端：新增 `/api/bots` 系列 API（列表、詳情、啟動、停止）
  - 前端：新增 Bot 列表頁 `/bots`、Bot 詳情頁 `/bots/:id`
  - 前端：頂部移除交易所/幣種選擇器，改為 StatusBar（全局視圖、返回全局）
  - 前端：側邊欄新增 Bot 列表入口，點擊 Bot 可進入工作區

## [3.54.2-rc1] - 2026-02-15

### Added
- **策略總覽優先**：導航改為策略維度優先，進入系統先看到所有策略運行概況
  - 新增 `GET /api/strategies/runtime/all` 聚合 API，返回所有幣種下所有策略的運行狀態
  - 新增策略總覽頁 `/strategy-overview`，展示所有策略卡片（狀態/PnL/持倉/資金），支持篩選與搜索
  - 新增策略詳情頁 `/strategy-detail`，展示單策略的持倉、訂單、統計與可視化
  - 側邊欄「策略總覽」置於全局監控首位
- **修復持倉 strategy 硬編碼**：`getPositionsSummaryAll` 從策略運行時獲取實際策略名稱，不再硬編碼 `"grid"`
- **Dashboard 去網格中心化**：Slots 矩陣與價格偏差僅在有 grid 策略時顯示

## [3.54.1-rc5] - 2026-02-12

### Fixed
- **401 未登錄時自動跳轉登錄頁**：API 返回 401 時自動跳轉至 `/login`，避免頁面顯示錯誤提示；`fetchWithAuth` 及 backtest/optimizer 共用此邏輯

## [3.54.1-rc4] - 2026-02-10

### Fixed
- **修復現貨交易對開倉管理/網格報 symbol_not_found**：開倉管理、網格上移/下移 API 現支援 `market_type` 查詢參數，按 `exchange:symbol:market_type` 精確查找運行時；前端開倉管理、配置頁網格操作傳入 `selectedMarketType`，現貨交易對（如 PAXGUSDT）可正常使用

## [3.54.1-rc3] - 2026-02-10

### Fixed
- **修復概覽頁「未運行」與「已啟動」狀態不一致**：判斷當前是否已啟動時區分 spot/future，避免選中現貨時顯示未運行但點擊啟動報「已在使用中」
  - 後端 `GET /api/status` 支援 `market_type` 查詢參數，按 `exchange:symbol:market_type` 精確查詢運行狀態；配置匹配時亦按 market_type 過濾
  - 後端 `GET /api/statuses` 列表 key 改為 `exchange:symbol:market_type`，現貨與合約不再互相覆蓋
  - 前端 `getSystemStatus` 傳入 `marketType`；Dashboard 拉狀態與匹配 isTrading 時均比較 `market_type`；GlobalDashboard 兜底拉單條狀態時傳入 `sym.market_type`

## [3.54.1-rc2] - 2026-02-10

### Fixed
- **修復現貨啟動誤啟合約**：`StartSymbol` 新增 `marketType` 參數，當前端傳入 `market_type=spot` 時優先啟動現貨配置，避免點擊現貨「啟動」時誤啟合約
- **修復現貨杠杆檢查錯誤**：`CheckAccountSafety` 對現貨市場跳過杠杆倍數檢查（恒為 1x），避免現貨啟動時因誤用合約 API 的杠杆數據而報「杠杆倍率太高」錯誤

## [3.54.1-rc1] - 2026-02-10

### Added
- **頂部菜單交易對選擇標明現貨/合約**：選擇交易所後的交易對下拉中每項顯示「現貨」或「合約」標籤，避免同名交易對混淆
  - SymbolContext 新增 `selectedMarketType` 並持久化；交易對選項使用複合 value（symbol::market_type）區分現貨與合約
  - Dashboard 起停交易、Orders/Positions/Reconciliation/Slots 的當前交易對匹配均按 exchange+symbol+market_type 精確匹配

## [3.54.0-rc8] - 2026-02-10

### Fixed
- **修復現貨 WebSocket 消息解析失敗**：`spot_websocket.go` 改用 `map[string]interface{}` 解析消息，兼容 Binance 推送的不同消息格式（miniTicker `e` 為字串、心跳/控制消息 `e` 為數字）。之前嚴格的 struct 解析導致所有消息都失敗，價格永遠收不到

## [3.54.0-rc7] - 2026-02-10

### Fixed
- **修復啟動/停止交易互相覆蓋 bug**：`SetSymbolEnabled` 新增 `marketType` 參數，按 `exchange + symbol + market_type` 精確匹配，避免啟動現貨時把合約的 enabled 狀態覆蓋（反之亦然）
  - `StartSymbol` / `StopSymbol` 調用 `SetSymbolEnabled` 時傳入 `marketType`
  - `StartSymbol` 第二次配置查找加入 `market_type` 精確匹配

## [3.54.0-rc6] - 2026-02-10

### Fixed
- **修復啟動/停止交易 API 未傳 market_type**：前端 `startTrading`/`stopTrading` 函數新增 `marketType` 參數；後端 handler 讀取 `market_type` query param 並用於精確查找 `statusBySymbol`
- **修復同名交易對啟動衝突**：`StartSymbol` 改為遍歷所有同名候選配置，自動啟動尚未運行的那個（如 BTCUSDT 合約已運行，再啟動 BTCUSDT 現貨不會報錯）
- 前端 `GlobalDashboard.handleToggleTrading` 傳入 `sym.market_type`

## [3.54.0-rc5] - 2026-02-10

### Fixed
- **修復啟動/停止交易對缺少 market_type 判斷**：`SymbolManager.runtimeKey` 從 `exchange:symbol` 改為 `exchange:symbol:market_type`，解決同名交易對（如 BTCUSDT 合約已運行時，BTCUSDT 現貨無法啟動）互相衝突的問題
  - `SymbolManager.Get`/`Add`/`Remove` 均支持 `market_type` 參數
  - `StartSymbol` 在找到配置後用 `market_type` 精確判斷是否已在運行
  - `StopSymbol`/`ClosePositions` 使用 `resolveMarketType` 推導正確的 market_type
  - `UpdateRuntimeTradingParams` 使用含 market_type 的 key 匹配運行時

## [3.54.0-rc4] - 2026-02-10

### Fixed
- **修復概覽頁同名交易對去重 bug**：同一交易所的 BTCUSDT 現貨和 BTCUSDT 合約會被錯誤合併為一個，因為 key 只用了 `exchange:symbol`
  - 後端：`makeSymbolKey` 改為 `exchange:symbol:market_type` 三段式 key
  - 後端：`SystemStatus` 新增 `MarketType` 欄位
  - 後端：`RegisterSymbolProviders` 支持傳入 `marketType`
  - 後端：`resolveSymbolKey` 支持 `market_type` 查詢參數，含向後兼容 fallback
  - 前端：`GlobalDashboard` 所有 key 更新為含 `market_type`，`pnlInfo` 查找加入 `market_type` 匹配

## [3.54.0-rc3] - 2026-02-10

### Fixed
- **修復現貨 WebSocket 連接失敗**：Binance 現貨 WebSocket 端點從 `stream.binance.com:9443` 改為 `stream.binance.com:443`（標準 HTTPS 端口），解決因 9443 端口被防火牆/代理阻擋導致 BTCU 等現貨交易對價格流啟動超時的問題

## [3.54.0-rc2] - 2026-02-10

### Fixed
- **修復交易對加載 bug**：切換市場類型（現貨/合約）後，`loadAvailableSymbols` 使用的是舊的 `market_type`（React state 異步更新問題），導致選「現貨」時仍拉取合約交易對，U 計價交易對無法顯示
- **交易對按計價幣分組**：Select 組件使用 `<optgroup>` 按計價幣（U / USDT 等）分組顯示，方便快速定位 U 計價零手續費交易對

## [3.54.0-rc1] - 2026-02-10

### Added
- **支持 United Stables (U) 計價幣**：新增對幣安 United Stables (U) 穩定幣的支持，可交易 BTC/U、ETH/U、SOL/U 等零手續費（Maker）交易對
  - 後端：`getBinanceSpotSymbols` 現貨交易對拉取支持 USDT + U 雙計價幣過濾
  - 後端：Binance Spot/Futures 適配器餘額檢測支持 U 資產
  - 後端：`symbol_manager` 餘額獲取改為動態 quote currency（使用 `GetQuoteAsset()`）
  - 後端：回測報告 `baseAssetFromSymbol` 支持 U 後綴解析
  - 後端：參數顧問 quote currency 校驗支持 U
  - 後端：Inspector 賬戶摘要 Currency 字段改為動態取值
  - 前端：新增 `utils/symbol.ts` 工具函數（`getQuoteAsset`/`getBaseAsset`）
  - 前端：Dashboard 所有貨幣單位顯示改為動態（不再硬編碼 USDT）
  - 前端：AIConfigWizard 餘額查詢支持 U/USDT/USDC/BUSD 多計價幣

## [3.53.1-rc1] - 2026-02-10

### Fixed
- **CI 修复**：移除 GitHub Actions CI 中的 ARM64 构建目标，修复因 ubuntu-latest (AMD64) 无法交叉编译 CGO ARM64 代码导致的 CI 失败问题

## [3.53.0] - 2026-02-10

### Added
- **網格策略增強（對標幣安）**：
  - **網格風控 UI**：配置頁交易對參數下新增「網格風控」區塊，可配置啟用、止損比例、止盈觸發比例、回撤止盈比例、最大持倉層數、預警時最多開倉單數、趨勢過濾；後端風控邏輯已存在，此前無 UI 暴露。
  - **價格範圍（軟限制）**：支持配置價格下限/上限；超出範圍時暫停新開倉，保留已有倉位的平倉單；槽位價格裁剪到 [price_low, price_high] 範圍內。
  - **觸發價格**：可設置觸發價，達到後才啟動網格（做多：當前價 ≤ 觸發價啟動；做空：當前價 ≥ 觸發價啟動）。
  - **網格模式**：支持等差（arithmetic）與等比（geometric）兩種網格間距；等比時 price_interval 為比例（如 0.005 表示 0.5%）。
  - **網格上移/下移**：配置項 grid_shift_step；新增 API `POST /api/grid/shift-up`、`POST /api/grid/shift-down`；配置頁提供上移/下移按鈕，可手動整體移動網格錨點並撤銷開倉委託。
  - **終止時全部平倉**：配置項 close_on_stop；策略停止時若啟用則自動執行全平倉。
- **後端**：`config.SymbolConfig` 與 `Config.Trading` 新增 price_low、price_high、trigger_price、grid_mode、grid_shift_enabled、grid_shift_step、close_on_stop；symbol_manager 合併上述字段到 localCfg；super_position_manager 實現觸發價檢查、價格範圍軟限制、等比網格計算、ShiftGrid 方法；symbol_manager 停止時若 close_on_stop 則調用 LiquidateAll。
- **前端**：TypeScript 類型補全（GridRiskControl、SymbolConfig 新字段）；配置頁新增價格範圍、觸發價、網格模式、終止時平倉、網格步長及上移/下移按鈕、網格風控卡片；24 語言 i18n 新增對應 key。

## [3.53.0-rc1] - 2026-02-10

### Added
- **交易面板/概览显示开仓暂停状态**：在交易面板（Dashboard）和概览（GlobalDashboard）页面中展示「暂停开仓」的醒目提示。
  - 后端 `SystemStatus` 新增 `opening_paused` 和 `pause_reason` 字段，`/api/status` 和 `/api/statuses` 接口自动返回开仓控制状态
  - 交易面板：当所选交易对处于暂停开仓状态时，显示橙色警告横幅，标明暂停原因（手动/定时/周期/限仓），并提供跳转至「开仓管理」的快捷入口
  - 概览页：在全局汇总区域下方显示暂停开仓的交易对计数提示，每个交易对卡片上也会显示橙色「已暂停开仓」标识
  - 支持全部 24 种语言的国际化翻译

## [3.52.2-rc4] - 2026-02-07

### Fixed
- **翻译修复**：修复编辑交易对时 `configuration.profitSpread` 和 `configuration.profitSpreadHint` 未翻译的问题，已在所有 24 个语言文件中添加相应翻译。

## [3.52.2-rc3] - 2026-02-07

### Fixed
- **订单管理交易对筛选修复**：修复订单管理页面在选择特定交易所和交易对时，仍显示其他交易所或交易对订单的问题。
  - 后端新增 `QueryOrdersWithFilter` 和 `CountOrdersWithFilter` 方法，支持按 `exchange` 和 `symbol` 筛选订单
  - 历史订单 API (`/api/orders/history`) 现在正确应用交易所和交易对筛选条件
  - 待成交订单 API (`/api/orders/pending`) 返回的订单信息中增加 `exchange` 和 `symbol` 字段

## [3.52.2-rc2] - 2026-02-07

### Fixed
- **持仓列表显示优化**：修复未持仓币种（如 BNB）不显示的问题。现在即使持仓为 0、盈利为 0，配置的币种也会显示在持仓列表中，保持表格高度一致，提升用户体验。

## [3.52.2-rc1] - 2026-02-07

### Added
- **交易对列表显示优化**：在交易对列表表格中新增「持仓安全检查阈值」列，显示每个交易对的 `position_safety_check` 参数值，方便用户查看和调整该参数。

### Changed
- **订单查询筛选增强**：订单历史查询和待成交订单列表支持按交易所（exchange）和交易对（symbol）进行筛选，提升查询灵活性。

### Fixed
- **開倉管理撤單增強**：修復暫停開倉時開倉委託單未撤銷的問題。在 `PauseOpening` 中增加異步強制撤單邏輯，直接從交易所獲取所有掛單並撤銷開倉方向的委託，解決本地狀態同步延遲導致的撤單不徹底問題。

## [3.52.1-rc2] - 2026-02-07

### Fixed
- **開倉管理翻譯修復**：補全 `common.delete` 翻譯（24 個語言）；將開倉管理中的 scheduleCard/addScheduleRule 術語由「定時規則」改為「重複規則」（Cron Rules），與實際功能（類似 crontab 的定時重複執行）一致。

## [3.52.1-rc1] - 2026-02-07

### Added
- **新聞分析品種開關（配置頁）**：在配置 → 新聞監控下新增「新聞分析品種」區塊，七個品種（BTC、國際金價、白銀、美股、ETH、SOL、DOGE）各有一個啟用開關；開啟的品種會按「AI 分析間隔」定時調用 AI 做預測，未開啟的品種可在新聞分析頁手動觸發。i18n：`newsAnalysisAssets`、`newsAnalysisAssetsDesc`（簡中/繁中/英文）。

### Fixed
- **新聞分析按品種返回**：後端 `GET /api/news/analysis?asset_type=` 補全 asset_type → symbol 映射（crypto_btc、commodity_gold、commodity_silver、stock_us、crypto_eth、crypto_sol、crypto_doge），切換白銀/黃金/ETH 等品種時正確返回該品種的 Analysis Summary 與評估結果。

### Changed
- **新聞分析頁**：品種按鈕文案改為 i18n（btc、eth、sol、doge 等）；無該品種分析結果時展示提示「該品種暫無分析結果，請手動觸發或啟用定時分析」。

## [3.52.0] - 2026-02-07

### Added
- **通知測試連接**：在通知配置頁面的每個通知渠道（Telegram、Webhook、Email、飛書、釘釘、企業微信、Slack）下方新增「測試連接」按鈕
  - 點擊按鈕會使用當前頁面上的配置向對應渠道發送一條測試通知
  - 發送成功/失敗會通過 Toast 即時反饋
  - 按鈕在必要配置項未填時自動禁用
  - 前端：`testNotification` API、i18n（中英文）、`Configuration.tsx` 測試按鈕 UI
  - 後端：復用已有 `POST /api/config/test-notification?channel=` 端點

## [3.51.0] - 2026-02-07

### Added
- **日盈虧拆解頁**：統計日曆支持點擊有數據的日期進入當日盈虧拆解
  - 後端：新增 `GET /api/statistics/daily/breakdown?date=YYYY-MM-DD&exchange=&symbol=`，按配置時區查詢當日訂單/成交/資金費/小時權益/每日快照，返回核心數據、計算步驟、最終等式、小時權益曲線、Top 成交
  - 存儲：`GetDailyTradesSummary`、`GetFilledOrderQtySumBeforeTime` 支持按日與時區聚合
  - 前端：日盈虧拆解頁 `/statistics/daily/:date`（核心數據表、四步計算卡片、最終等式、日內權益曲線、Top Trades），日曆格點擊導航；完整 i18n（dailyBreakdown.*，中英文）

## [3.50.0] - 2026-02-07

### Added
- **訂單來源標記**：在歷史訂單列表中新增「訂單來源」列，區分正常限價委託和止損平倉訂單
  - 正常委託（normal）：網格策略按價格間距正常下的限價單，顯示綠色標籤
  - 止損平倉（stop_loss）：風控觸發硬止損或策略止損時的平倉單，顯示紅色標籤
  - 後端：`storage.Order`、`position.OrderRequest`、`order.OrderRequest` 新增 `OrderSource` 字段
  - 數據庫：`orders` 表自動遷移新增 `order_source` 列，UPSERT 兼容舊數據
  - API：`/api/orders/history` 返回 `order_source` 字段
  - 前端：歷史訂單表格新增「訂單來源」列，完整 i18n 支持（中英文）

## [3.49.0] - 2026-02-07

### Added
- **開倉管理**：新增開倉管理模組，支持手動暫停開倉、限倉、定時規則、週期規則
  - 手動暫停開倉：一鍵暫停/恢復開倉，暫停時自動撤銷當前開倉委託（做多撤買單、做空撤賣單）
  - 限倉功能：當倉位價值或持倉層數達到上限時，自動暫停開倉並撤銷開倉委託
  - 定時規則：可配置在指定 UTC 時間執行暫停/恢復開倉，支持星期篩選
  - 週期規則：可配置開倉持續 N 分鐘、關倉持續 M 分鐘的週期性開關倉
  - 後端：`config.OpenPositionControl`、`position.OpeningController`、`web/api_opening_control.go`
  - 前端：開倉管理頁面（`/opening-control`）、完整 i18n 支持（中英文）

## [3.48.5-rc2] - 2026-02-07

### Fixed
- **修复非 Binance 交易所订单盈亏数据丢失**：交易所返回的已实现盈亏（RealizedPnL）未被正确捕获和存入数据库
  - **根因**：OKX、Gate.io、Bybit、Bitget 等交易所的 `OrderUpdate` 结构体缺少 `RealizedPnL` 字段，WebSocket 返回的盈亏数据在解析阶段即被丢弃
  - **二次丢失**：各适配器 `StartOrderStream` 中创建通用匿名结构体时也未包含 `RealizedPnL`、`Commission`、`CommissionAsset` 字段
  - 修复范围：Gate.io（`realised_pnl`）、Bitget（`totalProfits`）、OKX（`pnl`）、Bybit（`closedPnl`）均已正确解析
  - 所有交易所适配器包装层已补齐 `RealizedPnL`、`Commission`、`CommissionAsset` 字段传递

## [3.48.5-rc1] - 2026-02-07

### Added
- **AI 解读持久化与历史**：资金费率与价差监控页的「AI 解读」支持记住状态并列出历史
  - 点击「AI 解读」后离开页面再返回，自动恢复显示上次进行中或已完成的解读；进行中任务会继续轮询直到完成
  - 新增「历史解读」折叠列表，可按页面类型查看过往解读记录，点击可查看该次结果
  - 后端：市场解读任务写入 SQLite（`market_interpret_tasks` 表），新增 `GET /api/ai/market-interpret/latest?page_type=`、`GET /api/ai/market-interpret/history?page_type=&limit=`
  - 前端：挂载时请求最新一条并恢复展示；历史列表与选中查看结果；中英文 i18n（historyTitle、noHistory、status.*）

## [3.48.4] - 2026-02-07

### Added
- **当前持仓页「撤销所有委托买单」**：在持仓页标题旁新增按钮，可一键撤销当前交易对下所有委托买单；完整 i18n 支持（简体中文 / 繁体中文 / 英文 / 日文 / 韩文等）

## [3.48.3] - 2026-02-07

### Added
- **概览与交易面板显示当前币种杠杆**：在已选交易所和币种时展示杠杆倍数
  - 交易面板（Dashboard）：头部与币种/交易所/方向并列显示「杠杆 Nx」Badge，数据来自持仓汇总或交易所
  - 概览（GlobalDashboard）：当前持仓表格新增「杠杆」列，每行显示该币种杠杆
  - 新增 i18n：`dashboard.leverage`、`dashboard.leverageTimes`（简体中文 / 繁体中文 / 英文）

## [3.48.2-rc2] - 2026-02-07

### Changed
- **买单/卖单窗口滑块显示当前值**：滑块右侧显示当前选中的数值，便于确认配置

## [3.48.2] - 2026-02-07

### Changed
- **买单/卖单窗口大小改为滑块**：配置管理界面中，买单窗口大小、卖单窗口大小由数字输入框改为 1–100 范围滑块，并增加 10、20、30、50、100 快捷按钮

## [3.48.1] - 2026-02-07

### Added
- **新增利润间距（ProfitSpread）配置**：将网格间距和平仓利润目标解耦
  - 新增 `profit_spread` 配置字段，控制卖出价与买入价的价差
  - 不填或填 0 时默认使用 `price_interval`（完全向后兼容）
  - 例如：`price_interval=80`（网格间距 80），`profit_spread=100`（卖出价 = 买入价 + 100）
  - 支持主配置、Profile 配置、初始化向导中配置
  - 前端配置界面、交易对管理弹窗同步新增输入框
  - 完整 i18n 支持（简体中文 / 繁体中文 / 英文）

## [3.48.0-rc11] - 2026-02-07

### Fixed
- **修复交易参数热更新不生效的严重 Bug**：修改 `price_interval`、`order_quantity`、`buy_window_size`、`sell_window_size` 等参数后，运行中的 `SuperPositionManager` 内存中的数据不会同步更新，导致后续下单仍使用旧参数（如间隔从 200 改为 80 后，委托单仍按 200 间隔挂单）
  - 根因：`symbol_manager.go` 启动时通过 `localCfg := *baseCfg` 创建值拷贝，`SuperPositionManager` 持有此拷贝的指针，配置更新只修改了 `configManager.currentConfig`，未推送到运行时
  - 新增 `SuperPositionManager.UpdateTradingParams()` 方法，支持运行时更新交易参数
  - 新增 `SymbolManager.UpdateRuntimeTradingParams()` 方法，遍历所有运行时并推送最新配置
  - 在 `updateConfigHandler` 保存配置后自动调用热更新推送，确保参数立即生效
  - API 响应新增 `hot_updated` 字段，返回已热更新的交易对列表

### Added
- **实时价格范围计算**：配置页面新增「实时价格范围」面板
  - 根据当前市场价格、价格间隔和窗口大小自动计算买单/卖单的价格上下限
  - 显示当前价格、网格价格、锚点价格
  - 支持从运行时实时获取或从配置文件静态计算
  - 保存配置后自动刷新价格范围
  - 新增后端 API：`GET /api/config/price-range`
  - 完整 i18n 支持（简体中文 / 繁体中文 / 英文）

## [3.48.0-rc10] - 2026-02-07

### Fixed
- 修复 `symbol_manager.go` 中 `selectedProfile` 变量声明但未使用导致编译失败的问题

## [3.48.0-rc9] - 2026-02-06

### Added
- **配置页面新增「参数建议助手」**：在交易对参数设置区域新增可折叠的智能参数建议面板
  - 支持手动输入 Maker / Taker 手续费率，实时显示百分比换算
  - 支持「一键获取交易所费率」按钮，自动从交易所 API 拉取实际费率（Binance / Bitget，需配置 API Key）
  - 未配置 API Key 时自动回退到配置文件中的费率或行业默认值
  - 根据当前价格和手续费率自动计算：盈亏平衡间距、推荐的 price_interval 范围（最小/推荐/最大）、推荐的单笔订单金额范围
  - 显示当前已配置值是否在建议范围内（绿/橙/红标签提示）
  - 一键「应用推荐值」直接填入配置
  - 支持 Binance / Bitget / Bybit / OKX 多交易所价格获取
  - 新增后端 API：`GET /api/config/param-advisor`（参数建议）、`GET /api/config/exchange-fees`（交易所费率获取）
  - 完整的 i18n 支持（简体中文 / 繁体中文 / 英文）

## [3.48.0-rc8] - 2026-02-06

### Added
- **价差监控 & 资金费率页面新增「AI 解读」功能**：在现货-合约价差监控和资金费率页面底部新增 AI 市场解读按钮
  - 点击后自动收集当前页面数据（价差/资金费率）+ 最近 30 根 1 分钟 K 线 + 最近 16 根 15 分钟 K 线
  - 通过 Gemini API（启用 Google Search grounding）结合最新市场新闻和宏观经济形势进行综合分析
  - 使用异步任务机制，前端轮询获取结果，避免长时间阻塞
  - AI 输出 Markdown 格式的专业分析报告，包含市场概况、技术面分析、价差/费率分析、风险提示和操作建议
  - 新增后端 API：`POST /api/ai/market-interpret`（创建任务）、`GET /api/ai/market-interpret/:task_id`（查询状态）
  - 新增 `AIMarketInterpret` 通用组件，支持进度条、折叠/展开、错误提示
  - 完整的 i18n 支持（中文/英文）

## [3.48.0-rc7] - 2026-02-06

### Fixed
- **修复平仓委托总量超出实际持仓的 Bug**：当本地槽位状态与交易所实际仓位不一致时（存在"幻影"槽位），系统会为每个本地 FILLED 槽位都挂平仓委托，导致委托总量超出实际持仓。
  - 增强 `ForceSyncPositions`：新增 `trimExcessPositions` 方法，支持在交易所仍有持仓（非零）的情况下，修剪距离当前价格最远的多余幻影槽位，将本地持仓对齐交易所
  - 增强对账逻辑：当检测到 `本地持仓 > 交易所持仓 > 0` 时，自动调用 `ForceSyncPositions` 修剪多余槽位，而非仅记录警告
  - 此前系统仅在交易所仓位为 0 时才会同步清空本地状态，非零不一致只打日志不修复，导致幻影槽位长期残留

## [3.48.0-rc6] - 2026-02-06

### Added
- **对账页面新增「每日盈利增量」柱状图**：在聚合数据视图中新增一个直观的柱状图，展示每天/每周/每月的盈利变化量
  - 蓝色柱子表示每日预计盈利增量，绿色柱子表示每日实际盈利增量
  - 正值显示在零线上方，负值显示在下方，一目了然
  - 原有的累计盈利趋势图保留，标题改为「累计盈利趋势」以区分
  - 新增 i18n 翻译 key：dailyProfitChange, dailyEstimatedProfit, dailyActualProfit, cumulativeProfit, profitAmount

## [3.48.0-rc5] - 2026-02-06

### Fixed
- **历史订单统计数字不准确**：修复订单管理页"总订单数"和"今日订单数"始终受 API 返回条数限制（最多 200 条）的问题
  - 后端 `/api/orders/history` 新增 `total_count`（数据库真实总数）和 `today_count`（今日订单数）字段
  - 后端新增 `CountOrders` 方法，通过 `SELECT COUNT(*)` 从数据库获取真实订单总数
  - 前端统计卡片（今日订单数、总订单数）改为使用后端返回的真实数据，而非前端数组长度
  - 前端查询 limit 从默认 100 提升至 500，确保列表显示更多记录
- **修复多个 Go 编译错误**：补充缺失的包导入并修复变量遮蔽问题
  - `web/api_capital.go`：添加缺失的 `os` 包导入
  - `web/api_config.go`：添加缺失的 `time` 包导入
  - `web/api_news.go`：添加缺失的 `os` 和 `fmt` 包导入
  - `web/api_risk_check.go`：添加缺失的 `os` 包导入
  - `web/api_strategy.go`：修复局部变量 `config` 遮蔽 `config` 包名导致的类型错误，移除不存在的 `Priority` 字段引用

## [3.48.0-rc4] - 2026-02-06

### Fixed
- **修复 NewsAnalysisHistory 构建错误**：修复了 `NewsAnalysisHistory.tsx` 的两个问题导致 Vite 构建失败：
  - 缺少 `Button` 组件的导入（分页按钮使用了但未从 `@chakra-ui/react` 导入）
  - 多余的 `</VStack>` 闭合标签导致 Modal 成为第二个根元素，触发 JSX 解析错误 `Expected ")" but found "isOpen"`

## [3.48.0-rc3] - 2026-02-06

### Fixed
- **网格同价买卖单去重**：修复了网格策略在同一价格同时挂买单和卖单的 Bug。
  - 场景：LONG 模式下，空仓槽位 P 挂买单，同时已持仓槽位 (P - interval) 的平仓价也是 P，导致同价位同时出现买单和卖单，毫无意义还浪费手续费。
  - 修复：在下单前增加去重检查，若同一价格同时有开仓单和平仓单，移除开仓单（平仓优先），并重置对应槽位状态。
  - 同时适用于 SHORT 模式的对称场景。

## [3.48.0-rc2] - 2026-02-06

### Added
- **通知配置测试功能**：在配置管理页面为每个通知渠道（Telegram, Webhook, Email, 飞书, 钉钉, 企业微信, Slack）添加了“测试通知”按钮。
  - 后端：新增 `POST /api/config/test-notification` 接口，支持使用当前未保存的配置实时测试通知发送。
  - 前端：在通知设置卡片中集成了测试按钮，支持实时反馈测试结果。
  - 国际化：补全了中、英、日、繁体中文的测试相关翻译。
- **新闻分析多资产支持扩展**：新闻分析功能新增支持美股、白银、ETH、SOL、DOGE 等多种资产
  - 新增资产类型：美股（S&P 500）、白银（XAGUSDT）、以太坊（ETHUSDT）、Solana（SOLUSDT）、Dogecoin（DOGEUSDT）
  - 每个资产类型都有专门的关键词配置和 AI 分析 Prompt
  - 黄金分析改为预测国际金价，使用 PAXG/USDT 核对价格走势
  - 每个资产独立调用 Gemini 进行分析，避免一次性分析所有资产导致 API 限制
- **NewsAPI 单元测试**：新增 `monitor/news_collector_test.go` 单元测试文件
  - 测试 NewsAPI 新闻获取功能
  - 验证新闻项的基本字段完整性
  - 测试多关键词合并和收集功能
  - 测试上下文取消处理

### Fixed
- **统一配置历史记录逻辑**：确保通过 Web UI（表单编辑器、资金分配、策略管理、新手加固等）修改配置时，也能正确记录到“配置历史”中，而不仅仅是 YAML 编辑器。
  - 后端：在 `ConfigManager.UpdateConfig` 中统一注入历史记录保存逻辑。
  - 后端：修复 `SetSymbolEnabled`、`updateCapitalAllocationHandler`、`putNewsKeywords` 等直接调用 `SaveConfig` 的地方，补全历史记录。
  - 变更描述：自动生成更详细的变更描述（如“通过 Web UI 修改了 N 项配置”）。

## [3.48.0-rc1] - 2026-02-06

### Added
- **新闻分析多资产支持扩展**：新闻分析功能新增支持美股、白银、ETH、SOL、DOGE 等多种资产
  - 新增资产类型：美股（S&P 500）、白银（XAGUSDT）、以太坊（ETHUSDT）、Solana（SOLUSDT）、Dogecoin（DOGEUSDT）
  - 每个资产类型都有专门的关键词配置和 AI 分析 Prompt
  - 黄金分析改为预测国际金价，使用 PAXG/USDT 核对价格走势
  - 每个资产独立调用 Gemini 进行分析，避免一次性分析所有资产导致 API 限制
  - 后端：`config/config.go` 新增各资产的默认关键词函数（`DefaultSilverKeywords`、`DefaultStockKeywords`、`DefaultEthKeywords`、`DefaultSolKeywords`、`DefaultDogeKeywords`）
  - 后端：`monitor/news_monitor.go` 扩展 `SymbolToAssetType` 映射支持新资产
  - 后端：`monitor/gemini_news_analyzer.go` 优化 Prompt，为不同资产类型提供针对性分析指令
  - 前端：`NewsAnalysis.tsx` 增加新资产选项，支持切换不同资产查看分析结果
  - 国际化：新增资产相关翻译（goldInternational、silver、usStock）
- **NewsAPI 单元测试**：新增 `monitor/news_collector_test.go` 单元测试文件
  - 测试 NewsAPI 新闻获取功能
  - 验证新闻项的基本字段完整性
  - 测试多关键词合并和收集功能
  - 测试上下文取消处理

## [3.47.0-rc1] - 2026-02-06

### Changed
- **新闻分析页面 Tab 化改造**：将新闻分析页面重构为 Tab 布局
  - 将"最新分析"、"历史记录"、"预测准确率"整合到同一个页面的三个 Tab 中
  - 移除了原有的路由跳转按钮，统一使用 Tab 切换
  - 优化了页面结构，移除了重复的标题和返回按钮
  - 国际化支持：确保 Tab 标签翻译（tabAnalysis、tabHistory、tabPrediction）

## [3.46.2-rc1] - 2026-02-06

### Added
- **新闻分析波动曲线**：在新闻分析页面增加“风险评分”和“大跌概率”的历史波动曲线图
  - 支持选择时间段（最近 7 天、30 天、90 天）
  - 后端 API `GET /api/news/history` 增强，支持返回风险评分和大跌概率，并支持日期格式参数
  - 前端新增 `NewsTrendChart` 组件，使用 recharts 展示双曲线波动趋势
  - 国际化支持：新增波动趋势相关翻译文案

## [3.46.1-rc1] - 2026-02-06

### Added
- **历史订单时间范围限制**：历史订单查询必须携带时间范围，默认最近24小时（滚动），最大7天
  - 前端历史订单页面新增时间范围选择器（开始时间/结束时间）
  - 前端自动校验时间范围（结束时间必须晚于开始时间，跨度不超过7天）
  - 后端强制校验时间范围参数，缺失时默认最近24小时
  - 存储层 `QueryOrdersWithTimeRange` 支持时间范围过滤
  - 所有历史订单查询均应用时间范围限制，提升查询性能
  - 国际化支持：新增时间范围相关翻译文案（zh-CN/zh-TW/en-US/ja-JP）

## [3.46.0-rc1] - 2026-02-06

### Added
- **历史订单时间范围限制**：历史订单查询必须携带时间范围，默认最近24小时（滚动），最大7天
  - 前端历史订单页面新增时间范围选择器（开始时间/结束时间）
  - 前端自动校验时间范围（结束时间必须晚于开始时间，跨度不超过7天）
  - 后端强制校验时间范围参数，缺失时默认最近24小时
  - 存储层 `QueryOrdersWithTimeRange` 支持时间范围过滤
  - 所有历史订单查询均应用时间范围限制，提升查询性能
  - 国际化支持：新增时间范围相关翻译文案（zh-CN/zh-TW/en-US/ja-JP）

## [3.45.0] - 2026-02-06

### Added
- **多套配置自动切换功能**：根据资金费率和手续费率自动切换配置档案
  - 支持为每个交易对配置多个配置档案（如正费率/负费率）
  - 每个配置档案可独立设置价格间隔、订单数量、买卖窗口大小等参数
  - 支持基于资金费率阈值和手续费率阈值的自动切换规则
  - 可配置切换冷却时间，避免频繁切换
  - 后端实现：
    - `config.SymbolConfig` 新增 `Profiles` 和 `SwitchRules` 字段
    - `symbol_manager.go` 实现配置档案选择和应用逻辑
    - 启动时自动选择合适配置档案，运行时定期检查并自动切换
    - 配置切换时发布 `config_switched` 事件
  - 前端实现：
    - 配置页面新增「多套配置自动切换」卡片
    - 支持编辑正费率/负费率配置档案参数
    - 支持配置切换规则（资金费率阈值、手续费率阈值、冷却时间）
  - 国际化支持：新增相关翻译文案（zh-CN/zh-TW/en-US/ja-JP）

## [3.44.1-rc9] - 2026-02-06

### Fixed
- **订单策略归属记录**：修复历史订单页面「策略」列始终显示 `-` 的问题
  - `Order` 模型新增 `StrategyName` / `StrategyType` 字段
  - 数据库 `orders` 表自动迁移添加 `strategy_name` / `strategy_type` 列
  - 下单事件（`order_placed`）携带策略信息并持久化到数据库
  - 历史订单 API 返回 `strategy_name` / `strategy_type` 字段
  - 使用 UPSERT + COALESCE 确保后续状态更新（成交/取消）不会覆盖已有策略信息

## [3.44.1-rc8] - 2026-02-06

### Added
- **Gemini 分析间隔扩展**：在新闻监控配置中新增 2小时、4小时、8小时、24小时分析间隔选项
- **国际化完善**：补全了 zh-CN、zh-TW、en-US 中新增间隔选项的翻译文案

## [3.44.1-rc7] - 2026-02-06

### Added
- **交易所盈亏统计全覆盖**：在概览页(Dashboard)、收益统计页(Statistics)的汇总卡片、日历视图、每日统计表格中同步展示交易所已实现盈亏
  - 后端新增 `GetExchangePnLTotal` / `GetDailyExchangePnL`，从 `orders` 表聚合 `realized_pnl`
  - `/api/statistics` 返回 `exchange_pnl`（总计）；`/api/statistics/daily` 每日条目返回 `exchange_pnl`
  - Dashboard 总盈亏卡片下方显示交易所盈亏（带 Tooltip 说明计算差异）
  - Statistics 汇总区新增「交易所盈亏」卡片；每日统计表新增「交易所盈亏」列（蓝色区分）
  - 日历格子中在网格盈亏下方显示交易所盈亏行
  - 计算逻辑说明：网格 PnL = `(卖出价−买入价)×数量`（按买卖配对）；交易所 PnL = 交易所按加权平均成本法计算的已实现盈亏
- 多语言支持：`dashboard.exchangePnl`、`statistics.exchangePnl`/`exchangePnlShort`/`exchangePnlTooltip`（zh-CN/zh-TW/en-US/ja-JP/ko-KR）

## [3.44.1-rc6] - 2026-02-06

### Fixed
- **修复多处翻译缺失问题**：
  - 修复 zh-CN 中 dashboard 价格偏差统计区域 13 个 key 显示英文的问题（buyPriceDeviation、sellPriceDeviation、totalDeviationLoss 等）
  - 修复 zh-CN 中 configSetup 安全设置区域 10 个 key 显示英文的问题（enableEncryption、securitySettings 等）
  - 修复 Slots 页面 order_side（BUY/SELL）和 order_status 未翻译的问题
  - 修复 StrategyRuntimeStatus 组件订单方向和状态未翻译的问题
  - 修复 Dashboard 组件订单方向翻译 key 引用缺少命名空间前缀的问题
  - 同步更新全部 22 个语言文件的翻译（新增 slotsPage/strategyRuntime 下的订单方向与状态 key，修复 dashboard 价格偏差翻译）

## [3.44.1-rc5] - 2026-02-06

### Fixed
- **修复订单数量显示为 0.0000 的 Bug**：`order_filled` 事件字段名 `executed_qty` 与 `saveOrderFromMap` 读取的 `quantity` 不匹配，导致入库 quantity=0
- **修复 SaveOrder 覆盖问题**：从 `INSERT OR REPLACE` 改为 `INSERT ... ON CONFLICT DO UPDATE`，仅在新值非零/非空时更新，避免后续同步覆盖已有正确数据
- **事件补全字段**：`order_filled` 事件新增 `quantity`、`type`、`realized_pnl`、`exchange` 字段

### Added
- **双盈亏展示（网格 PnL + 交易所 PnL）**：
  - 订单历史页面同时展示「盈利(网格)」和「盈利(交易所)」两列
  - 网格 PnL = `(卖出价 - 买入价) × 数量`，按网格槽位买卖配对计算，反映每个网格周期的利润
  - 交易所 PnL = 币安等交易所按加权平均成本法计算的已实现盈亏（`RealizedPnL` 字段），反映持仓整体的会计核算
  - 两种计算方法的差异说明：网格策略的 PnL 始终为正（低买高卖），而交易所 PnL 可能为负（当整体仓位均价高于卖出价时）
  - 鼠标悬停交易所 PnL 有 Tooltip 说明计算方法差异
- **orders 表新增列**：`filled_qty`（已成交数量）、`exchange`（交易所）、`type`（订单类型）、`realized_pnl`（交易所已实现盈亏）
- **订单同步增强**：`order_sync` 同步时传递 `RealizedPnL`、`FilledQty`、`Exchange` 字段
- **API 增强**：`/api/orders/history` 返回 `filled_qty`、`exchange`、`type`、`exchange_pnl` 字段
- **多语言支持**：新增 `gridPnl`、`exchangePnl`、`exchangePnlTooltip` 国际化键（zh-CN/zh-TW/en-US/ja-JP/ko-KR）

## [3.44.1-rc4] - 2026-02-06

### Fixed
- 修复 main.go 中 Version 变量重复声明的编译错误

## [3.44.1-rc3] - 2026-02-06

### Fixed
- 修复 ConnectionStatusBanner 组件中 keyframes 导入错误（应从 @emotion/react 导入而非 @chakra-ui/react）

## [3.44.1-rc2] - 2026-02-06

### Fixed
- 修复 GitHub Actions 构建失败问题：为 Corepack 下载 Yarn 添加重试机制（应对 repo.yarnpkg.com 临时故障）

## [3.44.1-rc1] - 2026-02-06

### Fixed
- 修复 Dashboard.tsx、Slots.tsx、StrategyRuntimeStatus.tsx 中订单方向（BUY/SELL）和订单状态未翻译的问题
- 完善国际化翻译，确保所有订单相关显示都使用翻译键

## [3.44.0]

### Added
- 新增乌克兰语、孟加拉语、乌尔都语、他加禄语（菲律宾）4 种语言支持

## [3.44.0-rc1] - 2026-02-06

### Added
- 新增波斯语（fa-IR）到语言选择器

## [3.43.2-rc3] - 2026-02-06

### Improved
- 连接状态提示从全宽横幅改为右下角紧凑浮动胶囊，大幅减少屏幕占用
- 后端连通性检测从 REST API 轮询（/api/version 每 10 秒）改为 WebSocket 长连接，实时感知断连/恢复，支持指数退避自动重连

## [3.43.2-rc2] - 2026-02-06

### Fixed
- 修复 ServiceStatusPage.tsx 语法错误导致构建失败
- 优化前端构建分包：Monaco Editor、ECharts、PostHog、Markdown/Diff、html2canvas 独立 chunk
- 增大 PWA 预缓存文件大小上限至 5MB

## [3.43.2-rc1] - 2026-02-06

### Added
- 複合風控引擎擴展與回測/深度風控相關改進；前端與多語言更新

## [3.43.1-rc1] - 2026-02-06

### Fixed
- **修复交易记录重复写入 Bug**：`GridStrategy.OnOrderUpdate()` 重复转发导致每笔订单被处理两次（PnL 膨胀 2 倍、持仓翻倍）
- **修复订单数量被清零**：`SaveOrder` 从 `INSERT OR REPLACE` 改为 `INSERT ... ON CONFLICT DO UPDATE`，保留原始委托量
- **补全 filled_qty 字段**：`order_filled` 事件正确映射 `executed_qty`，补充 `exchange`/`type`
- **数据库三轮去重**：清理精确重复、合计重复、翻倍重复，624 → 324 条
- **修复历史数据**：780 个 FILLED 订单的 quantity/filled_qty 恢复为正确值

### Added
- **净盈亏展示**：Dashboard 卡片分解显示：已完成利润 + 持仓浮亏 - 手续费
- **`/api/statistics` 新增字段**：`unrealized_pnl`、`net_pnl`
- **成交明细弹窗**：订单列表点击盈利值查看委托详情和所有部分成交记录
- **`/api/trades/by-order/:order_id` 接口**：查询卖单的全部成交明细、手续费分摊、汇总
- **`/api/orders/history` 补全字段**：`filled_qty`、`exchange`、`type`

## [3.43.0-rc1] - 2026-02-06

### Added
- **複合風控引擎（Composite Risk Controller）**：
  - 新增 `safety/composite_risk.go`：風控因子接口、加權聚合、級別映射、定時評估
  - 五個風控因子：AI 新聞、均線趨勢、資金費率、市場深度、K 線異常（`factor_news.go`、`factor_trend.go`、`factor_funding.go`、`factor_depth.go`、`factor_kline.go`）
  - 配置項 `composite_risk`：啟用開關、評估間隔、閾值（caution/reduce_position/pause_buying/stop_trading）、各因子權重
  - `SuperPositionManager` 集成：根據複合風控結果調整買入（RiskStopTrading 撤買單並返回、RiskPauseBuying 暫停買入、RiskReducePosition/RiskCaution 縮減買單數量）
  - `symbol_manager` 初始化複合風控並注入新聞監控（main 中設置 NewsMonitor 後寫入各 runtime）
  - API `GET /api/composite-risk`：返回當前複合風控狀態與各因子評分

## [3.42.0-rc2] - 2026-02-06

### Fixed
- **修复前端构建错误**：在 `config.ts` 中补充导出 `getSecurityStatus` 和 `generateMasterKey` 函数，解决 Configuration.tsx 导入失败导致的构建失败

## [3.42.0] - 2026-02-06

### Added
- **配置加密自动支持明文和密文**：
  - `LoadConfig` 函数自动检测并解密敏感字段（API Key、Secret Key、Passphrase、AI API Key）
  - 支持明文配置（无加密前缀）：直接使用，无需主密钥
  - 支持密文配置（有加密前缀如 `AKIA...`）：自动解密，需要主密钥
  - 新增 `LoadMasterKey` 函数：仅在主密钥存在时加载，不会自动生成
  - 向后兼容：现有明文配置无需修改即可正常工作

## [3.41.0] - 2026-02-06

### Added
- **遙測（Telemetry）**：可選匿名使用統計（PostHog），含文檔與腳本（TELEMETRY_*.md、scripts/verify_telemetry.sh 等）
- **配置加密**：`config/encryption.go` 支援敏感配置加密存儲
- **多語言**：新增 i18n 語言 bn-BD、fa-IR、ja-JP、pl-PL、th-TH、tl-PH、uk-UA、ur-PK（後端 toml + 前端 JSON）
- **文檔**：推廣與安全相關文檔（PAID_PROMOTION_GUIDE、TELEGRAM_PROMOTION_QUICKSTART、security-enhancements 等）、sync 模塊

## [3.40.0-rc1] - 2026-02-05

### Added
- **新聞風控 AI Provider 和多時間間隔配置**：
  - 支援多種 AI Provider：Gemini、OpenAI、Claude、Poe
  - 每個 Provider 支援多個模型選擇（如 gpt-4、claude-3-opus 等）
  - 可配置分析時間間隔：5分鐘、15分鐘、30分鐘、1小時、2小時、4小時、8小時、24小時
  - 前端配置頁面新增 AI Provider 選擇器、模型選擇器、API Key 輸入框和 Base URL 輸入框
  - 後端新增統一的 AI 客戶端接口（`AIClient`），支援動態切換 Provider
  - Google Search 功能僅 Gemini 原生支援，其他 Provider 通過 prompt 增強
  - 保持向後兼容，現有配置無需修改即可工作

## [3.39.0-rc1] - 2026-02-05

### Fixed
- **一键平仓交易对匹配失败**：统一交易对键的大小写规范（exchange 小写、symbol 大写），避免大小写不一致导致找不到运行时

## [3.39.0] - 2026-02-05

### Added
- **方向顯示與切換確認**：
  - 訂單、持倉、槽位、對賬、Dashboard、全局概覽、策略運行狀態、交易對管理列表等處顯示做多/做空 Badge
  - 切換交易對方向時彈出確認，確認後依次執行：撤單 → 平倉 → 停止交易 → 更新配置 → 重啟交易
  - 新增交易對默認做多，可編輯
  - 交易對管理卡片新增「默認交易方向」選擇，新交易對未單獨設置時使用

## [3.38.0] - 2026-02-05

### Added
- **交易方向配置**：支援按交易對設置做多/做空方向（`direction: LONG/SHORT`，預設 LONG）
  - 配置：`SymbolConfig` 新增 `direction` 字段，前端配置頁交易對參數新增方向下拉
  - 網格策略：根據方向調整開倉/平倉與槽位價格（LONG：買低賣高；SHORT：賣高買低）
  - 持倉恢復：做空時從負數持倉恢復買單平倉槽位
- **新聞分析功能開關**：新增 `news_monitor.enable_analysis` 配置項，可單獨控制是否啟用新聞分析功能（Gemini 分析）
  - 關閉後僅收集新聞，不會定時調用 Gemini 對 BTC 市場做出預判
  - 前端配置頁面新增「啟用新聞分析」開關，僅在啟用新聞監控時顯示

### Fixed
- **NewsAPI 查詢字符串過長問題**：修復新聞收集時查詢字符串超過 NewsAPI 500 字符限制的問題
  - 自動限制關鍵詞數量，最多使用 15 個最重要的關鍵詞
  - 優先使用用戶配置的關鍵詞和核心關鍵詞（如 bitcoin, btc, cryptocurrency）
  - 每個資產最多取前 10 個關鍵詞，確保查詢字符串符合 NewsAPI 要求

## [3.37.0] - 2026-02-04

### Added
- **價格偏差統計功能**：新增價格偏差（slippage）統計，幫助了解因委託價格與實際成交價格差異導致的損失
  - 數據庫：`trades` 表新增 `buy_price_deviation` 和 `sell_price_deviation` 字段，記錄每筆交易的價格偏差
  - 後端：統計 API 返回買入/賣出價格偏差總和，Dashboard API 返回價格偏差損失
  - 前端：Dashboard 頁面新增價格偏差統計卡片，顯示買入偏差、賣出偏差和總損失
  - 回測系統：回測報告新增「價格偏差（slippage）累計損失」統計，顯示回測期間因價格偏差導致的累計損失
  - 實盤交易：`SuperPositionManager` 自動計算並記錄每筆交易的價格偏差，當理論盈利轉為實際虧損時記錄警告

## [3.36.0] - 2026-02-04

### Added
- **订单管理历史订单盈利列**：历史订单表格新增「盈利」列，已成交的卖单显示对应盈亏（从 trades 表关联），买入订单及无匹配交易的卖单显示「-」

## [3.35.0-rc4] - 2026-02-04

### Fixed
- **持倉模式 -4061 不再導致進程退出**：遇幣安「雙向持倉/單向持倉」錯誤碼 -4061 時改為記錄錯誤並返回，進程繼續運行，避免服務反覆重啟；用戶在交易所改為單向持倉後可手動重試

## [3.35.0-rc3] - 2026-02-04

### Fixed
- **持倉彙總頁未啟動交易時報錯**：修復未啟動交易時 `GET /api/positions` 返回 `{ "positions": [] }` 與前端期望的 `{ "summary": { "positions": [], ... } }` 不一致，導致「Invalid response format. Response keys: positions」報錯；無 provider 時改為返回與有 provider 時一致的 summary 結構

## [3.35.0-rc2] - 2026-02-04

### Fixed
- **交易所手续费率支持小数输入**：修复配置页「手续费率」输入框无法输入小数点的问题，可正常填写 0.0004 等费率

## [3.35.0-rc1] - 2026-02-04

### Improved
- **参数优化结果标题补全**：标题展示交易对、策略、K 线类型、风控参与（含订单深度有/无）及 K 线起止时间；当结果缺少任务上下文时自动使用任务信息补全

## [3.34.0-rc13] - 2026-02-04

### Fixed
- **概览页网格统计与槽位矩阵一致**：修复资金分配中「已用/已预留」显示为 0% 而槽位矩阵有大量 FILLED 的不一致问题
  - 原因：持仓恢复时只更新了仓位层 AllocationManager，策略层 CapitalAllocator 的 Used 未同步
  - 策略资金分配 API 汇总时改为优先使用仓位层（AllocationManager）的已用金额，与槽位 FILLED 状态一致

## [3.34.0-rc12] - 2026-02-04

### Added
- **参数优化结果弹窗标题增强**：查看任务结果时，标题展示交易对、策略、K 线类型（tick 线/1m 线等）、风控参与说明（成交量风控、是否订单深度）、K 线起始与结束时间，便于区分不同任务
  - 后端：优化结果 JSON 增加 `symbol`、`interval`、`start_time`、`end_time`、`use_order_depth`、`risk_info` 等任务上下文字段
  - 前端：`OptimResultModal` 根据结果中的任务上下文拼接标题；旧结果文件无上下文时仍显示「参数优化结果」

## [3.34.0-rc11] - 2026-02-04

### Added
- **收益统计增强**：每日 0 点记录未实现盈利快照；日历视图与每日统计表新增「未实现盈亏」「账面盈亏（已平仓+未实现）」列，便于查看真实账面值

## [3.34.0-rc10] - 2026-02-04

### Fixed
- **盈利管理翻译缺失**：补全 `profitManagement.netProfit`（净盈利）在所有 16 种语言中的翻译，修复繁体中文等语言下显示为 key 的问题

## [3.34.0-rc9] - 2026-02-04

### Fixed
- **回测配置支持小数输入**：修复新建回测时「风控-成交量倍数」等参数只能输入整数的问题，现在支持 2.5、3.5 等小数值
- **实盘配置支持小数输入**：同步优化实盘配置中「成交量倍数」输入框，增加精度支持

## [3.34.0-rc8] - 2026-02-04

### Fixed
- **关键空指针崩溃修复**：修复参数优化功能中导致服务崩溃的多个空指针问题
  - 修复 `backtest/data_fetcher.go:460` 中 `os.Stat` 错误未检查导致的空指针访问
  - 修复 `backtest/optimizer/universal_optimizer.go:269` 中 `res` 为 nil 时仍然访问 `res.Metrics` 的问题
  - 修复 `backtest/optimrun/manager.go:111` 中传入 nil context 导致的空指针问题
  - 修复 `tools/diagnose_events.go:48` 中类似的 `os.Stat` 空指针问题
  - 增强了参数优化器的错误处理和空值检查机制

## [3.34.0-rc7] - 2026-02-04

### Fixed
- **K 线文件加载失败修复**：修复回测页面切换到「K 线文件」数据来源时显示「载入 K 线文件列表失败」的问题
  - 修复 `storage/kline_file.go` 中时间字段读取错误（`created_at`、`updated_at` 需支持字符串和 Unix 时间戳两种格式）
  - 新增 `monitor/kline_collector.go` 启动时自动同步所有现有 K 线文件到数据库的功能
  - 现在服务启动时会自动将 `./data/kline` 目录下的所有 CSV 文件同步到 `kline_files` 表

## [3.34.0-rc6] - 2026-02-04

### Improved
- **回测报告记录数量优化**：将风控介入记录、成对交易、未成对交易的显示数量从 30/50 条减少为 10 条，报告更简洁

### Fixed
- **回测配置显示正确的初始资金**：修复回测报告配置表中 `total_capital` 显示错误的问题，现在使用任务级别的初始资金而非 params 中的值

## [3.34.0-rc5] - 2026-02-04

### Improved
- **回测风控对比优化**：将回测结果中「无风控」和「有风控」的各项指标改为表格对比形式，同一项指标在同一行显示，方便快速对比

## [3.34.0-rc4] - 2026-02-04

### Fixed
- **回测任务列表显示缓存数据源的币种信息**：修复使用 K 线缓存创建回测任务时，任务列表中交易对、周期、时间范围等字段为空的问题
  - 前端：创建缓存任务时从缓存元信息中提取 symbol、interval、start、end 并传递给后端
  - 后端：修复 `updateCacheIndex` 缓存名解析逻辑，支持 4 段（`BTCUSDT_1m_start_end`）和 5 段（`binance_BTCUSDT_1m_start_end`）两种格式
  - 后端：`ListCache` 增加自愈逻辑，对于旧索引中 symbol/interval/start/end 为空的条目，自动从缓存名解析填充

## [3.34.0-rc2] - 2026-02-04

### Fixed
- **回测页面 K 线文件列表加载失败提示**：回测页面加载时，若 K 线收集器未初始化不再弹出错误提示，改为静默处理；用户手动刷新时才显示警告

## [3.34.0-rc1] - 2026-02-04

### Fixed
- **回测参数输入框支持小数**：修复风控-成交量倍数等参数无法输入小数点的问题，现在可以输入 2.5、3.5 等小数值

## [3.34.0] - 2026-02-03

### Added
- **回测支持 K 线文件与深度风控**：回测可选择数据来源（交易所拉取 / K 线文件 / 缓存），支持从本地 K 线文件或回测缓存加载数据；深度风控支持配置档位与比例，在有深度数据时自动启用
  - 后端：`BacktestTask` 新增 `DataSource`、`KlineFile`、`CacheName` 字段；`backtest/data_source.go` 支持从 K 线文件和缓存加载；`backtest/risk_simulator.go` 支持深度风控参数与判断
  - 前端：回测菜单增加数据来源选择，可选「交易所」「K 线文件」「缓存」，并展示文件时间范围、K 线数量、是否带深度等信息
- **K 线文件统一管理**：K 线文件元信息统一入库管理，便于回测与收集器协同
  - 新增 `storage/kline_files` 表及 CRUD；迁移脚本扫描 `./data/kline` 与回测缓存目录导入 `kline_files`
  - `monitor/kline_collector.go` 写入 K 线时同步更新 `kline_files`，并定期更新文件状态
  - 新增 `GET /api/kline-files/available` 返回 `status=completed` 的可用文件列表；创建回测任务时校验所选文件为 completed
  - 回测菜单中 K 线文件选项仅展示已完成文件，并显示时间范围、深度、数据来源等

## [3.33.0] - 2026-02-03

### Added
- **策略可视化功能**：为DCA、趋势跟踪、均值回归、网格等主要策略添加可视化展示
  - 在Dashboard首页为每个有资金分配的策略显示可视化卡片
  - DCA策略可视化：显示分层持仓、ATR动态间距、止盈止损线、决策依据
  - 趋势跟踪策略可视化：显示快慢均线、金叉/死叉信号、趋势方向、持仓状态
  - 均值回归策略可视化：显示布林带上下中轨、价格在布林带中的位置、买入/卖出信号
  - 网格策略可视化：显示网格价格区间、槽位状态、填充率
  - 后端：扩展 `StrategyRuntimeStatusResponse` 添加 `visualizationData` 字段，为各策略实现 `GetVisualizationData()` 方法
  - 前端：新增 `strategy-visualization` 组件库，包含 `PriceChart` 共享组件和各策略专用可视化组件
  - API：`/api/strategies/runtime` 接口现在返回策略可视化数据
  - 实时更新：可视化数据随策略状态每5秒自动刷新

## [3.32.1] - 2026-02-03

### Fixed
- **修复"释放"按钮404错误**：修复概览页面点击策略资金"释放"按钮时返回404的问题
  - 原因：`/api/strategies/:name/release-capital` 与 `/api/strategies/:id` 路由冲突
  - 解决：将 release-capital 路由移入 strategies 路由组，统一使用 `:id` 参数
  - 影响文件：`web/server.go`、`web/api.go`

## [3.32.0] - 2026-02-03

### Added
- **K线数据自动收集与管理**：新增K线数据自动收集、存储和管理功能
  - 自动收集tick级K线数据（最新24小时，每分钟更新）
  - 自动收集分钟级K线数据（带订单深度，每分钟更新）
  - 自动收集小时级K线数据（带订单深度，每小时更新）
  - 支持前5大交易所（binance, okx, bybit, bitget, gate）和主要币种
  - CSV文件存储到 `./data/kline` 目录
  - 7天自动清理未保护的文件
  - 文件保护机制：用户可保护重要文件不被自动删除
  - 后端：`monitor/kline_collector.go`、`web/api_kline_files.go`、`storage/sql_storage.go`（新增 `protected_kline_files` 表）
  - 前端：`webui/src/components/KlineFilesManager.tsx`、`webui/src/services/klineFiles.ts`
  - API：`GET /api/kline-files`、`POST /api/kline-files/:filename/protect`、`DELETE /api/kline-files/:filename/protect`、`GET /api/kline-files/:filename/download`

- **回测报告导出功能**：在数据导出页面新增回测报告导出功能
  - 后端：`GET /api/export/backtest-reports` 接口，打包所有回测报告（.md和.csv文件）为ZIP
  - 前端：导出页面新增回测报告导出选项
  - 支持导出所有回测报告文件（Markdown报告和CSV权益曲线）

## [3.31.0] - 2026-02-03

### Added
- **每日统计增加资金费用**：每日统计表格和日历组件现在显示资金费率（Funding Fee）
  - 后端：新增 `GetDailyFundingPayments` 接口，按日期汇总资金费用
  - 每日统计 API 返回新增 `funding_fee` 字段
  - 日历组件：每日格子中显示资金费用（正数绿色，负数橙色）
  - 表格：新增「资金费用」列，显示每日资金费净额
  - 帮助排查交易盈利但账户资金减少的问题（资金费率支出）

- **参数自动优化**：新增「参数优化」功能，可自动遍历参数组合寻找最优解
  - 在回测菜单新增「参数优化」Tab，选定策略、交易对、日期范围、K 线周期与初始资金后，程序自动遍历不同参数组合回测
  - 支持策略：网格(grid)、动量(momentum)、均值回归(mean_reversion)、趋势跟踪(trend_following)、定投(dca)、马丁格尔(martingale)
  - 各策略有默认参数搜索范围（如网格：间距 100~500、订单金额 50~200、风控倍数 2~5）
  - 结果表格支持筛选（最大回撤≤X%、收益率≥X%、交易次数≥X）与排序（按收益率、夏普比率、最大回撤、胜率）
  - 异步执行，可查看进行中任务进度与历史完成任务
  - 后端：`backtest/optimizer/universal_optimizer.go`、`backtest/optimrun/`、`storage/optim_task.go`、`/api/backtest/optim/*` API
  - 移除侧边栏旧的「参数优化」入口，功能整合至回测菜单

### Fixed
- **界面语言修复**：修复选择简体中文时部分界面仍显示繁体中文的问题
  - BacktestMenu 组件：约 50 处繁体→简体（任務→任务、結果→结果、優化→优化、顯示→显示、載入→载入等）
  - OptimResultModal 组件：10 处繁体→简体（參數優化結果→参数优化结果、導出→导出、勝率→胜率等）

## [3.30.0] - 2026-02-03

*版本跳过，功能已整合到 3.31.0*

## [3.29.4] - 2026-02-03

### Added
- **订单取消功能**：待成交订单列表新增取消按钮，支持单个取消和批量取消全部待成交订单
  - 后端：新增 `POST /api/orders/:id/cancel` 和 `POST /api/orders/cancel` 接口
  - 前端：订单列表每行新增取消按钮，顶部新增「取消全部」按钮

- **资金概览增强**：Dashboard 资金分配卡片现在显示策略预留资金详情
  - 显示每个策略的：已分配、已预留（锁定）、可用资金
  - 使用进度条和颜色标签直观展示资金占用率

- **释放锁定资金功能**：支持手动释放被错误锁定的策略资金
  - 后端：新增 `POST /api/strategies/:name/release-capital` 和 `POST /api/strategies/release-all-capital` 接口
  - 前端：资金分配卡片中每个有锁定资金的策略旁新增「释放」按钮，底部新增「释放全部锁定资金」按钮

## [3.29.3] - 2026-02-03

### Added
- **订单列表显示策略来源**：待成交订单列表新增「策略」列，显示每个订单来自哪个策略（如 Grid-BTCUSDT、DCA 等）
  - 后端：`InventorySlot` 和 `SlotInfo` 结构新增 `StrategyName`、`StrategyType` 字段
  - 前端：订单管理页面待成交 Tab 新增策略列，使用颜色标签区分策略类型

## [3.29.2] - 2026-02-03

### Added
- **服務條款與隱私政策擴充**：服務條款與隱私政策內容擴充為更長、更正式的專業版本，適用金融/量化場景
  - 服務條款：14 條（條款接受、定義、服務描述、使用資格與合規、風險披露與金融免責、非投資建議、用戶責任、禁止用途、知識產權、責任限制、賠償、終止、適用法律與爭議解決、聯繫我們）
  - 隱私政策：11 條（引言與適用範圍、我們可能涉及的信息、使用目的、數據存儲與安全、第三方與交易所 API、Cookie 與會話、數據保留、您的權利、國際與本地部署、政策變更、聯繫我們）
  - 聯繫方式統一為 contact@quantmesh.io
  - 簡體中文、繁體中文、英文、德文為完整翻譯；其餘語言目前使用英文正文，頁面標題與導航仍為各語言

## [3.29.1-rc4] - 2026-02-03

### Fixed
- **交易所概覽默認展開**：修復交易所概覽區塊在數據加載後不會自動展開的問題，現在所有交易所默認展開顯示

## [3.29.1-rc3] - 2026-02-03

### Fixed
- **日曆視圖時區修正**：修復統計日曆按 UTC 時間分組導致日期錯位的問題，現按配置時區（如 Asia/Shanghai）正確分組每日統計數據
  - 涉及：`storage/sql_storage.go`（`QueryDailyStatisticsByExchange` 使用時區偏移）、`utils/timezone.go`（新增 `GetTimezoneOffsetSeconds`）

## [3.29.1-rc2] - 2026-02-03

### Changed
- **回測報告風控介入記錄分類顯示**：「風控介入記錄」區塊現分為「有跳過買入的介入」和「無跳過買入的介入」兩個表格，各顯示前 30 條，便於查看重點介入事件

## [3.29.1-rc1] - 2026-02-03

### Fixed
- **回測風控參數支持小數**：「風控-成交量倍數」和「手续费率」參數現在支持輸入小數值（如 2.5、0.0004），後端新增 `step` 欄位定義步長

## [3.29.1] - 2026-02-03

### Added
- **回測報告顯示配置與參數**：回測報告新增「回测配置」區塊，包含 K 線周期、回測時間範圍、所有回測參數（含策略參數與風控參數）以表格形式呈現
  - 涉及：`backtest/report_generator.go`（新增 `ReportMeta`、`ReportParamRow`）、`backtest/task_manager.go`

### Fixed
- **回測報告保存為圖片優化**：修復保存為圖片時使用克隆元素避免修改原始 DOM，改善截圖完整性

## [3.29.0] - 2026-02-03

### Added
- **回測報告保存為圖片**：回測結果彈窗新增「保存為圖片」按鈕，可將完整報告（含 K 線走勢圖表）導出為 PNG 高清圖片下載
  - 使用 `html2canvas` 庫將模態框內容渲染為圖片
  - 自動展開滾動區域確保完整截圖
- **回測風控參數可配置**：網格策略回測時支持在開始回測前指定風控模擬器參數（帶默認值，可微調）
  - `風控-成交量倍數`：成交量超過均量的倍數觸發風控（默認 3.0，越小越敏感）
  - `風控-均線窗口`：計算均價/均量的 K 線數量（默認 20）
- **帶風控回測對比**：網格策略回測時自動執行兩次（無風控 + 有風控），在同一份報告中呈現對比數據
  - 風控模擬邏輯與實盤 RiskMonitor 對齊（價格低於均線且成交量放大時觸發，跳過買入信號）
  - 報告包含：無風控 vs 有風控的收益率、最大回撤、交易次數等對比
  - 風控介入記錄表：時間、原因、類型、持續 K 線數、跳過的買入數
  - 風控效果分析：說明風控是否起到保護作用
- **期末持倉**：報告與彈窗新增「期末持倉（幣的數量）」「期末持倉市值」顯示
- **交易指標**：新增「買入次數」「賣出次數」顯示
- **回測報告**：新增成對交易（前50筆）、未成對交易（前50筆）明細表
- **K 線走勢圖**：回測報告彈窗內新增期間 K 線收盤價走勢圖，拆為 4 段折線圖便於查看
  - 新增 API：`GET /api/backtest/tasks/:id/klines`
- **當前持倉按交易所、币种、策略列出**：概覽頁「當前持倉」現支持按交易所、币种、策略維度展示
  - 單幣種概覽：持倉卡片標題顯示 交易所 · 币种 · 策略（如 BINANCE · BTCUSDT · 网格）
  - 全局概覽：新增「當前持倉」表格，列出所有有持倉的交易對，按交易所、币种、策略分列，可點擊行切換到該幣種詳情
  - 新增 API：`GET /api/positions/summary/all` 獲取所有交易對持倉彙總
- **服務狀態頁**：新增服務狀態監控頁面（ServiceStatusPage）

### Changed
- **回測報告彈窗展示**：點擊「查看」時改為以 Dialog（Modal）形式展示回測結果，便於專注閱讀；支持下載報告
- **回測報告小數格式統一**：統計值和專用指標改為小數點後 4 位（收益率、夏普比率、回撤率、勝率、利潤因子等），價格和數量保持原有格式

### Fixed
- **K 線走勢圖不顯示**：修復回測報告彈窗中「期間 K 線走勢」四段圖表框架存在但折線不渲染的問題
- **回測報告首次加載卡住**：修復第一次點擊新產生的回測報告時一直顯示「載入中」的問題
- **回測報告 Markdown 渲染**：回測任務列表點擊「查看」時，報告內容現正確渲染 Markdown（標題、表格、代碼塊等），不再顯示原始文本
- **回測任務列表高亮**：任務列表中當前查看的任務行增加背景高亮，便於辨識
- **回測無需 Binance API 配置**：回測獲取歷史 K 線時，若未配置 Binance API，自動使用公開數據適配器
- **回測使用已配置的 Binance API**：TaskManager 創建時從配置中讀取 Binance API，不再硬編碼為空
- **回測參數重複**：移除回測頁策略參數中的 `total_capital` 顯示，避免與「總投入資金」重複
- **回測參數提示**：補充網格策略「價格上/下限」填寫提示，協助理解區間含義
- **K 線圖異常插針**：新增通用 `exchange.ClipKlineSpikes`，在所有交易所的 K 線出口統一裁剪插針（High/Low 限制在鄰近價格 ±3% 內）

## [3.28.11] - 2026-02-03

### Added
- **當前持倉按交易所、币种、策略列出**：概覽頁「當前持倉」現支持按交易所、币种、策略維度展示
  - 單幣種概覽：持倉卡片標題顯示 交易所 · 币种 · 策略（如 BINANCE · BTCUSDT · 网格）
  - 全局概覽：新增「當前持倉」表格，列出所有有持倉的交易對，按交易所、币种、策略分列，可點擊行切換到該幣種詳情
  - 新增 API：`GET /api/positions/summary/all` 獲取所有交易對持倉彙總
  - 涉及：`web/api.go`、`web/server.go`、`webui/src/components/Dashboard.tsx`、`webui/src/components/GlobalDashboard.tsx`、`webui/src/services/api.ts`、i18n

## [3.28.10-rc2] - 2026-02-03

### Fixed
- **回測參數重複**：移除回測頁策略參數中的 `total_capital` 顯示，避免與「總投入資金」重複
  - 涉及：`webui/src/components/BacktestMenu.tsx`
- **回測參數提示**：補充網格策略「價格上/下限」填寫提示，協助理解區間含義
  - 涉及：`backtest/strategy_params.go`、`webui/src/components/BacktestMenu.tsx`
- **回測參數校驗提示**：明確「價格上/下限」需大於 0，且上限需大於下限
  - 涉及：`backtest/strategy_params.go`

## [3.28.9] - 2026-02-03

### Fixed
- **K 線圖異常插針**：本地 K 線圖出現超過 8 萬的異常上影線（插針），與 24h 內實際價格不符
  - 原因：交易所歷史 K 線接口可能返回壞 tick/異常數據，且原先僅打日志、未裁剪
  - 改動：新增通用 `exchange.ClipKlineSpikes`，在 **所有交易所** 的 K 線出口統一裁剪插針（High/Low 限制在鄰近價格 ±3% 內）；Binance 僅保留 detectPriceSpikes 日誌
  - 涉及：`exchange/spike_filter.go`（新增）、`web/api.go`（getKlines、日 K 線統計處調用 ClipKlineSpikes）、`exchange/binance/adapter.go`（移除重複裁剪）
- **文檔**：新增 `docs/KLINE_DATA_ANOMALIES.md`，說明源頭數據為何會出現插針（壞 tick、流動性枯竭、數據聚合問題等）及本專案處理方式

## [3.28.7] - 2026-02-02

### Added
- **网格参数优化页交易所与交易对来自 API**: 交易所下拉改为通过 `/api/backtest/exchanges` 获取全部支持的交易所（Binance、Bitget、OKX、Bybit、Gate），交易对通过 `/api/backtest/symbols` 按所选交易所与市场类型获取，不再写死为 Binance/Bitget 与少量交易对
  - 涉及：`webui/src/components/OptimizerPage.tsx`

## [3.28.6-rc1] - 2026-02-02

### Fixed
- **編譯錯誤修復**: 修復 CI 編譯失敗
  - Spot wrapper 的 `GetOrderFills` receiver 寫錯：`*okx_spotWrapper` 等改為正確的 `*okxSpotWrapper`（okx/gate/bybit/bitget 四個 spot wrapper）
  - `positionExchangeAdapter` 補上 `GetOrderFills` 方法以實現 `position.IExchange`
  - 涉及：`exchange/wrapper_okx_spot.go`、`exchange/wrapper_gate_spot.go`、`exchange/wrapper_bybit_spot.go`、`exchange/wrapper_bitget_spot.go`、`main.go`

## [3.28.6] - 2026-02-02

### Fixed
- **PWA / Service Worker 與 API 延遲**: 正式版包含 rc4/rc5 相關修復
  - 不再為 `/api`、`/ws` 註冊 Service Worker 的 runtimeCaching，請求直接走瀏覽器網絡，避免 SW 攔截導致冷啟動與延遲（如 `/api/version` 需 3 秒）
  - 移除 main.tsx 中重複的 Service Worker 註冊，僅保留 vite-plugin-pwa 自動註冊，避免雙重註冊導致 Chrome 載入卡住
  - 在 `vite.config.js` 中補充註釋說明為何不讓 SW 攔截 API
  - 涉及：`webui/vite.config.js`、`webui/src/main.tsx`
- **新聞分析價格預測格式**、**新聞收集顯示**、**登入頁重複請求**、**策略配比 Hooks**、**收益日曆今天焦點**、**DCA 資金釋放**等修復已包含於 3.28.5-rc1～rc5，本版統一發佈為 3.28.6。

## [3.28.5-rc5] - 2026-02-02

### Fixed
- **新聞分析價格預測格式修復**: 修復 Gemini 返回的價格預測格式不正確的問題（如返回 `2hcount_down_5_percent_...` 而非結構化 JSON）
  - 在 prompt 中添加明確的 JSON 示例，指導 AI 輸出正確格式
  - 強化 JSON Schema 的 enum 和 description 約束
  - 添加 `normalizeTimeframe` 函數，自動修正異常的時間窗口格式
  - 添加 probability 自動校正（如百分比轉小數）
  - 涉及：`monitor/gemini_news_analyzer.go`

- **新聞收集顯示修復**: 修復「已收集新聞」一直顯示「暫無」的問題
  - 原因：NewsAPI 返回的新聞通常超過 2 小時，被過濾後緩存為空
  - 改動：緩存保留 24 小時內的新聞，前端顯示所有緩存新聞；AI 分析仍使用最近 2 小時的新聞
  - 添加更多日誌幫助排查收集問題
  - 涉及：`monitor/news_collector.go`、`monitor/news_monitor.go`、`webui/src/components/NewsAnalysis.tsx`

## [3.28.5-rc4] - 2026-02-02

### Fixed
- **登入頁刷新變慢 / 請求長時間 Pending**: 讓 API 與 WebSocket 請求不再經由 Service Worker，直接走瀏覽器網絡，避免 SW 攔截導致請求排隊、刷新變慢
  - 涉及：`webui/vite.config.js`（移除 `/api`、`/ws` 的 runtimeCaching）
- **登入頁減少重複請求**: ConnectionStatusBanner 在登入頁延遲 3 秒再執行首次後端檢查，避免與登入頁的 `/api/version` 同時發送
  - 涉及：`webui/src/components/ConnectionStatusBanner.tsx`

## [3.28.5-rc3] - 2026-02-02

### Fixed
- **策略配比頁面 Hooks 規則修復**: 將 `useMemo` 置於條件 return 之前，遵守 React Hooks 調用順序
  - 涉及：`webui/src/components/StrategyAllocation.tsx`

## [3.28.5-rc2] - 2026-02-02

### Fixed
- **收益統計日曆「今天」焦點修復**: 修復日曆視圖在非 UTC 時區下「今天」高亮錯位的問題
  - 原因：使用 `toISOString().split('T')[0]` 得到的是 UTC 日期，在 UTC+8 等時區會導致焦點仍停留在昨日
  - 改動：改為使用本地時區的年/月/日組今日期字串，與日曆格子一致
  - 涉及：`webui/src/components/StatisticsCalendar.tsx`

## [3.28.5-rc1] - 2026-02-02

### Fixed
- **DCA/多策略資金釋放修復**: 修復 DCA 等策略配置固定資金池後仍報「資金不足」的問題
  - 原因：下單時會預留資金（Reserve），但訂單成交或取消後未釋放（Release），導致「可用」只減不增
  - 改動：MultiStrategyExecutor 記錄每筆訂單的預留金額，訂單 FILLED/CANCELED 時按 orderID 釋放；訂單流回調中通知策略層並調用釋放
  - 涉及：`strategy/multi_strategy_executor.go`、`symbol_manager.go`

## [3.28.5] - 2026-02-02

### Fixed
- **Binance 現貨價格流首價超時修復**: 修復 PAXGUSDT 等低流動性交易對啟動時「等待首個價格超時（10秒）」的問題
  - 原因：現貨價格流使用 aggTrade，僅在有成交時推送；低流動性對可能長時間無成交導致收不到首價
  - 改動：現貨改為使用 miniTicker 流（每 1 秒推送最新價），可穩定取得首價；首價等待超時由 10 秒改為 15 秒
  - 涉及：`exchange/binance/spot_websocket.go`、`exchange/binance/spot_adapter.go`

## [3.28.4] - 2026-02-02

### Fixed
- **Binance 杠杆倍數獲取修復**: 修復資金分配檢查時杠杆顯示錯誤為 1x 的問題
  - 問題原因：Binance adapter 的 `Account` 結構體缺少 `AccountLeverage` 欄位，導致資金分配計算時使用錯誤的杠杆值
  - 修復內容：
    - `binance/adapter.go`：新增 `AccountLeverage` 欄位，從持倉資訊中提取杠杆倍數
    - `wrapper_binance.go`：傳遞 `AccountLeverage` 值到通用 Account 結構
    - `super_position_manager.go`：修復從 `GetPositions` 獲取杠杆的反射邏輯，正確處理 `[]*Position` 類型
  - 影響：資金分配檢查現在會使用正確的杠杆計算實際保證金（訂單價值 / 杠杆）

## [3.28.3] - 2026-02-02

### Fixed
- **AI 任務超時處理**: 修復 AI 任務長時間顯示「運行中」不超時的問題
  - 問題：HTTP 未響應 context 取消時，任務可運行 99 分鐘仍顯示運行中
  - 新增 `GetStaleRunningTasks`：定期查出已超過 `TimeoutSeconds` 仍為 running 的任務並標記為 timeout
  - 處理器每輪詢（2 秒）先標記超時任務，再處理 pending
  - `context.DeadlineExceeded` 時將狀態設為 timeout 而非 failed
  - 預設任務超時由 15 分鐘改為 5 分鐘（`gemini_client` 與 DB 預設）

## [3.28.2] - 2026-02-02

### Fixed
- **DCA 策略平倉資金檢查修復**: 修復 DCA 策略觸發止損/止盈時因資金檢查導致平倉失敗的問題
  - 問題原因：`MultiStrategyExecutor.PlaceOrder()` 對所有訂單都進行資金充足檢查，但平倉（賣出）操作是釋放資金而非消耗資金
  - 修復方案：當 `ReduceOnly=true` 或 `Side=SELL` 時跳過資金檢查和預留
  - 影響範圍：`PlaceOrder()` 和 `BatchPlaceOrdersWithDetails()` 兩個方法

## [3.28.0] - 2026-02-02

### Added
- **智子巡檢 (Sophon Inspector)**: 智能中控/巡檢系統，彙總交易、風控、市場與新聞數據，並支援定時與緊急通知
  - 新增 `inspector/` 模塊：數據收集器、AI 分析引擎、事件監測器、報告生成器、調度器、黃金專項分析
  - 定時彙總報告：可配置常規間隔（預設 1h）、靜默時段（如 23:00–07:00 改為 4h 間隔）
  - 緊急事件立即通知：風控觸發/恢復、新聞風險評分突變、資金費率異常、賬戶餘額變動、黃金與 BTC 相關性突變
  - 報告內容：資金概覽、持倉狀態、盈虧統計、風控狀態、新聞風險、黃金專項（價格、與 BTC 相關性、避險情緒）
  - 可選 Gemini AI 分析：一句話總結、重要發現、操作建議、需關注幣種、黃金洞察
  - 配置節 `inspector`：啟用、名稱、調度、閾值、關注交易對、AI、報告格式
  - 通知：新增事件類型 `EventTypeInspectorReport`，支援 Telegram/Email 等渠道發送報告正文
  - 存儲：新增 `inspection_reports` 表與 `SaveInspectionReport` 接口，歷史報告可查
- **新聞監控擴展**: `news_monitor.custom_rss_feeds` 支援用戶自定義 RSS 源，與現有 `rss_feeds` 合併使用

### Changed
- 配置預設：`notifications.rules.inspector_report` 預設為 true（智子巡檢報告可通過現有通知渠道發送）

## [3.27.0] - 2026-02-02

### Security
- **認證數據丟失保護**: 新增 `.installed` 標記文件機制，防止數據庫被刪除後繞過認證
  - 首次設置密碼時自動創建 `data/.installed` 標記文件
  - 系統啟動時檢查：如果 `.installed` 存在但 `auth.db` 中無密碼記錄，阻止重新設置密碼
  - 前端顯示安全警告頁面，提示管理員檢查數據目錄
  - 新增 `IsSecurityCompromised()` 方法檢測安全隱患
  - 新增 `security_compromised` 字段在認證狀態 API 中返回
- **防止 Docker 部署數據丟失**: 當容器重新部署時未掛載 `data` 目錄，不再允許繞過認證重新設置密碼

### Added
- `PasswordManager.IsInstalled()`: 檢查系統是否已完成首次設置
- `PasswordManager.IsSecurityCompromised()`: 檢查認證數據是否丟失
- `PasswordManager.createInstalledMarker()`: 創建安裝標記文件
- 前端 `securityCompromised` 狀態：在 AuthContext 中追蹤安全隱患
- 前端安全警告頁面：當檢測到數據丟失時顯示詳細說明和處理建議

## [3.26.0] - 2026-02-02

### Added
- **新聞監控配置 UI**: 在配置管理頁面添加新聞監控配置項
  - 在全局視圖「API 配置」選項卡新增「新聞監控配置」卡片
  - 支援啟用/禁用新聞監控開關
  - 支援 NewsAPI Key 配置（密碼形式）
  - 支援 Gemini 實時搜索開關
  - 支援新聞收集間隔和 AI 分析間隔配置
  - 未配置 API Key 時顯示警告提示
- **Config 類型定義**: 前端新增 `news_monitor` 完整類型定義

### Fixed
- **NewsAPI 請求失敗**: 修復 NewsAPI 返回 HTTP 400 錯誤的問題
  - 原因：`language` 參數不支援逗號分隔的多語言格式（`zh,en`）
  - 解決：改為使用單一語言 `en` 以獲取更多結果
  - 改進：添加詳細錯誤信息輸出便於調試

## [3.25.0] - 2026-02-01

### Added
- **智能參數推薦服務**: 根據當前市場價格和波動率自動生成最優回測參數
  - 新增 `backtest/smart_params.go`：智能參數推薦核心服務
  - 根據實時價格、7/30日波動率、平均日振幅計算最優參數
  - 支援網格(grid)、動量(momentum)、均值回歸(mean_reversion)、趨勢跟蹤(trend_following)、定投(dca)、馬丁格爾(martingale)策略
  - 每個推薦包含置信度評分和詳細推薦理由
- **自動回測調度器**: 後台自動運行預計算回測，用戶進入頁面即可看到結果
  - 新增 `backtest/auto_scheduler.go`：自動回測調度核心
  - 定時（預設6小時）對配置的交易對運行回測
  - 預計算結果帶有市場分析報告和收益預測
  - 支援配置啟用/禁用、調度間隔、並行任務數等
- **前端智能推薦界面**: 回測頁面新增智能推薦區域
  - 頁面頂部展示預計算回測結果卡片（按收益率排序）
  - 顯示每個推薦的收益率、夏普比率、回撤、勝率、置信度
  - 一鍵應用推薦參數到回測表單
  - 策略選擇後可獲取基於當前市場的智能推薦
- **新增 API 端點**:
  - `GET /api/backtest/smart-params`：獲取智能參數推薦
  - `POST /api/backtest/smart-params`：獲取智能參數推薦（POST版本）
  - `GET /api/backtest/smart-params/multiple`：獲取多策略推薦
  - `GET /api/backtest/precomputed`：獲取預計算回測結果
  - `GET /api/backtest/precomputed/:symbol/:strategy`：獲取特定預計算結果
  - `POST /api/backtest/precomputed/trigger`：手動觸發預計算
  - `GET /api/backtest/scheduler/status`：獲取自動調度器狀態
- **配置項**: 新增 `auto_backtest` 配置區塊支援自動回測
  - `enabled`：是否啟用自動回測
  - `schedule_interval_hours`：調度間隔（小時）
  - `max_concurrent_tasks`：最大並行任務數
  - `default_capital`：預設回測資金
  - `symbols`：要自動回測的交易對和策略列表

## [3.24.0-rc1] - 2026-02-01

### Fixed
- **參數優化頁面超時**: 修復「開始優化」點擊後長時間等待最終 "failed to fetch" 的問題
  - 根本原因：獲取歷史 K 線數據是在 HTTP 請求處理過程中同步執行的，當下載時間過長時導致代理/瀏覽器超時
  - 解決方案：將歷史數據獲取移至後台任務異步執行，API 立即返回任務 ID
  - 新增 `loading_data` 任務狀態，前端顯示「正在從交易所下載歷史K線數據...」提示
- **TaskManager.GetResult 缺失**: 補齊 `backtest/task_manager.go` 中缺失的 GetResult 方法

## [3.24.0] - 2026-02-01

### Added
- **幣安現貨價格流**: 實現 Binance Spot WebSocket 價格流支援
  - 新增 `exchange/binance/spot_websocket.go`：現貨 WebSocket 管理器
  - 支援現貨交易對（如 PAXGUSDT）的實時價格推送
  - 使用 aggTrade 流獲取最新成交價格
  - 支援主網與測試網環境

### Fixed
- **現貨交易啟動失敗**: 修復「啟動價格流失敗（WebSocket 是唯一價格來源）：現貨價格流暫未實現」錯誤

## [3.23.0] - 2026-02-01

### Added
- **多語言翻譯優化**: 補齊並優化各語系 i18n
  - WebUI：以 en-US 為基準合併缺失鍵至所有語系，缺譯處暫以英文顯示，避免介面出現裸 key
  - 新增 `webui/scripts/merge-locales.js` 用於補齊鍵
  - 新增 `webui/scripts/zh-cn-to-zh-tw.js`：以 OpenCC 由 zh-CN 生成完整 zh-TW（無需 API）
  - 新增 `webui/scripts/translate-locales.js`：以 Gemini API 批量翻譯各語系（需 GEMINI_API_KEY，可選）
- **文檔**: 新增 `docs/I18N_LOCALES.md` 說明後端 TOML / 前端 JSON 維護流程與腳本用法

### Changed
- **後端 zh-TW.toml**: 統一繁體用詞（儲存/資料/模組/載入/登入等）
- **依賴**: webui 新增 devDependency `opencc-js` 用於簡繁轉換

## [3.22.0] - 2026-02-01

### Added
- **資料匯出功能**: 新增資料匯出頁面 `/data-export`，支援匯出各類交易資料
  - 匯出當前配置（已脫敏，不含 API 金鑰）
  - 匯出交易歷史、訂單歷史、持倉歷史
  - 匯出統計資料、對賬歷史、風控檢查歷史
  - 匯出系統監控資料、應用日誌、審計日誌
  - 全量資料匯出（ZIP 打包）
  - 支援 JSON/CSV 格式選擇和時間範圍篩選
- **側邊欄入口**: 在主導航欄新增「資料匯出」菜單項
- **多語言支援**: 新增資料匯出相關的中文簡體、中文繁體、英文翻譯

## [3.21.0] - 2026-02-01

### Added
- **策略運行狀態面板**: 新增策略運行狀態實時展示功能
  - 可查看每個策略的運行狀態（運行中/已啟用/未啟用）
  - 顯示策略資金分配：已分配、已使用、可用資金
  - 顯示策略統計：交易次數、勝率、總盈虧、交易量
  - 顯示策略持倉和訂單列表
  - 自動每 10 秒刷新數據
- **API**: 新增 `/api/strategies/runtime` 獲取所有策略運行狀態
- **API**: 新增 `/api/strategies/runtime/:id` 獲取單個策略運行狀態
- **CapitalAllocator**: 新增 `GetAllocated()` 方法獲取已分配資金

### Fixed
- **DCA 策略註冊**: 修復 `dca` 策略配置無法被註冊和執行的問題，現在支持 `dca` 和 `dca_enhanced` 兩種配置鍵
- **Systemd 配置**: 修復 `ReadWritePaths` 缺少 `config.yaml` 導致 Web UI 無法保存配置的問題

## [3.20.2] - 2026-02-01

### Fixed
- **CI 編譯**: `positionExchangeAdapter` 補齊 `GetOrderBook` 實作，滿足 `position.IExchange` 介面，修復 GitHub Actions Build (darwin-arm64) 失敗

## [3.20.1] - 2026-02-01

### Added
- **文檔**: 新增 P1/P2 進階功能指南 `docs/GRID_STRATEGY_ADVANCED_FEATURES.md`
- **文檔**: 新增現貨交易指南 `docs/SPOT_TRADING_GUIDE.md`
- **文檔**: 新增風控系統使用指南 `docs/RISK_CONTROL_GUIDE.md`
- **文檔**: 新增 API 參考 `docs/API_REFERENCE.md`
- **文檔**: 新增配置冗餘與遷移說明 `docs/CONFIGURATION_REDUNDANCY_AND_MIGRATION.md`

### Changed
- **配置**: SQLite 路徑統一：當 `database` 與 `storage` 均為 sqlite 時，以 `database.dsn` 為準，自動同步 `storage.path`，避免雙文件冗餘
- **README**: 更新核心特性與功能模組（多策略、技術指標、AI、回測、監控、事件與新聞）
- **README**: 更新模組架構圖，加入 strategy、indicators、ai、backtest、monitor、event、metrics、plugin、webui 等模組說明
- **README**: 新增功能模組概覽表與相關文檔連結

## [3.20.0] - 2026-02-01

### Added
- **P1: 資金費率與趨勢聯動**: 實現資金費率偏向策略與趨勢過濾的智能聯動功能
  - 新增 `funding_rate.trend_sync_enabled` 配置選項，預設為 true
  - 負費率 + 上漲趨勢：放寬趨勢過濾限制，允許少量買入並增加買單數量
  - 高正費率 + 下跌趨勢：強化賣出偏向，強制暫停買入
  - 提升買賣時機質量，優化網格策略效率
- **P2: 訂單簿優化掛單**: 實現基於訂單簿深度的智能掛單價格優化
  - 新增 `trading.orderbook_optimization` 配置模組，支持深度檔位數、最小深度閾值等設定
  - 自動檢測「空洞」區域（深度不足5000 USDT），微調掛單價格至有量檔位
  - 買單向下微調至ask檔位，賣單向上微調至bid檔位，提高成交機率
  - 支持優化間隔控制，降低API調用頻率
  - 微調幅度限制在price_interval的10%內，保持網格結構完整

### Changed
- **配置結構**: `FundingRateConfig` 新增 `TrendSyncEnabled` 欄位
- **配置結構**: `Trading` 新增 `OrderbookOptimization` 配置模組
- **網格策略**: `SuperPositionManager` 增強，支持費率趨勢聯動和訂單簿優化功能

### Fixed
- **P1 費率趨勢聯動**: 修復雙重放大問題，聯動時不再重複乘係數
- **P2 訂單簿優化**: 深度計算改為按前 N 檔累加（符合規格），微調方向邏輯簡化
- **P2 訂單簿優化**: 持倉恢複時賣單槽位也應用訂單簿優化

## [3.18.0] - 2026-02-01

### Added
- **每日統計盈利/止損交易量區分**: 收益統計頁面「每日統計」模組新增「盈利交易量」「止損交易量」兩欄
  - 盈利交易量：pnl>0 的交易數量總和（綠色）
  - 止損交易量：pnl<=0 的交易數量總和（紅色）
- **交易量說明 Tooltip**: 「交易量」表頭懸停提示：當日交易量少通常表示市場震盪較小，成交條件較少達成

### Changed
- **Storage**: `DailyStatisticsWithTradeCount` 新增 `VolumeProfit`、`VolumeStopLoss` 欄位
- **API**: 每日統計回應新增 `volume_profit`、`volume_stop_loss` 欄位

## [3.17.0] - 2026-02-01

### Added
- **監控每日快照** (`monitor/daily_snapshot.go`): 新增每日快照功能，便於營運與排查
- **繁體中文語系** (`i18n/locales/zh-TW.toml`): 新增繁體中文在地化檔
- **文檔 i18n**: 新增 `docs/i18n/README.en.md`、`docs/i18n/README.zh-Hans.md` 多語說明
- **交易所現貨適配器**: 補齊 Binance、Bitget、Bybit、Gate、OKX 現貨適配器與對應 wrapper（`spot_adapter.go`、`wrapper_*_spot.go`）
- **腳本** (`scripts/s2t_comments.py`): 註釋簡繁轉換輔助腳本

### Changed
- **註釋與文檔統一**: 專案內註釋統一為繁體中文或英文，符合專案規範
- **代碼與依賴**: 多處模組小幅調整與依賴更新，保持前後端版本號一致（3.17.0）

## [3.16.4] - 2026-02-01

### Fixed
- **配置備份只讀錯誤**: 修復保存配置時「read-only file system」錯誤
  - 備份目錄改為 `config.yaml` 同級的 `backups/`（不再使用 `config_backups/`）
  - 與 install.sh 的 ReadWritePaths 一致，確保 systemd 下可寫入

### Changed
- **配置備份目錄統一**: 查看、新建備份均使用 `backups/` 目錄
- **install.sh**: 創建 `backups` 目錄並設置 0776 權限，確保運行用戶可寫入

## [3.16.3] - 2026-02-01

### Added
- **概覽頁風控與交易幣種展示**: 在 Overview 頁面新增主要交易幣種列表與風控狀態
  - 全局概覽：顯示主要交易幣種（如 BTCUSDT, ETHUSDT...）、風控狀態（風控暫停交易 / 正常交易）
  - 單一幣種概覽：新增風控狀態卡片，即時顯示是否暫停或正常
  - 交易所下的幣種卡片：若該幣種風控觸發則顯示紅色標籤

## [3.16.2] - 2026-02-01

### Fixed
- **事件中心風控觸發詳情**: 風控觸發事件現在會顯示具體觸發原因
  - 市場異常：顯示「X/Y 幣種異常」及具體條件（如價格低於均線、成交量放大倍數）
  - 深度監控：顯示「深度風控觸發: 交易對 深度 X USDT」
  - 事件詳情中的 JSON 會包含 `reason` 欄位

### Improved
- **風控行為說明**: 風控觸發後會暫停買單與新開倉，待市場/深度恢復後會自動恢復交易（非永久停止）

## [3.16.1] - 2026-02-01

### Fixed
- **現貨交易代碼優化**: 修復多個現貨交易相關的技術問題
  - 修復 Binance Spot PlaceOrder 的 AvgPrice 計算錯誤
  - 修復 OKX Spot GetAccount 的 break 邏輯錯誤  
  - 修復 Gate Spot GetOrderBook 的時間戳處理問題
  - 修復 Bitget Spot 價格精度錯誤處理
  - 在 config.go 添加 MarketType 有效值驗證（"spot"/"futures"）

### Enhanced
- **現貨交易 UI 改進**: 顯著提升現貨交易的用戶體驗
  - SuperPositionManager 已完整支援現貨倉位處理（無 ReduceOnly，槓桿固定為 1）
  - 交易所工廠函數增加不支援現貨的交易所友好提示
  - SymbolManager 新增現貨/合約 Tab 分組視圖，支援按市場類型篩選
  - SymbolMultiSelect 增強市場類型視覺區分（現貨🟢綠色，合約📈紫色）
  - 新手一鍵設置功能支援選擇市場類型（現貨/合約）
  - Web API SymbolItem 新增 market_type 欄位以支援前端市場類型顯示

### Improved
- **交易所現貨支援狀態**: 清晰標示各交易所現貨支援情況
  - 支援現貨: Binance、Bitget、Bybit、Gate.io、OKX
  - 暫不支援: Huobi、KuCoin、Kraken、BitMEX、Phemex、WOO X、CoinEx、Bitrue、XT.COM、BTCC、AscendEX、Poloniex、Crypto.com
  - 選擇不支援的交易所時會顯示友好錯誤提示

## [3.16.0] - 2026-02-01

### Added
- **現貨交易支援**: 系統現已支援現貨交易，不再侷限於合約交易
  - 配置層：`SymbolConfig` 新增 `market_type` 欄位，支援 `"spot"` 或 `"futures"`（預設）
  - 交易所適配器：為 Binance、OKX、Bybit、Bitget、Gate 實現了現貨適配器
  - 倉位管理：現貨模式下自動跳過 `ReduceOnly`，槓桿固定為 1
  - Web API：交易對介面支援 `market_type` 參數區分現貨/合約
  - 前端 UI：交易對管理頁新增市場類型選擇器，可選擇現貨或合約交易
  - 範例交易對：PAXG/USDT（黃金代幣）等現貨交易對

### API
- `GET /api/exchanges/{exchange}/symbols?market_type=spot` - 獲取現貨交易對列表
- `GET /api/exchanges/{exchange}/symbols?market_type=futures` - 獲取合約交易對列表（預設）

## [3.15.0-rc1] - 2026-02-01

### Fixed
- **最大回撤計算修復**: 修復統計頁面最大回撤百分比可能超過 100% 的問題
  - 原邏輯使用累計盈虧直接計算回撤，當從小正值跌到負值時會導致回撤超過 100%（如 189%）
  - 新邏輯使用淨值（虛擬初始本金 + 累計盈虧）計算，確保回撤百分比始終在 0-100% 範圍內

## [3.15.0] - 2026-02-01

### Added
- **多資產預測與驗證**
  - 擴展新聞監控支援多資產：BTC、黃金（PAXGUSDT）
  - 黃金分析：專用 Prompt 與關鍵詞（美聯儲、美元指數、通脹、地緣政治等）
  - 價格歷史記錄：每 5 分鐘寫入 price_history 表
  - 預測驗證：prediction_verification 表，校驗預測方向正確性
  - PAXGUSDT 風控：使用黃金分析結果
  - API: `GET /api/predictions/accuracy`、`GET /api/predictions/history`
  - 前端：資產切換（BTC/黃金）、準確率統計、預測驗證歷史頁
- **參數優化器增強**
  - 交易所選擇器：支援 Binance、Bitget，先選交易所再選交易對
  - K 線週期擴展：支援 1m、5m、15m、30m、1h、4h、1d
  - 常用交易對快捷列表：BTCUSDT、ETHUSDT、BNBUSDT、SOLUSDT、PAXGUSDT、XRPUSDT、DOGEUSDT、ADAUSDT
  - 搜尋空間自動初始化：根據所選交易對當前價格自動設定價格上下限與步長（85%-95% / 105%-120%）

### API
- `GET /api/optimizer/price` - 獲取交易對當前價格
- 優化器 run 請求新增 `exchange` 參數

## [3.14.0] - 2026-02-01

### Added
- **新聞驅動風控**: 基於新聞與 Gemini 的智慧風控系統
  - NewsAPI 每 5 分鐘靜默收集，維護 2 小時新聞快取
  - Gemini 即時搜尋 + 歷史新聞彙總，每 30 分鐘分析一次
  - 預測各時間視窗（2h/4h/6h/12h/24h）價格波動機率，輸出建議（正常/謹慎/減倉/暫停交易）
  - 風控模組根據預測機率自動觸發暫停交易或減倉
  - 手動觸發分析，支援指定焦點事件（如「伊朗大爆炸」）
  - 關鍵詞可在 UI 修改，預設 40+ 條影響幣價的關鍵詞
  - 配置項：NewsAPI Key、Gemini 搜尋開關、分析間隔、風險閾值
  - 新聞分析頁面：當前分析、價格預測、已收集新聞、歷史記錄
  - Prometheus 指標：`quantmesh_news_prediction_probability`、`quantmesh_news_recommendation` 等

### API
- `GET /api/news/analysis` - 最新分析結果
- `POST /api/news/analyze` - 手動觸發分析（支援 focus_event）
- `GET /api/news/collected` - 已收集新聞
- `GET/PUT /api/news/keywords` - 關鍵詞管理
- `GET /api/news/history` - 分析歷史

## [3.13.2] - 2026-02-01

### Fixed
- **首次設定頁面版本號修復**: 修復版本號顯示錯誤
  - 之前顯示的是動態時間戳 `v2.0.{timestamp}`，導致每次打字時版本號都會變化
  - 現在改為建構時從 `package.json` 注入的正確版本號
  - 新增 `vite-env.d.ts` 類型宣告，在 `vite.config.js` 中定義 `__APP_VERSION__` 和 `__BUILD_TIME__`
- **Footer 版本號硬編碼修復**: 頁面底部版本號之前是硬編碼的 v3.8.3，現改為使用 `__APP_VERSION__` 動態讀取

## [3.13.1] - 2026-02-01

### Fixed
- **CGO 編譯修復**: CI/CD 建構時正確啟用 CGO 並安裝 SQLite 依賴
  - 修復 Linux 建構時 `go-sqlite3` 因 CGO 未啟用導致的執行時錯誤
  - 安裝 `build-essential` 和 `libsqlite3-dev` 確保 SQLite 正確連結
  - 解決「密碼管理器未初始化」問題

## [3.13.0] - 2026-02-01

### Added
- **盈利趨勢曲線圖增強**: 盈利管理頁面圖表升級
  - 柱狀圖改為曲線圖，使用 recharts 雙軸展示
  - 新增幣種選擇器，支援選擇交易對
  - 選擇幣種後可疊加顯示該幣種每日價格變化（收盤價 - 開盤價）
  - 雙 Y 軸：左軸盈利金額，右軸價格變化，便於對比盈利與市場表現

## [3.12.0] - 2026-01-31

### Added
- **利潤自動提取定時任務**: 新增利潤提取執行器
  - Immediate 任務：每 5 分鐘檢查規則條件
  - Daily 任務：每天凌晨 2 點執行
  - Weekly 任務：每週一凌晨 2 點執行
  - 根據已實現盈利與規則觸發金額/比例執行內部轉帳
- **交易所內部轉帳**: 交易所介面新增 `InternalTransfer` 方法（幣安已實現，期貨帳戶轉現貨）
- **提取記錄儲存**: 新增 `profit_withdraw_records` 表及儲存介面
  - 支援儲存/更新提取記錄狀態、按帳戶查詢提取歷史
- **手動提取完善**: 手動提取 API 呼叫交易所內部轉帳並持久化記錄
- **提取歷史查詢 API**: `GET /api/profit/history` 回傳真實提取記錄（支援 `limit` 參數）

### Changed
- 提取規則表新增 `last_triggered_at` 欄位，用於 daily/weekly 頻率防重複執行

## [3.11.3] - 2026-01-31

### Changed
- **CI/CD 簡化**: 移除伺服器部署步驟，改用 GitHub Container Registry (ghcr.io) 發布 Docker 映像
- Docker 映像現在發布到 `ghcr.io/ghostsworm/quantmesh`

## [3.11.2] - 2026-01-31

### Fixed
- **CI/CD 修復**: 重構 workflow 架構，先建構所有平台產物再統一建立 release，徹底解決 immutable release 問題

## [3.11.1] - 2026-01-31

### Fixed
- **CI/CD 修復**: 升級 `softprops/action-gh-release` 到 v2，修復並行建構時 release asset 上傳失敗的問題

## [3.11.0] - 2026-01-31

### Added
- **資料匯出功能**: 新增完善的資料匯出策略
  - 配置檔案匯出：下載當前配置與歷史版本（API Key 等敏感資訊自動脫敏）
  - 交易資料匯出：訂單歷史、交易歷史、持倉歷史（支援 CSV/JSON）
  - 統計與對帳：每日統計、對帳歷史、風控檢查歷史
  - 系統資料：系統監控指標匯出
  - 日誌匯出：應用日誌、合規審計交易日誌
  - 一鍵全量匯出：ZIP 打包所有資料
  - 匯出 API 支援時間範圍、交易所、交易對等過濾參數

### Added (API)
- `GET /api/export/config` - 下載當前配置（脫敏）
- `GET /api/export/config/history/:version` - 下載歷史配置
- `GET /api/export/trades` - 匯出交易歷史
- `GET /api/export/orders` - 匯出訂單歷史
- `GET /api/export/positions` - 匯出持倉歷史
- `GET /api/export/statistics` - 匯出統計資料
- `GET /api/export/reconciliation` - 匯出對帳歷史
- `GET /api/export/risk-checks` - 匯出風控檢查歷史
- `GET /api/export/system-metrics` - 匯出系統監控
- `GET /api/export/logs` - 匯出應用日誌
- `GET /api/export/audit-logs` - 匯出審計日誌（ZIP）
- `GET /api/export/all` - 全量資料匯出（ZIP）

## [3.10.0] - 2026-01-31

### Added
- **每日統計增強**: 新增市場漲跌幅與最大回撤指標
  - 每日統計表格新增「開盤/收盤」列，顯示當日標的開盤價與收盤價
  - 每日統計表格新增「漲跌幅」列，顯示當日價格變化百分比
  - 每日統計表格新增「累計盈虧」列，顯示累計盈虧金額
  - 關鍵指標卡片新增「最大回撤」指標，顯示回撤百分比與金額
  - 回撤超過 10% 時自動高亮警示

### Changed
- 統計卡片版面調整為更緊湊的 5 列展示

## [3.9.0] - 2026-01-31

### Added
- **線上 YAML 配置編輯器**: 新增完整的線上配置編輯功能
  - 使用 Monaco Editor 提供語法高亮與程式碼摺疊
  - 即時 YAML 語法錯誤提示
  - 儲存前 Diff 預覽確認，支援並排對比與統一視圖
  - 使用 react-diff-viewer 渲染差異

- **配置歷史版本管理**: 新增配置版本控制功能
  - 歷史版本儲存到資料庫（SQLite），永久保存
  - 本機磁碟備份保留最近 10 個版本
  - 支援檢視任意歷史版本的完整內容
  - 支援任意兩個版本之間的 Diff 對比（包含與當前版本對比）
  - 一鍵還原到指定歷史版本，還原前自動備份當前配置
  - 配置修改後自動記錄歷史版本

- **後端 API**: 新增配置歷史相關介面
  - `GET /api/config/history` - 獲取歷史版本列表
  - `GET /api/config/history/:version` - 獲取指定版本內容
  - `POST /api/config/history/:version/restore` - 還原到指定版本
  - `POST /api/config/history/diff` - 對比任意兩個版本
  - `POST /api/config/validate-yaml` - 驗證 YAML 配置
  - `POST /api/config/update-yaml` - 更新 YAML 配置

### Changed
- **配置備份數量**: 本機磁碟備份從 50 個減少到 10 個
- **配置頁面**: 全域視圖新增「YAML 編輯器」與「歷史版本」兩個 Tab

## [3.8.3] - 2026-01-31

### Added
- **安裝腳本**: 新增 `install.sh` 自動安裝腳本，支援一鍵部署
  - 自動安裝二進位檔到 `/opt/quantmesh`
  - 自動設定 systemd 服務
  - 智慧處理配置檔案（保留/覆蓋/備份）
  - 支援從舊路徑遷移資料（歷史誤拼目錄名 `quntmesh` 亦會處理）
  - 建立 quantmesh 使用者並設定安全權限

### Changed
- **Release 打包優化**: GitHub Actions 建構的 Linux 發行包現在包含完整的安裝工具
  - 包含 `install.sh` 安裝腳本
  - 包含 `quantmesh.service` systemd 服務檔
  - 包含 `backup.sh` 與 `restore.sh` 輔助腳本
  - 解壓後可直接執行 `sudo ./install.sh` 完成安裝

### Fixed
- **版本號同步**: 統一前後端版本號

## [3.8.2] - 2026-01-31

### Fixed
- **交易對配置自動儲存**: 修復新增/編輯/刪除交易對後重新整理頁面配置遺失的問題
  - 之前 `SymbolManager` 元件的 `onUpdate` 回呼只更新了本機 React 狀態，未提交到後端
  - 現在交易對變更後會自動呼叫 `updateConfig` API 儲存到後端
  - 新增儲存成功/失敗的 Toast 提示

## [3.4.5] - 2026-01-24

### Improved
- **概覽頁預設展開交易所**: 概覽頁面預設展開所有交易所下的交易對列表，無需手動點擊
  - 使用 `defaultIndex` 屬性自動展開所有 Accordion 項目
  - 優化使用者體驗，快速檢視所有交易對狀態

## [3.4.4] - 2025-01-01

### Fixed
- **CI 建構修復**: 修復 GitHub Actions 建構失敗問題
  - 確保 `web/dist` 目錄至少有一個檔案，避免 `go:embed dist/*` 報錯
  - 改進前端建構步驟，新增更好的錯誤處理與降級方案
  - 當前端建構失敗時，建立佔位檔案以確保 Go 建構可以繼續

## [3.4.3] - 2025-01-01

### Added
- **內建非同步 AI 任務系統**: 整合完整的非同步 AI 呼叫能力，無需依賴外部 `go-gemini-proxy` 服務
  - 新增 `AsyncTask` 模型支援非同步任務持久化（支援 SQLite/PostgreSQL/MySQL）
  - 新增 `TaskService` 提供任務 CRUD 操作
  - 新增 `AIService` 封裝 Gemini API 直接呼叫
  - 新增 `TaskProcessor` 背景任務處理器，支援並行控制與重試機制
- **多交易對管理與資金分配增強**: 完善交易對管理與資金分配系統
  - 支援批次新增常用交易對（BTC/ETH/SOL 等）
  - 策略資金配置持久化，支援最大資金限額、佔比、儲備金比例等
  - 即時資金分配視圖，顯示各策略的已分配/已使用/可用資金
  - 交易對啟用/停用控制
- **交易所盈虧診斷 API**: 新增 `/api/exchange/profit-diagnosis` 介面，提供交易所盈虧分析
- **精度調整優化**: Binance 適配器支援 TickSize/StepSize，自動從交易所獲取最小變動單位

### Changed
- **統一 AI 存取方式**: 移除 `native`/`proxy` 存取模式選擇，統一使用內建非同步系統
  - `GeminiClient` 重構為 `AsyncGeminiClient`，內部自動處理任務建立與輪詢
  - 配置檔案移除 `access_mode` 與 `proxy` 相關配置項
  - 前端移除 AI 存取方式選擇 UI 與代理配置表單
- **簡化 API 介面**: `/api/ai/generate-config` 介面移除存取模式與代理相關參數
- **網格參數優化**: 修復網格參數價格間隔單位，從百分比改為 USDT 絕對值
- **專案檔案結構優化**: 整理專案檔案結構，移動測試檔、腳本與文件到專屬目錄
- **README 優化**: 新增徽章、效能指標與對比表

### Fixed
- **價差監控修復**: 修復價差監控中所有幣種使用同一個合約價格的問題
  - 修改 13 個交易所適配器的 `GetLatestPrice` 方法簽名，新增 symbol 參數
  - 現在能正確顯示每個幣種（SOL/ETH/BNB/BTC）的實際合約價格
- **首頁 Dashboard 修復**: 
  - 資料口徑統一：P&L/成交量改為讀取 `/api/statistics` 累計資料
  - 修復 uptime=0 時 trades/hour 計算導致的 NaN 顯示
  - 新增價格回退機制，當 status.current_price 不可用時使用 positionsSummary 中的價格
- **國際化完善**: 修復首頁 Dashboard 的國際化問題，補全 zh-CN/zh-TW 翻譯
- **對帳校驗頁面修復**: 修復預計盈利曲線鋸齒跳動問題

### Security
- **API Token 保護**: AI 呼叫完全在本機完成，敏感的 API Key 不再傳送到外部服務

### Removed
- 移除對外部 `gemini.facev.app` 代理服務的依賴
- 移除 `ProxyGeminiClient` 與 `NativeGeminiClient` 雙模式實作
- 移除配置中的 `ai.access_mode`、`ai.proxy.base_url`、`ai.proxy.username`、`ai.proxy.password` 欄位

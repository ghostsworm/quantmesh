package main

const (
	zhGroupConfigHelp    = "只包含保护组列表的本地 JSON 或 YAML 文件"
	zhGroupIDHelp        = "用于预览的 shadow 保护组 ID"
	zhGroupFlagsRequired = "-group-config 和 -group-id 必须同时指定；配置须为本地文件"
	zhInputHelp          = "本地快照 JSON 路径，使用 - 从标准输入读取"
	zhFormatHelp         = "报告格式：json 或 markdown"
	zhInputRequired      = "需要指定 -input 快照路径或 -input -"
	zhInvalidFormat      = "-format 只支持 json 和 markdown"
	zhOpenSnapshot       = "打开快照: %w"
	zhUnknownAmount      = "无法判断"
	zhDeribitHelp        = "采集 Deribit 公开合约和盘口，不访问账户"
	zhAccountsHelp       = "导入脱敏账户快照的路径（仅公开行情模式）"
	zhSamplesHelp        = "公开行情采样次数（1～60）"
	zhIntervalHelp       = "连续采样的等待间隔（至少 15 秒）"
	zhDeribitAccountHelp = "采集独占 Deribit 期权子账户，填写预期的数字账户 ID"
	zhGridOriginHelp     = "采集 QuantMesh 网格账本，填写运行实例的 HTTPS 或本机地址"
	zhInvalidObservation = "连续采样与账户导入仅用于公开行情模式；检查路径、次数和间隔"
)

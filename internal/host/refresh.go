package host

// RefreshResult 汇总宿主强制刷新查询的覆盖情况
type RefreshResult struct {
	Queried int // 本次尝试查询的目标资料数
	Failed  int // 本次未完成必要查询或转换的目标数
}

package prenode

import (
	"GoSearch/enum"
	"GoSearch/internal/searchcontextv2"
)

type ReWrite struct{}

// 重写
func (n *ReWrite) Name() string {
	return "re_write"
}
func (n *ReWrite) Requires() []string {
	return []string{"tokenize_query"}
}
func (n *ReWrite) Produces() []string {
	return []string{"re_write"}
}
func (n *ReWrite) Scene() []string {
	return []string{"*"}
}
func (n *ReWrite) Run(ctx *searchcontextv2.SearchContextV2) error {
	//零查询 走热门/推荐
	if ctx.IsZeroQuery {
		return nil
	}
	//编辑距离+布隆过滤
	//先走布隆过滤 判断是否存在这个词

	//再走编辑距离 进行词纠错--->BK-TREE
	//失败了就按照原来的词进行查询
	return nil
}
func (n *ReWrite) Strategy() enum.FailureStrategy {
	return enum.Ignore
}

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
	return []string{"safe_query"}
}
func (n *ReWrite) Produces() []string {
	return []string{"re_write"}
}
func (n *ReWrite) Scene() []string {
	return []string{"*"}
}
func (n *ReWrite) Run(ctx *searchcontextv2.SearchContextV2) error {
	//编辑距离+布隆过滤
	return nil
}
func (n *ReWrite) Strategy() enum.FailureStrategy {
	return enum.Abort
}

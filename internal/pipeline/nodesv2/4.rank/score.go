package rank

//打分排序
//先用Go实现 再用RUST重构

import (
	"GoSearch/enum"
	"GoSearch/internal/searchcontextv2"
)

type Score struct{}

// 重写
func (n *Score) Name() string {
	return "re_write"
}
func (n *Score) Requires() []string {
	return []string{"safe_query"}
}
func (n *Score) Produces() []string {
	return []string{"re_write"}
}
func (n *Score) Scene() []string {
	return []string{"*"}
}
func (n *Score) Run(ctx *searchcontextv2.SearchContextV2) error {
	//分词
	return nil
}
func (n *Score) Strategy() enum.FailureStrategy {
	return enum.Abort
}

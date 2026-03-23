package merge

import (
	"GoSearch/enum"
	"GoSearch/internal/searchcontextv2"
)

type TopK struct{}

// 重写
func (n *TopK) Name() string {
	return "re_write"
}
func (n *TopK) Requires() []string {
	return []string{"safe_query"}
}
func (n *TopK) Produces() []string {
	return []string{"re_write"}
}
func (n *TopK) Scene() []string {
	return []string{"*"}
}
func (n *TopK) Run(ctx *searchcontextv2.SearchContextV2) error {
	//分词
	return nil
}
func (n *TopK) Strategy() enum.FailureStrategy {
	return enum.Abort
}

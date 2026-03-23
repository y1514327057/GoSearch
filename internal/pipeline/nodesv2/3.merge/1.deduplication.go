package merge

import (
	"GoSearch/enum"
	"GoSearch/internal/searchcontextv2"
)

type DeDuplication struct{}

// 重写
func (n *DeDuplication) Name() string {
	return "re_write"
}
func (n *DeDuplication) Requires() []string {
	return []string{"safe_query"}
}
func (n *DeDuplication) Produces() []string {
	return []string{"re_write"}
}
func (n *DeDuplication) Scene() []string {
	return []string{"*"}
}
func (n *DeDuplication) Run(ctx *searchcontextv2.SearchContextV2) error {
	//分词
	return nil
}
func (n *DeDuplication) Strategy() enum.FailureStrategy {
	return enum.Abort
}

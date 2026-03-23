package merge

import (
	"GoSearch/enum"
	"GoSearch/internal/searchcontextv2"
)

type Normalization struct{}

// 重写
func (n *Normalization) Name() string {
	return "re_write"
}
func (n *Normalization) Requires() []string {
	return []string{"safe_query"}
}
func (n *Normalization) Produces() []string {
	return []string{"re_write"}
}
func (n *Normalization) Scene() []string {
	return []string{"*"}
}
func (n *Normalization) Run(ctx *searchcontextv2.SearchContextV2) error {
	//分词
	return nil
}
func (n *Normalization) Strategy() enum.FailureStrategy {
	return enum.Abort
}

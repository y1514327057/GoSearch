package prenode

import (
	"GoSearch/enum"
	"GoSearch/internal/searchcontextv2"
)

type Tokenized struct{}

// 重写
func (n *Tokenized) Name() string {
	return "re_write"
}
func (n *Tokenized) Requires() []string {
	return []string{"safe_query"}
}
func (n *Tokenized) Produces() []string {
	return []string{"re_write"}
}
func (n *Tokenized) Scene() []string {
	return []string{"*"}
}
func (n *Tokenized) Run(ctx *searchcontextv2.SearchContextV2) error {
	//分词
	return nil
}
func (n *Tokenized) Strategy() enum.FailureStrategy {
	return enum.Abort
}

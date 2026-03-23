package wrap

//打包成Response返回

import (
	"GoSearch/enum"
	"GoSearch/internal/searchcontextv2"
)

type Wrap struct{}

// 重写
func (n *Wrap) Name() string {
	return "re_write"
}
func (n *Wrap) Requires() []string {
	return []string{"safe_query"}
}
func (n *Wrap) Produces() []string {
	return []string{"re_write"}
}
func (n *Wrap) Scene() []string {
	return []string{"*"}
}
func (n *Wrap) Run(ctx *searchcontextv2.SearchContextV2) error {
	//分词
	return nil
}
func (n *Wrap) Strategy() enum.FailureStrategy {
	return enum.Abort
}

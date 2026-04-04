package prenode

import (
	"GoSearch/enum"
	"GoSearch/internal/searchcontextv2"
)

type Embedding struct{}

func (n *Embedding) Name() string {
	return "embed"
}
func (n *Embedding) Requires() []string {
	return []string{"re_write"}
}
func (n *Embedding) Produces() []string {
	return []string{"embed_query"}
}
func (n *Embedding) Scene() []string {
	return []string{"*"}
}
func (n *Embedding) Run(ctx *searchcontextv2.SearchContextV2) error {
	//向量化 （语句+用户画像)
	//调用fastembed->512维度
	return nil
}
func (n *Embedding) Strategy() enum.FailureStrategy {
	return enum.Abort
}

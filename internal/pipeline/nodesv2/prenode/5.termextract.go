package prenode

import (
	"GoSearch/enum"
	"GoSearch/internal/searchcontextv2"
)

type TextExtract struct{}

func (n *TextExtract) Name() string {
	return "term_extract"
}
func (n *TextExtract) Requires() []string {
	return []string{"embed_query"}
}
func (n *TextExtract) Produces() []string {
	return []string{"term_extract"}
}
func (n *TextExtract) Scene() []string {
	return []string{"*"}
}
func (n *TextExtract) Run(ctx *searchcontextv2.SearchContextV2) error {
	//LLM调用->权重分配
	return nil
}
func (n *TextExtract) Strategy() enum.FailureStrategy {
	return enum.Abort
}

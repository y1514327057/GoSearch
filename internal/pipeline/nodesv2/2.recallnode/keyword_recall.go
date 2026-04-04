package recallnode

import (
	"GoSearch/enum"
	"GoSearch/internal/searchcontextv2"
)

type KeyWordRecall struct{}

// 文本召回
func (n *KeyWordRecall) Name() string {
	return "keyword_recall"
}
func (n *KeyWordRecall) Requires() []string {
	return []string{"term_extract"}
}
func (n *KeyWordRecall) Produces() []string {
	return []string{""}
}
func (n *KeyWordRecall) Scene() []string {
	return []string{"*"}
}
func (n *KeyWordRecall) Run(ctx *searchcontextv2.SearchContextV2) error {
	return nil
}
func (n *KeyWordRecall) Strategy() enum.FailureStrategy {
	return enum.Abort
}

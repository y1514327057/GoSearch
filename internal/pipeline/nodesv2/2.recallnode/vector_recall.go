package recallnode

import (
	"GoSearch/enum"
	"GoSearch/internal/searchcontextv2"
)

type VectorRecall struct{}

// 向量召回
func (n *VectorRecall) Name() string {
	return "vector_recall"
}
func (n *VectorRecall) Requires() []string {
	return []string{"term_extract"}
}
func (n *VectorRecall) Produces() []string {
	return []string{""}
}
func (n *VectorRecall) Scene() []string {
	return []string{"*"}
}
func (n *VectorRecall) Run(ctx *searchcontextv2.SearchContextV2) error {
	//分词
	return nil
}
func (n *VectorRecall) Strategy() enum.FailureStrategy {
	return enum.Abort
}

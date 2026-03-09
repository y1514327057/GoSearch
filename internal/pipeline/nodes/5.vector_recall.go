package nodes

import (
	"GoSearch/enum"
	"GoSearch/internal/searchcontext"
)

// 向量召回
type VectorRecallNode struct {
}

func (n *VectorRecallNode) Name() string {
	return "vector_recall"
}

func (n *VectorRecallNode) Requires() []string {
	return []string{"EmbeddedTokens"}
}
func (n *VectorRecallNode) Produces() []string {
	return []string{"VectorDocs"}
}
func (n *VectorRecallNode) Strategy() enum.FailureStrategy {
	return enum.Ignore
}
func (n *VectorRecallNode) Run(ctx *searchcontext.SearchContext) error {
	//查询DashVector数据库---->用别的向量库替代

	return nil
}

package nodes

import (
	"GoSearch/enum"
	"GoSearch/internal/pipeline"
	"GoSearch/internal/searchcontext"
)

//风控管理节点

type SafetyNode struct {
	pipeline.BaseNode
}

func (n *SafetyNode) Name() string {
	return "safety_node"
}
func (n *SafetyNode) Requires() []string {
	return []string{"NormalizedQuery"}
}
func (n *SafetyNode) Produces() []string {
	return []string{"SafetyQuery"}
}
func (n *SafetyNode) Strategy() enum.FailureStrategy {
	return enum.Abort
}
func (n *SafetyNode) Run(ctx *searchcontext.SearchContext) error {
	query := ctx.State.NormalizedQuery
	ctx.State.SafetyQuery = query
	return nil
}

//正则

//向量相似度

//AI推理模型

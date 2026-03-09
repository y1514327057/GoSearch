package nodes

import (
	"GoSearch/enum"
	"GoSearch/internal/pipeline"
	"GoSearch/internal/searchcontext"
)

type RankNode struct {
	pipeline.BaseNode
}

func (n *RankNode) Name() string {
	return "rank_node"
}
func (n *RankNode) Requires() []string {
	return []string{"TextDocs"}
}
func (n *RankNode) Produces() []string {
	return []string{"RankedTextIds"}
}

func (n *RankNode) Strategy() enum.FailureStrategy {
	return enum.FastFail
}
func (n *RankNode) Run(ctx *searchcontext.SearchContext) error {
	//二次排序
	return nil
}

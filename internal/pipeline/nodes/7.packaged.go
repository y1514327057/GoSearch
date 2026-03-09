package nodes

import (
	"GoSearch/enum"
	"GoSearch/internal/pipeline"
	"GoSearch/internal/searchcontext"
)

type PackagedNode struct {
	pipeline.BaseNode
}

func (n *PackagedNode) Name() string {
	return "packaged_node"
}
func (n *PackagedNode) Requires() []string {
	return []string{"RankedTextIds"}
}
func (n *PackagedNode) Strategy() enum.FailureStrategy {
	return enum.FastFail
}

// 包装返回 + 过滤黑名单
func (n *PackagedNode) Run(ctx *searchcontext.SearchContext) error {
	return nil
}

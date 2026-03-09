package nodes

import (
	"GoSearch/enum"
	"GoSearch/internal/pipeline"
	"GoSearch/internal/searchcontext"
	"fmt"
	"strings"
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
	//TODO检测违禁词---->需要模型检测
	query := ctx.State.NormalizedQuery
	//TODO AI过滤
	blackList := []string{"A", "B", "C"}
	for _, word := range blackList {
		if strings.Contains(query, word) {
			ctx.Abort = true
			ctx.AbortedReason = fmt.Sprintf("sensitive content detected:[%s]", word)
			return nil
		}
	}
	ctx.State.SafetyQuery = query
	return nil
}

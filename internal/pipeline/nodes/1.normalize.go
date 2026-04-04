package nodes

import (
	"GoSearch/enum"
	"GoSearch/internal/pipeline"
	"GoSearch/internal/searchcontext"
	"strings"
)

type NormalizeNode struct {
	pipeline.BaseNode
}

func (n *NormalizeNode) Name() string {
	return "normalize_node"
}

func (n *NormalizeNode) Produces() []string {
	return []string{"NormalizedQuery"}
}

func (n *NormalizeNode) Strategy() enum.FailureStrategy {
	return enum.FastFail
}

// 预处理节点
func (n *NormalizeNode) Run(ctx *searchcontext.SearchContext) error {
	n.fillDefault(ctx)
	rawQuery := n.cleanQuery(ctx.RawRequest.Query)
	if rawQuery == "" && ctx.RawRequest.Query != "" {
		ctx.Abort = true
		ctx.AbortedReason = "no valid keywords found after cleaning"
		return nil
	}
	query := strings.ToLower(rawQuery)

	ctx.State.NormalizedQuery = query
	return nil
}
func (n *NormalizeNode) fillDefault(ctx *searchcontext.SearchContext) {
	if len(ctx.RawRequest.Types) == 0 {
		ctx.RuntimeParams.Types = []string{"all"}
	}
	if len(ctx.RawRequest.SortBy) == 0 {
		ctx.RuntimeParams.SortStrategy = []string{"weight"}
	}
}

func (n *NormalizeNode) cleanQuery(input string) string {
	//加上特殊字符
	badChars := []string{"'", ";", "--", "\x00", "\\", "\"", "(", ")", "*"}
	res := input
	for _, s := range badChars {
		res = strings.ReplaceAll(res, s, "")
	}
	res = strings.Join(strings.Fields(res), " ")
	return res
}

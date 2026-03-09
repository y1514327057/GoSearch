package nodes

import (
	"GoSearch/enum"
	"GoSearch/internal/pipeline"
	"GoSearch/internal/searchcontext"
	"strings"
)

// 原始查询词处理,数据清理
type NormalizeNode struct {
	pipeline.BaseNode
}

// 节点名字
func (n *NormalizeNode) Name() string {
	return "normalize_node"
}

// 产生的数据
func (n *NormalizeNode) Produces() []string {
	return []string{"NormalizedQuery"}
}

// 失败策略
func (n *NormalizeNode) Strategy() enum.FailureStrategy {
	return enum.FastFail
}

// 运行过程
func (n *NormalizeNode) Run(ctx *searchcontext.SearchContext) error {
	//默认参数填充
	n.fillDefault(ctx)
	//数据清洗
	rawQuery := n.cleanQuery(ctx.RawRequest.Query)
	if rawQuery == "" && ctx.RawRequest.Query != "" {
		ctx.Abort = true
		ctx.AbortedReason = "no valid keywords found after cleaning"
		return nil
	}
	//统一转小写
	query := strings.ToLower(rawQuery)

	ctx.State.NormalizedQuery = query
	return nil
}

// 参数默认填充
func (n *NormalizeNode) fillDefault(ctx *searchcontext.SearchContext) {
	if len(ctx.RawRequest.Types) == 0 {
		ctx.RuntimeParams.Types = []string{"all"}
	}
	if len(ctx.RawRequest.SortBy) == 0 {
		//默认排序策略
		ctx.RuntimeParams.SortStrategy = []string{"weight"}
	}
}

// 数据清理
func (n *NormalizeNode) cleanQuery(input string) string {
	//防止SQL注入这种简单的，然后给请求过来的数据过滤一下
	badChars := []string{"'", ";", "--", "\x00", "\\", "\"", "(", ")", "*"}
	res := input
	for _, s := range badChars {
		res = strings.ReplaceAll(res, s, "")
	}
	//粗粒度分词 按 空格分词
	res = strings.Join(strings.Fields(res), " ")
	return res
}

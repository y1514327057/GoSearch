package prenode

import (
	"GoSearch/enum"
	"GoSearch/internal/searchcontextv2"
	"errors"
	"strings"
)

type Safety struct{}

// 安全校验
func (n *Safety) Name() string {
	return "safety_check"
}
func (n *Safety) Requires() []string {
	return []string{"valid_params"}
}
func (n *Safety) Produces() []string {
	return []string{"safe_query"}
}
func (n *Safety) Scene() []string {
	return []string{"*"}
}
func (n *Safety) Strategy() enum.FailureStrategy {
	return enum.FastFail
}

func (n *Safety) Run(ctx *searchcontextv2.SearchContextV2) error {
	if ctx.IsZeroQuery {
		//零查询 走热门/推荐
		return nil
	}
	// 模拟敏感词过滤
	//TODO模型构建
	blackList := []string{"违禁词1", "违禁词2"}
	for _, word := range blackList {
		if strings.Contains(ctx.Signals.RawQuery, word) {
			return errors.New("Invalidate Words")
		}
	}
	// 没问题则将原始 Query 赋值给后续使用的 CleanQuery
	ctx.Signals.CleanQuery = ctx.Signals.RawQuery
	return nil
}

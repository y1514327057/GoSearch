package nodesdetect

import (
	"GoSearch/enum"
	"GoSearch/internal/searchcontextdetect"
	"regexp"
)

type RegexNode struct {
	rules map[string]*regexp.Regexp
}

func (n *RegexNode) Name() string {
	return "regex"
}
func (n *RegexNode) Requires() []string {
	return []string{"KeyWord"}
}
func (n *RegexNode) Produces() []string {
	return []string{"Regex"}
}

func (n *RegexNode) Strategy() enum.FailureStrategy {
	return enum.FastFail
}

// 正则表达式
func (n *RegexNode) Run(ctx *searchcontextdetect.SearchContextDetect) error {
	//只有小文本用正则
	if ctx.IsMalicious {
		return nil
	}
	//遍历预定义的正则规则
	for name, re := range n.rules {
		if re.MatchString(ctx.NormalizeText) {
			ctx.IsMalicious = true
			ctx.Reason = "正则匹配模式:" + name
			ctx.Score = 0.9
			break
		}
	}
	return nil
}

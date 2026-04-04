package nodesdetect

import (
	"GoSearch/enum"
	"GoSearch/internal/searchcontextdetect"
)

type RegexNode struct {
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
	if ctx.IsMalicious {
		return nil
	}
	found := n.goRegexMatch(ctx.NormalizeText)
	if found {
		ctx.IsMalicious = true
	}
	return nil
}
func (n *RegexNode) goRegexMatch(text string) bool {
	return false
}

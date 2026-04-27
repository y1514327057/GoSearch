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

// 正则匹配
func (n *RegexNode) Run(ctx *searchcontextdetect.SearchContextDetect) error {
	if ctx.IsMalicious {
		return nil
	}

	return nil
}

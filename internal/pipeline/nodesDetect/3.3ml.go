package nodesdetect

import (
	"GoSearch/enum"
	"GoSearch/internal/searchcontextdetect"
)

type MLNode struct {
}

func (n *MLNode) Name() string {
	return "ml"
}
func (n *MLNode) Requires() []string {
	return []string{"Regex"}
}
func (n *MLNode) Produces() []string {
	return []string{"ML"}
}

func (n *MLNode) Strategy() enum.FailureStrategy {
	return enum.FastFail
}

// 分类模型
func (n *MLNode) Run(ctx *searchcontextdetect.SearchContextDetect) error {
	//TODO分类模型

	return nil
}

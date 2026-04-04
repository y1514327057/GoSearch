package nodesdetect

import (
	"GoSearch/enum"
	"GoSearch/internal/searchcontextdetect"
)

type Wrapped struct {
}

func (n *Wrapped) Name() string {
	return "wrap"
}
func (n *Wrapped) Requires() []string {
	return []string{"ML"}
}
func (n *Wrapped) Produces() []string {
	return []string{"Wrap"}
}

func (n *Wrapped) Strategy() enum.FailureStrategy {
	return enum.FastFail
}

// 结果封装返回
func (n *Wrapped) Run(ctx *searchcontextdetect.SearchContextDetect) error {
	return nil
}

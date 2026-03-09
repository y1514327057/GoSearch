package nodes

import (
	"GoSearch/enum"
	"GoSearch/internal/searchcontext"
)

type CoreSelectNode struct{}

func (n *CoreSelectNode) Name() string {
	return "core_select_node"
}

func (n *CoreSelectNode) Requires() []string {
	return []string{"Tokens"}
}
func (n *CoreSelectNode) Produces() []string {
	return []string{"CoreTokens"}
}
func (n *CoreSelectNode) Strategy() enum.FailureStrategy {
	return enum.FastFail
}

// 搜索的核心----->确保搜索质量   做成训练模型---->去使用
func (n *CoreSelectNode) Run(ctx *searchcontext.SearchContext) error {
	return nil
}

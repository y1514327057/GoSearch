package pipeline

import (
	"GoSearch/enum"
	"GoSearch/internal/searchcontext"
)

// Node表示一个算子执行逻辑
// Go里面隐式实现
type Node interface {
	//节点名字
	Name() string
	//需要的数据
	Requires() []string
	//产生的数据
	Produces() []string
	//每个节点的执行情况
	Run(ctx *searchcontext.SearchContext) error
	//节点的失败策略
	Strategy() enum.FailureStrategy
}
type Fallback interface {
	HandleFallback(ctx *searchcontext.SearchContext, err error) error
}

// 默认实现方法
type BaseNode struct {
}

func (b *BaseNode) Requires() []string {
	return []string{}
}
func (b *BaseNode) Produces() []string {
	return []string{}
}
func (b *BaseNode) Strategy() enum.FailureStrategy {
	return enum.FastFail
}

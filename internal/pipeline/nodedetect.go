package pipeline

import (
	"GoSearch/enum"
	"GoSearch/internal/searchcontextdetect"
)

type NodeDetect interface {
	//节点名字
	Name() string
	//需要的数据
	Requires() []string
	//产生的数据
	Produces() []string
	//每个节点的执行情况
	Run(ctx *searchcontextdetect.SearchContextDetect) error
	//节点的失败策略
	Strategy() enum.FailureStrategy
}
type FallbackDetect interface {
	HandleFallbackDetect(ctx *searchcontextdetect.SearchContextDetect, err error) error
}

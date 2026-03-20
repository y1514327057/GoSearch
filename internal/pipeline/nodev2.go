package pipeline

import (
	"GoSearch/enum"
	"GoSearch/internal/searchcontextv2"
)

type NodeV2 interface {
	Name() string
	Requires() []string
	Produces() []string
	//支持的场景
	Scene() []string
	Run(ctx *searchcontextv2.SearchContextV2) error
	Strategy() enum.FailureStrategy
}
type FallbackV2 interface {
	HandleFallbackV2(ctx *searchcontextv2.SearchContextV2, err error) error
}

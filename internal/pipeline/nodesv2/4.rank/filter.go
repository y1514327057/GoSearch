package rank

//根据用户画像过滤
//黑名单
//最近感兴趣的部分

import (
	"GoSearch/enum"
	"GoSearch/internal/searchcontextv2"
)

type Filter struct{}

func (n *Filter) Name() string {
	return "re_write"
}
func (n *Filter) Requires() []string {
	return []string{"safe_query"}
}
func (n *Filter) Produces() []string {
	return []string{"re_write"}
}
func (n *Filter) Scene() []string {
	return []string{"*"}
}
func (n *Filter) Run(ctx *searchcontextv2.SearchContextV2) error {
	//分词
	return nil
}
func (n *Filter) Strategy() enum.FailureStrategy {
	return enum.Abort
}

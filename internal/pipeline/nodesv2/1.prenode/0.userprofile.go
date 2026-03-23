package prenode

//拿到用户画像

import (
	"GoSearch/enum"
	"GoSearch/internal/searchcontextv2"
)

type UserProfile struct{}

// 参数校验+填充
func (n *UserProfile) Name() string {
	return "param_check"
}
func (n *UserProfile) Requires() []string {
	return []string{}
}
func (n *UserProfile) Produces() []string {
	return []string{}
}
func (n *UserProfile) Scene() []string {
	return []string{"*"}
}
func (n *UserProfile) Strategy() enum.FailureStrategy {
	return enum.Abort
}
func (n *UserProfile) Run(ctx *searchcontextv2.SearchContextV2) error {
	//获取用户画像
	//游客处理
	if ctx.UserID == "" {
		ctx.IsTourist = true
		return nil
	}
	//获取画像
	//从redis/mongodb中拿

	return nil
}

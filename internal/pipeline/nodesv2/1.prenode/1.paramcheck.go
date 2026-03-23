package prenode

import (
	"GoSearch/enum"
	"GoSearch/internal/searchcontextv2"
)

type ParamCheck struct{}

// 参数校验+填充
func (n *ParamCheck) Name() string {
	return "param_check"
}
func (n *ParamCheck) Requires() []string {
	return []string{}
}
func (n *ParamCheck) Produces() []string {
	return []string{"valid_params"}
}
func (n *ParamCheck) Scene() []string {
	return []string{"*"}
}
func (n *ParamCheck) Strategy() enum.FailureStrategy {
	return enum.Abort
}
func (n *ParamCheck) Run(ctx *searchcontextv2.SearchContextV2) error {
	//如果是QueryRaw是Nil可以接受,直接走推荐逻辑
	//默认参数填充这里可以
	return nil
}

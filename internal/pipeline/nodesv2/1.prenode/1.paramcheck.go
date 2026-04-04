package prenode

import (
	"GoSearch/enum"
	"GoSearch/internal/searchcontextv2"
	"GoSearch/utils"
	"fmt"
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
	return enum.FastFail
}
func (n *ParamCheck) Run(ctx *searchcontextv2.SearchContextV2) error {
	//如果是QueryRaw是Nil可以接受,直接走默认策略
	if ctx.Signals.RawQuery == "" {
		ctx.IsZeroQuery = true
		return nil
	}
	//默认参数填充
	if err := defaultFullParam(ctx); err != nil {
		return err
	}
	return nil
}
func defaultFullParam(ctx *searchcontextv2.SearchContextV2) error {
	params := &ctx.RuntimeParams
	if params.Limit <= 0 {
		params.Limit = 20
	} else if params.Limit > 100 {
		// 工业级规范：强制设置上限（如 100），防止恶意爬虫或误操作压垮后端
		params.Limit = 100
	}
	if params.Page <= 0 {
		params.Page = 1
	}
	if len(params.SortStrategy) == 0 {
		params.SortStrategy = []string{"default"}
	}

	// 4. 内容类型默认值
	// 如果不指定，默认召回所有类型（article, video, code 等）
	if len(params.Types) == 0 {
		params.Types = []string{"all"}
	}
	if ctx.UserID == "" {
		id := utils.GenerateRandomID()
		if id == "000000" {
			return fmt.Errorf("CreateUID Failed")
		}
		ctx.UserID = id
	}
	return nil
}

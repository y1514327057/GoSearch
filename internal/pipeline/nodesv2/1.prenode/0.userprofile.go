package prenode

//拿到用户画像

import (
	"GoSearch/common/redis"
	"GoSearch/enum"
	"GoSearch/internal/searchcontextv2"
	"encoding/json"
	"fmt"
)

type UserProfile struct{}

// 参数校验+填充
func (n *UserProfile) Name() string {
	return "user_profile"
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
	return enum.Ignore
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
	key := "user_profile:" + ctx.UserID
	val, err := redis.RDB.Get(ctx.Ctx, key).Bytes()
	if err != nil {
		ctx.IsTourist = true
		return nil
	}
	type tempProfile struct {
		Tags      map[string]float32 `json:"tags"`
		Embedding []float32          `json:"embedding"`
	}
	var p tempProfile
	if err := json.Unmarshal(val, &p); err != nil {
		//解析失败了打印信息，按游客走
		ctx.IsTourist = true
		return fmt.Errorf("json invalid: %w", err) // 向上抛错，交给引擎记录日志和判断策略
	}
	ctx.Signals.UserTags = p.Tags
	ctx.Signals.UserEmbedding = p.Embedding
	return nil
}

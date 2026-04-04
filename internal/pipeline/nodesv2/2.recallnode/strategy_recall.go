package recallnode

import (
	"GoSearch/enum"
	"GoSearch/internal/searchcontextv2"
)

type StrategyRecall struct{}

// 策略召回
func (n *StrategyRecall) Name() string {
	return "strategy_recall"
}
func (n *StrategyRecall) Requires() []string {
	return []string{"term_extract"}
}
func (n *StrategyRecall) Produces() []string {
	return []string{""}
}
func (n *StrategyRecall) Scene() []string {
	return []string{"*"}
}
func (n *StrategyRecall) Run(ctx *searchcontextv2.SearchContextV2) error {
	//分词
	return nil
}
func (n *StrategyRecall) Strategy() enum.FailureStrategy {
	return enum.Abort
}

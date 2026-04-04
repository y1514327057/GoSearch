package prenode

import (
	"GoSearch/enum"
	"GoSearch/internal/pipeline/model"
	"GoSearch/internal/searchcontextv2"
	"errors"
	"strings"
)

type TokenizeCore interface {
	TokenizeQuery(query string) []string
}

type Tokenized struct {
	tokenizer TokenizeCore
}

func NewTokenizer(t TokenizeCore) *Tokenized {
	return &Tokenized{
		tokenizer: t,
	}
}

// 分词逻辑
func (n *Tokenized) Name() string {
	return "re_write"
}
func (n *Tokenized) Requires() []string {
	return []string{"safe_query"}
}
func (n *Tokenized) Produces() []string {
	return []string{"tokenize_query"}
}
func (n *Tokenized) Scene() []string {
	return []string{"*"}
}
func (n *Tokenized) Run(ctx *searchcontextv2.SearchContextV2) error {
	if ctx.IsZeroQuery {
		//零查询 走热门/推荐
		return nil
	}
	//分词
	query := ctx.Signals.CleanQuery
	if query == "" {
		return errors.New("Clean Query Is Nil")
	}
	tokens := n.tokenizer.TokenizeQuery(query)
	if len(tokens) == 0 {
		return errors.New("Tokenize Rs is nil")
	}
	var result []*model.QueryTokens
	for _, t := range tokens {
		t = strings.ToLower(t)
		result = append(result, &model.QueryTokens{
			Term:   t,
			Weight: 1.0,
			Source: enum.RawQuery,
		})
	}
	ctx.Signals.TermLists = result
	return nil
}
func (n *Tokenized) Strategy() enum.FailureStrategy {
	return enum.FastFail
}

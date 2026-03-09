package nodes

import (
	"GoSearch/enum"
	"GoSearch/internal/pipeline/model"
	"GoSearch/internal/searchcontext"
	"log"
	"strings"
)

//分词、同义词、相似词

type TokenizeCore interface {
	TokenizeQuery(query string) []string
}

type TokenizeNode struct {
	tokenizer TokenizeCore
}

func NewTokenizer(t TokenizeCore) *TokenizeNode {
	return &TokenizeNode{
		tokenizer: t,
	}
}

func (n *TokenizeNode) Name() string {
	return "tokenize_node"
}
func (n *TokenizeNode) Requires() []string {
	return []string{"SafetyQuery"}
}
func (n *TokenizeNode) Produces() []string {
	return []string{"Tokens"}
}
func (n *TokenizeNode) Strategy() enum.FailureStrategy {
	return enum.Abort
}

func (n *TokenizeNode) Run(ctx *searchcontext.SearchContext) error {
	query := ctx.State.SafetyQuery
	if query == "" {
		log.Printf("SafetyQuery is NIL ")
		return nil
	}
	//查询分词
	tokens := n.tokenizer.TokenizeQuery(query)
	if len(tokens) == 0 {
		log.Printf("Tokenize Result is nil")
		return nil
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
	ctx.State.Tokens = result

	return nil
}

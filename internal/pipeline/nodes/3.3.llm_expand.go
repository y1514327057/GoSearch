package nodes

import (
	"GoSearch/enum"
	"GoSearch/internal/pipeline/model"
	"GoSearch/internal/searchcontext"
)

type LLMExpandNode struct {
}

func (n *LLMExpandNode) Name() string {
	return "llmExpand_node"
}

func (n *LLMExpandNode) Requires() []string {
	return []string{"Tokens"}
}
func (n *LLMExpandNode) Produces() []string {
	return []string{"LLMExpandTokens"}
}

func (n *LLMExpandNode) Strategy() enum.FailureStrategy {
	return enum.Ignore
}

// 利用LLM分析意图+分配权重+拓展
func (n *LLMExpandNode) Run(ctx *searchcontext.SearchContext) error {
	// tokens := ctx.State.Tokens
	// res := make([]string, 0, len(tokens))
	// for token := range tokens {
	// 	res = append(res, token)
	// }
	// //拿到map[string][]model.QueryTokens
	// //LLM->处理进行 近义词拓展+权重分配'
	// resp, err := llm.AnalyzeQuery(ctx.Ctx, ctx.RawRequest.Query, res)
	// if err != nil {
	// 	return err
	// }
	// for _, item := range resp.Analysis {
	// 	key := strings.ToLower(item.Term)
	// 	tokenList, ok := ctx.State.Tokens[key]
	// 	if !ok {
	// 		continue
	// 	}
	// 	//矫正原始的token
	// 	for i := range tokenList {
	// 		if tokenList[i].Source == model.NLTK || tokenList[i].Source == model.JIEBA {
	// 			tokenList[i].Weight = item.Weight
	// 		}
	// 	}
	// 	//注入近义词
	// 	for _, syn := range item.Synonyms {
	// 		if existsToken(tokenList, syn, model.AIEXPAND) {
	// 			continue
	// 		}
	// 		tokenList = append(tokenList, model.QueryTokens{
	// 			Term:   strings.ToLower(syn),
	// 			Weight: item.Weight * 0.8,
	// 			Source: model.AIEXPAND,
	// 		})
	// 	}
	// 	ctx.State.Tokens[key] = tokenList
	// }
	return nil
}
func existsToken(list []model.QueryTokens, term string, source enum.TokenSource) bool {
	for _, t := range list {
		if t.Term == term && t.Source == source {
			return true
		}
	}
	return false
}

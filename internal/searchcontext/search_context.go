package searchcontext

import (
	"GoSearch/internal/pipeline/model"
	"GoSearch/mysearchengine"
	"context"
)

// 搜索的上下文
type SearchContext struct {
	//lifecycle
	Ctx    context.Context
	Cancel context.CancelFunc
	//Input
	RawRequest    *SearchRequest
	RuntimeParams struct {
		Types        []string
		SortStrategy []string
		Limit        int32
		Page         int32
	}
	//Data Flow
	State struct {
		NormalizedQuery string
		SafetyQuery     string
		Tokens          []*model.QueryTokens
		TextDocs        []mysearchengine.Document
		TextDocsSorted  []mysearchengine.Document
		VectorDocs      []string
	}
	//Query->Vector
	Vector []float32
	//Output
	RawResponse *SearchResponse

	//Flow Control
	Abort         bool
	AbortedReason string
	FailedNode    string
}

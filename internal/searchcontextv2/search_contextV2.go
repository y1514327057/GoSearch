package searchcontextv2

import (
	"GoSearch/mysearchengine"
	"context"
	"sync"
)

type SearchContextV2 struct {
	//生命周期
	Ctx    context.Context
	Cancel context.CancelFunc
	//推荐
	//Scene决定谁去执行
	Scene  string
	UserID string
	//运行时参数
	RuntimeParams struct {
		Types        []string
		SortStrategy []string
		Limit        int32
		Page         int32
	}
	//中间态
	Signals struct {
		RawQuery       string             // 原始搜索词
		CleanQuery     string             // 归一化后的词
		UserEmbedding  []float32          // 用户的兴趣向量 (推荐用)
		QueryEmbedding []float32          // 搜索词的语义向量 (搜索用)
		UserTags       map[string]float32 // 用户标签偏和 (如 {"golang": 0.8, "rust": 0.2})
	}
	//多路召回池
	RecallPool struct {
		sync.Mutex
		Data map[string][]mysearchengine.Document
	}
	//召回候选
	CandidateList []mysearchengine.Document
	//最终返回结果
	FinalList []mysearchengine.Document
	//状态控制
	Abort       bool
	AbortReason string
	FailedNode  string
}

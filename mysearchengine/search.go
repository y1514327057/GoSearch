package mysearchengine

import (
	"GoSearch/internal/pipeline/model"
	"log"
	"sort"
)

// 搜索核心实现 TODO
func (e *SimpleEngine) SearchCore(tokens []*model.QueryTokens) ([]Document, error) {
	//拿到了分词后结果
	if len(tokens) == 0 {
		log.Printf("No tokens Provided In SearchCore")
		return nil, nil
	}
	scoreMap := make(map[string]float64)
	//倒排召回
	for _, token := range tokens {
		term := token.Term
		shard := e.getIndexShard(term)
		shard.mu.RLock()
		Posting, ok := shard.index[term]
		if !ok {
			continue
		}
		//根据索引中的频率进行相加
		for _, p := range Posting {
			scoreMap[p.DocId] += float64(p.Frequency)
		}
	}
	//对文档搜索
	var results []Document
	for docId, score := range scoreMap {
		docShard := e.getDocShard(docId)
		docShard.mu.RLock()
		doc, ok := docShard.documents[docId]
		docShard.mu.RUnlock()
		if !ok {
			continue
		}
		doc.Score = score
		results = append(results, doc)
	}
	//排序
	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})
	//TopK Control?
	if len(results) > 100 {
		results = results[:100]
	}
	return results, nil
}

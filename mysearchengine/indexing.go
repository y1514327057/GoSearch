package mysearchengine

import (
	"fmt"
	"strings"
)

// 存储文档&索引构建->存储引擎->底层数据结构存储
func (e *SimpleEngine) AddDocument(doc Document) error {
	//修改->WAL->统一调用内存更新
	if e.aof != nil {
		if err := e.aof.Write(OpSet, doc); err != nil {
			return fmt.Errorf("AOF write failed %v", err)
		}
	}
	e.applyAddOrUpdate(doc)
	return nil
}
func (e *SimpleEngine) DeleteDocument(docId string) error {
	//WAL
	if e.aof == nil {
		return fmt.Errorf("AOF INIT Failed")
	}
	shard := e.getDocShard(docId)
	shard.mu.RLock()
	doc, exist := shard.documents[docId]
	shard.mu.RUnlock()
	if !exist {
		//说明不存在
		return fmt.Errorf("该文件不存在:%v\n", docId)
	}
	//写入AOF删除命令
	if err := e.aof.Write(OpDelete, doc); err != nil {
		return fmt.Errorf("Delete Document Error:%v", docId)
	}
	//执行内存删除
	e.applyDelete(docId)
	return nil
}

// Relay Start 加载文档
func (e *SimpleEngine) applyAddOrUpdate(doc Document) {
	//写文档分片
	docShard := e.getDocShard(doc.ID)
	docShard.mu.Lock()
	oldDoc, exists := docShard.documents[doc.ID]
	docShard.documents[doc.ID] = doc
	docShard.mu.Unlock()

	if exists {
		e.removeFromIndex(oldDoc.ID)
	}
	terms := e.addToIndex(doc)
	docShard.mu.Lock()
	//添加至正排索引--->map[string]->Terms 用于删除
	docShard.docTerms[doc.ID] = terms
	docShard.mu.Unlock()
}

// Relay Start 删除文档
func (e *SimpleEngine) applyDelete(docId string) {
	docShard := e.getDocShard(docId)
	docShard.mu.Lock()
	_, exists := docShard.documents[docId]
	if exists {
		delete(docShard.documents, docId)
	}
	docShard.mu.Unlock()
	if exists {
		e.removeFromIndex(docId)
	}
}

// 删除索引
func (e *SimpleEngine) removeFromIndex(docId string) {
	shard := e.getDocShard(docId)
	shard.mu.RLock()
	terms := shard.docTerms[docId]
	shard.mu.RUnlock()
	if len(terms) == 0 {
		return
	}
	//按shard分组 上锁
	shardTerms := make(map[*IndexShard][]string)
	for _, term := range terms {
		shard := e.getIndexShard(term)
		shardTerms[shard] = append(shardTerms[shard], term)
	}
	//每个shard只上锁1次
	for shard, terms := range shardTerms {
		shard.mu.Lock()
		for _, term := range terms {
			postings := shard.index[term]
			n := postings[:0]
			for _, p := range postings {
				if p.DocId != docId {
					n = append(n, p)
				}
			}
			if len(n) == 0 {
				delete(shard.index, term)
			} else {
				shard.index[term] = n
			}
		}
		shard.mu.Unlock()
	}
	//删除正排索引
	shard.mu.Lock()
	delete(shard.docTerms, docId)
	shard.mu.Unlock()
}

// 添加索引
func (e *SimpleEngine) addToIndex(doc Document) []string {
	tokens1 := e.TokenizeDoc(doc.Title, Title)
	tokens2 := e.TokenizeDoc(doc.Content, Content)
	tokens := append(tokens1, tokens2...)
	seen := make(map[string]struct{})
	var terms []string
	for _, tk := range tokens {
		term := strings.ToLower(tk.Term)
		if term == "" {
			continue
		}
		if _, ok := seen[term]; ok {
			continue
		}
		seen[term] = struct{}{}
		//保存-->分词
		terms = append(terms, term)
		shard := e.getIndexShard(term)
		shard.mu.Lock()
		shard.index[term] = append(shard.index[term], Posting{
			DocId: doc.ID,
		})
		shard.mu.Unlock()
	}
	return terms
}

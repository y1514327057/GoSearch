package nodes

import (
	"GoSearch/enum"
	"GoSearch/internal/pipeline/model"
	"GoSearch/internal/searchcontext"
	"GoSearch/mysearchengine"
	"log"
)

// 文本召回
type SearchCore interface {
	SearchCore(tokens []*model.QueryTokens) ([]mysearchengine.Document, error)
}

type TextRecallNode struct {
	searcher SearchCore
}

// 构造方法
func NewTextRecallNode(s SearchCore) *TextRecallNode {
	return &TextRecallNode{
		searcher: s,
	}
}

// 召回数据
func (n *TextRecallNode) Name() string {
	return "text_recall"
}
func (n *TextRecallNode) Requires() []string {
	return []string{"Tokens"}
}
func (n *TextRecallNode) Produces() []string {
	return []string{"TextDocs"}
}
func (n *TextRecallNode) Strategy() enum.FailureStrategy {
	return enum.FastFail
}

// 文本召回-精确召回

func (n *TextRecallNode) Run(ctx *searchcontext.SearchContext) error {
	//[]*model.QueryTokens
	tokens := ctx.State.Tokens
	//一次排序由SearchCore做
	resp, err := n.searcher.SearchCore(tokens)
	if err != nil {
		log.Print("Yts-Search Failed")
		return err
	}
	if len(resp) == 0 {
		log.Printf("No Docs Found")
		return nil
	}
	//封装
	ctx.State.TextDocs = resp
	return nil
}

// 返回的响应体
// type SearchDocument struct {
// 	ID      string   `json:"id"`
// 	Title   string   `json:"title"`
// 	Content string   `json:"content"`
// 	Tags    []string `json:"tags"`
// }

// 构建http请求调用 远程包--->旧版本
//func (n *TextRecallNode) YtsSearch(query string) ([]SearchDocument, error) {
//	//安全构建url
//	params := url.Values{}
//	params.Add("query", query)
//	addr := "http://localhost:8848"
//	fullURL := fmt.Sprintf("%s/search?%s", addr, params.Encode())
//	//Get请求
//	resp, err := http.Get(fullURL)
//	if err != nil {
//		return nil, err
//	}
//	defer resp.Body.Close()
//	//检查http码
//	if resp.StatusCode != http.StatusOK {
//		body, _ := io.ReadAll(resp.Body)
//		return nil, fmt.Errorf("搜索服务报错: status=%d, msg=%s", resp.StatusCode, string(body))
//	}
//	var searchDocs []SearchDocument
//	if err := json.NewDecoder(resp.Body).Decode(&searchDocs); err != nil {
//		return nil, fmt.Errorf("解析响应 JSON 失败: %w", err)
//	}
//	return searchDocs, nil
//}

//meiliSearch
// resp, err := searchEngine.SearchDocs("my_go_search", query)
// if err != nil {
// 	return
// }
// for _, hit := range resp.Hits {
// 	var doc model.SearchDocument
// 	if err := json.Unmarshal(hit["id"], &doc.Id); err != nil {
// 		continue
// 	}
// 	json.Unmarshal(hit["title"], &doc.Title)
// 	json.Unmarshal(hit["content"], &doc.Content)
// 	json.Unmarshal(hit["tags"], &doc.Tags)
// 	doc.Score = totalSum
// 	mu.Lock()
// 	finalDocs[doc.Id] = doc
// 	mu.Unlock()
// }

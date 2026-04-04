package nodes

import (
	"GoSearch/enum"
	"GoSearch/internal/pipeline/model"
	"GoSearch/internal/searchcontext"
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

// 向量化整句
type EmbeddingNode struct {
}

func (n *EmbeddingNode) Name() string {
	return "embedding_node"
}
func (n *EmbeddingNode) Requires() []string {
	return []string{"Tokens"}
}
func (n *EmbeddingNode) Produces() []string {
	return []string{"EmbeddedTokens"}
}
func (n *EmbeddingNode) Strategy() enum.FailureStrategy {
	return enum.Fallback
}
func (n *EmbeddingNode) HandleFallback(ctx *searchcontext.SearchContext, err error) error {
	log.Println("[Warning] EmbeddingNode Failed,Fallback to TEXT search,Reason:", err)
	return nil
}

func (n *EmbeddingNode) Run(ctx *searchcontext.SearchContext) error {
	//调用Python的FastEmbed库,获取512维度向量
	rawQuery := ctx.RawRequest.Query
	texts := []string{rawQuery}
	vector, err := n.callEmbeddingService(texts)
	if err != nil {
		log.Printf("Embedding Failed,falling back to keywords:%v", err)
		return nil
	}
	if len(vector) == 0 {
		log.Println("Vecotr Return is nil")
		return nil
	}
	//赋予向量值
	ctx.Vector = vector[0]
	return nil
}

// http请求调用接口
func (n *EmbeddingNode) callEmbeddingService(text []string) ([][]float32, error) {
	req := model.EmbeddingRequest{Text: text}
	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	httpReq, err := http.NewRequest(http.MethodPost, "http://localhost:8000/v1/embed", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("embedding service status=%d", resp.StatusCode)
	}
	var res model.EmbeddingResponse
	if err = json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return nil, err
	}
	return res.Vector, nil
}

package model

type EmbeddingRequest struct {
	Text []string `json:"texts"`
}
type EmbeddingResponse struct {
	Vector [][]float32 `json:"vectors"`
}

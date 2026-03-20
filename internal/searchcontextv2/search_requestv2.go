package searchcontextv2

//查询请求
type SearchRequestV2 struct {
	UserID string   `json:"user_id"`
	Scene  string   `json:"scene"` //显式指定
	Query  string   `json:"query"`
	Types  []string `json:"type"`
	SortBy []string `json:"sort_by"`
	Limit  int32    `json:"limit"`
	Page   int32    `json:"page"`
}

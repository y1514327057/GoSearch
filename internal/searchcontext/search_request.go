package searchcontext

type SearchRequest struct {
	Query  string   `json:"query"`
	Types  []string `json:"type"`
	SortBy []string `json:"sort_by"`
	Limit  int32    `json:"limit"`
	Page   int32    `json:"page"`
}

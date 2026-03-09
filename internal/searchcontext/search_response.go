package searchcontext

type SearchResponse struct {
	//总记录条数
	Total int `json:"total"`
	//当前返回数量
	Number int `json:"number"`
	//当前返回数据
	Data []any `json:"data"`
	//拓展字段
	Extra string `json:"extra"`
}

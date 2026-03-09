package searchcontext

// 要返回展示的结果
type Doc struct {
	//Basic Info
	ID     int64    `json:"id"`
	Title  string   `json:"title"`
	Author string   ` json:"author"`
	Conver string   ` json:"conver"` //封面
	Intro  string   `json:"intro"`   //简介
	Types  []string `json:"types"`   //类型
	//SortStrategy
	Score      float64 `json:"score"` //搜索得分
	UpdateTime int64   `json:"update_time"`
	Likes      int     `json:"likes"`
	Collects   int     `json:"collects"`
	IsFinished bool    `json:"is_finished"` //是否完结
	//拓展字段
	Ext map[string]any `json:"ext"`
}

package model

import "GoSearch/enum"

// V1--V2一起用
type QueryTokens struct {
	Term      string           //词语
	Weight    float64          //权重
	Source    enum.TokenSource //来源
	Language  enum.Lang        //语言
	Position  []int            //位置  phrase / proximity   做高亮
	Frequency int              //频率
}

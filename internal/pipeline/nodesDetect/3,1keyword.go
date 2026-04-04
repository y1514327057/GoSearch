package nodesdetect

import (
	"GoSearch/enum"
	"GoSearch/internal/searchcontextdetect"
)

//TODO RUST重写该模块

type KeyWord struct {
}

func (n *KeyWord) Name() string {
	return "keyword"
}
func (n *KeyWord) Requires() []string {
	return []string{"Normalize"}
}
func (n *KeyWord) Produces() []string {
	return []string{"KeyWord"}
}

func (n *KeyWord) Strategy() enum.FailureStrategy {
	return enum.FastFail
}

// 敏感词匹配
func (n *KeyWord) Run(ctx *searchcontextdetect.SearchContextDetect) error {
	text := ctx.NormalizeText
	if ctx.IsLarge {
		return nil
	}
	found := n.goFastMatch(text)
	if found {
		ctx.IsMalicious = true
	}
	return nil
}
func (n *KeyWord) goFastMatch(text string) bool {
	//实现一个简单的Trie树
	return false
}

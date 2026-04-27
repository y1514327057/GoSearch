package nodesdetect

import (
	"GoSearch/enum"
	"GoSearch/internal/searchcontextdetect"
)

type TrieNode struct {
	children map[rune]*TrieNode
	isEnd    bool
}

type KeyWord struct {
	root *TrieNode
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
	if ctx.IsLarge || ctx.Abort {
		return nil
	}
	found := n.goFastMatch(text)
	if found {
		ctx.IsMalicious = true
	}
	return nil
}

// 前缀树实现--->承接敏感词集合
func (n *KeyWord) goFastMatch(text string) bool {
	runes := []rune(text)
	for i := 0; i < len(runes); i++ {
		curr := n.root
		for j := i; j < len(runes); j++ {
			if next, ok := curr.children[runes[j]]; ok {
				curr = next
				if curr.isEnd {
					return true
				}
			} else {
				break
			}
		}
	}
	return false
}

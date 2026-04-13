package nodesdetect

import (
	"GoSearch/enum"
	"GoSearch/internal/searchcontextdetect"
	"GoSearch/rustcgo"
	"strings"
	"unicode"
)

type Normalize struct {
}

func (n *Normalize) Name() string {
	return "normalize"
}
func (n *Normalize) Requires() []string {
	return []string{"PreHandle"}
}

func (n *Normalize) Produces() []string {
	return []string{"Normalize"}
}

func (n *Normalize) Strategy() enum.FailureStrategy {
	return enum.FastFail
}

// 停用词去除+标准化
func (n *Normalize) Run(ctx *searchcontextdetect.SearchContextDetect) error {
	text := ctx.CleanText
	//判断  是否是大文本，大文本走RUST 小文本本地调 防止CGO开销
	if ctx.IsLarge {
		//TODO CGO
		ctx.NormalizeText = n.rustNormalize(text)
	} else {
		ctx.NormalizeText = n.goNormalize(text)
	}
	return nil
}
func (n *Normalize) goNormalize(src string) string {
	var sb strings.Builder
	sb.Grow(len(src))
	for _, r := range src {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			sb.WriteRune(unicode.ToLower(r))
		}
	}
	return sb.String()
}
func (n *Normalize) rustNormalize(ctx *searchcontextdetect.SearchContextDetect) error {
	//一次CGO调用  实现全部的内容
	//AC自动机+向量计算
	res, err := rustcgo.Detect(ctx.CleanText)
	if err != nil {
		return err
	}
	ctx.Matches = res.Matches
	if res.HasSensitive {
		ctx.IsMalicious = true
		ctx.Reason = "Sensitive content detected by AC automaton"
	}
	return nil
}

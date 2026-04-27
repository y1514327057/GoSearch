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
	if ctx.IsLarge {
		if err := n.rustNormalize(ctx); err != nil {
			return err
		}
	} else {
		ctx.NormalizeText = n.goNormalize(text)
	}
	return nil
}

// 统一大小写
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

// 大文本直接走这个 RUST逻辑
func (n *Normalize) rustNormalize(ctx *searchcontextdetect.SearchContextDetect) error {
	//调用rustcgo的方法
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

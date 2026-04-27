package nodesdetect

import (
	"GoSearch/enum"
	"GoSearch/internal/searchcontextdetect"
	"strings"
	"unicode/utf8"
)

// Big Text Check Treshold
const LargeTextTreshold = 500

type PreHandle struct {
}

func (n *PreHandle) Name() string {
	return "prehandle"
}

func (n *PreHandle) Requires() []string {
	return []string{""}
}

func (n *PreHandle) Produces() []string {
	return []string{"PreHandle"}
}

func (n *PreHandle) Strategy() enum.FailureStrategy {
	return enum.FastFail
}

// 预处理文本 区分大小
func (n *PreHandle) Run(ctx *searchcontextdetect.SearchContextDetect) error {
	rawText := ctx.Text
	cleanText := strings.TrimSpace(rawText)
	//Count Text Length Use UTF-8 Format
	textlen := utf8.RuneCountInString(cleanText)
	ctx.TextLen = textlen
	//Judge Text type
	if textlen > LargeTextTreshold {
		ctx.IsLarge = true
	} else {
		ctx.IsLarge = false
	}
	ctx.CleanText = cleanText
	return nil
}

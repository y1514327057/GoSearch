package mysearchengine

import (
	"log"
	"strings"
	"sync"
	"unicode"

	"github.com/go-ego/gse"
	"github.com/ikawaha/kagome-dict/ipa"
	"github.com/ikawaha/kagome/v2/tokenizer"
)

// 分词逻辑
// 这里的目的是 进行 索引搜索
// 中文gse 英文segment 日文kagome
// 双层过滤 内容分流

// TODO
// 字段权重
// 前缀匹配
// 双索引

type Segmenter struct {
	China *gse.Segmenter
	Japan *tokenizer.Tokenizer
}

var (
	seg     *Segmenter
	segOnce sync.Once
)

func GetSegmenter() *Segmenter {
	segOnce.Do(func() {
		s := &Segmenter{}
		s.China = &gse.Segmenter{}
		s.China.LoadDict()

		var err error
		s.Japan, err = tokenizer.New(ipa.Dict())
		if err != nil {
			log.Printf("Japanese Load Dict Failed")
			panic(err)
		}
		seg = s
	})
	return seg
}

type Token struct {
	Term     string
	Position int
	Filed    FileBelong
	Weight   float64
}
type FileBelong string

const (
	Title   FileBelong = "file"
	Content FileBelong = "content"
)

// 查询分词
func (e *SimpleEngine) TokenizeQuery(query string) []string {
	if query == "" {
		return nil
	}
	query = strings.ToLower(query)
	var tokens []string
	currentLang := LangUnknown
	var buf strings.Builder
	flush := func(lang Lang) {
		segment := buf.String()
		if segment != "" {
			sub := segmentByLang(segment, lang)
			tokens = append(tokens, sub...)
		}
		buf.Reset()
	}
	for _, r := range query {
		lang := identifyLang(r)
		//遇到分隔符
		if isSeparator(r) || (lang != currentLang && buf.Len() > 0) {
			flush(currentLang)
		}
		if !isSeparator(r) {
			buf.WriteRune(r)
			currentLang = lang
		}
	}
	flush(currentLang)
	return tokens
}

// 插入分词
// 分词不能破坏原始 顺序+权重+字段
func (e *SimpleEngine) TokenizeDoc(query string, field FileBelong) []Token {
	if query == "" {
		return nil
	}
	//统一转Lower
	query = strings.ToLower(query)
	var tokens []Token
	pos := 0
	currentLang := LangUnknown
	var buf strings.Builder

	//回调函数
	flush := func(lang Lang) {
		segment := buf.String()
		if segment != "" {
			subStrings := segmentByLang(segment, lang)
			for _, s := range subStrings {
				tokens = append(tokens, Token{
					Term:     s,
					Position: pos,
					Weight:   1.0,
					Filed:    field,
				})
				pos++
			}
		}
		buf.Reset()
	}

	for _, r := range query {
		lang := identifyLang(r)
		if isSeparator(r) || (lang != currentLang && buf.Len() > 0) {
			flush(currentLang)
		}
		if !isSeparator(r) {
			buf.WriteRune(r)
			currentLang = lang
		}
	}
	flush(currentLang)
	return tokens
}
func segmentByLang(segment string, currentLang Lang) []string {
	switch currentLang {
	case LangJA:
		return kagomeTokenize(segment)
	case LangCN:
		return gseTokenize(segment)
	case LangEN:
		return englishTokenize(segment)
	default:
		return englishTokenize(segment)
	}
}

// 判断是否是空格和标点
func isSeparator(r rune) bool {
	return unicode.IsSpace(r) || unicode.IsPunct(r)
}

// 区分语言
func identifyLang(r rune) Lang {
	switch {
	case isJapanese(r):
		return LangJA
	case isChinese(r):
		return LangCN
	case isLatin(r):
		return LangEN
	default:
		return LangEN
	}
}

// 英文分词
func englishTokenize(text string) []string {
	var tokens []string
	var buf strings.Builder
	for i, r := range text {
		//遇到大写分割
		if i > 0 && unicode.IsUpper(r) {
			tokens = append(tokens, strings.ToLower(buf.String()))
			buf.Reset()
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			buf.WriteRune(r)
		} else {
			if buf.Len() > 0 {
				tokens = append(tokens, strings.ToLower(buf.String()))
				buf.Reset()
			}
		}
	}
	if buf.Len() > 0 {
		tokens = append(tokens, strings.ToLower(buf.String()))
	}
	return tokens
}

// 中文
func gseTokenize(text string) []string {
	return seg.China.Cut(text, true)
}

// 日文
func kagomeTokenize(text string) []string {
	tokens := seg.Japan.Tokenize(text)
	var result []string
	for _, t := range tokens {
		if t.Class != tokenizer.DUMMY {
			result = append(result, t.Surface)
		}
	}
	return result
}

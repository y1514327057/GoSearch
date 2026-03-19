package enum

type Lang string

// 分词逻辑
const (
	LangEN Lang = "en"
	LangCN Lang = "cn"
	LangJA Lang = "ja"
)

func IsChineses(r rune) bool {
	return (r >= 0x4e00 && r <= 0x9fa5)
}
func IsJapanese(r rune) bool {
	return (r >= 0x3040 && r <= 0x309f) || (r >= 0x30a0 && r <= 0x30ff)
}
func IsLatin(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')
}

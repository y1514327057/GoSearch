package mysearchengine

type Lang string

const (
	LangUnknown Lang = "unknown"
	LangEN      Lang = "en"
	LangCN      Lang = "cn"
	LangJA      Lang = "ja"
)

func isChinese(r rune) bool {
	return (r >= 0x4e00 && r <= 0x9fa5)
}
func isJapanese(r rune) bool {
	return (r >= 0x3040 && r <= 0x309f) || (r >= 0x30a0 && r <= 0x30ff)
}
func isLatin(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')
}

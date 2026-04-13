package searchcontextdetect

import (
	"GoSearch/rustcgo"
	"context"
)

type SearchContextDetect struct {
	Ctx     context.Context
	Text    string
	TextLen int
	IsLarge bool
	Score   float32

	CleanText string

	NormalizeText string

	Matches []rustcgo.MatchResult

	IsMalicious bool
	Reason      string
	Abort       bool
	AbortReason string
}

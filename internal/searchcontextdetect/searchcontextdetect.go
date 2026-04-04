package searchcontextdetect

import "context"

type SearchContextDetect struct {
	Ctx     context.Context
	Text    string
	TextLen int
	IsLarge bool

	CleanText string

	NormalizeText string

	IsMalicious bool
	Reason      string
	Abort       bool
	AbortReason string
}

package enum

type TokenSource string

const (
	RawQuery     TokenSource = "raw"
	SimilarQuery TokenSource = "similar"
	SynonymQuery TokenSource = "synonym"
	LLMQuery     TokenSource = "ai"
)

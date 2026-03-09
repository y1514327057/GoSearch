package model

type LLMTermAnalysis struct {
	Term     string   `json:"term"`
	Weight   float64  `json:"weight"`
	Synonyms []string `json:"synonyms"`
}

type LLMResponse struct {
	Analysis []LLMTermAnalysis `json:"analysis"`
}

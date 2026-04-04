package model

type DetectRequest struct {
	Text string `json:"text"`
}
type DetectResponse struct {
	IsMalicious bool   `json:"is_malicious"`
	Reason      string `json:"reason"`
}

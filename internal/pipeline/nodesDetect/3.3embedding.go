package nodesdetect

import (
	"GoSearch/enum"
	"GoSearch/internal/searchcontextdetect"
)

type EmbedNode struct {
}

func (n *EmbedNode) Name() string {
	return "embed"
}
func (n *EmbedNode) Requires() []string {
	return []string{"Regex"}
}
func (n *EmbedNode) Produces() []string {
	return []string{"Embed"}
}

func (n *EmbedNode) Strategy() enum.FailureStrategy {
	return enum.FastFail
}
func (n *EmbedNode) Run(ctx *searchcontextdetect.SearchContextDetect) error {

	return nil
}

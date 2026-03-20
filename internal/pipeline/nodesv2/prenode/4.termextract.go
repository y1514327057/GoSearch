package prenode

import (
	"GoSearch/enum"
	"GoSearch/internal/searchcontextv2"
)

type TextExtract struct{}

func (n *TextExtract) Name() string
func (n *TextExtract) Requires() []string
func (n *TextExtract) Produces() []string
func (n *TextExtract) Scene() []string
func (n *TextExtract) Run(ctx *searchcontextv2.SearchRequestV2) error
func (n *TextExtract) Strategy() enum.FailureStrategy

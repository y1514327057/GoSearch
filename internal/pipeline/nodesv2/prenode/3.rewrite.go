package prenode

import (
	"GoSearch/enum"
	"GoSearch/internal/searchcontextv2"
)

type ReWrite struct{}

func (n *ReWrite) Name() string
func (n *ReWrite) Requires() []string
func (n *ReWrite) Produces() []string
func (n *ReWrite) Scene() []string
func (n *ReWrite) Run(ctx *searchcontextv2.SearchRequestV2) error
func (n *ReWrite) Strategy() enum.FailureStrategy

package prenode

import (
	"GoSearch/enum"
	"GoSearch/internal/searchcontextv2"
)

type Safety struct{}

func (n *Safety) Name() string
func (n *Safety) Requires() []string
func (n *Safety) Produces() []string
func (n *Safety) Scene() []string
func (n *Safety) Run(ctx *searchcontextv2.SearchRequestV2) error
func (n *Safety) Strategy() enum.FailureStrategy

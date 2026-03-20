package prenode

import (
	"GoSearch/enum"
	"GoSearch/internal/searchcontextv2"
)

type ParamCheck struct{}

func (n *ParamCheck) Name() string
func (n *ParamCheck) Requires() []string
func (n *ParamCheck) Produces() []string
func (n *ParamCheck) Scene() []string
func (n *ParamCheck) Run(ctx *searchcontextv2.SearchRequestV2) error
func (n *ParamCheck) Strategy() enum.FailureStrategy

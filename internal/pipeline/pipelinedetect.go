package pipeline

import (
	"GoSearch/enum"
	"GoSearch/internal/searchcontextdetect"
	"fmt"
	"log"
)

type PipelineDetect struct {
	nodes []NodeDetect
	plan  []NodeDetect
}

// Construct
func NewPipelineDetect(nodes ...NodeDetect) (*PipelineDetect, error) {
	p := &PipelineDetect{
		nodes: nodes,
	}
	if err := p.buildDetect(); err != nil {
		return nil, err
	}
	return p, nil
}
func (p *PipelineDetect) buildDetect() error {
	produced := make(map[string]bool)
	remaining := make(map[string]NodeDetect)
	for _, n := range p.nodes {
		remaining[n.Name()] = n
	}
	var plan []NodeDetect
	for len(remaining) > 0 {
		progress := false
		for name, node := range remaining {
			if canRunDetect(node, produced) {
				plan = append(plan, node)
				for _, f := range node.Produces() {
					produced[f] = true
				}
				delete(remaining, name)
				progress = true
			}
		}
		if !progress {
			return fmt.Errorf("detect pipeline build failed: circular dependency")
		}
	}
	p.plan = plan
	return nil
}
func canRunDetect(node NodeDetect, produced map[string]bool) bool {
	for _, req := range node.Requires() {
		if !produced[req] {
			return false
		}
	}
	return true
}
func (p *PipelineDetect) EngineRunDetect(ctx *searchcontextdetect.SearchContextDetect) error {
	for _, node := range p.nodes {
		if ctx.Abort {
			return nil
		}
		if err := node.Run(ctx); err != nil {
			//检测失败策略
			strategy := node.Strategy()
			switch strategy {
			case enum.FastFail:
				return fmt.Errorf("critical node [%s] failed:%w", node.Name(), err)
			case enum.Fallback:
				//降级
				if f, ok := node.(FallbackDetect); ok {
					log.Printf("Node [%s] failed,triggering fallback...", node.Name())
					log.Printf("Error:%s", err)
					err := f.HandleFallbackDetect(ctx, err)
					if err != nil {
						log.Printf("HandleFallback Error")
						return err
					}
					continue
				} else {
					//有Fallback策略但没有实现
					return fmt.Errorf("node [%s] set to Fallback but does not implement HandleFallback interface", node.Name())
				}
			case enum.Abort:
				//中间态 停止后续节点的执行，但不向Api返回错误
				log.Printf("Pipeline aborted at node [%s]:%v", node.Name(), err)
				ctx.Abort = true
				ctx.AbortReason = err.Error()
				return nil
			case enum.Ignore:
				log.Printf("Warning: non-critical node [%s] failed,error:%v Continuing...", node.Name(), err)
				continue
			}
		}
	}
	return nil
}

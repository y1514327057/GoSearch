package pipeline

import (
	"GoSearch/enum"
	"GoSearch/internal/searchcontext"
	"fmt"
	"log"
)

// 相当于GraphEngine
type Pipeline struct {
	nodes []Node
	plan  []Node
}

// 有参构造
func NewPipeline(nodes ...Node) (*Pipeline, error) {
	p := &Pipeline{
		nodes: nodes,
	}
	if err := p.build(); err != nil {
		return nil, err
	}
	return p, nil
}

// DAG建图
func (p *Pipeline) build() error {
	produced := make(map[string]bool)
	remaining := make(map[string]Node)
	//构建未执行节点
	for _, n := range p.nodes {
		remaining[n.Name()] = n
	}
	var plan []Node
	for len(remaining) > 0 {
		//死锁检测器
		progress := false
		for name, node := range remaining {
			if canRun(node, produced) {
				plan = append(plan, node)
				for _, field := range node.Produces() {
					produced[field] = true
				}
				delete(remaining, name)
				progress = true
			}
		}
		if !progress {
			return fmt.Errorf("pipeline build failed:circular or missing dependencies")
		}
	}
	//运行计划
	p.plan = plan
	return nil
}

// 是否满足了条件
func canRun(n Node, produced map[string]bool) bool {
	for _, req := range n.Requires() {
		//判断是否还有依赖项
		if !produced[req] {
			return false
		}
	}
	return true
}

func (p *Pipeline) EngineRun(ctx *searchcontext.SearchContext) error {
	for _, node := range p.plan {
		//如果前面的节点 给Abort状态改成true Stop
		if ctx.Abort {
			return nil
		}
		if err := node.Run(ctx); err != nil {
			//执行失败策略
			strategy := node.Strategy()
			switch strategy {
			case enum.FastFail:
				//直接返回错误 停止整个流程
				return fmt.Errorf("critical node [%s] failed:%w", node.Name(), err)
			case enum.Ignore:
				//直接忽略当前节点 继续下一个
				log.Printf("Warning: non-critical node [%s] failed,error:%v Continuing...", node.Name(), err)
				continue
			case enum.Fallback:
				//降级
				if f, ok := node.(Fallback); ok {
					log.Printf("Node [%s] failed,triggering fallback...", node.Name())
					log.Printf("Error:%s", err)
					err := f.HandleFallback(ctx, err)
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
				ctx.AbortedReason = err.Error()
				ctx.FailedNode = node.Name()
				return nil
			}
		}
	}
	return nil
}

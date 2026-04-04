package pipeline

import (
	"GoSearch/enum"
	"GoSearch/internal/searchcontextv2"
	"fmt"
	"sync"
	"time"
)

// 旧版 (Linear DAG): 节点 A -> 节点 B -> 节点 C。即使 B 和 C 互不依赖，也要等 B 跑完 C 才能动。
// 新版 (Concurrent DAG): * 层级并行： 拓扑排序后，同一层级（Dependency Level）的节点应该并发跑。
// 动态分叉： 根据 Scene 动态决定哪些分支不跑，节省资源。
type PipelineV2 struct {
	layeredPlan [][]NodeV2
}

func (p *PipelineV2) buildV2(nodes ...NodeV2) error {
	produced := make(map[string]bool)
	remaining := make(map[string]NodeV2)
	for _, n := range nodes {
		remaining[n.Name()] = n
	}
	for len(remaining) > 0 {
		var currentLayer []NodeV2
		//判断是否有环
		progress := false
		for name, node := range remaining {
			if canRunV2(node, produced) {
				currentLayer = append(currentLayer, node)
				delete(remaining, name)
				progress = true
			}
		}
		if !progress {
			return fmt.Errorf("circular dependency detected in V2 pipeline")
		}
		//标记下一层可运行的节点
		for _, n := range currentLayer {
			for _, f := range n.Produces() {
				produced[f] = true
			}
		}
		p.layeredPlan = append(p.layeredPlan, currentLayer)
	}
	return nil
}
func canRunV2(node NodeV2, produced map[string]bool) bool {
	for _, require := range node.Requires() {
		if !produced[require] {
			return false
		}
	}
	return true
}
func (p *PipelineV2) EngineRunV2(ctx *searchcontextv2.SearchContextV2) error {
	for _, layer := range p.layeredPlan {
		if ctx.Abort {
			return nil
		}
		//准备并发执行
		var wg sync.WaitGroup
		//崩溃错误信息
		fatalErrChan := make(chan error, len(layer))
		//Start
		for _, node := range layer {
			//判断是否匹配节点
			if !p.matchScene(node, ctx.Scene) {
				continue
			}
			wg.Add(1)
			go func(n NodeV2) {
				defer wg.Done()
				start := time.Now()
				err := n.Run(ctx)
				duration := time.Since(start)
				stat := searchcontextv2.NodeState{
					UserId:   ctx.UserID,
					NodeName: n.Name(),
					Duration: duration,
				}
				if err == nil {
					//并发安全添加 链路日志
					stat.Status = "Success"
					ctx.RecordStat(stat)
					return
				}
				//处理失败策略
				switch n.Strategy() {
				case enum.Ignore:
					stat.Status = "Ignored"
					stat.ErrMsg = err.Error()
					ctx.RecordStat(stat)
				case enum.FastFail:
					stat.Status = "FastFail"
					stat.ErrMsg = err.Error()
					ctx.RecordStat(stat)
					fatalErrChan <- err
				case enum.Fallback:
					//降级
					if f, ok := n.(FallbackV2); ok {
						//有降级策略
						fbErr := f.HandleFallbackV2(ctx, err)
						if fbErr == nil {
							stat.Status = "Fallbacked"
							ctx.RecordStat(stat)
							return
						}
						fatalErrChan <- fbErr
					}
				case enum.Abort:
					ctx.SetAbort(err.Error(), n.Name())
					stat.Status = "Abort"
					stat.ErrMsg = err.Error()
					ctx.RecordStat(stat)
				}
			}(node)
		}
		wg.Wait()
		close(fatalErrChan)
		//检查是否有致命错误
		for err := range fatalErrChan {
			if err != nil {
				return err
			}
		}
	}
	return nil
}
func (p *PipelineV2) matchScene(node NodeV2, currentScene string) bool {
	for _, s := range node.Scene() {
		if currentScene == s || s == "*" {
			return true
		}
	}
	return false
}

package main

import (
	"GoSearch/common/etcd"
	"GoSearch/common/redis"
	"GoSearch/config"
	"GoSearch/internal/api"
	"GoSearch/internal/pipeline"
	"GoSearch/internal/pipeline/nodes"
	"GoSearch/llm"
	"GoSearch/mysearchengine"
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

var engine *mysearchengine.SimpleEngine

func main() {
	config.InitConfig()
	//Redis
	if err := redis.InitRedis(); err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}
	log.Println("Redis Init Successfully")
	//RDB PathFile
	snapshotPath := "./data/snapshot"
	//AOF PathFile
	aofPath := "./data/engine.aof"
	engine = mysearchengine.NewSimpleEngine(snapshotPath, aofPath)

	// DI
	tokenizeNode := nodes.NewTokenizer(engine)
	textRecallNode := nodes.NewTextRecallNode(engine)

	//TODO  TO FIX----INIT LLM
	err := llm.InitLLM()
	if err != nil {
		fmt.Println(err)
	}

	//Init-pipeline
	pipe, err := pipeline.NewPipeline(
		&nodes.NormalizeNode{},
		tokenizeNode,
		&nodes.SafetyNode{},
		//&nodes.LLMExpandNode{},
		textRecallNode,
		&nodes.RankNode{},
		//依赖注入
	)
	if err != nil {
		log.Printf("Init Pipeline Failed")
		panic(err)
	}

	//Http端口 监听8888-----路由器Router
	log.Println("Http Port 8888 Running")
	handler := api.SetupHandler(pipe, engine)
	server := &http.Server{
		Addr:    ":8888",
		Handler: handler,
	}
	//它一旦启动成功
	//程序就卡在那一行
	//下面的优雅关闭代码根本执行不到
	//因此要用协程去启动,主线程进行监听-->手动去停止server
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed:%v", err)
		}
	}()
	//注册
	registry, err := etcd.ServiceRegister(
		context.Background(),
		[]string{"47.105.117.129:2379"},
		"/service/gosearch",
		"127.0.0.1:8888",
		10,
	)
	if err != nil {
		log.Fatalf("Etcd register failed: %v", err)
	}
	defer registry.Close()

	ctxSave, ctxCancel := context.WithCancel(context.Background())

	var wg sync.WaitGroup
	//定时RDB快照 5*Minute
	wg.Add(1)
	go func() {
		defer wg.Done()
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				if err := engine.Save(snapshotPath); err != nil {
					log.Printf("Auto-Save Failed:%v", err)
				}
			case <-ctxSave.Done():
				return
			}
		}
	}()

	//等待退出信号
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	log.Println("shutting down...")
	//停止定时RDB服务
	ctxCancel()
	wg.Wait()
	//优雅地关闭
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Printf("Server shutdown failed: %v", err)
	}
	//强制退出保存
	if err := engine.Save(snapshotPath); err != nil {
		log.Printf("Final save failed: %v", err)
	}
	if err := engine.Close(); err != nil {
		log.Printf("Engine close error: %v", err)
	}

	log.Println("Graceful shutdown complete")
}

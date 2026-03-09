package mysearchengine

import (
	"encoding/gob"
	"fmt"
	"io"
	"log"
	"os"
	"sync"
)

// AOF->单线程
type AofManager struct {
	file   *os.File
	enc    *gob.Encoder
	ch     chan AofEntry
	wg     sync.WaitGroup
	mu     sync.Mutex    //For Reset
	closed chan struct{} //接受信号量
}

func NewAofManager(path string) (*AofManager, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_RDWR, 0644)
	if err != nil {
		return nil, err
	}
	a := &AofManager{
		file:   f,
		enc:    gob.NewEncoder(f),
		ch:     make(chan AofEntry, 1000),
		closed: make(chan struct{}),
	}
	a.wg.Add(1)
	go a.run()
	return a, nil
}

// 后台写线程  写入文件
func (a *AofManager) run() {
	defer a.wg.Done()
	for {
		select {
		case entry := <-a.ch:
			a.enc.Encode(entry)
		case <-a.closed:
			//把剩余的写完再关闭
			for {
				select {
				case entry := <-a.ch:
					a.enc.Encode(entry)
				default:
					return
				}
			}
		}
	}
}

func (a *AofManager) Write(op AofOp, doc Document) error {
	entry := AofEntry{
		Op:  op,
		Doc: doc,
	}
	select {
	case a.ch <- entry:
		return nil
	default:
		return fmt.Errorf("aof channel full")
	}
}

func (a *AofManager) Close() error {
	close(a.closed)
	//等待线程完成
	a.wg.Wait()
	return a.file.Close()
}

// 清空AOF
// 加锁
// Flush
// 关闭旧文件
// 重新以 O_TRUNC 打开
// 重新创建 gob encoder
func (a *AofManager) Reset() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.file == nil {
		return fmt.Errorf("AOF file not initialized")
	}
	//拿到文件路径
	path := a.file.Name()
	//先同步 Flush
	if err := a.file.Sync(); err != nil {
		return err
	}
	//关闭句柄
	if err := a.file.Close(); err != nil {
		return err
	}
	//重新以 截断模式打开  ->就是把文件清0
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}
	a.file = f
	//必须重建  gob会缓存旧信息
	a.enc = gob.NewEncoder(a.file)
	return nil
}

// 确保Windows系统下只有一个句柄
func (a *AofManager) Replay(handler func(AofEntry)) error {
	//写缓冲冲刷
	a.file.Sync()

	if _, err := a.file.Seek(0, 0); err != nil {
		return err
	}
	decoder := gob.NewDecoder(a.file)
	for {
		var entry AofEntry
		if err := decoder.Decode(&entry); err != nil {
			if err == io.EOF {
				break
			}
			log.Panicf("Decode to Entry Failed")
			return err
		}
		handler(entry)
	}
	//指针移动至末尾
	_, err := a.file.Seek(0, io.SeekEnd)
	return err
}

// /AOF是追加MOD
func (e *SimpleEngine) ReplayAof() {
	if e.aof == nil {
		return
	}
	err := e.aof.Replay(func(ae AofEntry) {
		switch ae.Op {
		case OpSet:
			e.applyAddOrUpdate(ae.Doc)
		case OpDelete:
			e.applyDelete(ae.Doc.ID)
		}
	})
	if err != nil {
		fmt.Printf("Aof Replay Error:%v", err)
	} else {
		fmt.Println("AOF REPLAY COMPLETED")
	}
}
func (e *SimpleEngine) Close() error {
	if e.aof != nil {
		return e.aof.Close()
	}
	return nil
}

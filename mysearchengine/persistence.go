package mysearchengine

import (
	"encoding/gob"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

func (e *SimpleEngine) Save(dir string) error {
	e.saveMu.Lock()
	defer e.saveMu.Unlock()
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	//限制并发
	sem := make(chan struct{}, 4)
	var wg sync.WaitGroup
	errCh := make(chan error, ShardCount*2)

	//保存索引
	for i := 0; i < ShardCount; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() {
				<-sem
			}()
			//锁内做数据复制
			shard := e.indexshards[id]
			//读锁
			shard.mu.RLock()
			snapShot := make(map[string][]Posting, len(shard.index))
			for k, v := range shard.index {
				snapShot[k] = v
			}
			shard.mu.RUnlock()
			path := filepath.Join(dir, fmt.Sprintf("index_%d.db", id))
			if err := e.SaveToBinary(path, snapShot); err != nil {
				errCh <- err
			}
		}(i)
	}
	//保存文档
	for i := 0; i < ShardCount; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			shard := e.docshards[id]
			shard.mu.RLock()
			snapShotDoc := make(map[string]Document, len(shard.documents))
			for k, v := range shard.documents {
				snapShotDoc[k] = v
			}
			shard.mu.RUnlock()
			path := filepath.Join(dir, fmt.Sprintf("doc_%d.db", id))
			if err := e.SaveToBinary(path, snapShotDoc); err != nil {
				errCh <- err
			}
		}(i)
	}
	//
	wg.Wait()
	close(errCh)
	for err := range errCh {
		if err != nil {
			return err
		}
	}
	//完成RDB后可以清空AOF
	if e.aof != nil {
		return e.aof.Reset()
	}
	return nil
}
func (e *SimpleEngine) SaveToBinary(path string, data interface{}) error {
	//For Security
	tmp := path + ".tmp"
	file, err := os.Create(tmp)
	if err != nil {
		return err
	}

	enc := gob.NewEncoder(file)
	if err := enc.Encode(data); err != nil {
		os.Remove(tmp)
		return err
	}
	//保存成功
	if err := file.Sync(); err != nil {
		os.Remove(tmp)
		return err
	}
	//手动释放文件句柄
	file.Close()
	//删除旧文件再Rename
	_ = os.Remove(path)
	return os.Rename(tmp, path)
}

// 启动时恢复
func (e *SimpleEngine) Load(dir string) error {
	for i := 0; i < ShardCount; i++ {
		//index
		indexPath := filepath.Join(dir, fmt.Sprintf("index_%d.db", i))
		if _, err := os.Stat(indexPath); err == nil {
			if err := e.LoadFromBinary(indexPath, &e.indexshards[i].index); err != nil {
				return err
			}
		}
		//doc
		docPath := filepath.Join(dir, fmt.Sprintf("doc_%d.db", i))
		if _, err := os.Stat(docPath); err == nil {
			if err := e.LoadFromBinary(docPath, &e.docshards[i].documents); err != nil {
				return err
			}
		}
	}
	return nil
}
func (e *SimpleEngine) LoadFromBinary(path string, target interface{}) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	//Decode -> &必须是指针类型
	return gob.NewDecoder(file).Decode(target)
}

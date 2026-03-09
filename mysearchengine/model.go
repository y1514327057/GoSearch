package mysearchengine

import (
	"fmt"
	"hash/fnv"
	"os"
	"sync"
)

const ShardCount = 32 //分段锁 32

// 查询哈希分段
type IndexShard struct {
	mu    sync.RWMutex
	index map[string][]Posting
}

// 存储哈希分段
type DocumentShard struct {
	mu        sync.RWMutex
	documents map[string]Document
	//解决重新分词-->Posting的问题
	docTerms map[string][]string //正排索引
}

// 文档信息
type Document struct {
	ID      string   `json:"id"`
	Title   string   `json:"title"`
	Content string   `json:"content"`
	Tags    []string `json:"tags"`
	Score   float64  `json:"score"`
}

// 索引文档信息
type Posting struct {
	DocId     string
	Frequency int
	Position  []int
}

type SimpleEngine struct {
	indexshards []*IndexShard
	docshards   []*DocumentShard
	snapshotDir string //全局快照恢复
	saveMu      sync.Mutex
	aof         *AofManager //aof文件追加
	segmenter   *Segmenter
}

// 哈希路由->索引
func (e *SimpleEngine) getIndexShard(token string) *IndexShard {
	//Build->32 FNV-1a HashFunction
	h := fnv.New32a()
	//Hash token
	h.Write([]byte(token))
	return e.indexshards[h.Sum32()%ShardCount]
}

// 哈希路由->文档
func (e *SimpleEngine) getDocShard(docId string) *DocumentShard {
	//Build->32 FNV-1a HashFunction
	h := fnv.New32a()
	//Hash docId
	h.Write([]byte(docId))
	return e.docshards[h.Sum32()%ShardCount]
}

// 初始化
func NewSimpleEngine(dbDir, aofPath string) *SimpleEngine {
	if err := os.MkdirAll(dbDir, 0755); err != nil {
		fmt.Printf("无法创建数据库目录: %v\n", err)
	}
	//初始化分词器
	seg := GetSegmenter()
	engine := &SimpleEngine{
		indexshards: make([]*IndexShard, ShardCount),
		docshards:   make([]*DocumentShard, ShardCount),
		snapshotDir: dbDir,
		segmenter:   seg,
	}
	for i := 0; i < ShardCount; i++ {
		engine.indexshards[i] = &IndexShard{
			index: make(map[string][]Posting),
		}
		engine.docshards[i] = &DocumentShard{
			documents: make(map[string]Document),
			docTerms:  make(map[string][]string),
		}
	}
	//挂载AOF管理器
	aof, err := NewAofManager(aofPath)
	if err != nil {
		fmt.Printf("AOF INIT FAILED:%v\n", err)
	}
	engine.aof = aof
	//启动时先从SnapShot加载,再从AOF恢复增量
	engine.Load(dbDir)
	engine.ReplayAof()
	return engine
}

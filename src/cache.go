package fzf

import (
	"container/list"
	"sync"
)

const defaultPreviewCacheSize = 100

type lruEntry struct {
	key   string
	lines []string
}

type previewCache struct {
	mutex   sync.Mutex
	maxSize int
	cache   map[string]*list.Element
	lru     *list.List
}

func newPreviewCache() *previewCache {
	return newPreviewCacheWithSize(defaultPreviewCacheSize)
}

func newPreviewCacheWithSize(maxSize int) *previewCache {
	return &previewCache{
		maxSize: maxSize,
		cache:   make(map[string]*list.Element),
		lru:     list.New(),
	}
}

func (pc *previewCache) Clear() {
	pc.mutex.Lock()
	defer pc.mutex.Unlock()

	pc.cache = make(map[string]*list.Element)
	pc.lru.Init()
}

func (pc *previewCache) Add(key string, lines []string) {
	if len(key) == 0 || pc.maxSize <= 0 {
		return
	}

	pc.mutex.Lock()
	defer pc.mutex.Unlock()

	if elem, ok := pc.cache[key]; ok {
		pc.lru.MoveToFront(elem)
		entry := elem.Value.(*lruEntry)
		entry.lines = make([]string, len(lines))
		copy(entry.lines, lines)
		return
	}

	if pc.lru.Len() >= pc.maxSize {
		oldest := pc.lru.Back()
		if oldest != nil {
			oldEntry := oldest.Value.(*lruEntry)
			delete(pc.cache, oldEntry.key)
			pc.lru.Remove(oldest)
		}
	}

	linesCopy := make([]string, len(lines))
	copy(linesCopy, lines)
	entry := &lruEntry{key: key, lines: linesCopy}
	elem := pc.lru.PushFront(entry)
	pc.cache[key] = elem
}

func (pc *previewCache) Lookup(key string) ([]string, bool) {
	if len(key) == 0 || pc.maxSize <= 0 {
		return nil, false
	}

	pc.mutex.Lock()
	defer pc.mutex.Unlock()

	if elem, ok := pc.cache[key]; ok {
		pc.lru.MoveToFront(elem)
		entry := elem.Value.(*lruEntry)
		linesCopy := make([]string, len(entry.lines))
		copy(linesCopy, entry.lines)
		return linesCopy, true
	}
	return nil, false
}

func (pc *previewCache) Size() int {
	pc.mutex.Lock()
	defer pc.mutex.Unlock()
	return pc.lru.Len()
}

func (pc *previewCache) MaxSize() int {
	return pc.maxSize
}

type ChunkBitmap [chunkBitWords]uint64

type queryCache map[string]ChunkBitmap

type ChunkCache struct {
	mutex sync.Mutex
	cache map[*Chunk]*queryCache
}

func NewChunkCache() *ChunkCache {
	return &ChunkCache{sync.Mutex{}, make(map[*Chunk]*queryCache)}
}

func (cc *ChunkCache) Clear() {
	cc.mutex.Lock()
	cc.cache = make(map[*Chunk]*queryCache)
	cc.mutex.Unlock()
}

func (cc *ChunkCache) retire(chunk ...*Chunk) {
	cc.mutex.Lock()
	for _, c := range chunk {
		delete(cc.cache, c)
	}
	cc.mutex.Unlock()
}

func (cc *ChunkCache) Add(chunk *Chunk, key string, bitmap ChunkBitmap, matchCount int) {
	if len(key) == 0 || !chunk.IsFull() || matchCount > queryCacheMax {
		return
	}

	cc.mutex.Lock()
	defer cc.mutex.Unlock()

	qc, ok := cc.cache[chunk]
	if !ok {
		cc.cache[chunk] = &queryCache{}
		qc = cc.cache[chunk]
	}
	(*qc)[key] = bitmap
}

func (cc *ChunkCache) Lookup(chunk *Chunk, key string) *ChunkBitmap {
	if len(key) == 0 || !chunk.IsFull() {
		return nil
	}

	cc.mutex.Lock()
	defer cc.mutex.Unlock()

	qc, ok := cc.cache[chunk]
	if ok {
		if bm, ok := (*qc)[key]; ok {
			return &bm
		}
	}
	return nil
}

func (cc *ChunkCache) Search(chunk *Chunk, key string) *ChunkBitmap {
	if len(key) == 0 || !chunk.IsFull() {
		return nil
	}

	cc.mutex.Lock()
	defer cc.mutex.Unlock()

	qc, ok := cc.cache[chunk]
	if !ok {
		return nil
	}

	for idx := 1; idx < len(key); idx++ {
		prefix := key[:len(key)-idx]
		suffix := key[idx:]
		for _, substr := range [2]string{prefix, suffix} {
			if bm, found := (*qc)[substr]; found {
				return &bm
			}
		}
	}
	return nil
}

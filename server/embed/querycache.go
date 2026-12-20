package embed

import (
	"container/list"
	"sync"
	"time"
)

const queryCacheSize = 2048

type queryEntry struct {
	key     string
	vector  []float32
	expires time.Time
}

type queryCache struct {
	mu    sync.Mutex
	size  int
	order *list.List
	items map[string]*list.Element
}

func newQueryCache(size int) *queryCache {
	return &queryCache{size: size, order: list.New(), items: map[string]*list.Element{}}
}

func (c *queryCache) get(key string, now time.Time) ([]float32, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	el, ok := c.items[key]
	if !ok {
		return nil, false
	}
	entry := el.Value.(*queryEntry)
	if !now.Before(entry.expires) {
		c.order.Remove(el)
		delete(c.items, key)
		return nil, false
	}
	c.order.MoveToFront(el)
	return entry.vector, true
}

func (c *queryCache) put(key string, vector []float32, expires time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if el, ok := c.items[key]; ok {
		entry := el.Value.(*queryEntry)
		entry.vector, entry.expires = vector, expires
		c.order.MoveToFront(el)
		return
	}
	c.items[key] = c.order.PushFront(&queryEntry{key: key, vector: vector, expires: expires})
	for c.order.Len() > c.size {
		oldest := c.order.Back()
		c.order.Remove(oldest)
		delete(c.items, oldest.Value.(*queryEntry).key)
	}
}

package main

type CacheEntry struct {
	Key   string
	Value interface{}
	next *CacheEntry
	prev *CacheEntry
}

type CacheStats struct {
	Hits      int
	Misses    int
	Evictions int
}

type LRUCache struct {
	capacity int
	byKey map[string]*CacheEntry
	head *CacheEntry
	foot *CacheEntry
	// TODO: добавьте поля для хранения данных
}

func NewLRUCache(capacity int) *LRUCache {
	head := &CacheEntry{}
	foot := &CacheEntry{}
	head.next = foot
	foot.prev = head
	
	cache := LRUCache{
		capacity: capacity,
		byKey: map[string]*CacheEntry{},
		head: head, 
		foot: foot, 
	}

	return &cache
}

func (c *LRUCache) Get(key string) (any, bool) {
	entry, ok := c.byKey[key];
	if  !ok {
		return nil, false
	}

	c.moveToFront(entry)

	return entry.Value, true
}

func (c *LRUCache) Put(key string, value any) {
	if entry, ok := c.byKey[key]; ok {
		c.update(entry, value)
		return 
	} 
		
	c.insert(key, value)
}

func (c *LRUCache) Len() int {
	return len(c.byKey)
}

func (c *LRUCache) Stats() CacheStats {
	// TODO
	return CacheStats{}
}

func (c *LRUCache) HitRate() float64 {
	// TODO: вычислите процент попаданий
	return 0.0
}

func (c *LRUCache) Keys() []string {
	// TODO
	return nil
}

func (c *LRUCache) Clear() {
	// TODO
}

func (c *LRUCache) Delete(key string) bool {
	// TODO: вернуть true если элемент был удалён
	return false
}

func (c *LRUCache) Contains(key string) bool {
	// TODO: проверить без обновления статистики использования
	return false
}

func (c *LRUCache) Clone() *LRUCache {
	// TODO: создать независимую копию с той же capacity
	
	
	return nil
}

func (c *LRUCache) moveToFront(entry *CacheEntry) {
	entryPrev := entry.prev
	entryNext := entry.next 

	isExistsEntry := entryNext != nil && entryPrev != nil 
	if isExistsEntry {
		entryPrev.next = entryNext
		entryNext.prev = entryPrev
	}

	c.head.next.prev = entry  
	entry.next =  c.head.next

	c.head.next = entry
	entry.prev = c.head
}

func (c *LRUCache) delLast() {
	last := c.foot.prev

	if last == c.head {
		return 
	}

	c.foot.prev = last.prev
	last.prev.next = c.foot
	
	last.next = nil
	last.prev = nil

	delete(c.byKey, last.Key)
}


func (c *LRUCache) update(entry *CacheEntry, value any) {
	entry.Value = value
	c.moveToFront(entry)
}

func (c *LRUCache) insert(key string, value any) {
	entry := &CacheEntry{
		Key: key,
		Value: value,
	}

	c.byKey[entry.Key] = entry
	c.moveToFront(entry)

	if c.capacity < len(c.byKey) {
		c.delLast()
	} 
}

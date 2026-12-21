package main

import (
	"sync"

	"golang.org/x/exp/maps"
)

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
	mu sync.RWMutex
	capacity int
	byKey map[string]*CacheEntry
	head *CacheEntry
	foot *CacheEntry
	stats CacheStats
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
	c.mu.Lock()
	defer c.mu.	Unlock()
	
	entry, ok := c.byKey[key];
	if  !ok {
		c.stats.Misses++
		return nil, false
	}

	c.moveToFront(entry)
	c.stats.Hits++
	return entry.Value, true
}

func (c *LRUCache) Put(key string, value any) {
	c.mu.Lock()
	defer c.mu.	Unlock()
	
	if entry, ok := c.byKey[key]; ok {
		c.update(entry, value)
		return 
	} 
		
	c.insert(key, value)
}

func (c *LRUCache) Len() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	
	return len(c.byKey)
}

func (c *LRUCache) Stats() CacheStats {
	c.mu.RLock()
	defer c.mu.RUnlock()
	
	return c.stats
}

func (c *LRUCache) HitRate() float64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	
	total := c.stats.Hits + c.stats.Misses 
	if total <= 0 {
		return 0.0
	}

	return float64(c.stats.Hits)/float64(total) * 100
}

func (c *LRUCache) Keys() []string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	
	if len(c.byKey) > 0 {
		return maps.Keys(c.byKey)
	}
	
	return nil
}

func (c *LRUCache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	maps.Clear(c.byKey)
	c.head = &CacheEntry{}	
	c.foot = &CacheEntry{}

	c.head.next = c.foot
	c.foot.prev = c.head
}

func (c *LRUCache) Delete(key string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	entry, ok := c.byKey[key]
	
	if !ok {
		return false
	} 

	entry.next.prev = entry.prev
	entry.prev.next = entry.next
	
	entry.prev = nil
	entry.next = nil

	delete(c.byKey, key)
	
	return true
}

func (c *LRUCache) Contains(key string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	
	if _, ok := c.byKey[key]; ok {
		return true
	} 

	return false
}

func (c *LRUCache) Clone() *LRUCache {
	c.mu.RLock()
	defer c.mu.RUnlock()
	
	clone := NewLRUCache(c.capacity)
	entry := c.head.next
	newEntry := clone.head
	
	for entry != nil && entry != c.foot {
		entryClone := *entry

		clone.byKey[entryClone.Key] = &entryClone

		entryClone.prev = newEntry 
		entryClone.next = newEntry.next 
		entryClone.next.prev = &entryClone
		newEntry.next = &entryClone 
		
		entry = entry.next
		newEntry = newEntry.next 
	}

	clone.stats = c.stats

	return clone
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
	c.stats.Evictions++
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

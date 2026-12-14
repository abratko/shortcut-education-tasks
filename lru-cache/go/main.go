package main

type CacheEntry struct {
	Key   string
	Value interface{}
	// TODO: добавьте поля для отслеживания использования
}

type LRUCache struct {
	capacity int
	// TODO: добавьте поля для хранения данных
}

func NewLRUCache(capacity int) *LRUCache {
	// TODO
	return nil
}

func (c *LRUCache) Get(key string) (interface{}, bool) {
	// TODO: найти элемент и отметить как использованный
	return nil, false
}

func (c *LRUCache) Put(key string, value interface{}) {
	// TODO: добавить/обновить элемент
	// TODO: при переполнении удалить наименее использованный
}

func (c *LRUCache) Len() int {
	return 0
}

type CacheStats struct {
	Hits      int
	Misses    int
	Evictions int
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

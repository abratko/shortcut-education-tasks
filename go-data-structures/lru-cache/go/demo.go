package main

import "fmt"

func main() {
	cache := NewLRUCache(3)

	cache.Put("a", "one")
	cache.Put("b", "two")
	cache.Put("c", "three")

	fmt.Println(cache.Get("a")) // "one", true - теперь "a" недавно использован

	cache.Put("d", "four") // Должно вытеснить "b" (наименее использованный)

	fmt.Println(cache.Get("b")) // nil, false
	fmt.Println(cache.Get("a")) // "one", true
}

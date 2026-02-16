package main

import (
	"fmt"
	"time"
	"ttlcache/cmd/cache"
)

func main() {
	keys := []string{"apple", "orange", "bakeyr"}

	cache := cache.NewTtl(keys, cache.WithTTL(35*time.Second))
	for i := 0; i < 10; i++ {
		for _, key := range keys {
			v, _ := cache.Get(key)
			fmt.Printf("found %s, value=%s\n", key, v)
		}
		fmt.Println("--------------------------------")
		time.Sleep(8 * time.Second)
	}
	fmt.Println("Done")
}

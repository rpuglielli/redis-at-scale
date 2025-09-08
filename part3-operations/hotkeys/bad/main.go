package main

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	redis "github.com/redis/go-redis/v9"
)

// BAD example: concentrates reads and writes on a single hot key with no cache or spreading.
// This increases contention on one shard and can amplify latency under load.
func main() {
	ctx := context.Background()
	cc := redis.NewClusterClient(&redis.ClusterOptions{Addrs: []string{
		"127.0.0.1:7001","127.0.0.1:7002","127.0.0.1:7003",
		"127.0.0.1:7004","127.0.0.1:7005","127.0.0.1:7006",
	}})
	defer cc.Close()

	key := "profile:42" // all traffic goes to this key

	// Writer: updates the same key repeatedly
	go func() {
		for i := 0; i < 200; i++ {
			if err := cc.Set(ctx, key, fmt.Sprintf("value-%d", i), 10*time.Second).Err(); err != nil {
				log.Println("write error:", err)
			}
			time.Sleep(20 * time.Millisecond)
		}
	}()

	// Readers: hammer the same key with no local cache
	var wg sync.WaitGroup
	start := time.Now()
	for g := 0; g < 10; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 500; i++ {
				_, _ = cc.Get(ctx, key).Result()
			}
		}()
	}
	wg.Wait()
	fmt.Println("BAD hotkey run finished in", time.Since(start))
	fmt.Println("Note: All traffic targeted a single key; under real load this concentrates pressure on one shard.")
}

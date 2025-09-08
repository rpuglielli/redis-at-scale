package main

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"sync"
	"time"

	redis "github.com/redis/go-redis/v9"
)

// This demo creates a hot key scenario and shows two simple mitigations:
// 1) Local in-process cache for read-heavy hot keys.
// 2) Key spreading: use a small set of replicas for the same logical key and pick randomly on writes.

func main() {
	ctx := context.Background()
 cc := redis.NewClusterClient(&redis.ClusterOptions{Addrs: []string{"127.0.0.1:7001","127.0.0.1:7002","127.0.0.1:7003","127.0.0.1:7004","127.0.0.1:7005","127.0.0.1:7006"}})
	defer cc.Close()

	// Seed: logical key "profile:42" becomes hot
	logical := "profile:42"
	variants := 8 // spread across N keys to distribute load

	// Writer: periodically updates (spreads writes)
	go func() {
		for i := 0; i < 50; i++ {
			key := fmt.Sprintf("%s:%d", logical, rand.Intn(variants))
   if err := cc.Set(ctx, key, fmt.Sprintf("value-%d", i), 15*time.Second).Err(); err != nil {
				log.Println("write error:", err)
			}
			time.Sleep(100 * time.Millisecond)
		}
	}()

	// Reader: heavy read traffic
	localCache := NewLocalCache(500 * time.Millisecond)
	wg := sync.WaitGroup{}
	for g := 0; g < 5; g++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < 100; i++ {
				// 1) Try local cache first
				if v, ok := localCache.Get(logical); ok {
					_ = v
				} else {
					// 2) On cache miss, read from one of the spread keys (approximate read)
					key := fmt.Sprintf("%s:%d", logical, rand.Intn(variants))
     v, err := cc.Get(ctx, key).Result()
					if err == nil {
						localCache.Set(logical, v)
					}
				}
				time.Sleep(20 * time.Millisecond)
			}
		}(g)
	}
	wg.Wait()
	fmt.Println("Hot key demo finished (with local cache + key spreading)")
}

type LocalCache struct {
	mu    sync.RWMutex
	data  map[string]entry
	ttl   time.Duration
}

type entry struct {
	val string
	exp time.Time
}

func NewLocalCache(ttl time.Duration) *LocalCache {
	return &LocalCache{data: make(map[string]entry), ttl: ttl}
}

func (c *LocalCache) Get(k string) (string, bool) {
	c.mu.RLock()
	e, ok := c.data[k]
	c.mu.RUnlock()
	if !ok || time.Now().After(e.exp) {
		return "", false
	}
	return e.val, true
}

func (c *LocalCache) Set(k, v string) {
	c.mu.Lock()
	c.data[k] = entry{val: v, exp: time.Now().Add(c.ttl)}
	c.mu.Unlock()
}

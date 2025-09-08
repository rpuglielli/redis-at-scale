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

// GOOD example: mitigates a hot key with local in-process cache + key spreading across a small set of variants.
// Uses Redis Cluster and spreads load across hash slots; local cache reduces read amplification.
func main() {
	ctx := context.Background()
	cc := redis.NewClusterClient(&redis.ClusterOptions{Addrs: []string{
		"127.0.0.1:7001","127.0.0.1:7002","127.0.0.1:7003",
		"127.0.0.1:7004","127.0.0.1:7005","127.0.0.1:7006",
	}})
	defer cc.Close()

	logical := "profile:42"
	variants := 8

	// Writer: spread writes across variants
	go func() {
		for i := 0; i < 200; i++ {
			key := fmt.Sprintf("%s:%d", logical, rand.Intn(variants))
			if err := cc.Set(ctx, key, fmt.Sprintf("value-%d", i), 15*time.Second).Err(); err != nil {
				log.Println("write error:", err)
			}
			time.Sleep(20 * time.Millisecond)
		}
	}()

	// Reader: use local cache; on miss, read from a random variant
	localCache := NewLocalCache(500 * time.Millisecond)
	var wg sync.WaitGroup
	start := time.Now()
	for g := 0; g < 10; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 500; i++ {
				if v, ok := localCache.Get(logical); ok {
					_ = v
				} else {
					k := fmt.Sprintf("%s:%d", logical, rand.Intn(variants))
					if v, err := cc.Get(ctx, k).Result(); err == nil {
						localCache.Set(logical, v)
					}
				}
			}
		}()
	}
	wg.Wait()
	fmt.Println("GOOD hotkey run finished in", time.Since(start))
}

type LocalCache struct {
	mu   sync.RWMutex
	data map[string]entry
	ttl  time.Duration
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

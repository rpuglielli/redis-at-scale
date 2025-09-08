package main

import (
	"context"
	"fmt"
	"log"
	"sort"
	"time"

	redis "github.com/redis/go-redis/v9"
)

// BAD example: creates a single very large list (no TTL) and scans for big keys.
// In production, very large values make operations expensive and eviction painful.
func main() {
	ctx := context.Background()
	cc := redis.NewClusterClient(&redis.ClusterOptions{Addrs: []string{
		"127.0.0.1:7001","127.0.0.1:7002","127.0.0.1:7003",
		"127.0.0.1:7004","127.0.0.1:7005","127.0.0.1:7006",
	}})
	defer cc.Close()

	seedBad(ctx, cc)

	thresholdBytes := int64(8 * 1024)
	big := findBigKeysCluster(ctx, cc, thresholdBytes)
	fmt.Println("Big keys (BAD) over", thresholdBytes, "bytes:")
	for _, b := range big {
		fmt.Printf("- key=%s type=%s size=%d bytes\n", b.Key, b.Type, b.Bytes)
	}
}

type BigKey struct {
	Key   string
	Type  string
	Bytes int64
}

func seedBad(ctx context.Context, rdb redis.Cmdable) {
	// create a very large list without TTL
	for i := 0; i < 20_000; i++ {
		rdb.RPush(ctx, "biglist", fmt.Sprintf("item-%d", i))
	}
	// some regular keys
	for i := 0; i < 1000; i++ {
		rdb.Set(ctx, fmt.Sprintf("s:%d", i), "v", 5*time.Minute)
	}
}

func findBigKeysCluster(ctx context.Context, cc *redis.ClusterClient, threshold int64) []BigKey {
	big := make([]BigKey, 0)
	_ = cc.ForEachShard(ctx, func(ctx context.Context, c *redis.Client) error {
		var cursor uint64
		for {
			keys, next, err := c.Scan(ctx, cursor, "*", 2000).Result()
			if err != nil { return err }
			for _, k := range keys {
				typ, _ := c.Type(ctx, k).Result()
				bs, _ := c.MemoryUsage(ctx, k).Result()
				if bs >= threshold {
					big = append(big, BigKey{Key: k, Type: typ, Bytes: bs})
				}
			}
			cursor = next
			if cursor == 0 { break }
		}
		return nil
	})
	sort.Slice(big, func(i, j int) bool { return big[i].Bytes > big[j].Bytes })
	return big
}

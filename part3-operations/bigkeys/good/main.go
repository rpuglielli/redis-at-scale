package main

import (
	"context"
	"fmt"
	"sort"
	"time"

	redis "github.com/redis/go-redis/v9"
)

// GOOD example: avoids a single big key by chunking data and applying TTLs.
// We create multiple smaller lists/hashes and keep per-key sizes below the threshold.
func main() {
	ctx := context.Background()
	cc := redis.NewClusterClient(&redis.ClusterOptions{Addrs: []string{
		"127.0.0.1:7001","127.0.0.1:7002","127.0.0.1:7003",
		"127.0.0.1:7004","127.0.0.1:7005","127.0.0.1:7006",
	}})
	defer cc.Close()

	seedGood(ctx, cc)

	thresholdBytes := int64(8 * 1024)
	big := findBigKeysCluster(ctx, cc, thresholdBytes)
	fmt.Println("Big keys (GOOD) over", thresholdBytes, "bytes:", len(big))
	for i, b := range big {
		if i >= 10 { // print at most 10
			break
		}
		fmt.Printf("- key=%s type=%s size=%d bytes\n", b.Key, b.Type, b.Bytes)
	}
}

type BigKey struct {
	Key   string
	Type  string
	Bytes int64
}

func seedGood(ctx context.Context, rdb redis.Cmdable) {
	// Instead of one big list, use chunked lists with TTL
	for chunk := 0; chunk < 50; chunk++ { // 50 chunks
		key := fmt.Sprintf("biglist:chunk:%d", chunk)
		for i := 0; i < 200; i++ { // 200 items per chunk
			rdb.RPush(ctx, key, fmt.Sprintf("item-%d", i))
		}
		rdb.Expire(ctx, key, 30*time.Minute)
	}
	// Small hashes
	for i := 0; i < 200; i++ {
		rdb.HSet(ctx, fmt.Sprintf("h:%d", i), "a", "x", "b", "y")
		rdb.Expire(ctx, fmt.Sprintf("h:%d", i), 30*time.Minute)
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

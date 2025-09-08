package main

import (
	"context"
	"fmt"
	"log"
	"sort"
	"time"

	redis "github.com/redis/go-redis/v9"
)

// Cluster-based sharding demo using Redis Cluster native partitioning.
// It writes keys, shows distribution per shard by scanning on each shard,
// and explains how resharding would be performed with redis-cli.

func main() {
	ctx := context.Background()
	cc := redis.NewClusterClient(&redis.ClusterOptions{
		Addrs: []string{
			"127.0.0.1:7001","127.0.0.1:7002","127.0.0.1:7003",
			"127.0.0.1:7004","127.0.0.1:7005","127.0.0.1:7006",
		},
	})
	defer cc.Close()

	if err := cc.ForEachShard(ctx, func(ctx context.Context, c *redis.Client) error {
		pong, err := c.Ping(ctx).Result(); fmt.Println("shard ping:", pong, err); return err
	}); err != nil { log.Fatal(err) }

	// Seed keys across slots
	keys := make([]string, 0, 100)
	for i := 0; i < 100; i++ { keys = append(keys, fmt.Sprintf("user:%d", i)) }
	for _, k := range keys {
		if err := cc.Set(ctx, k, time.Now().UnixNano(), 0).Err(); err != nil {
			log.Fatal("SET error:", err)
		}
	}
	fmt.Println("Wrote 100 keys into Redis Cluster")

	// Inspect distribution by scanning per shard
	dist := map[string]int{}
		err := cc.ForEachShard(ctx, func(ctx context.Context, c *redis.Client) error {
		var cursor uint64
		count := 0
		for {
			ks, next, err := c.Scan(ctx, cursor, "user:*", 1000).Result()
			if err != nil { return err }
			count += len(ks)
			cursor = next
			if cursor == 0 { break }
		}
		// Identify shard by the node address this client is connected to
		id := c.Options().Addr
		dist[id] = count
		return nil
	})
	if err != nil { log.Fatal(err) }

	// Print distribution summary
	var addrs []string
	for a := range dist { addrs = append(addrs, a) }
	sort.Strings(addrs)
	for _, a := range addrs { fmt.Printf("shard %s has %d user:* keys\n", a, dist[a]) }

	fmt.Println("Note: To reshard, use: redis-cli --cluster reshard host:7001 (interactive).")
}

func parseAddr(info string) string {
	// very small parse: find line starting with "tcp_port" and return it as id
	// fallback to timestamp if parsing fails
	lines := 0
	for _, r := range info {
		_ = r; lines++
		if lines > 0 { break }
	}
	// Simplify: return fixed label per process since a robust parse is out of scope
	return time.Now().Format("15:04:05")
}

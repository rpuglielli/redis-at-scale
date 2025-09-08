package main

import (
	"context"
	"fmt"
	"log"
	"time"

	redis "github.com/redis/go-redis/v9"
)

func main() {
	ctx := context.Background()

	// Cluster client (assumes docker-compose cluster is running on localhost ports 7001..7006)
	cc := redis.NewClusterClient(&redis.ClusterOptions{
		Addrs: []string{
			"127.0.0.1:7001",
			"127.0.0.1:7002",
			"127.0.0.1:7003",
			"127.0.0.1:7004",
			"127.0.0.1:7005",
			"127.0.0.1:7006",
		},
		RouteRandomly: true, // better demo behavior when only reading
	})
	defer cc.Close()

	if err := cc.ForEachShard(ctx, func(ctx context.Context, c *redis.Client) error {
		pong, err := c.Ping(ctx).Result()
		fmt.Println("Shard PING:", pong, err)
		return err
	}); err != nil {
		log.Fatalf("cluster ping failed: %v", err)
	}

	// Write keys that map to different hash slots
	for i := 0; i < 5; i++ {
		key := fmt.Sprintf("user:%d", i)
		if err := cc.Set(ctx, key, time.Now().UnixNano(), 10*time.Second).Err(); err != nil {
			log.Fatal(err)
		}
	}
	// Use hash tags to co-locate data on same slot
	if err := cc.MSet(ctx, "cart:{42}:item:1", 1, "cart:{42}:item:2", 2).Err(); err != nil {
		log.Fatal(err)
	}
	lenRes, _ := cc.Keys(ctx, "cart:{42}:*").Result() // Cluster supports pattern by routing across nodes client-side
	fmt.Println("cart:{42} keys count:", len(lenRes))
}

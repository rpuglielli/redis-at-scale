package main

import (
	"context"
	"fmt"
	"log"
	"time"

	redis "github.com/redis/go-redis/v9"
)

// Demo: connect via Sentinel to a master that may failover.
// Run docker-compose for sentinel-ha first.
func main() {
	ctx := context.Background()

	failover := redis.NewFailoverClient(&redis.FailoverOptions{
		MasterName:    "mymaster",
		SentinelAddrs: []string{"127.0.0.1:26379", "127.0.0.1:26380", "127.0.0.1:26381"},
		// Route reads to replicas when possible
		ReadOnly: true,
	})
	defer failover.Close()

	if err := retry(5, 2*time.Second, func() error {
		res, err := failover.Ping(ctx).Result()
		fmt.Println("PING:", res, err)
		return err
	}); err != nil {
		log.Fatalf("cannot reach sentinel/master: %v", err)
	}

	// Write and read in a loop; if you stop the master container, failover should happen
	for i := 0; i < 10; i++ {
		key := fmt.Sprintf("ha-key:%d", i)
		if err := failover.Set(ctx, key, i, 0).Err(); err != nil {
			fmt.Println("SET error:", err)
		} else {
			fmt.Println("SET", key, "OK")
		}
		val, err := failover.Get(ctx, key).Result()
		fmt.Println("GET", key, val, err)
		time.Sleep(1 * time.Second)
	}
}

func retry(times int, delay time.Duration, f func() error) error {
	var err error
	for i := 0; i < times; i++ {
		if err = f(); err == nil {
			return nil
		}
		time.Sleep(delay)
	}
	return err
}

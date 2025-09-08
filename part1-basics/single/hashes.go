package main

import (
	"context"
	"fmt"

	redis "github.com/redis/go-redis/v9"
)

func hashExample(ctx context.Context, rdb *redis.Client) {
	fmt.Println("\n== Hashes ==")
	key := "user:42"
	_ = rdb.HSet(ctx, key, "name", "Alice", "age", 30, "plan", "pro").Err()
	all, _ := rdb.HGetAll(ctx, key).Result()
	fmt.Println("HGETALL", key, all)
}

package main

import (
	"context"
	"fmt"

	redis "github.com/redis/go-redis/v9"
)

func listExample(ctx context.Context, rdb *redis.Client) {
	fmt.Println("\n== Lists ==")
	key := "queue:emails"
	rdb.Del(ctx, key)
	_ = rdb.RPush(ctx, key, "e1", "e2", "e3").Err()
	vals, _ := rdb.LRange(ctx, key, 0, -1).Result()
	fmt.Println("LRANGE", key, vals)
}

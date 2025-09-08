package main

import (
	"context"
	"fmt"

	redis "github.com/redis/go-redis/v9"
)

func setExample(ctx context.Context, rdb *redis.Client) {
	fmt.Println("\n== Sets ==")
	key := "tags:post:1"
	rdb.Del(ctx, key)
	_ = rdb.SAdd(ctx, key, "go", "redis", "scale", "redis").Err() // duplicate ignored
	members, _ := rdb.SMembers(ctx, key).Result()
	isMember, _ := rdb.SIsMember(ctx, key, "go").Result()
	fmt.Println("SMEMBERS", key, members, "contains 'go'?", isMember)
}

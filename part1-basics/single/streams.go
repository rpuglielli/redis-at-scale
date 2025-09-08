package main

import (
	"context"
	"fmt"

	redis "github.com/redis/go-redis/v9"
)

func streamExample(ctx context.Context, rdb *redis.Client) {
	fmt.Println("\n== Streams (XADD/XREAD) ==")
	key := "stream:events"
	rdb.Del(ctx, key)
	id1, _ := rdb.XAdd(ctx, &redis.XAddArgs{Stream: key, Values: map[string]any{"type": "signup", "user": "u1"}}).Result()
	_, _ = rdb.XAdd(ctx, &redis.XAddArgs{Stream: key, Values: map[string]any{"type": "purchase", "user": "u2"}}).Result()
	msgs, _ := rdb.XRead(ctx, &redis.XReadArgs{Streams: []string{key, "0-0"}, Count: 10, Block: 0}).Result()
	fmt.Println("XADD first id:", id1, "XREAD count:", len(msgs[0].Messages))
}

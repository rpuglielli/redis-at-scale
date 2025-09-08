package main

import (
	"context"
	"fmt"

	redis "github.com/redis/go-redis/v9"
)

func zsetExample(ctx context.Context, rdb *redis.Client) {
	fmt.Println("\n== Sorted Sets (ZSET) ==")
	key := "leaderboard"
	rdb.Del(ctx, key)
	_ = rdb.ZAdd(ctx, key,
		redis.Z{Score: 100, Member: "p1"},
		redis.Z{Score: 250, Member: "p2"},
		redis.Z{Score: 175, Member: "p3"},
	).Err()
	top, _ := rdb.ZRevRangeWithScores(ctx, key, 0, -1).Result()
	fmt.Println("ZREVRANGE WITHSCORES", top)
}

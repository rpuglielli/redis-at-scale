package main

import (
	"context"
	"fmt"

	redis "github.com/redis/go-redis/v9"
)

func hllExample(ctx context.Context, rdb *redis.Client) {
	fmt.Println("\n== HyperLogLog (PFADD/PFCOUNT) ==")
	key := "hll:visitors"
	rdb.Del(ctx, key)
	_ = rdb.PFAdd(ctx, key, "u1", "u2", "u3", "u1").Err()
	cnt, _ := rdb.PFCount(ctx, key).Result()
	fmt.Println("approx unique visitors:", cnt)
}

package main

import (
	"context"
	"fmt"

	redis "github.com/redis/go-redis/v9"
)

func bitmapExample(ctx context.Context, rdb *redis.Client) {
	fmt.Println("\n== Bitmaps (SETBIT/GETBIT) ==")
	key := "feature:flags"
	rdb.Del(ctx, key)
	_ = rdb.SetBit(ctx, key, 1, 1).Err()
	_ = rdb.SetBit(ctx, key, 3, 1).Err()
	b1, _ := rdb.GetBit(ctx, key, 1).Result()
	count, _ := rdb.BitCount(ctx, key, nil).Result()
	fmt.Println("bit 1:", b1, "BITCOUNT:", count)
}

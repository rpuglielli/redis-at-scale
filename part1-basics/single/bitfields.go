package main

import (
	"context"
	"fmt"

	redis "github.com/redis/go-redis/v9"
)

func bitfieldExample(ctx context.Context, rdb *redis.Client) {
	fmt.Println("\n== Bitfields (BITFIELD) ==")
	key := "bf:counters"
	rdb.Del(ctx, key)
	// Use a signed 5-bit integer at offset 0, increment by 1
	res, _ := rdb.BitField(ctx, key, "INCRBY", "i5", "0", "1", "GET", "i5", "0").Result()
	fmt.Println("BITFIELD result:", res)
}

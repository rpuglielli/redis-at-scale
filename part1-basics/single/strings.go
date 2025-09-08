package main

import (
	"context"
	"fmt"
	"log"
	"time"

	redis "github.com/redis/go-redis/v9"
)

func basicSetGet(ctx context.Context, rdb *redis.Client) {
	fmt.Println("\n== Strings + TTL ==")
	if err := rdb.Set(ctx, "hello", "world", 10*time.Second).Err(); err != nil {
		log.Fatal(err)
	}
	val, err := rdb.Get(ctx, "hello").Result()
	if err != nil {
		log.Fatal(err)
	}
	ttl, _ := rdb.TTL(ctx, "hello").Result()
	fmt.Println("GET hello:", val, "TTL:", ttl)
}

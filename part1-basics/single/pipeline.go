package main

import (
	"context"
	"fmt"
	"log"
	"time"

	redis "github.com/redis/go-redis/v9"
)

func pipelineExample(ctx context.Context, rdb *redis.Client) {
	fmt.Println("\n== Pipelining ==")
	pipe := rdb.Pipeline()
	incr := pipe.Incr(ctx, "pipe_counter")
	pipe.Expire(ctx, "pipe_counter", 60*time.Second)
	_, err := pipe.Exec(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("pipe_counter:", incr.Val())
}

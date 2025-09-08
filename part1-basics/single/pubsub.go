package main

import (
	"context"
	"fmt"
	"time"

	redis "github.com/redis/go-redis/v9"
)

func pubsubExample(ctx context.Context, rdb *redis.Client) {
	fmt.Println("\n== Pub/Sub ==")
	topic := "events"
	sub := rdb.Subscribe(ctx, topic)
	defer sub.Close()
	_, _ = sub.Receive(ctx) // Wait for subscription to be created
	ch := sub.Channel()

	go func() {
		for i := 0; i < 3; i++ {
			rdb.Publish(ctx, topic, fmt.Sprintf("evt-%d", i))
			time.Sleep(200 * time.Millisecond)
		}
	}()

	for i := 0; i < 3; i++ {
		msg := <-ch
		fmt.Println("received:", msg.Payload)
	}
}

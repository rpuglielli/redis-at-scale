package main

import (
	"context"
	"fmt"
	"log"

	redis "github.com/redis/go-redis/v9"
)

func transactionExample(ctx context.Context, rdb *redis.Client) {
	fmt.Println("\n== Transaction (WATCH/MULTI/EXEC) ==")
	key := "balance"
	// Initialize
	rdb.Set(ctx, key, 100, 0)

	// Transfer 10 with optimistic locking
	err := rdb.Watch(ctx, func(tx *redis.Tx) error {
		valStr, err := tx.Get(ctx, key).Result()
		if err != nil && err != redis.Nil {
			return err
		}
		var cur int
		fmt.Sscanf(valStr, "%d", &cur)
		if cur < 10 {
			return fmt.Errorf("insufficient funds")
		}
		_, err = tx.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
			pipe.Set(ctx, key, cur-10, 0)
			return nil
		})
		return err
	}, key)
	if err != nil {
		log.Fatal("transaction failed:", err)
	}
	newVal, _ := rdb.Get(ctx, key).Int()
	fmt.Println("new balance:", newVal)
}

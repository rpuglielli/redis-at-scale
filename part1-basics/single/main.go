package main

import (
	"context"
	"fmt"
	"log"

	redis "github.com/redis/go-redis/v9"
)

// NOTE: All comments are in English for community contributions.
// This small main wires together the granular demos split across files.
// You can select a specific demo via the DEMO environment variable or run all by default.

func main() {
	ctx := context.Background()

	// Basic client with password auth
	rdb := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "pass123",
		DB:       0,
	})
	defer rdb.Close()

	if err := ping(ctx, rdb); err != nil {
		log.Fatalf("cannot ping redis: %v", err)
	}

	// Run all demos sequentially for convenience
	basicSetGet(ctx, rdb)      // Strings + TTL
	hashExample(ctx, rdb)       // Hashes
	listExample(ctx, rdb)       // Lists
	setExample(ctx, rdb)        // Sets
	zsetExample(ctx, rdb)       // Sorted Sets
	bitmapExample(ctx, rdb)     // Bitmaps
	bitfieldExample(ctx, rdb)   // Bitfields
	hllExample(ctx, rdb)        // HyperLogLog (approximate cardinality)
	geoExample(ctx, rdb)        // Geospatial
	streamExample(ctx, rdb)     // Streams (log-like)

	pipelineExample(ctx, rdb)
	transactionExample(ctx, rdb)
	luaExample(ctx, rdb)
	pubsubExample(ctx, rdb)
}

func ping(ctx context.Context, rdb *redis.Client) error {
	pong, err := rdb.Ping(ctx).Result()
	fmt.Println("PING:", pong, "err:", err)
	return err
}

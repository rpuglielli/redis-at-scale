package main

import (
	"context"
	"fmt"
	"log"

	redis "github.com/redis/go-redis/v9"
)

func luaExample(ctx context.Context, rdb *redis.Client) {
	fmt.Println("\n== Lua Script ==")
	// Atomic increment-if-below script
	script := redis.NewScript(`
		local key = KEYS[1]
		local max = tonumber(ARGV[1])
		local cur = tonumber(redis.call('GET', key) or '0')
		if cur < max then
		  cur = cur + 1
		  redis.call('SET', key, cur)
		  return cur
		end
		return cur
	`)
	res, err := script.Run(ctx, rdb, []string{"lua_rate"}, 5).Result()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("lua_rate after run:", res)
}

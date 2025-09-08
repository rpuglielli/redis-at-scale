package main

import (
	"context"
	"fmt"
	"log"
	"time"

	redis "github.com/redis/go-redis/v9"
)

// BAD example: no hash tag. If your limiter used multiple keys (tokens and ts as separate keys),
// cross-slot errors would occur on Redis Cluster. Our single-key HMSET script still runs, but we
// keep it here to explain the anti-pattern and encourage using hash tags to colocate state.
var lua = redis.NewScript(`
local key = KEYS[1]
local capacity = tonumber(ARGV[1])
local refill_rate = tonumber(ARGV[2])
local now_ms = tonumber(ARGV[3])
local cost = tonumber(ARGV[4])

local data = redis.call('HMGET', key, 'tokens', 'ts')
local tokens = tonumber(data[1])
local ts = tonumber(data[2])

if tokens == nil then
  tokens = capacity
  ts = now_ms
else
  local delta = (now_ms - ts) / 1000.0
  local refill = delta * refill_rate
  tokens = math.min(capacity, tokens + refill)
end

local allowed = 0
if tokens >= cost then
  tokens = tokens - cost
  allowed = 1
end

redis.call('HMSET', key, 'tokens', tokens, 'ts', now_ms)
redis.call('PEXPIRE', key, 60000)
return allowed
`)

func main() {
	ctx := context.Background()
	cc := redis.NewClusterClient(&redis.ClusterOptions{Addrs: []string{
		"127.0.0.1:7001","127.0.0.1:7002","127.0.0.1:7003",
		"127.0.0.1:7004","127.0.0.1:7005","127.0.0.1:7006",
	}})
	defer cc.Close()

	key := "rl:api:42" // no hash tag -> if split into multiple keys, they will likely be on different slots
	capacity := 10.0
	refill := 5.0
	cost := 1.0

	for i := 0; i < 15; i++ {
		allowed, err := lua.Run(ctx, cc, []string{key}, capacity, refill, time.Now().UnixMilli(), cost).Int()
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("request %d allowed=%v\n", i, allowed == 1)
		time.Sleep(200 * time.Millisecond)
	}

	fmt.Println("Note: Without hash tags, multi-key operations (e.g., HMGET across rl:api:42:tokens and rl:api:42:ts)\nwould fail with CROSSSLOT in Redis Cluster. Use hash tags to colocate state.")
}

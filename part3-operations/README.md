Part 3: Operating at Scale

Examples
- hotkeys/: Simulate hot key workload with bad vs good patterns on Redis Cluster (3 masters + 3 replicas).
  - bad/: single hot key, no cache/spreading (anti-pattern)
  - good/: local cache + key spreading (mitigation)
- bigkeys/: Scan for big keys and contrast bad vs good data modeling.
  - bad/: single huge list (anti-pattern)
  - good/: chunked keys + TTLs (mitigation)
- ratelimit/: Token bucket rate limiter (bad vs good for clustering state).
  - bad/: no hash tag (state not co-located)
  - good/: hash tag to co-locate state

How to run (each example spins up its own Redis Cluster)
- Hot keys (cluster):
  - docker-compose -f hotkeys/docker-compose.yml up -d
  - go run ./hotkeys/bad      # anti-pattern
  - go run ./hotkeys/good     # mitigation
- Big keys scan (cluster):
  - docker-compose -f bigkeys/docker-compose.yml up -d
  - go run ./bigkeys/bad      # anti-pattern
  - go run ./bigkeys/good     # mitigation
- Rate limiter (cluster):
  - docker-compose -f ratelimit/docker-compose.yml up -d
  - go run ./ratelimit/bad    # anti-pattern
  - go run ./ratelimit/good   # mitigation

Clean up
- docker-compose -f hotkeys/docker-compose.yml down -v
- docker-compose -f bigkeys/docker-compose.yml down -v
- docker-compose -f ratelimit/docker-compose.yml down -v

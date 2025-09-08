Redis at Scale: Go Examples

This repository contains runnable examples in Go 1.25 that accompany a three-part Medium series about Redis at scale.

Articles
- Part 1: Basics to Distributed Architectures
  https://medium.com/@itsmerob/scaling-redis-from-basics-to-distributed-architectures-f1ad7d8688b2
- Part 2: Sharding, Resharding and High Availability
  https://medium.com/@itsmerob/sharding-resharding-and-high-availability-in-redis-43d248bfe1af
- Part 3: Operating at Scale: Hot keys, Big keys and Practical Trade-offs
  https://medium.com/@itsmerob/operating-redis-at-scale-hotkeys-big-keys-and-practical-trade-offs-0e9cb8f3bf93

Requirements
- Go 1.25
- Docker and Docker Compose
- Redis 7+ (preferably Redis 8 where available)

Structure
- part1-basics/: Single-node Redis, pipelining, transactions, Lua, Pub/Sub, and a minimal cluster demo.
- part2-ha-sharding/: Sentinel HA, client-side sharding, and a resharding simulation.
- part3-operations/: Hot key stress & mitigations, big key scanning, TTL & caching, and a token bucket rate limiter.

Quickstart
- Install Docker and Docker Compose.
- Install Go 1.25.
- Navigate to any part directory and follow its README instructions.

Makefile helpers
- This repo includes a simple Makefile with convenience targets to spin services up/down:
  - make p1-single-up / make p1-single-down
  - make p1-cluster-up / make p1-cluster-down
  - make p2-sentinel-up / make p2-sentinel-down
  - make p2-sharding-up / make p2-sharding-down
  - make p3-hotkeys-up / make p3-hotkeys-down
  - make p3-bigkeys-up / make p3-bigkeys-down
  - make p3-rl-up / make p3-rl-down
- These targets just wrap docker-compose commands in each example folder.

Notes
- Examples are intentionally minimal and purely illustrative for learning purposes; do not use as-is in production.

Contributing
- Feedback, critiques, and suggestions for improvements are very welcome. Please open an issue or a Pull Request.

Part 1: Basics to Distributed Architectures

This folder contains examples for the first article. All examples use Go 1.25 and Redis 8 (falls back to 7 if needed).

Examples
- single/: Single Redis instance demonstrating core Redis data types and features:
  - Strings + TTL, Hashes, Lists, Sets, Sorted Sets, Bitmaps, Bitfields,
    HyperLogLog, Geospatial, Streams, plus Pipelining, Transactions, Lua, Pub/Sub.
  - Note: The single example is intentionally split into small files (strings.go, hashes.go, lists.go, etc.).
    main.go remains a tiny orchestrator that runs all demos sequentially.
- cluster/: Minimal Redis Cluster demo (3 masters + 3 replicas) and a Go client using the cluster API.

How to run
- Single instance:
  - docker-compose -f single/docker-compose.yml up -d
  - go run ./single
- Cluster:
  - docker-compose -f cluster/docker-compose.yml up -d
  - go run ./cluster

Clean up
- docker-compose -f single/docker-compose.yml down -v
- docker-compose -f cluster/docker-compose.yml down -v

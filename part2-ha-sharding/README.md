Part 2: Sharding, Resharding and High Availability

Examples
- sentinel-ha/: Single primary + 2 replicas managed by 3 sentinels; Go client with automatic failover.
- client-sharding/: Redis Cluster native sharding demo (3 masters + 3 replicas). Shows key distribution and notes on resharding.

How to run
- Sentinel HA (standalone + Sentinel):
  - docker-compose -f sentinel-ha/docker-compose.yml up -d
  - go run ./sentinel-ha
- Cluster sharding (native):
  - docker-compose -f client-sharding/docker-compose.yml up -d
  - go run ./client-sharding

Resharding: hands-on (optional)
- Use the interactive tool provided by redis-cli to move hash slots between masters:
  - redis-cli --cluster reshard 127.0.0.1:7001
  - Follow the prompts to choose how many slots to move, the source/target node IDs, and whether to rebalance.
- After resharding, re-run the client-sharding example to observe distribution changes per shard.
- Notes:
  - The Go example distributes keys by writing to Redis Cluster; slot-to-node mapping is maintained by the cluster and updated transparently after reshard.
  - For production, consider using --cluster rebalance for even slot distribution and to minimize moved keys.

Clean up
- docker-compose -f sentinel-ha/docker-compose.yml down -v
- docker-compose -f client-sharding/docker-compose.yml down -v

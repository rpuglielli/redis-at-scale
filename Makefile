# Simple helpers

.PHONY: p1-single-up p1-single-down p1-cluster-up p1-cluster-down \
        p2-sentinel-up p2-sentinel-down p2-sharding-up p2-sharding-down \
        p3-hotkeys-up p3-hotkeys-down p3-bigkeys-up p3-bigkeys-down p3-rl-up p3-rl-down

p1-single-up:
	cd part1-basics/single && docker-compose up -d
p1-single-down:
	cd part1-basics/single && docker-compose down -v

p1-cluster-up:
	cd part1-basics/cluster && docker-compose up -d
p1-cluster-down:
	cd part1-basics/cluster && docker-compose down -v

p2-sentinel-up:
	cd part2-ha-sharding/sentinel-ha && docker-compose up -d
p2-sentinel-down:
	cd part2-ha-sharding/sentinel-ha && docker-compose down -v

p2-sharding-up:
	cd part2-ha-sharding/client-sharding && docker-compose up -d
p2-sharding-down:
	cd part2-ha-sharding/client-sharding && docker-compose down -v

p3-hotkeys-up:
	cd part3-operations/hotkeys && docker-compose up -d
p3-hotkeys-down:
	cd part3-operations/hotkeys && docker-compose down -v

p3-bigkeys-up:
	cd part3-operations/bigkeys && docker-compose up -d
p3-bigkeys-down:
	cd part3-operations/bigkeys && docker-compose down -v

p3-rl-up:
	cd part3-operations/ratelimit && docker-compose up -d
p3-rl-down:
	cd part3-operations/ratelimit && docker-compose down -v

package main

import (
	"context"
	"fmt"

	redis "github.com/redis/go-redis/v9"
)

func geoExample(ctx context.Context, rdb *redis.Client) {
	fmt.Println("\n== Geospatial (GEOADD/GEOSEARCH) ==")
	key := "geo:stores"
	rdb.Del(ctx, key)
	_ = rdb.GeoAdd(ctx, key,
		&redis.GeoLocation{Name: "sfo", Longitude: -122.389, Latitude: 37.616},
		&redis.GeoLocation{Name: "sjc", Longitude: -121.929, Latitude: 37.363},
	).Err()
	// distance between sfo and sjc in km
	d, _ := rdb.GeoDist(ctx, key, "sfo", "sjc", "km").Result()
	fmt.Println("GEODIST sfo-sjc:", d, "km")
}

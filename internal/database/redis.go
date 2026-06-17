package database

import (
	"context"
	"log"

	"github.com/redis/go-redis/v9"
)

var Redis *redis.Client

func ConnectRedis() {
	Redis = redis.NewClient(&redis.Options{
		Addr: "redis:6379",
	})

	_, err := Redis.Ping(context.Background()).Result()

	if err != nil {
		log.Fatal(err)
	}

	log.Println("Redis connected")
}
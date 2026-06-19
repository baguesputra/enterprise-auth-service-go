package database

import (
	"context"
	"fmt"
	"log"

	"github.com/redis/go-redis/v9"

	"github.com/baguesputra/enterprise-auth-service-go/configs"
)

var Redis *redis.Client

func ConnectRedis() {
	Redis = redis.NewClient(&redis.Options{
	Addr: fmt.Sprintf(
		"%s:%s",
		configs.AppConfig.RedisHost,
		configs.AppConfig.RedisPort,
	),
})

	_, err := Redis.Ping(context.Background()).Result()

	if err != nil {
		log.Fatal(err)
	}

	log.Println("Redis connected")
}
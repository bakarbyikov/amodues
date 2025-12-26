package redisstorage

import (
	"github.com/go-redis/redis/v8"
)

type RedisStorage struct {
	client *redis.Client
}

func NewRedisStorage(addres string, password string, db int) *RedisStorage {
	client := redis.NewClient(&redis.Options{
		Addr: addres,
		// Password: password,
		DB: db,
	})
	return &RedisStorage{
		client: client,
	}
}

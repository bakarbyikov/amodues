package bootstrap

import (
	"fmt"

	"github.com/Domenick1991/students/config"
	"github.com/Domenick1991/students/internal/storage/redisstorage"
)

func InitRedisStorage(cfg *config.Config) *redisstorage.RedisStorage {
	addres := fmt.Sprintf("%v:%v", cfg.Redis.Host, cfg.Redis.Port)
	storage := redisstorage.NewRedisStorage(addres, "", cfg.Redis.DB)
	return storage
}

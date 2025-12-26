package bootstrap

import (
	"github.com/Domenick1991/students/config"
	"github.com/Domenick1991/students/internal/storage/cachedstorage"
	"github.com/Domenick1991/students/internal/storage/pgstorage"
	"github.com/Domenick1991/students/internal/storage/redisstorage"
)

func InitCachedStorage(
	cfg *config.Config,
	pgStorage *pgstorage.PGstorage,
	redisStorage *redisstorage.RedisStorage,
) *cachedstorage.CachedStorage {
	storage := cachedstorage.NewCachedStorage(pgStorage, redisStorage)
	return storage
}

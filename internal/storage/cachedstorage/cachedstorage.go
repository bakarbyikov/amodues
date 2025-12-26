package cachedstorage

import (
	"context"

	"github.com/Domenick1991/students/internal/models"
)

type UserStorage interface {
	GetUsernames(
		ctx context.Context,
		emails ...string,
	) ([]string, error)
	SetUsers(
		ctx context.Context,
		users []*models.UserInfo,
	) error
}

type CachedStorage struct {
	persistent UserStorage
	cache      UserStorage
}

func NewCachedStorage(
	persistent UserStorage,
	cache UserStorage,
) *CachedStorage {
	return &CachedStorage{
		persistent: persistent,
		cache:      cache,
	}
}

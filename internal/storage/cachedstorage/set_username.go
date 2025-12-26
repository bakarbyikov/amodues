package cachedstorage

import (
	"context"

	"github.com/Domenick1991/students/internal/models"
)

func (s *CachedStorage) SetUsers(
	ctx context.Context,
	users []*models.UserInfo,
) error {
	return s.persistent.SetUsers(ctx, users)
}

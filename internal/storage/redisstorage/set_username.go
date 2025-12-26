package redisstorage

import (
	"context"

	"github.com/Domenick1991/students/internal/models"
	"github.com/pkg/errors"
)

func (s *RedisStorage) SetUsers(
	ctx context.Context,
	users []*models.UserInfo,
) error {
	// TODO: zip/map probably
	values := make([]string, len(users)*2)
	for i, user := range users {
		values[i*2] = user.Email
		values[i*2+1] = user.Name
	}
	err := s.client.MSet(ctx, values).Err()
	if err != nil {
		return errors.Wrap(err, "redis error")
	}
	return nil
}

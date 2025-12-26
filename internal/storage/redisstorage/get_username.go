package redisstorage

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/pkg/errors"
)

func (s *RedisStorage) getUsername(
	ctx context.Context,
	email string,
) (*string, error) {
	username, err := s.client.Get(ctx, email).Result()
	if err != nil {
		return nil, errors.Wrap(err, "redis error")
	}
	return &username, nil
}

func (s *RedisStorage) GetUsernames(
	ctx context.Context,
	emails ...string,
) ([]string, error) {
	values, err := s.client.MGet(ctx, emails...).Result()
	if err != nil {
		return nil, errors.Wrap(err, "redis error")
	}
	slog.Info(fmt.Sprintf("Got redis response, %v", values))

	usernames := make([]string, len(values))
	for i, r := range values {
		if r == nil {
			return nil, errors.New("can't find user")
		}
		slog.Info(fmt.Sprintf("Casting to string %v", r))
		username, ok := r.(string)
		if !ok {
			return nil, errors.New("can't cast username to string")
		}
		usernames[i] = username
	}
	return usernames, nil
}

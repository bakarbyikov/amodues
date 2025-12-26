package cachedstorage

import (
	"context"

	"github.com/pkg/errors"

	"github.com/Domenick1991/students/internal/models"
)

func (s *CachedStorage) GetUsernames(
	ctx context.Context,
	emails ...string,
) ([]string, error) {
	usernames, err := s.cache.GetUsernames(ctx, emails...)
	if err == nil {
		return usernames, nil
	}
	usernames, err = s.persistent.GetUsernames(ctx, emails...)
	if err != nil {
		return nil, err
	}
	err = s.update(ctx, emails, usernames)
	if err != nil {
		return nil, errors.Wrap(err, "cache update error")
	}
	return usernames, nil
}

func (s *CachedStorage) update(
	ctx context.Context,
	emails []string,
	usernames []string,
) error {
	users := make([]*models.UserInfo, len(emails))
	for i, email := range emails {
		users[i] = &models.UserInfo{
			Email: email,
			Name:  usernames[i],
		}
	}
	return s.cache.SetUsers(ctx, users)
}

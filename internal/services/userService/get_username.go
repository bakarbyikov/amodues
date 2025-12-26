package userService

import (
	"context"
)

func (s *UserService) GetUsernames(
	ctx context.Context,
	emails ...string,
) ([]string, error) {
	return s.userStorage.GetUsernames(ctx, emails...)
}

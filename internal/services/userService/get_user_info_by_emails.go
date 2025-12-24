package userService

import (
	"context"
)

func (s *UserService) GetUserInfoByEmails(
	ctx context.Context,
	Emails []string,
) (*[]string, error) {
	return s.userStorage.GetUserInfoByEmails(ctx, Emails)
}

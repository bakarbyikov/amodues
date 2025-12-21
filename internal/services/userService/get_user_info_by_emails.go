package userService

import (
	"context"

	"github.com/Domenick1991/students/internal/models"
)

func (s *UserService) GetUserInfoByEmails(
	ctx context.Context,
	Emails []string,
) ([]*models.UserInfo, error) {
	return s.userStorage.GetUserInfoByEmails(ctx, Emails)
}

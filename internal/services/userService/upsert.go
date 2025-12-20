package userService

import (
	"context"

	"github.com/Domenick1991/students/internal/models"
)

func (s *UserService) UpsertUserInfo(
	ctx context.Context,
	userInfos []*models.UserInfo,
) error {
	if err := s.validateInfo(userInfos); err != nil {
		return err
	}
	return s.userStorage.UpsertUserInfo(ctx, userInfos)
}

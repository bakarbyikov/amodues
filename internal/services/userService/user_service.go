package userService

import (
	"context"

	"github.com/Domenick1991/students/internal/models"
)

type UserStorage interface {
	GetUserInfoByEmails(
		ctx context.Context,
		Emails []string,
	) ([]*models.UserInfo, error)
	UpsertUserInfo(
		ctx context.Context,
		userInfos []*models.UserInfo,
	) error
}

type UserService struct {
	userStorage UserStorage
	minNameLen  int
	maxNameLen  int
}

func NewUserService(
	ctx context.Context,
	userStorage UserStorage,
	minNameLen int,
	maxNameLen int,
) *UserService {
	return &UserService{
		userStorage: userStorage,
		minNameLen:  minNameLen,
		maxNameLen:  maxNameLen,
	}
}

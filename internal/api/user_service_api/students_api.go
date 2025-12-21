package user_service_api

import (
	"context"

	"github.com/Domenick1991/students/internal/models"
	"github.com/Domenick1991/students/internal/pb/students_api"
)

type userService interface {
	GetUserInfoByEmails(
		ctx context.Context,
		Emails []string,
	) ([]*models.UserInfo, error)
	UpsertUserInfo(
		ctx context.Context,
		userInfos []*models.UserInfo,
	) error
}

// StudentServiceAPI реализует grpc StudentsServiceServer
type UserServiceAPI struct {
	students_api.UnimplementedUserServiceServer
	userService userService
}

func NewStudentServiceAPI(userService userService) *UserServiceAPI {
	return &UserServiceAPI{
		userService: userService,
	}
}

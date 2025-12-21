package bootstrap

import (
	server "github.com/Domenick1991/students/internal/api/user_service_api"
	"github.com/Domenick1991/students/internal/services/userService"
)

func InitUserServiceAPI(
	userService *userService.UserService,
) *server.UserServiceAPI {
	return server.NewStudentServiceAPI(userService)
}

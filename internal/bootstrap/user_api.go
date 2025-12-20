package bootstrap

import (
	server "github.com/Domenick1991/students/internal/api/student_service_api"
	"github.com/Domenick1991/students/internal/services/userService"
)

func InitUserServiceAPI(
	userService *userService.UserService,
) *server.StudentServiceAPI {
	return server.NewStudentServiceAPI(userService)
}

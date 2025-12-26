package bootstrap

import (
	"context"

	"github.com/Domenick1991/students/config"
	"github.com/Domenick1991/students/internal/services/userService"
)

func InitUserService(
	storage userService.UserStorage,
	cfg *config.Config,
) *userService.UserService {
	return userService.NewUserService(
		context.Background(),
		storage,
		cfg.StudentServiceSettings.MinNameLen,
		cfg.StudentServiceSettings.MaxNameLen,
	)
}

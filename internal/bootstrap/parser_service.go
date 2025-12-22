package bootstrap

import (
	"context"

	"github.com/Domenick1991/students/config"
	parserservice "github.com/Domenick1991/students/internal/services/parserService"
	"github.com/Domenick1991/students/internal/services/userService"
)

func InitParserService(
	userService *userService.UserService,
	cfg *config.Config,
) *parserservice.ParserService {
	return parserservice.NewParserService(
		context.Background(),
		userService,
	)
}

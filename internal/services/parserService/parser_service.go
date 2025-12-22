package parserservice

import (
	"context"

	"github.com/Domenick1991/students/internal/models"
)

type UserService interface {
	GetUserInfoByEmails(
		ctx context.Context,
		Emails []string,
	) ([]*models.UserInfo, error)
}

type ParserService struct {
	userService UserService
}

func NewParserService(
	ctx context.Context,
	userService UserService,
) *ParserService {
	return &ParserService{
		userService: userService,
	}
}

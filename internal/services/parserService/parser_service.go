package parserservice

import (
	"context"
)

// type UserService interface {
// 	GetUserInfoByEmails(
// 		ctx context.Context,
// 		Emails *[]string,
// 	) (*[]string, error)
// }

type ParserService struct {
	// userService UserService
}

func NewParserService(
	ctx context.Context,
	// userService UserService,
) *ParserService {
	return &ParserService{
		// userService: userService,
	}
}

package user_service_api

import (
	"context"
	"log"

	"github.com/Domenick1991/students/internal/pb/students_api"
)

func (s *UserServiceAPI) GetUsernamesByEmails(
	ctx context.Context,
	req *students_api.GetUsernamesByEmailsRequest,
) (*students_api.GetUsernamesByEmailsResponse, error) {
	log.Printf("Received request with IDs: %v", req.Emails)

	responce, err := s.userService.GetUserInfoByEmails(ctx, req.Emails)
	if err != nil {
		return &students_api.GetUsernamesByEmailsResponse{}, err
	}
	return &students_api.GetUsernamesByEmailsResponse{
		Usernames: *responce,
	}, nil
}

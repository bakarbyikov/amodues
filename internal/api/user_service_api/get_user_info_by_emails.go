package user_service_api

import (
	"context"
	"log"

	"github.com/Domenick1991/students/internal/pb/students_api"
)

func (s *UserServiceAPI) GetUsernames(
	ctx context.Context,
	req *students_api.GetUsernamesRequest,
) (*students_api.GetUsernamesResponse, error) {
	log.Printf("Received request with IDs: %v", req.Emails)

	responce, err := s.userService.GetUsernames(ctx, req.Emails...)
	if err != nil {
		return &students_api.GetUsernamesResponse{}, err
	}
	return &students_api.GetUsernamesResponse{
		Usernames: responce,
	}, nil
}

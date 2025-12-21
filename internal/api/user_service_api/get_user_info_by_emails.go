package user_service_api

import (
	"context"
	"log"

	"github.com/Domenick1991/students/internal/models"
	proto_models "github.com/Domenick1991/students/internal/pb/models"
	"github.com/Domenick1991/students/internal/pb/students_api"
	"github.com/samber/lo"
)

func (s *UserServiceAPI) GetUserInfoByEmails(
	ctx context.Context,
	req *students_api.GetUserInfoByEmailsRequest,
) (*students_api.GetUserInfoByEmailsResponse, error) {
	log.Printf("Received request with IDs: %v", req.Emails)

	responce, err := s.userService.GetUserInfoByEmails(ctx, req.Emails)
	if err != nil {
		return &students_api.GetUserInfoByEmailsResponse{}, err
	}
	return &students_api.GetUserInfoByEmailsResponse{
		UserInfos: mapUserInfoByResponce(responce),
	}, nil
}

func mapUserInfoByResponce(
	userInfo []*models.UserInfo,
) []*proto_models.UserInfoModel {
	return lo.Map(userInfo, func(
		s *models.UserInfo, _ int,
	) *proto_models.UserInfoModel {
		return &proto_models.UserInfoModel{
			Email: s.Email,
			Name:  s.Name,
		}
	})
}

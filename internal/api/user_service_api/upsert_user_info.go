package user_service_api

import (
	"context"

	"github.com/Domenick1991/students/internal/models"
	proto_models "github.com/Domenick1991/students/internal/pb/models"
	"github.com/Domenick1991/students/internal/pb/students_api"
	"github.com/samber/lo"
)

func (s *UserServiceAPI) UpsertUserInfos(
	ctx context.Context,
	req *students_api.GetUserInfoUpsertRequest,
) (*students_api.GetUserInfoUpsertResponce, error) {
	err := s.userService.UpsertUserInfo(ctx, mapUserInfo(req.Users))
	if err != nil {
		return &students_api.GetUserInfoUpsertResponce{}, err
	}
	return &students_api.GetUserInfoUpsertResponce{}, nil
}

func mapUserInfo(
	userInfo []*proto_models.UserInfoModel,
) []*models.UserInfo {
	return lo.Map(userInfo, func(
		s *proto_models.UserInfoModel, _ int,
	) *models.UserInfo {
		return &models.UserInfo{
			Email: s.Email,
			Name:  s.Name,
		}
	})
}

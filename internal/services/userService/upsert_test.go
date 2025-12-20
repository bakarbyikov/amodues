package userService

import (
	"errors"

	"github.com/Domenick1991/students/internal/models"
	"gotest.tools/v3/assert"
)

func (s *UserServiceSuite) TestUpsertSuccess() {
	userInfos := []*models.UserInfo{
		{
			Email: "vasya@mail.ru",
			Name:  "Vasya",
		},
	}

	s.userStorage.EXPECT().UpsertUserInfo(s.ctx, userInfos).Return(nil)

	err := s.userService.UpsertUserInfo(s.ctx, userInfos)

	assert.NilError(s.T(), err)
}

func (s *UserServiceSuite) TestUpsertStorageError() {
	userInfos := []*models.UserInfo{
		{
			Email: "vasya@mail.ru",
			Name:  "Vasya",
		},
	}
	wantErr := errors.New("error")

	s.userStorage.EXPECT().UpsertUserInfo(s.ctx, userInfos).Return(wantErr)

	err := s.userService.UpsertUserInfo(s.ctx, userInfos)

	assert.ErrorIs(s.T(), err, wantErr)
}

func (s *UserServiceSuite) TestUpsertEmptyNameError() {
	userInfos := []*models.UserInfo{
		{
			Email: "vasya@mail.ru",
			Name:  "",
		},
	}

	err := s.userService.UpsertUserInfo(s.ctx, userInfos)

	assert.Check(s.T(), err != nil)
}

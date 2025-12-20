package userService

import (
	"github.com/Domenick1991/students/internal/models"
	"gotest.tools/v3/assert"
)

func (s *UserServiceSuite) TestShortEmail() {
	email := "aa"

	got := s.userService.isValidEmail(email)

	assert.Equal(s.T(), got, false)
}

func (s *UserServiceSuite) TestLongName() {
	userInfos := []*models.UserInfo{
		{
			Name:  "abc abc abc",
			Email: "vasya@mail.ru",
		},
	}

	err := s.userService.validateInfo(userInfos)

	assert.Check(s.T(), err != nil)
}

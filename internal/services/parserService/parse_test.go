package parserservice

import (
	"context"

	"github.com/Domenick1991/students/internal/models"
	"github.com/Domenick1991/students/internal/services/parserService/mocks"
	"github.com/stretchr/testify/suite"
	"gotest.tools/v3/assert"
)

type ParserServiceSuite struct {
	suite.Suite
	ctx           context.Context
	userService   *mocks.UserService
	parserService *ParserService
}

func (s *ParserServiceSuite) SetupTest() {
	s.userService = mocks.NewUserService(s.T())
	s.ctx = context.Background()
	s.parserService = NewParserService(s.ctx, s.userService)
}

func (s *ParserServiceSuite) TestEmptyMail() {
	mails := []*models.Mail{
		{
			Reciever: "",
			Text:     "",
		},
	}
	userInfos := []*models.UserInfo{
		{
			Email: "MyMail@addres.com",
			Name:  "Oleg",
		},
	}

	s.userService.EXPECT().
		GetUserInfoByEmails(s.ctx, mails[0].Reciever).
		Return(userInfos, nil)

	_, err := s.parserService.Parse(s.ctx, mails)

	assert.NilError(s.T(), err)

}

package userService

import (
	"context"
	"testing"

	"github.com/Domenick1991/students/internal/services/userService/mocks"
	"github.com/stretchr/testify/suite"
)

type UserServiceSuite struct {
	suite.Suite
	ctx         context.Context
	userStorage *mocks.UserStorage
	userService *UserService
}

func (s *UserServiceSuite) SetupTest() {
	s.userStorage = mocks.NewUserStorage(s.T())
	s.ctx = context.Background()
	s.userService = NewUserService(s.ctx, s.userStorage, 1, 10)
}

func TestExampleTestSuite(t *testing.T) {
	suite.Run(t, new(UserServiceSuite))
}

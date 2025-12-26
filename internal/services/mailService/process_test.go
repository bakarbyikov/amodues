package mailService

import (
	"context"
	"testing"

	"errors"

	"github.com/Domenick1991/students/internal/models"
	"github.com/Domenick1991/students/internal/services/mailService/mocks"
	"github.com/stretchr/testify/suite"
	"gotest.tools/v3/assert"
)

type MailServiceSuite struct {
	suite.Suite
	ctx           context.Context
	eventProducer *mocks.EventProducer
	parserService *mocks.ParserService
	userService   *mocks.UserService
	mailservice   *MailService
}

func (s *MailServiceSuite) SetupTest() {
	s.ctx = context.Background()
	s.eventProducer = mocks.NewEventProducer(s.T())
	s.parserService = mocks.NewParserService(s.T())
	s.userService = mocks.NewUserService(s.T())
	s.mailservice = NewMailService(s.ctx, s.eventProducer, s.parserService, s.userService)
}

func (s *MailServiceSuite) TestParseError() {
	mails := []*models.Mail{{
		Reciever: "oleg@pepeg.ru",
		Text:     "hello",
	}}
	wantErr := errors.New("error")

	s.parserService.EXPECT().
		Parse(s.ctx, mails[0].Text).
		Return(nil, wantErr)

	err := s.mailservice.Process(s.ctx, mails)

	assert.ErrorIs(s.T(), err, wantErr)
}

// func (s *MailServiceSuite) TestProducerError() {
// 	mails := []*models.Mail{{
// 		Reciever: "oleg@pepeg.ru",
// 		Text:     "hello",
// 	}}
// 	events := []*mode
// 	var events []*models.Event
// 	wantErr := errors.New("error")

// 	s.parserService.EXPECT().
// 		Parse(s.ctx, mails).
// 		Return(events, nil)
// 	s.eventProducer.EXPECT().
// 		Produce(s.ctx, events).
// 		Return(wantErr)

// 	err := s.mailservice.Process(s.ctx, mails)

// 	assert.ErrorIs(s.T(), err, wantErr)
// }

func (s *MailServiceSuite) TestSuccess() {
	recievers := []string{"oleg@pepeg.ru"}
	text := "hello"
	mails := []*models.Mail{{
		Reciever: recievers[0],
		Text:     text,
	}}
	events := []*models.Event{{}}
	usernames := []string{"oleg"}
	userEvents := models.UserEvents{
		Username: usernames[0],
		Events:   events,
	}

	s.parserService.EXPECT().
		Parse(s.ctx, text).
		Return(events, nil)
	s.userService.EXPECT().
		GetUsernames(s.ctx, recievers).
		Return(usernames, nil)
	s.eventProducer.EXPECT().
		Produce(s.ctx, &userEvents).
		Return(nil)

	err := s.mailservice.Process(s.ctx, mails)

	assert.NilError(s.T(), err)
}

func TestExampleTestSuite(t *testing.T) {
	suite.Run(t, new(MailServiceSuite))
}

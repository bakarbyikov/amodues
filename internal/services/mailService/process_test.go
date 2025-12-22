package mailService

import (
	"errors"

	"github.com/Domenick1991/students/internal/models"
	"gotest.tools/v3/assert"
)

func (s *MailServiceSuite) TestParseError() {
	var mails []*models.Mail
	wantErr := errors.New("error")

	s.parserService.EXPECT().
		Parse(s.ctx, mails).
		Return(nil, wantErr)

	err := s.mailservice.Process(s.ctx, mails)

	assert.ErrorIs(s.T(), err, wantErr)
}

func (s *MailServiceSuite) TestProducerError() {
	var mails []*models.Mail
	var events []*models.Event
	wantErr := errors.New("error")

	s.parserService.EXPECT().
		Parse(s.ctx, mails).
		Return(events, nil)
	s.eventProducer.EXPECT().
		PostEvents(s.ctx, events).
		Return(wantErr)

	err := s.mailservice.Process(s.ctx, mails)

	assert.ErrorIs(s.T(), err, wantErr)
}

func (s *MailServiceSuite) TestSuccess() {
	var mails []*models.Mail
	var events []*models.Event

	s.parserService.EXPECT().
		Parse(s.ctx, mails).
		Return(events, nil)
	s.eventProducer.EXPECT().
		PostEvents(s.ctx, events).
		Return(nil)

	err := s.mailservice.Process(s.ctx, nil)

	assert.NilError(s.T(), err)
}

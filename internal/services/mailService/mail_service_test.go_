package mailService

import (
	"context"
	"testing"

	"github.com/Domenick1991/students/internal/services/mailService/mocks"
	"github.com/stretchr/testify/suite"
)

type MailServiceSuite struct {
	suite.Suite
	ctx           context.Context
	eventProducer *mocks.EventProducer
	parserService *mocks.ParserService
	mailservice   *MailService
}

func (s *MailServiceSuite) SetupTest() {
	s.ctx = context.Background()
	s.eventProducer = mocks.NewEventProducer(s.T())
	s.parserService = mocks.NewParserService(s.T())
	s.mailservice = NewMailService(s.ctx, s.eventProducer, s.parserService)
}

func TestExampleTestSuite(t *testing.T) {
	suite.Run(t, new(MailServiceSuite))
}

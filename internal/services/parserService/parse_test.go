package parserservice

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"
	"gotest.tools/v3/assert"
)

type ParserServiceSuite struct {
	suite.Suite
	ctx           context.Context
	parserService *ParserService
}

func (s *ParserServiceSuite) SetupTest() {
	s.ctx = context.Background()
	s.parserService = NewParserService(s.ctx)
}

func (s *ParserServiceSuite) TestNoList() {
	text := ""

	_, err := s.parserService.Parse(s.ctx, text)
	assert.Error(s.T(), err, "Can't find list in text")
}

func (s *ParserServiceSuite) TestNoItems() {
	text := "<ul></ul>"

	_, err := s.parserService.Parse(s.ctx, text)

	assert.Error(s.T(), err, "Can't find items in list")
}

func (s *ParserServiceSuite) TestNoPlace() {
	text := "<ul><li></li></ul>"

	_, err := s.parserService.Parse(s.ctx, text)

	assert.Error(s.T(), err, "Can't find place in item")
}

func TestExampleTestSuite(t *testing.T) {
	suite.Run(t, new(ParserServiceSuite))
}

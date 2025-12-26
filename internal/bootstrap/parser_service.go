package bootstrap

import (
	"context"

	"github.com/Domenick1991/students/config"
	parserservice "github.com/Domenick1991/students/internal/services/parserService"
)

func InitParserService(
	cfg *config.Config,
) *parserservice.ParserService {
	return parserservice.NewParserService(
		context.Background(),
	)
}

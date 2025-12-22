package studentsinfoprocessor

import (
	"context"

	"github.com/Domenick1991/students/internal/models"
)

func (p *MailProcessor) Handle(
	ctx context.Context,
	mail *models.Mail,
) error {
	return p.mailService.Process(ctx, []*models.Mail{mail})
}

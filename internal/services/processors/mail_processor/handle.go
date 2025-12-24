package studentsinfoprocessor

import (
	"context"
	"log/slog"

	"github.com/Domenick1991/students/internal/models"
)

func (p *MailProcessor) Handle(
	ctx context.Context,
	mail *models.Mail,
) error {
	slog.Info("Processing", "mail", mail)
	return p.mailService.Process(ctx, []*models.Mail{mail})
}

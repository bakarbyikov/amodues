package parserservice

import (
	"context"

	"github.com/pkg/errors"

	"github.com/Domenick1991/students/internal/models"
)

func (s *ParserService) Parse(
	ctx context.Context,
	mails []*models.Mail,
) ([]*models.Event, error) {
	// expect one event for each mail
	events := make([]*models.Event, len(mails))

	// TODO: replace loop with map
	emails := make(([]string), len((mails)))
	for i, mail := range mails {
		emails[i] = mail.Reciever
	}

	usernames, err := s.userService.GetUserInfoByEmails(ctx, emails)
	if err != nil {
		return events, errors.Wrap(err, "GetUserInfoByEmails error")
	}

	for i, mail := range mails {
		events[i] = &models.Event{
			ID:       1,
			Unit:     mail.Reciever,
			Topic:    mail.Text,
			Start:    1672123200, // Example timestamp
			End:      1672126800, // Example timestamp
			Location: "Room 101",
			Lecturer: (*usernames)[i],
			Group:    "CS101",
			Type:     "Lecture",
		}
	}
	return events, nil
}

package parserservice

import (
	"context"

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
		return events, err
	}

	for i, mail := range mails {
		events[i] = &models.Event{
			ID:       1,
			Unit:     mail.Reciever,
			Topic:    mail.Text,
			Start:    1672123200, // Example timestamp
			End:      1672126800, // Example timestamp
			Location: "Room 101",
			Lecturer: usernames[i].Name,
			Group:    "CS101",
			Type:     "Lecture",
		}
	}
	return events, nil
}

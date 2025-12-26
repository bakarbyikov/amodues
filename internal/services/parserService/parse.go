package parserservice

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"regexp"

	"github.com/Domenick1991/students/internal/models"
)

func (s *ParserService) Parse(
	ctx context.Context,
	text string,
) ([]*models.Event, error) {
	items, err := get_items(normalize(text))
	if err != nil {
		return nil, err
	}
	events := make([]*models.Event, len(items))
	for i, item := range items {
		event, err := get_event(item)
		if err != nil {
			return nil, err
		}
		events[i] = event
	}
	return events, nil
}

func get_event(item string) (*models.Event, error) {
	place, err := get_place(item)
	if err != nil {
		return nil, err
	}
	event := models.Event{
		ID:       0,
		Unit:     "Unit",
		Topic:    "Topic",
		Start:    0,
		End:      0,
		Location: place,
		Lecturer: "Lecturer",
		Group:    "Group",
		Type:     "Type",
	}
	return &event, nil
}

func normalize(text string) string {
	dedup_exp := regexp.MustCompile(`\s+`)
	return dedup_exp.ReplaceAllString(text, " ")
}

func get_list(text string) (string, error) {
	list_exp := regexp.MustCompile(`<ul> ?([^\s]*) ?</ul>`)
	matches := list_exp.FindStringSubmatch(text)

	slog.Info(fmt.Sprintf("Got matches=%v", matches))

	if len(matches) <= 1 {
		return "", errors.New("Can't find list in text")
	}

	return matches[1], nil
}

func get_items(text string) ([]string, error) {
	item_exp := regexp.MustCompile(`<li> ?([^\s]*) ?</li>`)
	list, err := get_list(text)
	if err != nil {
		return nil, err
	}
	matches := item_exp.FindStringSubmatch(list)
	if len(matches) <= 1 {
		return nil, errors.New("Can't find items in list")
	}
	return matches[1:], nil
}

func get_place(text string) (string, error) {
	place_exp := regexp.MustCompile(`<br /> Место проведения: ?([^\s]*) ?<br />`)
	matches := place_exp.FindStringSubmatch(text)
	if len(matches) <= 1 {
		return "", errors.New("Can't find place in item")
	}
	return matches[1], nil
}

package pgstorage

import (
	"context"

	"github.com/Domenick1991/students/internal/models"
	"github.com/Masterminds/squirrel"
	"github.com/pkg/errors"
)

func (storage *PGstorage) GetUserInfoByEmails(
	ctx context.Context,
	Emails []string,
) ([]*models.UserInfo, error) {
	query := storage.getQuery(Emails)
	queryText, args, err := query.ToSql()
	if err != nil {
		return nil, errors.Wrap(err, "generate query error")
	}
	rows, err := storage.db.Query(ctx, queryText, args...)
	if err != nil {
		return nil, errors.Wrap(err, "quering error")
	}
	var users []*models.UserInfo
	for rows.Next() {
		var s models.UserInfo
		if err := rows.Scan(&s.Email, &s.Name); err != nil {
			return nil, errors.Wrap(err, "failed to scan row")
		}
		users = append(users, &s)
	}
	return users, nil
}

func (storage *PGstorage) getQuery(Emails []string) squirrel.Sqlizer {
	q := squirrel.
		Select(EmailСolumnName, NameСolumnName).
		From(tableName).
		Where(squirrel.Eq{EmailСolumnName: Emails}).
		PlaceholderFormat(squirrel.Dollar)
	return q
}

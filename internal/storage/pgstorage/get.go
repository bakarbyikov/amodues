package pgstorage

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/pkg/errors"
)

func (storage *PGstorage) getUsernameByEmail(
	ctx context.Context,
	email string,
) (*string, error) {
	query := storage.getQuery(email)
	queryText, args, err := query.ToSql()
	if err != nil {
		return nil, errors.Wrap(err, "generate query error")
	}
	rows, err := storage.db.Query(ctx, queryText, args...)
	if err != nil {
		return nil, errors.Wrap(err, "quering error")
	}
	if !rows.Next() {
		return nil, errors.New("can't find user")
	}
	var name string
	if err := rows.Scan(&name); err != nil {
		return nil, errors.Wrap(err, "failed to scan row")
	}
	return &name, nil
}

func (storage *PGstorage) GetUserInfoByEmails(
	ctx context.Context,
	emails []string,
) (*[]string, error) {
	names := make([]string, len(emails))
	for i, email := range emails {
		name, err := storage.getUsernameByEmail(ctx, email)
		if err != nil {
			return nil, errors.Wrap(err, "get user by email error")
		}
		names[i] = *name
	}
	return &names, nil
}

func (storage *PGstorage) getQuery(Email string) squirrel.Sqlizer {
	q := squirrel.
		Select(NameСolumnName).
		From(tableName).
		Where(squirrel.Eq{EmailСolumnName: Email}).
		PlaceholderFormat(squirrel.Dollar)
	return q
}

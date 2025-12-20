package pgstorage

import (
	"context"

	"github.com/Domenick1991/students/internal/models"
	"github.com/Masterminds/squirrel"
	"github.com/pkg/errors"
	"github.com/samber/lo"
)

func (storage *PGstorage) UpsertUserInfo(
	ctx context.Context,
	userInfos []*models.UserInfo,
) error {
	query := storage.upsertQuery(userInfos)
	queryText, args, err := query.ToSql()
	if err != nil {
		return errors.Wrap(err, "generate query error")
	}
	_, err = storage.db.Exec(ctx, queryText, args...)
	if err != nil {
		err = errors.Wrap(err, "exeс query")
	}
	return err
}

func (storage *PGstorage) upsertQuery(
	userInfos []*models.UserInfo,
) squirrel.Sqlizer {
	infos := lo.Map(userInfos, func(
		info *models.UserInfo, _ int,
	) *UserInfo {
		return &UserInfo{
			Email: info.Email,
			Name:  info.Name,
		}
	})

	q := squirrel.
		Insert(tableName).
		Columns(EmailСolumnName, NameСolumnName).
		PlaceholderFormat(squirrel.Dollar)
	for _, info := range infos {
		q = q.Values(info.Email, info.Name)
	}
	return q
}

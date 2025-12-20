package pgstorage

type UserInfo struct {
	Email string `db:"email"`
	Name  string `db:"name"`
}

const (
	tableName = "userInfo"

	NameСolumnName  = "name"
	EmailСolumnName = "email"
)

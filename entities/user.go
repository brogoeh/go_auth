package entities

import (
	"database/sql"
	"time"
)

type User struct {
	Id          uint64
	Fullname    string
	Email       string
	Username    string
	Password    string
	ConfirmPass string
	CreatedAt   time.Time
	Deletedat   *sql.NullTime
}

type UserInput struct {
	Username, Password string
}

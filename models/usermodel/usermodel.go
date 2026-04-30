package usermodel

import (
	"github.com/brogoeh/go_auth/config"
	"github.com/brogoeh/go_auth/entities"
	"golang.org/x/crypto/bcrypt"
)

func CheckUsername(user *entities.User, fieldName, fieldValue string) error {
	row, err := config.DB.Query("SELECT id, fullname, username, password FROM users WHERE "+fieldName+" = ? limit 1", fieldValue)

	if err != nil {
		panic(err)
	}
	defer row.Close()
	for row.Next() {
		if err := row.Scan(&user.Id, &user.Fullname, &user.Username, &user.Password); err != nil {
			panic(err)
		}
	}
	return nil
}

func Register(user entities.User) bool {
	passHash, _ := bcrypt.GenerateFromPassword([]byte(user.Password), 8)
	password := string(passHash)

	result, err := config.DB.Exec(`
	INSERT INTO users(id, fullname, username, email, password, created_at) VALUES(?,?,?,?,?,?)
	`, &user.Id, &user.Fullname, &user.Username, &user.Email, password, &user.CreatedAt)
	if err != nil {
		panic(err)
	}
	id, _ := result.LastInsertId()
	return id > 0
}

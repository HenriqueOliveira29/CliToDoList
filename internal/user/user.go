package user

import (
	"time"
)

type User struct {
	Id           int       "json:id"
	Username     string    "json:username"
	Email        string    "json:email"
	PasswordHash []byte    "json:PasswordHash"
	Created_at   time.Time "json.created_at"
}

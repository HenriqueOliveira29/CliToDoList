package "model"

import (
	"time"
)

type UserRole struct {
	Id int "json:id"
	UserId int "json:user_id"
	RoleId int "json:role_id"
}

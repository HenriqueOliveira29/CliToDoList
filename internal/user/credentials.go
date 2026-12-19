package user

type Credentials struct {
	UserID       int64
	PasswordHash []byte
	Roles        []string
}

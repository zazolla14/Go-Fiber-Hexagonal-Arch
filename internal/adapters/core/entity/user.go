package entity

type User struct {
	Id       int64
	Username string
	Name     string
}

const (
	ContextUser      string = "user"
	ContextTokenUser string = "token_user"
)

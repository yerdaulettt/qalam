package user

import "errors"

var (
	ErrEmpty             = errors.New("Empty value")
	ErrNotFound          = errors.New("Not found")
	ErrUsername          = errors.New("Username exists")
	ErrShortPassword     = errors.New("Minimum password len is 8")
	ErrIncorrectPassword = errors.New("Incorrect password")
	ErrRole              = errors.New("Incorrect role")
)

type User struct {
	Id       int    `json:"id"`
	Name     string `json:"name"`
	Username string `json:"username"`
	Role     string `json:"role"`
}

type UserUpdate struct {
	Id       int
	Name     string `json:"name"`
	Username string `json:"username"`
	Password string `json:"password"`
}

type UserVerify struct {
	Id   int
	Role string
	Hash string
}

type JwtTokens struct {
	Access  string `json:"access"`
	Refresh string `json:"refresh"`
}

type RegisterReq struct {
	Name     string `json:"name"`
	Username string `json:"username"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

type UserEvent struct {
	UserId   int    `json:"user_id"`
	Username string `json:"username"`
}

type UserDeleted struct {
	UserId int `json:"user_id"`
}

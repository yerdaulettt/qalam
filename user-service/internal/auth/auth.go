package auth

import (
	"errors"

	"github.com/golang-jwt/jwt/v5"
)

var (
	ErrIncorrectToken = errors.New("Incorrect token")
	ErrExpired        = errors.New("Token expired")
)

type claims struct {
	jwt.RegisteredClaims
	UserId int
	Role   string
	Type   string
}

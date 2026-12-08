package httphandler

import (
	"errors"

	"github.com/golang-jwt/jwt/v5"
)

type claims struct {
	jwt.RegisteredClaims
	UserId int
	Role   string
	Type   string
}

type jwtAuth struct {
	secret []byte
}

func newJwtAuth(s []byte) *jwtAuth {
	return &jwtAuth{secret: s}
}

func (j *jwtAuth) checkToken(t string) (*claims, error) {
	token, err := jwt.ParseWithClaims(t, &claims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errToken
		}

		return j.secret, nil
	}, jwt.WithExpirationRequired())

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, errExpired
		}

		return nil, errToken
	}

	c, ok := token.Claims.(*claims)
	if !ok || !token.Valid {
		return nil, errToken
	}

	if c.Type != "access" {
		return nil, errToken
	}

	return c, nil
}

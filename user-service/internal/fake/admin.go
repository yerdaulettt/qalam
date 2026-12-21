package fake

import (
	"context"

	"user-service/internal/user"
)

type adminRepo struct {
	Users []user.User
}

func NewFakeAdmin() *adminRepo {
	return &adminRepo{}
}
func (f *adminRepo) GetUsers(ctx context.Context, cursor, limit int) ([]user.User, error) {
	var users []user.User

	for _, u := range f.Users {
		if u.Id >= cursor {
			users = append(users, u)
		}

		if len(users) == limit {
			break
		}
	}

	return users, nil
}

func (f *adminRepo) DeleteUser(ctx context.Context, id int) error {
	for i, u := range f.Users {
		if u.Id == id {
			f.Users[i] = user.User{}
			return nil
		}
	}

	return user.ErrNotFound
}

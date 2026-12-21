package admin

import (
	"context"

	"user-service/internal/user"
)

type adminRepository interface {
	GetUsers(ctx context.Context, cursor, limit int) ([]user.User, error)
	DeleteUser(ctx context.Context, id int) error
}

type AdminService struct {
	repo adminRepository
}

func NewAdminService(r adminRepository) *AdminService {
	return &AdminService{repo: r}
}

func (s *AdminService) GetUsers(ctx context.Context, cursor, limit int) (UserList, error) {
	if limit < 5 {
		limit = 5
	} else if limit > 20 {
		limit = 20
	}

	users, err := s.repo.GetUsers(ctx, cursor, limit+1)
	if err != nil {
		return UserList{}, err
	}

	var u UserList
	if len(users) == limit+1 {
		u.Users = users[:limit]
		u.NextCursor = users[limit].Id
	} else {
		u.Users = users
	}

	return u, nil
}

func (s *AdminService) DeleteUser(ctx context.Context, id int) error {
	if err := s.repo.DeleteUser(ctx, id); err != nil {
		return err
	}

	return nil
}

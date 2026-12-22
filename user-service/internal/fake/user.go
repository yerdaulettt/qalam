package fake

import (
	"context"

	"user-service/internal/user"
)

type TestUser struct {
	user.User
	Hash string
}

type userRepo struct {
	usernames map[string]TestUser
	Users     map[int]TestUser
}

func NewUserRepo() *userRepo {
	return &userRepo{usernames: make(map[string]TestUser), Users: make(map[int]TestUser)}
}

func (f *userRepo) GetUser(ctx context.Context, username string) (user.UserVerify, error) {
	u, ok := f.usernames[username]
	if !ok {
		return user.UserVerify{}, user.ErrNotFound
	}

	return user.UserVerify{Id: u.Id, Role: u.Role, Hash: u.Hash}, nil
}

func (f *userRepo) GetUsernameStatus(ctx context.Context, username string) (bool, error) {
	u, ok := f.usernames[username]
	if !ok {
		return true, nil
	}

	if u.Id != 0 {
		return false, nil
	}

	return true, nil
}

func (f *userRepo) Register(ctx context.Context, event string, u user.RegisterReq) (user.User, error) {
	newUser := user.User{Id: len(f.usernames) + 1, Name: u.Name, Username: u.Username, Role: u.Role}
	tu := TestUser{User: newUser, Hash: u.Password}

	f.usernames[u.Username] = tu

	return newUser, nil
}

func (f *userRepo) GetMyProfile(ctx context.Context, userId int) (user.User, error) {
	u, ok := f.Users[userId]
	if !ok {
		return user.User{}, user.ErrNotFound
	}

	return u.User, nil
}

func (f *userRepo) UpdateMyProfile(ctx context.Context, u user.UserUpdate, eventType string, event user.UserEvent) error {
	uu, ok := f.Users[u.Id]
	if !ok {
		return user.ErrNotFound
	}

	if u.Name != "" {
		uu.Name = u.Name
	} else if u.Username != "" {
		uu.Username = u.Username
	} else if u.Password != "" {
		uu.Hash = u.Password
	}

	f.Users[u.Id] = uu

	return nil
}

func (f *userRepo) DeleteMyProfile(ctx context.Context, userId int, eventType string, event user.UserDeleted) error {
	_, ok := f.Users[userId]
	if !ok {
		return user.ErrNotFound
	}

	delete(f.Users, userId)

	return nil
}

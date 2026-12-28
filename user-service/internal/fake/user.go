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
	Usernames map[string]TestUser
	Users     map[int]TestUser
	Err       error
}

func NewUserRepo() *userRepo {
	return &userRepo{Usernames: make(map[string]TestUser), Users: make(map[int]TestUser)}
}

func (f *userRepo) GetUser(ctx context.Context, username string) (user.UserVerify, error) {
	if f.Err != nil {
		return user.UserVerify{}, f.Err
	}

	u, ok := f.Usernames[username]
	if !ok {
		return user.UserVerify{}, user.ErrNotFound
	}

	return user.UserVerify{Id: u.Id, Role: u.Role, Hash: u.Hash}, nil
}

func (f *userRepo) GetUsernameStatus(ctx context.Context, username string) (bool, error) {
	u, ok := f.Usernames[username]
	if !ok {
		return true, nil
	}

	if u.Id != 0 {
		return false, nil
	}

	return true, nil
}

func (f *userRepo) Register(ctx context.Context, event string, u user.RegisterReq) (user.User, error) {
	newUser := user.User{Id: len(f.Usernames) + 1, Name: u.Name, Username: u.Username, Role: u.Role}
	tu := TestUser{User: newUser, Hash: u.Password}

	f.Usernames[u.Username] = tu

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
	if f.Err != nil {
		return f.Err
	}

	uu, ok := f.Users[u.Id]
	if !ok {
		return user.ErrNotFound
	}

	if u.Name != "" {
		uu.Name = u.Name
	}

	if u.Username != "" {
		ok, _ := f.GetUsernameStatus(ctx, u.Username)
		if !ok {
			return user.ErrUsername
		}

		uu.Username = u.Username
	}

	if u.Password != "" {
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

package user_test

import (
	"errors"
	"testing"
	"time"

	"user-service/internal/auth"
	"user-service/internal/fake"
	"user-service/internal/user"

	"golang.org/x/crypto/bcrypt"
)

func TestRegister(t *testing.T) {
	repo := fake.NewUserRepo()
	service := user.NewUserService(repo, nil)

	tests := []struct {
		newUser user.RegisterReq
		err     error
	}{
		{newUser: user.RegisterReq{}, err: user.ErrEmpty},
		{newUser: user.RegisterReq{Name: "Test"}, err: user.ErrEmpty},
		{newUser: user.RegisterReq{Username: "test"}, err: user.ErrEmpty},
		{newUser: user.RegisterReq{Password: "123"}, err: user.ErrEmpty},
		{newUser: user.RegisterReq{Name: "Test", Username: "test", Password: "123"}, err: user.ErrShortPassword},
		{newUser: user.RegisterReq{Name: "Test", Username: "test", Password: "test1234", Role: "role"}, err: user.ErrRole},
		{newUser: user.RegisterReq{Name: "Test", Username: "test", Password: "test1234", Role: "user"}, err: nil},
		{newUser: user.RegisterReq{Name: "Test", Username: "test", Password: "test1234"}, err: user.ErrUsername},
		{newUser: user.RegisterReq{Name: "Test", Username: "test1", Password: "test1234"}, err: nil},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			_, err := service.Register(t.Context(), tt.newUser)
			if !errors.Is(err, tt.err) {
				t.Errorf("Error %v, correct %v", err, tt.err)
			}
		})
	}
}

func TestLogin(t *testing.T) {
	repo := fake.NewUserRepo()
	jwtAuth := auth.NewJwtAuth([]byte("123"), time.Minute*time.Duration(5), time.Minute*time.Duration(15))
	service := user.NewUserService(repo, jwtAuth)

	_, err := service.Register(t.Context(), user.RegisterReq{Username: "user1", Password: "user1234", Name: "User"})
	if err != nil {
		t.Errorf("Error %v", err)
	}

	tests := []struct {
		username string
		password string
		err      error
	}{
		{err: user.ErrEmpty},
		{username: "user", err: user.ErrEmpty},
		{password: "123", err: user.ErrEmpty},
		{username: "user", password: "123", err: user.ErrNotFound},
		{username: "user1", password: "123", err: user.ErrIncorrectPassword},
		{username: "user1", password: "user1234", err: nil},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			_, err := service.Login(t.Context(), tt.username, tt.password)
			if !errors.Is(err, tt.err) {
				t.Errorf("Error %v, correct %v", err, tt.err)
			}
		})
	}
}

func TestTokenRefresh(t *testing.T) {
	repo := fake.NewUserRepo()
	jwtAuth := auth.NewJwtAuth([]byte("123"), time.Minute*time.Duration(5), time.Minute*time.Duration(15))
	service := user.NewUserService(repo, jwtAuth)

	tokens, err := jwtAuth.NewTokens(1, "user")
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		refresh string
		err     error
	}{
		{refresh: "", err: user.ErrEmpty},
		{refresh: "123", err: auth.ErrIncorrectToken},
		{refresh: tokens.Access, err: auth.ErrIncorrectToken},
		{refresh: tokens.Refresh, err: nil},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			_, err := service.TokenRefresh(t.Context(), tt.refresh)
			if !errors.Is(err, tt.err) {
				t.Errorf("Error %v, correct %v", err, tt.err)
			}
		})
	}
}

func TestGetMyProfile(t *testing.T) {
	repo := fake.NewUserRepo()
	service := user.NewUserService(repo, nil)

	repo.Users[1] = fake.TestUser{User: user.User{Id: 1, Name: "Test", Username: "test"}}

	tests := []struct {
		id  int
		err error
	}{
		{id: 1, err: nil},
		{id: 2, err: user.ErrNotFound},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			u, err := service.GetMyProfile(t.Context(), tt.id)
			if !errors.Is(err, tt.err) {
				t.Errorf("Error %v, correct %v", err, tt.err)
			}

			if u.Id != 0 && u.Id != tt.id {
				t.Errorf("Error %v, correct %v", u.Id, tt.id)
			}
		})
	}
}

func TestUpdateMyProfile(t *testing.T) {
	repo := fake.NewUserRepo()
	service := user.NewUserService(repo, nil)

	repo.Users[1] = fake.TestUser{User: user.User{Id: 1}}

	tests := []struct {
		u   user.UserUpdate
		err error
	}{
		{u: user.UserUpdate{Id: 1}, err: user.ErrEmpty},
		{u: user.UserUpdate{Id: 1, Name: "Test"}, err: nil},
		{u: user.UserUpdate{Id: 2, Name: "Test"}, err: user.ErrNotFound},
		{u: user.UserUpdate{Id: 1, Password: "123"}, err: user.ErrShortPassword},
		{u: user.UserUpdate{Id: 1, Password: "12345678910"}, err: nil},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			err := service.UpdateMyProfile(t.Context(), tt.u)
			if !errors.Is(err, tt.err) {
				t.Errorf("Error %v, correct %v", err, tt.err)
			}

			u, ok := repo.Users[tt.u.Id]
			if ok && len(tt.u.Password) > 8 {
				err = bcrypt.CompareHashAndPassword([]byte(u.Hash), []byte(tt.u.Password))
				if err != nil {
					t.Error(err)
				}
			}
		})
	}
}

func TestDeleteMyProfile(t *testing.T) {
	repo := fake.NewUserRepo()
	service := user.NewUserService(repo, nil)

	repo.Users[1] = fake.TestUser{User: user.User{Id: 1}}

	tests := []struct {
		id  int
		err error
	}{
		{id: 1, err: nil},
		{id: 1, err: user.ErrNotFound},
		{id: 2, err: user.ErrNotFound},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			err := service.DeleteMyProfile(t.Context(), tt.id)
			if !errors.Is(err, tt.err) {
				t.Errorf("Error %v, correct %v", err, tt.err)
			}
		})
	}
}

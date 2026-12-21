package admin_test

import (
	"errors"
	"testing"

	"user-service/internal/admin"
	"user-service/internal/fake"
	"user-service/internal/user"
)

func TestGetUsers(t *testing.T) {
	repo := fake.NewFakeAdmin()
	service := admin.NewAdminService(repo)

	var users []user.User
	for i := range 30 {
		users = append(users, user.User{Id: i + 1})
	}

	tests := []struct {
		cursor       int
		limit        int
		nextCursor   int
		correctLimit int
		users        []user.User
	}{
		{limit: 0, correctLimit: 5, nextCursor: 6, users: users},
		{limit: 4, correctLimit: 5, nextCursor: 6, users: users},
		{cursor: 6, limit: 0, correctLimit: 5, nextCursor: 11, users: users},
		{cursor: 27, limit: 10, correctLimit: 4, nextCursor: 0, users: users},
		{limit: 100, correctLimit: 20, nextCursor: 21, users: users},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			repo.Users = tt.users

			u, err := service.GetUsers(t.Context(), tt.cursor, tt.limit)
			if err != nil {
				t.Fatal(err)
			}

			if len(u.Users) != tt.correctLimit {
				t.Errorf("Error %v, correct %v", len(u.Users), tt.correctLimit)
			}

			if u.NextCursor != tt.nextCursor {
				t.Errorf("Error %v, correct %v", u.NextCursor, tt.nextCursor)
			}
		})
	}
}

func TestDeleteUser(t *testing.T) {
	repo := fake.NewFakeAdmin()
	service := admin.NewAdminService(repo)

	repo.Users = []user.User{{Id: 1}, {Id: 2}}

	tests := []struct {
		id  int
		err error
	}{
		{id: 1, err: nil},
		{id: 1, err: user.ErrNotFound},
		{id: 3, err: user.ErrNotFound},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			err := service.DeleteUser(t.Context(), tt.id)
			if !errors.Is(err, tt.err) {
				t.Errorf("Error %v, correct %v", err, tt.err)
			}
		})
	}
}

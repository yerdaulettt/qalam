package handler

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"user-service/internal/auth"
	"user-service/internal/fake"
	"user-service/internal/user"

	"golang.org/x/crypto/bcrypt"
)

func TestLogin(t *testing.T) {
	repo := fake.NewUserRepo()
	service := user.NewUserService(repo, auth.NewJwtAuth([]byte("123"), 5*time.Minute, 7*time.Hour))
	userH := newUserHandler(service)

	hash, err := bcrypt.GenerateFromPassword([]byte("test1234"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatal(err)
	}
	repo.Usernames["test"] = fake.TestUser{User: user.User{Username: "test"}, Hash: string(hash)}

	tests := []struct {
		body    string
		repoErr error
		code    int
	}{
		{body: "", code: http.StatusBadRequest},
		{body: `{"username": "", "password": ""}`, code: http.StatusBadRequest},
		{body: `{"username": "a", "password": "123"}`, code: http.StatusNotFound},
		{body: `{"username": "test", "password": "test1233"}`, code: http.StatusBadRequest},
		{body: `{"username": "test", "password": "test1234"}`, code: http.StatusOK},
		{body: `{"username": "test", "password": "test1234"}`, repoErr: sql.ErrConnDone, code: http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			repo.Err = tt.repoErr
			r := httptest.NewRequest("POST", "/", strings.NewReader(tt.body))
			rr := httptest.NewRecorder()

			userH.Login(rr, r)

			if rr.Code != tt.code {
				t.Errorf("Error %v, correct %v", rr.Code, tt.code)
			}
		})
	}
}

package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"user-service/internal/admin"
	"user-service/internal/fake"
	"user-service/internal/user"
)

func TestDeleteUser(t *testing.T) {
	repo := fake.NewFakeAdmin()
	adminH := newAdminHandler(admin.NewAdminService(repo))

	repo.Users = []user.User{{Id: 1}}

	tests := []struct {
		id   string
		code int
	}{
		{id: "a", code: http.StatusBadRequest},
		{id: "2", code: http.StatusNotFound},
		{id: "1", code: http.StatusOK},
		{id: "1", code: http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			r := httptest.NewRequest("DELETE", "/", nil)
			r.SetPathValue("id", tt.id)

			rr := httptest.NewRecorder()
			adminH.DeleteUser(rr, r)

			if rr.Code != tt.code {
				t.Errorf("Error %v, correct %v", rr.Code, tt.code)
			}
		})
	}
}

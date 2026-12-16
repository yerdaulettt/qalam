package httphandler

import (
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"book-service/internal/book"
	"book-service/internal/fake"
)

const cTypeJson = "application/json"

func TestGetBook(t *testing.T) {
	repo := fake.NewBookRepo()
	repo.Books[1] = book.Book{Id: 1, Name: "A"}

	handler := GetRoutes(book.NewBookService(repo), nil, []byte(`test`))

	tests := []struct {
		id      string
		repoErr error
		code    int
	}{
		{id: "10", code: http.StatusNotFound},
		{id: "10", repoErr: sql.ErrConnDone, code: http.StatusInternalServerError},
		{id: "1", code: http.StatusOK},
		{id: "a", code: http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			repo.Err = tt.repoErr

			r := httptest.NewRequest("GET", fmt.Sprintf("/api/books/%s", tt.id), nil)
			rr := httptest.NewRecorder()

			handler.ServeHTTP(rr, r)

			if rr.Code != tt.code {
				t.Errorf("Error %v, correct %v", rr.Code, tt.code)
			}

			cType := rr.Header().Get("Content-Type")
			if cType != cTypeJson {
				t.Errorf("Error %v, correct %v", cType, cTypeJson)
			}
		})
	}
}

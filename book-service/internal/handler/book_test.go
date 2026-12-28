package handler

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"

	"book-service/internal/book"
	"book-service/internal/fake"
)

const cTypeJson = "application/json"

func TestGetBook(t *testing.T) {
	repo := fake.NewBookRepo()
	bookH := newBookHandler(book.NewBookService(repo))

	repo.Books = []book.Book{{Id: 1, Name: "A"}}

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

			r := httptest.NewRequest("GET", "/", nil)
			r.SetPathValue("id", tt.id)

			rr := httptest.NewRecorder()
			bookH.GetBook(rr, r)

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

func TestGetGenres(t *testing.T) {
	repo := fake.NewBookRepo()
	bookH := newBookHandler(book.NewBookService(repo))

	repo.Genres = []book.Genre{{Id: 1}, {Id: 2}}

	tests := []struct {
		repoErr error
		code    int
	}{
		{code: http.StatusOK},
		{repoErr: sql.ErrConnDone, code: http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			repo.Err = tt.repoErr

			r := httptest.NewRequest("GET", "/", nil)
			rr := httptest.NewRecorder()

			bookH.GetGenres(rr, r)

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

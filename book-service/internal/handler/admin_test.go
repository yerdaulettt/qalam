package handler

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"book-service/internal/admin"
	"book-service/internal/book"
	"book-service/internal/fake"
)

func TestAddGenre(t *testing.T) {
	repo := fake.NewAdminRepo()
	handler := newAdminHandler(admin.NewAdminService(repo))

	tests := []struct {
		genre   string
		repoErr error
		code    int
	}{
		{genre: "", code: http.StatusBadRequest},
		{genre: "{}", code: http.StatusBadRequest},
		{genre: `{"name": ""}`, code: http.StatusBadRequest},
		{genre: `{"name": "a"}`, code: http.StatusCreated},
		{genre: `{"name": "a"}`, repoErr: sql.ErrConnDone, code: http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			repo.Err = tt.repoErr

			r := httptest.NewRequest("POST", "/", strings.NewReader(tt.genre))

			rr := httptest.NewRecorder()
			handler.AddGenre(rr, r)

			if rr.Code != tt.code {
				t.Errorf("Error %v, correct %v", rr.Code, tt.code)
			}
		})
	}
}

func TestUpdateGenre(t *testing.T) {
	repo := fake.NewAdminRepo()
	handler := newAdminHandler(admin.NewAdminService(repo))

	repo.Genres[1] = book.Genre{}

	tests := []struct {
		id      string
		genre   string
		repoErr error
		code    int
	}{
		{id: "1", genre: "", code: http.StatusBadRequest},
		{id: "1", genre: "{}", code: http.StatusBadRequest},
		{id: "1", genre: `{"name": ""}`, code: http.StatusBadRequest},
		{id: "a", genre: `{"name": "a"}`, code: http.StatusBadRequest},
		{id: "1", genre: `{"name": "a"}`, code: http.StatusOK},
		{id: "2", genre: `{"name": "a"}`, code: http.StatusNotFound},
		{id: "1", genre: `{"name": "a"}`, repoErr: sql.ErrConnDone, code: http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			repo.Err = tt.repoErr

			r := httptest.NewRequest("PATCH", "/", strings.NewReader(tt.genre))
			r.SetPathValue("id", tt.id)

			rr := httptest.NewRecorder()
			handler.UpdateGenre(rr, r)

			if rr.Code != tt.code {
				t.Errorf("Error %v, correct %v", rr.Code, tt.code)
			}
		})
	}
}

func TestDeleteGenre(t *testing.T) {
	repo := fake.NewAdminRepo()
	handler := newAdminHandler(admin.NewAdminService(repo))

	repo.Genres[1] = book.Genre{Id: 1}

	tests := []struct {
		id      string
		repoErr error
		code    int
	}{
		{id: "3", code: http.StatusNotFound},
		{id: "3", repoErr: sql.ErrConnDone, code: http.StatusInternalServerError},
		{id: "1", code: http.StatusOK},
		{id: "1", code: http.StatusNotFound},
		{id: "a", code: http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			repo.Err = tt.repoErr

			r := httptest.NewRequest("DELETE", "/", nil)
			r.SetPathValue("id", tt.id)

			rr := httptest.NewRecorder()
			handler.DeleteGenre(rr, r)

			if rr.Code != tt.code {
				t.Errorf("Error %v, correct %v", rr.Code, tt.code)
			}
		})
	}
}

func TestAddBook(t *testing.T) {
	repo := fake.NewAdminRepo()
	handler := newAdminHandler(admin.NewAdminService(repo))

	repo.Authors[1] = book.Author{}
	repo.Genres[1] = book.Genre{}
	repo.Genres[2] = book.Genre{}

	tests := []struct {
		body    string
		repoErr error
		code    int
	}{
		{body: "", code: http.StatusBadRequest},
		{body: "{}", code: http.StatusBadRequest},
		{body: `{"name": ""}`, code: http.StatusBadRequest},
		{body: `{"name": "a", "description": "a", "author_id": 1, "genres": [1, 2]}`, code: http.StatusCreated},
		{body: `{"name": "a", "description": "a", "author_id": 1, "genres": [1]}`, code: http.StatusCreated},
		{body: `{"name": "a", "description": "a", "author_id": 2, "genres": [1, 2]}`, code: http.StatusNotFound},
		{body: `{"name": "a", "description": "a", "author_id": 1, "genres": [1, 2, 3]}`, code: http.StatusNotFound},
		{body: `{"name": "a", "description": "a", "author_id": 1, "genres": [1]}`, repoErr: sql.ErrConnDone, code: http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			repo.Err = tt.repoErr
			r := httptest.NewRequest("POST", "/", strings.NewReader(tt.body))

			rr := httptest.NewRecorder()
			handler.AddBook(rr, r)

			if rr.Code != tt.code {
				t.Errorf("Error %v, correct %v", rr.Code, tt.code)
			}
		})
	}
}

func TestUpdateBook(t *testing.T) {
	repo := fake.NewAdminRepo()
	handler := newAdminHandler(admin.NewAdminService(repo))

	repo.Books[1] = book.BookDetails{}

	tests := []struct {
		id      string
		body    string
		repoErr error
		code    int
	}{
		{id: "1", body: "", code: http.StatusBadRequest},
		{id: "1", body: "{}", code: http.StatusBadRequest},
		{id: "1", body: `{"name": ""}`, code: http.StatusBadRequest},
		{id: "a", body: `{"name": "a"}`, code: http.StatusBadRequest},
		{id: "1", body: `{"name": "a"}`, code: http.StatusOK},
		{id: "1", body: `{"name": "a", "description": "a"}`, code: http.StatusOK},
		{id: "1", body: `{"name": "a", "description": "a", "author_id": 1}`, code: http.StatusOK},
		{id: "2", body: `{"name": "a"}`, code: http.StatusNotFound},
		{id: "1", body: `{"name": "a"}`, repoErr: sql.ErrConnDone, code: http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			repo.Err = tt.repoErr

			r := httptest.NewRequest("PATCH", "/", strings.NewReader(tt.body))
			r.SetPathValue("id", tt.id)

			rr := httptest.NewRecorder()
			handler.UpdateBook(rr, r)

			if rr.Code != tt.code {
				t.Errorf("Error %v, correct %v", rr.Code, tt.code)
			}
		})
	}
}

func TestDeleteBook(t *testing.T) {
	repo := fake.NewAdminRepo()
	handler := newAdminHandler(admin.NewAdminService(repo))

	repo.Books[1] = book.BookDetails{}

	tests := []struct {
		id      string
		repoErr error
		code    int
	}{
		{id: "3", code: http.StatusNotFound},
		{id: "3", repoErr: sql.ErrConnDone, code: http.StatusInternalServerError},
		{id: "1", code: http.StatusOK},
		{id: "1", code: http.StatusNotFound},
		{id: "a", code: http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			repo.Err = tt.repoErr

			r := httptest.NewRequest("DELETE", "/", nil)
			r.SetPathValue("id", tt.id)

			rr := httptest.NewRecorder()
			handler.DeleteBook(rr, r)

			if rr.Code != tt.code {
				t.Errorf("Error %v, correct %v", rr.Code, tt.code)
			}
		})
	}
}

func TestAddAuthor(t *testing.T) {
	repo := fake.NewAdminRepo()
	handler := newAdminHandler(admin.NewAdminService(repo))

	tests := []struct {
		body    string
		repoErr error
		code    int
	}{
		{body: "", code: http.StatusBadRequest},
		{body: "{}", code: http.StatusBadRequest},
		{body: `{"name": ""}`, code: http.StatusBadRequest},
		{body: `{"name": "a", "surname": "a", "about": "a"}`, code: http.StatusCreated},
		{body: `{"name": "a", "surname": "a", "about": "a"}`, repoErr: sql.ErrConnDone, code: http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			repo.Err = tt.repoErr
			r := httptest.NewRequest("POST", "/", strings.NewReader(tt.body))

			rr := httptest.NewRecorder()
			handler.AddAuthor(rr, r)

			if rr.Code != tt.code {
				t.Errorf("Error %v, correct %v", rr.Code, tt.code)
			}
		})
	}
}

func TestUpdateAuthor(t *testing.T) {
	repo := fake.NewAdminRepo()
	handler := newAdminHandler(admin.NewAdminService(repo))

	repo.Authors[1] = book.Author{}

	tests := []struct {
		id      string
		body    string
		repoErr error
		code    int
	}{
		{id: "1", body: "", code: http.StatusBadRequest},
		{id: "1", body: "{}", code: http.StatusBadRequest},
		{id: "1", body: `{"name": ""}`, code: http.StatusBadRequest},
		{id: "a", body: `{"name": "a"}`, code: http.StatusBadRequest},
		{id: "1", body: `{"name": "a"}`, code: http.StatusOK},
		{id: "1", body: `{"name": "a", "surname": "a"}`, code: http.StatusOK},
		{id: "1", body: `{"name": "a", "surname": "a", "about": "a"}`, code: http.StatusOK},
		{id: "2", body: `{"name": "a"}`, code: http.StatusNotFound},
		{id: "1", body: `{"name": "a"}`, repoErr: sql.ErrConnDone, code: http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			repo.Err = tt.repoErr

			r := httptest.NewRequest("PATCH", "/", strings.NewReader(tt.body))
			r.SetPathValue("id", tt.id)

			rr := httptest.NewRecorder()
			handler.UpdateAuthor(rr, r)

			if rr.Code != tt.code {
				t.Errorf("Error %v, correct %v", rr.Code, tt.code)
			}
		})
	}
}

func TestDeleteAuthor(t *testing.T) {
	repo := fake.NewAdminRepo()
	handler := newAdminHandler(admin.NewAdminService(repo))

	repo.Authors[1] = book.Author{}

	tests := []struct {
		id      string
		repoErr error
		code    int
	}{
		{id: "3", code: http.StatusNotFound},
		{id: "3", repoErr: sql.ErrConnDone, code: http.StatusInternalServerError},
		{id: "1", code: http.StatusOK},
		{id: "1", code: http.StatusNotFound},
		{id: "a", code: http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			repo.Err = tt.repoErr

			r := httptest.NewRequest("DELETE", "/", nil)
			r.SetPathValue("id", tt.id)

			rr := httptest.NewRecorder()
			handler.DeleteAuthor(rr, r)

			if rr.Code != tt.code {
				t.Errorf("Error %v, correct %v", rr.Code, tt.code)
			}
		})
	}
}

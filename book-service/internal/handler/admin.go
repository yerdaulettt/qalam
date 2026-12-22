package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"book-service/internal/admin"
)

type adminHandler struct {
	service *admin.AdminService
}

func newAdminHandler(s *admin.AdminService) *adminHandler {
	return &adminHandler{service: s}
}

func (h *adminHandler) AddGenre(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var g struct {
		Name string `json:"name"`
	}

	err := json.NewDecoder(r.Body).Decode(&g)
	if err != nil {
		httpError(w, err)
		return
	}

	err = h.service.AddGenre(r.Context(), g.Name)
	if err != nil {
		httpError(w, err)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func (h *adminHandler) UpdateGenre(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	genreId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		httpError(w, err)
		return
	}

	var g struct {
		Name string `json:"name"`
	}

	err = json.NewDecoder(r.Body).Decode(&g)
	if err != nil {
		httpError(w, err)
		return
	}

	err = h.service.UpdateGenre(r.Context(), genreId, g.Name)
	if err != nil {
		httpError(w, err)
		return
	}
}

func (h *adminHandler) DeleteGenre(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	genreId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		httpError(w, err)
		return
	}

	err = h.service.DeleteGenre(r.Context(), genreId)
	if err != nil {
		httpError(w, err)
		return
	}
}

func (h *adminHandler) AddBook(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var newBook admin.NewBook
	err := json.NewDecoder(r.Body).Decode(&newBook)
	if err != nil {
		httpError(w, err)
		return
	}

	err = h.service.AddBook(r.Context(), newBook)
	if err != nil {
		httpError(w, err)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func (h *adminHandler) UpdateBook(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	bookId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		httpError(w, err)
		return
	}

	var newBook admin.BookUpdate

	err = json.NewDecoder(r.Body).Decode(&newBook)
	if err != nil {
		httpError(w, err)
		return
	}

	newBook.Id = bookId

	err = h.service.UpdateBook(r.Context(), newBook)
	if err != nil {
		httpError(w, err)
		return
	}
}

func (h *adminHandler) DeleteBook(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	bookId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		httpError(w, err)
		return
	}

	err = h.service.DeleteBook(r.Context(), bookId)
	if err != nil {
		httpError(w, err)
		return
	}
}

func (h *adminHandler) AddAuthor(w http.ResponseWriter, r *http.Request) {
	var author struct {
		Name    string `json:"name"`
		Surname string `json:"surname"`
		About   string `json:"about"`
	}

	err := json.NewDecoder(r.Body).Decode(&author)
	if err != nil {
		httpError(w, err)
		return
	}

	err = h.service.AddAuthor(r.Context(), author.Name, author.Surname, author.About)
	if err != nil {
		httpError(w, err)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func (h *adminHandler) UpdateAuthor(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		httpError(w, errNumber)
		return
	}

	var author struct {
		Name    string `json:"name"`
		Surname string `json:"surname"`
		About   string `json:"about"`
	}

	err = json.NewDecoder(r.Body).Decode(&author)
	if err != nil {
		httpError(w, err)
		return
	}

	err = h.service.UpdateAuthor(r.Context(), id, author.Name, author.Surname, author.About)
	if err != nil {
		httpError(w, err)
		return
	}
}

func (h *adminHandler) DeleteAuthor(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		httpError(w, errNumber)
		return
	}

	err = h.service.DeleteAuthor(r.Context(), id)
	if err != nil {
		httpError(w, err)
		return
	}
}

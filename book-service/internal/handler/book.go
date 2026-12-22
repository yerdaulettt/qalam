package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"book-service/internal/book"
)

type bookHandler struct {
	service *book.BookService
}

func newBookHandler(s *book.BookService) *bookHandler {
	return &bookHandler{service: s}
}

func (h *bookHandler) GetBooks(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	cursor, err := strconv.Atoi(query.Get("cursor"))
	if err != nil && query.Has("cursor") {
		httpError(w, errNumber)
		return
	}

	limit, err := strconv.Atoi(query.Get("limit"))
	if err != nil && query.Has("limit") {
		httpError(w, errNumber)
		return
	}

	var f book.BookFilter
	authorId, err := strconv.Atoi(query.Get("author_id"))
	if err != nil && query.Has("author_id") {
		httpError(w, errNumber)
		return
	}
	f.AuthorId = authorId

	books, err := h.service.GetBooks(r.Context(), f, cursor, limit)
	if err != nil {
		httpError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(&books)
	if err != nil {
		httpError(w, err)
		return
	}
}

func (h *bookHandler) GetBook(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	bookId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		httpError(w, errNumber)
		return
	}

	b, err := h.service.GetBook(r.Context(), bookId)
	if err != nil {
		httpError(w, err)
		return
	}

	err = json.NewEncoder(w).Encode(b)
	if err != nil {
		httpError(w, err)
		return
	}
}

func (h *bookHandler) GetGenres(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	g, err := h.service.GetGenres(r.Context())
	if err != nil {
		httpError(w, err)
		return
	}

	err = json.NewEncoder(w).Encode(&g)
	if err != nil {
		httpError(w, err)
		return
	}
}

func (h *bookHandler) AddRating(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	bookId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		httpError(w, errNumber)
		return
	}

	rating, err := strconv.Atoi(r.URL.Query().Get("rating"))
	if err != nil {
		httpError(w, errQuery)
		return
	}

	userId, ok := r.Context().Value("userId").(int)
	if !ok {
		httpError(w, errUserId)
		return
	}

	err = h.service.AddRating(r.Context(), bookId, userId, rating)
	if err != nil {
		httpError(w, err)
		return
	}
}

func (h *bookHandler) DeleteRating(w http.ResponseWriter, r *http.Request) {
	bookId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		httpError(w, errNumber)
		return
	}

	userId, ok := r.Context().Value("userId").(int)
	if !ok {
		httpError(w, errUserId)
		return
	}

	err = h.service.DeleteRating(r.Context(), bookId, userId)
	if err != nil {
		httpError(w, err)
	}
}

package handler

import (
	"errors"
	"log"
	"net/http"

	"book-service/internal/book"
)

var (
	errInternal = errors.New("Internal server error")
	errNumber   = errors.New("Incorrect number")
	errQuery    = errors.New("Incorrect query param")
	errUserId   = errors.New("Incorrect user id")
	errNoToken  = errors.New("No token")
	errRole     = errors.New("Incorrect role")
	errToken    = errors.New("Incorrect token")
	errExpired  = errors.New("Token expired")
)

func httpError(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "application/json")

	log.Println(err)

	switch {
	case errors.Is(err, book.ErrNotFound):
		w.WriteHeader(http.StatusNotFound)
	case errors.Is(err, errNumber):
		w.WriteHeader(http.StatusBadRequest)
	default:
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"` + errInternal.Error() + `"}`))
		return
	}

	w.Write([]byte(`{"error":"` + err.Error() + `"}`))
}

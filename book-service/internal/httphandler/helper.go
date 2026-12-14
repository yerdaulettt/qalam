package httphandler

import (
	"errors"
	"log"
	"net/http"
	"net/url"
	"strings"

	"book-service/internal/book"
)

var (
	ErrInternal = errors.New("Internal server error")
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
	default:
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"` + ErrInternal.Error() + `"}`))
		return
	}

	w.Write([]byte(`{"error":"` + err.Error() + `"}`))
}

func getFilters(values url.Values) []book.Filter {
	var f []book.Filter

	for k, v := range values {
		switch {
		case k == "cursor" || k == "limit":
			continue
		case strings.HasSuffix(k, "_gte"):
			f = append(f, book.Filter{Column: strings.TrimSuffix(k, "_gte"), Operation: ">=", Value: v[0]})
		case strings.HasSuffix(k, "_lte"):
			f = append(f, book.Filter{Column: strings.TrimSuffix(k, "_lte"), Operation: "<=", Value: v[0]})
		case strings.HasSuffix(k, "_like"):
			f = append(f, book.Filter{Column: strings.TrimSuffix(k, "_like"), Operation: "like", Value: v[0]})
		default:
			f = append(f, book.Filter{Column: k, Operation: "=", Value: v[0]})
		}
	}

	return f
}

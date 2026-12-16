package httphandler

import (
	"net/http"

	"book-service/internal/admin"
	"book-service/internal/book"

	"github.com/go-chi/chi/v5"
)

func GetRoutes(b *book.BookService, a *admin.AdminService, jwtSecret []byte) http.Handler {
	bookR := chi.NewRouter()
	bookH := newBookHandler(b)

	bookR.Group(func(r chi.Router) {
		r.HandleFunc("GET /books", bookH.GetBooks)
		r.HandleFunc("GET /books/{id}", bookH.GetBook)
		r.HandleFunc("GET /genres", bookH.GetGenres)
	})

	bookR.Group(func(r chi.Router) {
		r.Use(jwtMiddleware(newJwtAuth(jwtSecret)))
		r.HandleFunc("PUT /books/{id}/ratings", bookH.AddRating)
		r.HandleFunc("DELETE /books/{id}/ratings", bookH.DeleteRating)
	})

	adminR := chi.NewRouter()
	adminH := newAdminHandler(a)
	adminR.Use(jwtMiddleware(newJwtAuth(jwtSecret)))
	adminR.Use(roleMiddleware("admin"))

	adminR.HandleFunc("POST /genres", adminH.AddGenre)
	adminR.HandleFunc("PATCH /genres/{id}", adminH.UpdateGenre)
	adminR.HandleFunc("DELETE /genres/{id}", adminH.DeleteGenre)
	adminR.HandleFunc("POST /books", adminH.AddBook)
	adminR.HandleFunc("PATCH /books/{id}", adminH.UpdateBook)
	adminR.HandleFunc("DELETE /books/{id}", adminH.DeleteBook)
	adminR.HandleFunc("POST /authors", adminH.AddAuthor)
	adminR.HandleFunc("PATCH /authors/{id}", adminH.UpdateAuthor)
	adminR.HandleFunc("DELETE /authors/{id}", adminH.DeleteAuthor)

	r := chi.NewRouter()
	r.Mount("/api", bookR)
	r.Mount("/admin", adminR)

	return r
}

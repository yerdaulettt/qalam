package httphandler

import (
	"net/http"

	"review-service/internal/admin"
	"review-service/internal/review"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func GetRoutes(s *review.ReviewService, a *admin.AdminService, jwtSecret []byte) http.Handler {
	reviewR := chi.NewRouter()
	reviewH := newReviewHandler(s)

	reviewR.Group(func(r chi.Router) {
		r.HandleFunc("GET /books/{id}/reviews", reviewH.GetReviews)
		r.HandleFunc("GET /users/{username}/reviews", reviewH.GetUserReviews)
		r.HandleFunc("POST /reviews/{id}/reports", reviewH.ReportReview)
	})

	reviewR.Group(func(r chi.Router) {
		r.Use(jwtMiddleware(newJwtAuth(jwtSecret)))
		r.HandleFunc("GET /my/reviews", reviewH.GetMyReviews)
		r.HandleFunc("POST /books/{id}/reviews", reviewH.AddReview)
		r.HandleFunc("PUT /reviews/{id}/likes", reviewH.ReviewLike)
		r.HandleFunc("PATCH /reviews/{id}", reviewH.UpdateReview)
		r.HandleFunc("DELETE /reviews/{id}", reviewH.DeleteReview)
	})

	adminR := chi.NewRouter()
	adminR.Use(jwtMiddleware(newJwtAuth(jwtSecret)))
	adminR.Use(roleMiddleware("admin"))
	adminH := newAdminHandler(a)

	adminR.HandleFunc("GET /reviews", adminH.GetAllReviews)
	adminR.HandleFunc("DELETE /reviews/{id}", adminH.DeleteReview)
	adminR.HandleFunc("GET /reports", adminH.GetReports)
	adminR.HandleFunc("DELETE /reviews/{id}/reports", adminH.DeleteFakeReports)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Mount("/api", reviewR)
	r.Mount("/admin", adminR)

	return r
}

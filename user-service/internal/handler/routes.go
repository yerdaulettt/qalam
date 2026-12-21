package handler

import (
	"net/http"

	"user-service/internal/admin"
	"user-service/internal/auth"
	"user-service/internal/user"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func GetRoutes(s *user.UserService, a *admin.AdminService, j *auth.JwtAuth) http.Handler {
	userR := chi.NewRouter()
	userH := newUserHandler(s)

	userR.Group(func(r chi.Router) {
		r.HandleFunc("POST /auth/register", userH.UserRegister)
		r.HandleFunc("POST /auth/login", userH.Login)
		r.HandleFunc("POST /auth/refresh", userH.TokenRefresh)
	})

	userR.Group(func(r chi.Router) {
		r.Use(jwtMiddleware(j))
		r.HandleFunc("GET /my/profile", userH.GetMyProfile)
		r.HandleFunc("PATCH /my/profile", userH.UpdateMyProfile)
		r.HandleFunc("DELETE /my/profile", userH.DeleteMyProfile)
	})

	adminR := chi.NewRouter()
	adminR.Use(jwtMiddleware(j))
	adminR.Use(roleMiddleware("admin"))
	adminH := newAdminHandler(a)

	adminR.HandleFunc("GET /users", adminH.GetUsers)
	adminR.HandleFunc("DELETE /users/{id}", adminH.DeleteUser)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Mount("/api", userR)
	r.Mount("/admin", adminR)

	return r
}

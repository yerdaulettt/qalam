package handler

import (
	"encoding/json"
	"net/http"

	"user-service/internal/user"
)

type userHandler struct {
	service *user.UserService
}

func newUserHandler(s *user.UserService) *userHandler {
	return &userHandler{service: s}
}

func (h *userHandler) UserRegister(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var userReg user.RegisterReq

	err := json.NewDecoder(r.Body).Decode(&userReg)
	if err != nil {
		httpError(w, err)
		return
	}

	u, err := h.service.Register(r.Context(), userReg)
	if err != nil {
		httpError(w, err)
		return
	}

	w.WriteHeader(http.StatusCreated)
	err = json.NewEncoder(w).Encode(&u)
	if err != nil {
		httpError(w, err)
		return
	}
}

func (h *userHandler) Login(w http.ResponseWriter, r *http.Request) {
	var login struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	err := json.NewDecoder(r.Body).Decode(&login)
	if err != nil {
		httpError(w, errJson)
		return
	}

	tokens, err := h.service.Login(r.Context(), login.Username, login.Password)
	if err != nil {
		httpError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(&tokens)
	if err != nil {
		httpError(w, err)
		return
	}
}

func (h *userHandler) GetMyProfile(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userId, ok := r.Context().Value("userId").(int)
	if !ok {
		httpError(w, errUserId)
		return
	}

	u, err := h.service.GetMyProfile(r.Context(), userId)
	if err != nil {
		httpError(w, err)
		return
	}

	err = json.NewEncoder(w).Encode(&u)
	if err != nil {
		httpError(w, err)
		return
	}
}

func (h *userHandler) UpdateMyProfile(w http.ResponseWriter, r *http.Request) {
	userId, ok := r.Context().Value("userId").(int)
	if !ok {
		httpError(w, errUserId)
		return
	}

	var u user.UserUpdate
	err := json.NewDecoder(r.Body).Decode(&u)
	if err != nil {
		httpError(w, errJson)
		return
	}

	u.Id = userId

	err = h.service.UpdateMyProfile(r.Context(), u)
	if err != nil {
		httpError(w, err)
	}
}

func (h *userHandler) DeleteMyProfile(w http.ResponseWriter, r *http.Request) {
	userId, ok := r.Context().Value("userId").(int)
	if !ok {
		httpError(w, errUserId)
		return
	}

	err := h.service.DeleteMyProfile(r.Context(), userId)
	if err != nil {
		httpError(w, err)
	}
}

func (h *userHandler) TokenRefresh(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var refresh struct {
		Refresh string `json:"refresh"`
	}

	err := json.NewDecoder(r.Body).Decode(&refresh)
	if err != nil {
		httpError(w, err)
		return
	}

	access, err := h.service.TokenRefresh(r.Context(), refresh.Refresh)
	if err != nil {
		httpError(w, err)
		return
	}

	w.Write([]byte(`{"access":"` + access + `"}`))
}

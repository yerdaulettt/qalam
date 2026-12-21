package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"user-service/internal/admin"
)

type adminHandler struct {
	service *admin.AdminService
}

func newAdminHandler(s *admin.AdminService) *adminHandler {
	return &adminHandler{service: s}
}

func (h *adminHandler) GetUsers(w http.ResponseWriter, r *http.Request) {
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

	users, err := h.service.GetUsers(r.Context(), cursor, limit)
	if err != nil {
		httpError(w, err)
		return
	}

	err = json.NewEncoder(w).Encode(&users)
	if err != nil {
		httpError(w, err)
		return
	}
}

func (h *adminHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		httpError(w, errNumber)
		return
	}

	err = h.service.DeleteUser(r.Context(), id)
	if err != nil {
		httpError(w, err)
	}
}

package users

import (
	"net/http"

	"github.com/alcb1310/bca-refactor/internal/utils"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.Handle("GET /api/v2/users", utils.ErrorHandler(h.list))
	mux.Handle("PUT /api/v2/users", utils.ErrorHandler(h.change))
	mux.Handle("POST /api/v2/users", utils.ErrorHandler(h.create))
	mux.Handle("GET /api/v2/users/me", utils.ErrorHandler(h.me))
	mux.Handle("GET /api/v2/users/{id}", utils.ErrorHandler(h.byID))
	mux.Handle("PUT /api/v2/users/{id}", utils.ErrorHandler(h.update))
	mux.Handle("DELETE /api/v2/users/{id}", utils.ErrorHandler(h.delete))
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) error {
	users, err := h.svc.list(r.Context())
	if err != nil {
		return utils.WriteJSON(w, http.StatusInternalServerError, err)
	}

	return utils.WriteJSON(w, http.StatusOK, users)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) error {
	return utils.WriteJSON(w, http.StatusNotImplemented, nil)
}

func (h *Handler) me(w http.ResponseWriter, r *http.Request) error {
	return utils.WriteJSON(w, http.StatusNotImplemented, nil)
}

func (h *Handler) byID(w http.ResponseWriter, r *http.Request) error {
	return utils.WriteJSON(w, http.StatusNotImplemented, nil)
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) error {
	return utils.WriteJSON(w, http.StatusNotImplemented, nil)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) error {
	return utils.WriteJSON(w, http.StatusNotImplemented, nil)
}

func (h *Handler) change(w http.ResponseWriter, r *http.Request) error {
	return utils.WriteJSON(w, http.StatusNotImplemented, nil)
}

package users

import (
	"net/http"

	"github.com/alcb1310/bca-refactor/internal/utils"
	"github.com/google/uuid"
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
		return utils.APIError{
			Code: http.StatusInternalServerError,
			Msg:  err.Error(),
		}
	}

	return utils.WriteJSON(w, http.StatusOK, users)
}

func (h *Handler) byID(w http.ResponseWriter, r *http.Request) error {
	id := r.PathValue("id")
	parsedID, err := uuid.Parse(id)
	if err != nil {
		return utils.APIError{
			Code: http.StatusBadRequest,
			Msg:  "ID de usuario invalido",
		}
	}

	user, err := h.svc.byID(r.Context(), parsedID)
	if err != nil {
		info := map[string]any{
			"error": err.Error(),
		}

		return utils.APIError{
			Code: http.StatusNotFound,
			Msg:  "Usuario no encontrado",
			Info: info,
		}
	}

	return utils.WriteJSON(w, http.StatusOK, user)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) error {
	return utils.WriteJSON(w, http.StatusNotImplemented, nil)
}

func (h *Handler) me(w http.ResponseWriter, r *http.Request) error {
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

package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/vinylhousegarage/idpproxy/internal/oauth/idpproxy/client"
)

type RegistrationService interface {
	Register(ctx context.Context, redirectURI string) (*client.Client, error)
}

type Handler struct {
	service RegistrationService
}

func NewHandler(service RegistrationService) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if h == nil || h.service == nil {
		http.Error(w, "service unavailable", http.StatusInternalServerError)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}

	registered, err := h.service.Register(
		r.Context(),
		r.PostForm.Get("redirect_uri"),
	)
	if err != nil {
		if errors.Is(err, client.ErrInvalidRedirectURI) {
			http.Error(w, "invalid redirect URI", http.StatusBadRequest)
			return
		}

		http.Error(w, "failed to register client", http.StatusInternalServerError)
		return
	}

	if registered == nil {
		http.Error(w, "failed to register client", http.StatusInternalServerError)
		return
	}

	response := struct {
		ClientID    string `json:"client_id"`
		RedirectURI string `json:"redirect_uri"`
	}{
		ClientID:    registered.ID,
		RedirectURI: registered.RedirectURI,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(response); err != nil {
		return
	}
}

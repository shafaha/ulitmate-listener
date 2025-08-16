package auth

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/ultimate-listener/authd/service"
	"github.com/ultimate-listener/authd/service/auth"
)

type Handler struct {
	authService service.AuthService
}

func NewHandler(authService service.AuthService) *Handler {
	return &Handler{
		authService: authService,
	}
}

// RegisterRoutes registers all the authentication routes
func (h *Handler) RegisterRoutes(mux *mux.Router) {
	mux.HandleFunc("/login", h.handleLogin)
	mux.HandleFunc("/token/client", h.handleClientCredentials)
	mux.HandleFunc("/refresh", h.handleRefreshToken)
	mux.HandleFunc("/logout", h.handleLogout)
	mux.HandleFunc("/.well-known/jwks.json", h.handleJWKS)
}

type errorResponse struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	err := json.NewEncoder(w).Encode(v)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *Handler) handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost && r.Method != http.MethodOptions {
		writeJSON(w, http.StatusMethodNotAllowed, errorResponse{"Method not allowed"})
		return
	}

	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{"Invalid request"})
		return
	}

	tokenPair, err := h.authService.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		switch err {
		case auth.ErrUserNotFound, auth.ErrInvalidCredentials:
			writeJSON(w, http.StatusUnauthorized, errorResponse{err.Error()})
		default:
			writeJSON(w, http.StatusInternalServerError, errorResponse{"Internal server error"})
		}
		return
	}

	writeJSON(w, http.StatusOK, tokenPair)
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

func (h *Handler) handleRefreshToken(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, errorResponse{"Method not allowed"})
		return
	}

	var req refreshRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{"Invalid request"})
		return
	}

	tokenPair, err := h.authService.RefreshToken(r.Context(), req.RefreshToken)
	if err != nil {
		switch err {
		case auth.ErrInvalidToken, auth.ErrExpiredToken, auth.ErrRevokedToken:
			writeJSON(w, http.StatusUnauthorized, errorResponse{err.Error()})
		default:
			writeJSON(w, http.StatusInternalServerError, errorResponse{"Internal server error"})
		}
		return
	}

	writeJSON(w, http.StatusOK, tokenPair)
}

type clientCredentialsRequest struct {
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
}

func (h *Handler) handleClientCredentials(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, errorResponse{"Method not allowed"})
		return
	}

	var req clientCredentialsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{"Invalid request"})
		return
	}

	tokenPair, err := h.authService.ClientCredentials(r.Context(), req.ClientID, req.ClientSecret)
	if err != nil {
		switch err {
		case auth.ErrClientNotFound, auth.ErrInvalidCredentials:
			writeJSON(w, http.StatusUnauthorized, errorResponse{err.Error()})
		default:
			writeJSON(w, http.StatusInternalServerError, errorResponse{"Internal server error"})
		}
		return
	}

	writeJSON(w, http.StatusOK, tokenPair)
}

func (h *Handler) handleLogout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, errorResponse{"Method not allowed"})
		return
	}

	var req refreshRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{"Invalid request"})
		return
	}

	if err := h.authService.Logout(r.Context(), req.RefreshToken); err != nil {
		switch err {
		case auth.ErrInvalidToken:
			writeJSON(w, http.StatusUnauthorized, errorResponse{err.Error()})
		default:
			writeJSON(w, http.StatusInternalServerError, errorResponse{"Internal server error"})
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) handleJWKS(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, errorResponse{"Method not allowed"})
		return
	}

	writeJSON(w, http.StatusOK, h.authService.GetJWKS())
}

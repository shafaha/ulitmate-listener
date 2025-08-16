package handler

import (
	"net/http"

	"github.com/gorilla/mux"
)

type UserHandler interface {
	// Route registration
	RegisterRoutes(r *mux.Router)

	// HTTP Handlers
	SignUp(w http.ResponseWriter, r *http.Request)
	GetCurrentUser(w http.ResponseWriter, r *http.Request)
	UpdateCurrentUser(w http.ResponseWriter, r *http.Request)
	GetUser(w http.ResponseWriter, r *http.Request)
	DeleteUser(w http.ResponseWriter, r *http.Request)
	ValidateCredentials(w http.ResponseWriter, r *http.Request)
}

// ResponseWriter interface for standardized responses
type ResponseWriter interface {
	Success(w http.ResponseWriter, data interface{}, status int)
	Error(w http.ResponseWriter, message string, status int)
	ValidationError(w http.ResponseWriter, errors map[string]string)
}

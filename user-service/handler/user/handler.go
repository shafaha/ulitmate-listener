package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-lib/pkg/httputil"
	"github.com/gofrs/uuid"
	"github.com/gorilla/mux"
	"github.com/ultimate-listener/user-service/middleware"
	"github.com/ultimate-listener/user-service/models"
	"github.com/ultimate-listener/user-service/service"
	userSvc "github.com/ultimate-listener/user-service/service/user"
)

type userHandler struct {
	userService service.UserService
}

func NewUserHandler(userService service.UserService) *userHandler {
	return &userHandler{userService: userService}
}

func (h *userHandler) RegisterRoutes(r *mux.Router) {
	r.HandleFunc("/signup", h.SignUp).Methods("POST")
	r.HandleFunc("/me", h.GetCurrentUser).Methods("GET")
	r.HandleFunc("/me", h.UpdateCurrentUser).Methods("PUT")
	r.HandleFunc("/users/{id}", h.GetUser).Methods("GET")
	r.HandleFunc("/users/{id}", h.DeleteUser).Methods("DELETE")
	r.HandleFunc("/validate-credentials", h.ValidateCredentials).Methods("POST")
}

func (h *userHandler) SignUp(w http.ResponseWriter, r *http.Request) {
	var signup models.UserSignup
	if err := json.NewDecoder(r.Body).Decode(&signup); err != nil {
		httputil.ErrorResponse(w, "INVALID_REQUEST", "Invalid request body", http.StatusBadRequest)
		return
	}

	user, err := h.userService.CreateUser(r.Context(), &signup)
	if err != nil {
		switch err {
		case userSvc.ErrInvalidInput:
			httputil.ErrorResponse(w, "VALIDATION_ERROR", "Invalid input data", http.StatusBadRequest)
		case userSvc.ErrEmailExists:
			httputil.ErrorResponse(w, "EMAIL_EXISTS", "Email already registered", http.StatusConflict)
		default:
			httputil.ErrorResponse(w, "INTERNAL_ERROR", "Internal server error", http.StatusInternalServerError)
		}
		return
	}

	httputil.JSON(w, user, http.StatusCreated)
}

func (h *userHandler) GetCurrentUser(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDContextKey).(string)
	if !ok {
		httputil.ErrorResponse(w, "UNAUTHORIZED", "User not authenticated", http.StatusUnauthorized)
		return
	}

	uid, err := uuid.FromString(userID)
	if err != nil {
		httputil.ErrorResponse(w, "INTERNAL_ERROR", "Invalid user ID format", http.StatusInternalServerError)
		return
	}

	user, err := h.userService.GetUser(r.Context(), uid)
	if err != nil {
		if err == userSvc.ErrUserNotFound {
			httputil.ErrorResponse(w, "USER_NOT_FOUND", "User not found", http.StatusNotFound)
			return
		}
		httputil.ErrorResponse(w, "INTERNAL_ERROR", "Internal server error", http.StatusInternalServerError)
		return
	}

	httputil.JSON(w, user, http.StatusOK)
}

func (h *userHandler) UpdateCurrentUser(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDContextKey).(string)
	if !ok {
		httputil.ErrorResponse(w, "UNAUTHORIZED", "User not authenticated", http.StatusUnauthorized)
		return
	}

	uid, err := uuid.FromString(userID)
	if err != nil {
		httputil.ErrorResponse(w, "INTERNAL_ERROR", "Invalid user ID format", http.StatusInternalServerError)
		return
	}

	var update models.UserUpdate
	if err := json.NewDecoder(r.Body).Decode(&update); err != nil {
		httputil.ErrorResponse(w, "INVALID_REQUEST", "Invalid request body", http.StatusBadRequest)
		return
	}

	user, err := h.userService.UpdateUser(r.Context(), uid, &update)
	if err != nil {
		switch err {
		case userSvc.ErrInvalidInput:
			httputil.ErrorResponse(w, "VALIDATION_ERROR", "Invalid input data", http.StatusBadRequest)
		case userSvc.ErrUserNotFound:
			httputil.ErrorResponse(w, "USER_NOT_FOUND", "User not found", http.StatusNotFound)
		default:
			httputil.ErrorResponse(w, "INTERNAL_ERROR", "Internal server error", http.StatusInternalServerError)
		}
		return
	}

	httputil.JSON(w, user, http.StatusOK)
}

func (h *userHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID, err := uuid.FromString(vars["id"])
	if err != nil {
		httputil.ErrorResponse(w, "INVALID_ID", "Invalid user ID", http.StatusBadRequest)
		return
	}

	user, err := h.userService.GetUser(r.Context(), userID)
	if err != nil {
		if err == userSvc.ErrUserNotFound {
			httputil.ErrorResponse(w, "USER_NOT_FOUND", "User not found", http.StatusNotFound)
			return
		}
		httputil.ErrorResponse(w, "INTERNAL_ERROR", "Internal server error", http.StatusInternalServerError)
		return
	}

	httputil.JSON(w, user, http.StatusOK)
}

func (h *userHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID, err := uuid.FromString(vars["id"])
	if err != nil {
		httputil.ErrorResponse(w, "INVALID_ID", "Invalid user ID", http.StatusBadRequest)
		return
	}

	if err := h.userService.DeleteUser(r.Context(), userID); err != nil {
		if err == userSvc.ErrUserNotFound {
			httputil.ErrorResponse(w, "USER_NOT_FOUND", "User not found", http.StatusNotFound)
			return
		}
		httputil.ErrorResponse(w, "INTERNAL_ERROR", "Internal server error", http.StatusInternalServerError)
		return
	}

	httputil.JSON(w, map[string]string{"message": "User deleted successfully"}, http.StatusOK)
}

func (h *userHandler) ValidateCredentials(w http.ResponseWriter, r *http.Request) {
	var credentials struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&credentials); err != nil {
		httputil.ErrorResponse(w, "INVALID_REQUEST", "Invalid request body", http.StatusBadRequest)
		return
	}

	user, err := h.userService.ValidateCredentials(r.Context(), credentials.Email, credentials.Password)
	if err != nil {
		switch err {
		case userSvc.ErrInvalidInput:
			httputil.ErrorResponse(w, "VALIDATION_ERROR", "Invalid input data", http.StatusBadRequest)
		case userSvc.ErrUserNotFound:
			httputil.ErrorResponse(w, "INVALID_CREDENTIALS", "Invalid email or password", http.StatusUnauthorized)
		case userSvc.ErrInvalidPassword:
			httputil.ErrorResponse(w, "INVALID_CREDENTIALS", "Invalid email or password", http.StatusUnauthorized)
		default:
			httputil.ErrorResponse(w, "INTERNAL_ERROR", "Internal server error", http.StatusInternalServerError)
		}
		return
	}

	httputil.JSON(w, user, http.StatusOK)
}

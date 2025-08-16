package handler

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/ultimate-listener/request-service/models"
	"github.com/ultimate-listener/request-service/service"
	requestSvc "github.com/ultimate-listener/request-service/service/requests"
)

type requestHandler struct {
	service service.RequestService
}

func NewRequestHandler(service service.RequestService) *requestHandler {
	return &requestHandler{
		service: service,
	}
}

func (h *requestHandler) RegisterRoutes(r *mux.Router) {
	r.HandleFunc("/requests", h.Create).Methods(http.MethodPost, http.MethodOptions)
	r.HandleFunc("/requests", h.List).Methods(http.MethodGet, http.MethodOptions)
	r.HandleFunc("/requests/{id}", h.Get).Methods(http.MethodGet, http.MethodOptions)
	r.HandleFunc("/requests/{id}", h.Update).Methods(http.MethodPut, http.MethodOptions)
	r.HandleFunc("/requests/{id}", h.Delete).Methods(http.MethodDelete, http.MethodOptions)
}

func (h *requestHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req models.Request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	userID := r.Context().Value("user_id").(uuid.UUID)
	req.CreatedBy = userID
	req.UpdatedBy = userID
	req.RequesterID = userID

	if err := h.service.CreateRequest(r.Context(), &req); err != nil {
		if err == requestSvc.ErrInvalidRequest {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(req)
}

func (h *requestHandler) Get(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	req, err := h.service.GetRequest(r.Context(), id)
	if err != nil {
		if err == requestSvc.ErrNotFound {
			http.Error(w, "Request not found", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(req)
}

func (h *requestHandler) Update(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	var req models.Request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	req.ID = id
	req.UpdatedBy = r.Context().Value("user_id").(uuid.UUID)

	if err := h.service.UpdateRequest(r.Context(), &req); err != nil {
		switch err {
		case requestSvc.ErrInvalidRequest:
			http.Error(w, err.Error(), http.StatusBadRequest)
		case requestSvc.ErrNotFound:
			http.Error(w, "Request not found", http.StatusNotFound)
		default:
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	json.NewEncoder(w).Encode(req)
}

func (h *requestHandler) Delete(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	if err := h.service.DeleteRequest(r.Context(), id); err != nil {
		if err == requestSvc.ErrNotFound {
			http.Error(w, "Request not found", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *requestHandler) List(w http.ResponseWriter, r *http.Request) {
	filters := make(map[string]interface{})

	if typ := r.URL.Query().Get("type"); typ != "" {
		filters["type"] = typ
	}

	if requesterID := r.URL.Query().Get("requester_id"); requesterID != "" {
		id, err := uuid.Parse(requesterID)
		if err != nil {
			http.Error(w, "Invalid requester ID", http.StatusBadRequest)
			return
		}
		filters["requester_id"] = id
	}

	userID := r.Context().Value("user_id").(uuid.UUID)
	if userID != uuid.Nil {
		filters["requester_id"] = userID
	}

	requests, err := h.service.ListRequests(r.Context(), filters)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(requests)
}

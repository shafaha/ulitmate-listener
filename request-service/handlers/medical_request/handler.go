package medical_request

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/ultimate-listener/request-service/models"
	"github.com/ultimate-listener/request-service/service"
)

type medicalRequestHandler struct {
	service service.MedicalRequestService
}

func NewMedicalRequestHandler(service service.MedicalRequestService) *medicalRequestHandler {
	return &medicalRequestHandler{
		service: service,
	}
}

func (h *medicalRequestHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req models.MedicalRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := h.service.CreateMedicalRequest(r.Context(), &req); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(req)
}

func (h *medicalRequestHandler) Get(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Invalid request ID", http.StatusBadRequest)
		return
	}

	req, err := h.service.GetMedicalRequest(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if req == nil {
		http.Error(w, "Medical request not found", http.StatusNotFound)
		return
	}

	json.NewEncoder(w).Encode(req)
}

func (h *medicalRequestHandler) Update(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Invalid request ID", http.StatusBadRequest)
		return
	}

	var req models.MedicalRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	req.RequestID = id
	if err := h.service.UpdateMedicalRequest(r.Context(), &req); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(req)
}

func (h *medicalRequestHandler) List(w http.ResponseWriter, r *http.Request) {
	filters := make(map[string]interface{})

	if requesterID := r.URL.Query().Get("requesterId"); requesterID != "" {
		id, err := uuid.Parse(requesterID)
		if err != nil {
			http.Error(w, "Invalid requester ID", http.StatusBadRequest)
			return
		}
		filters["requester_id"] = id
	}

	requests, err := h.service.ListMedicalRequests(r.Context(), filters)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(requests)
}

func (h *medicalRequestHandler) Delete(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Invalid request ID", http.StatusBadRequest)
		return
	}

	if err := h.service.DeleteMedicalRequest(r.Context(), id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *medicalRequestHandler) RegisterRoutes(r *mux.Router) {
	r.HandleFunc("/medical-requests", h.List).Methods("POST")
	r.HandleFunc("/medical-requests/{id}", h.Get).Methods("GET")
	r.HandleFunc("/medical-requests/{id}", h.Update).Methods("PUT")
	r.HandleFunc("/medical-requests", h.List).Methods("GET")
	r.HandleFunc("/medical-requests/{id}", h.Delete).Methods("DELETE")
}

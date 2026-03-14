package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"backend/internal/auth"
	"backend/internal/models"
	"backend/internal/service"

	"github.com/go-chi/chi/v5"
)

type ProjectHandler struct {
	service *service.ProjectService
}

func NewProjectHandler(s *service.ProjectService) *ProjectHandler {
	return &ProjectHandler{
		service: s,
	}
}

func (h *ProjectHandler) CreateProject(w http.ResponseWriter, r *http.Request) {
	var p models.Project

	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	userValue := r.Context().Value(auth.UserContextKey)
	ownerID, ok := userValue.(string)
	if !ok || ownerID == "" {
		log.Println("User ID missing from context")
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	p.Owner = ownerID

	if err := h.service.Create(r.Context(), &p); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(p)
}

func (h *ProjectHandler) GetProjects(w http.ResponseWriter, r *http.Request) {
	userValue := r.Context().Value(auth.UserContextKey)
	ownerID, ok := userValue.(string)
	if !ok || ownerID == "" {
		log.Println("User ID missing from context")
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	log.Println("Fetching projects for user:", ownerID)

	projects, err := h.service.GetByOwner(r.Context(), ownerID)
	if err != nil {
		log.Println("Service error:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	log.Println("Projects returned:", len(projects))
	json.NewEncoder(w).Encode(projects)
}

func (h *ProjectHandler) GetProjectByID(w http.ResponseWriter, r *http.Request) {
	idParam := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		log.Println("Invalid ID param:", idParam)
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	userValue := r.Context().Value(auth.UserContextKey)
	ownerID, ok := userValue.(string)
	if !ok || ownerID == "" {
		log.Println("User ID missing from context")
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
}

	project, err := h.service.GetByID(r.Context(), uint(id), ownerID)
	if err != nil {
		http.Error(w, "Not found", http.StatusNotFound)
		return
	}

	json.NewEncoder(w).Encode(project)
}

func (h *ProjectHandler) UpdateProject(w http.ResponseWriter, r *http.Request) {
	idParam := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		log.Println("Invalid ID param:", idParam)
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	var payload struct {
		Name string `json:"name"`
	}

	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	userValue := r.Context().Value(auth.UserContextKey)
	ownerID, ok := userValue.(string)
	if !ok || ownerID == "" {
		log.Println("User ID missing from context")
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
}

	if err := h.service.Update(r.Context(), uint(id), ownerID, payload.Name); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *ProjectHandler) DeleteProject(w http.ResponseWriter, r *http.Request) {
	idParam := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		log.Println("Invalid ID param:", idParam)
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	userValue := r.Context().Value(auth.UserContextKey)
	ownerID, ok := userValue.(string)
	if !ok || ownerID == "" {
		log.Println("User ID missing from context")
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
}

	if err := h.service.Delete(r.Context(), uint(id), ownerID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
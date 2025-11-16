package handlers

import (
	"avito-task/internal/models"
	"avito-task/internal/service"
	"encoding/json"
	"log"
	"net/http"
)

type Handlers struct {
	service *service.Service
}

func New(svc *service.Service) *Handlers {
	return &Handlers{service: svc}
}

// Обработчики команд
func (h *Handlers) CreateTeam(w http.ResponseWriter, r *http.Request) {
	var req models.CreateTeamRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("Error decoding CreateTeam request: %v", err)
		h.sendError(w, http.StatusBadRequest, "Invalid request body", "")
		return
	}

	teamResp, err := h.service.CreateTeam(&req)
	if err != nil {
		log.Printf("Error creating team: %v", err)
		if svcErr, ok := err.(*service.ServiceError); ok {
			h.sendError(w, http.StatusConflict, svcErr.Message, svcErr.Code)
			return
		}
		h.sendError(w, http.StatusBadRequest, err.Error(), "")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(teamResp)
}

func (h *Handlers) GetTeam(w http.ResponseWriter, r *http.Request) {
	teamName := r.URL.Query().Get("team_name")
	if teamName == "" {
		h.sendError(w, http.StatusBadRequest, "team_name is required", "")
		return
	}

	team, err := h.service.GetTeam(teamName)
	if err != nil {
		log.Printf("Error getting team %s: %v", teamName, err)
		if svcErr, ok := err.(*service.ServiceError); ok {
			h.sendError(w, http.StatusNotFound, svcErr.Message, svcErr.Code)
			return
		}
		h.sendError(w, http.StatusNotFound, err.Error(), "")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(team)
}

// Обработчики пользователей
func (h *Handlers) SetUserActive(w http.ResponseWriter, r *http.Request) {
	var req models.SetUserActiveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("Error decoding SetUserActive request: %v", err)
		h.sendError(w, http.StatusBadRequest, "Invalid request body", "")
		return
	}

	if err := h.service.SetUserActive(&req); err != nil {
		log.Printf("Error setting user active: %v", err)
		if svcErr, ok := err.(*service.ServiceError); ok {
			h.sendError(w, http.StatusNotFound, svcErr.Message, svcErr.Code)
			return
		}
		h.sendError(w, http.StatusBadRequest, err.Error(), "")
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *Handlers) GetReview(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		h.sendError(w, http.StatusBadRequest, "user_id is required", "")
		return
	}

	response, err := h.service.GetReview(userID)
	if err != nil {
		log.Printf("Error getting review for user %s: %v", userID, err)
		if svcErr, ok := err.(*service.ServiceError); ok {
			h.sendError(w, http.StatusNotFound, svcErr.Message, svcErr.Code)
			return
		}
		h.sendError(w, http.StatusBadRequest, err.Error(), "")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// Обработчики Pull Request'ов
func (h *Handlers) CreatePR(w http.ResponseWriter, r *http.Request) {
	var req models.CreatePRRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("Error decoding CreatePR request: %v", err)
		h.sendError(w, http.StatusBadRequest, "Invalid request body", "")
		return
	}

	prResp, err := h.service.CreatePR(&req)
	if err != nil {
		log.Printf("Error creating PR: %v", err)
		if svcErr, ok := err.(*service.ServiceError); ok {
			statusCode := http.StatusBadRequest
			if svcErr.Code == "PR_EXISTS" {
				statusCode = http.StatusConflict
			} else if svcErr.Code == "NOT_FOUND" {
				statusCode = http.StatusNotFound
			}
			h.sendError(w, statusCode, svcErr.Message, svcErr.Code)
			return
		}
		h.sendError(w, http.StatusBadRequest, err.Error(), "")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(prResp)
}

func (h *Handlers) MergePR(w http.ResponseWriter, r *http.Request) {
	var req models.MergePRRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("Error decoding MergePR request: %v", err)
		h.sendError(w, http.StatusBadRequest, "Invalid request body", "")
		return
	}

	prResp, err := h.service.MergePR(&req)
	if err != nil {
		log.Printf("Error merging PR: %v", err)
		if svcErr, ok := err.(*service.ServiceError); ok {
			h.sendError(w, http.StatusNotFound, svcErr.Message, svcErr.Code)
			return
		}
		h.sendError(w, http.StatusBadRequest, err.Error(), "")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(prResp)
}

func (h *Handlers) ReassignReviewer(w http.ResponseWriter, r *http.Request) {
	var req models.ReassignReviewerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("Error decoding ReassignReviewer request: %v", err)
		h.sendError(w, http.StatusBadRequest, "Invalid request body", "")
		return
	}

	reassignResp, err := h.service.ReassignReviewer(&req)
	if err != nil {
		log.Printf("Error reassigning reviewer: %v", err)
		if svcErr, ok := err.(*service.ServiceError); ok {
			statusCode := http.StatusBadRequest
			if svcErr.Code == "PR_MERGED" || svcErr.Code == "NOT_ASSIGNED" || svcErr.Code == "NO_CANDIDATE" {
				statusCode = http.StatusConflict
			} else if svcErr.Code == "NOT_FOUND" {
				statusCode = http.StatusNotFound
			}
			h.sendError(w, statusCode, svcErr.Message, svcErr.Code)
			return
		}
		h.sendError(w, http.StatusBadRequest, err.Error(), "")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(reassignResp)
}

// Вспомогательный метод для ответов с ошибками
func (h *Handlers) sendError(w http.ResponseWriter, statusCode int, message, code string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	
	errorCode := code
	if errorCode == "" {
		errorCode = "UNKNOWN_ERROR"
	}
	
	errorResp := models.ErrorResponse{
		Error: models.ErrorDetail{
			Code:    errorCode,
			Message: message,
		},
	}
	json.NewEncoder(w).Encode(errorResp)
}

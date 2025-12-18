package handlers

import (
	"encoding/json"
	"net/http"

	"hospitals/internal/domain"
	"hospitals/internal/transport/dto/request"
	"hospitals/internal/transport/dto/response"
)

type OptimizerHandler struct {
	svc domain.OptimizerService
}

func NewOptimizerHandler(s domain.OptimizerService) *OptimizerHandler {
	return &OptimizerHandler{svc: s}
}

func (h *OptimizerHandler) Optimize(w http.ResponseWriter, r *http.Request) {
	var reqDto request.OptimizationRequest
	if err := json.NewDecoder(r.Body).Decode(&reqDto); err != nil {
		http.Error(w, "неверное тело запроса", http.StatusBadRequest)
		return
	}

	domainPrereq := request.ToModel(reqDto)

	domainResult, err := h.svc.Optimize(r.Context(), domainPrereq)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	respDto := response.FromModel(domainResult)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(respDto)
}

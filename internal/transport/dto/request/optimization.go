package request

import "hospitals/internal/domain"

type OptimizationRequest struct {
	Region   string   `json:"region"`
	Services []string `json:"services"`
}

func ToModel(req OptimizationRequest) domain.OptimizationPrerequisites {
	return domain.OptimizationPrerequisites{
		Region:   req.Region,
		Services: req.Services,
	}
}

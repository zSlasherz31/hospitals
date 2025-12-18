package response

import "hospitals/internal/domain"

type OptimizationResponse struct {
	Region            string `json:"region"`
	TotalSettlements  int    `json:"total_settlements"`
	ExistingHospitals int    `json:"existing_hospitals"`
	NewHospitals      int    `json:"new_hospitals"`
	Settlements       []struct {
		ID          int64  `json:"id"`
		Name        string `json:"name"`
		Population  int    `json:"population"`
		Coordinates struct {
			Lat float64 `json:"lat"`
			Lon float64 `json:"lon"`
		} `json:"coordinates"`
		Hospital *struct {
			IsNewHospital bool     `json:"is_new_hospital"`
			Services      []string `json:"services"`
			BedCount      int      `json:"bed_count"`
		} `json:"hospital,omitempty"`
	} `json:"settlements"`
}

func FromModel(res *domain.OptimizationResult) OptimizationResponse {
	resp := OptimizationResponse{
		Region:            res.Region,
		TotalSettlements:  res.TotalSettlements,
		ExistingHospitals: res.ExistingHospitals,
		NewHospitals:      res.NewHospitals,
		Settlements: make([]struct {
			ID          int64  `json:"id"`
			Name        string `json:"name"`
			Population  int    `json:"population"`
			Coordinates struct {
				Lat float64 `json:"lat"`
				Lon float64 `json:"lon"`
			} `json:"coordinates"`
			Hospital *struct {
				IsNewHospital bool     `json:"is_new_hospital"`
				Services      []string `json:"services"`
				BedCount      int      `json:"bed_count"`
			} `json:"hospital,omitempty"`
		}, len(res.Settlements)),
	}

	for i, s := range res.Settlements {
		resp.Settlements[i].ID = s.ID
		resp.Settlements[i].Name = s.Name
		resp.Settlements[i].Population = s.Population
		resp.Settlements[i].Coordinates.Lat = s.Coordinates.Lat
		resp.Settlements[i].Coordinates.Lon = s.Coordinates.Lon

		if s.Hospital != nil {
			h := struct {
				IsNewHospital bool     `json:"is_new_hospital"`
				Services      []string `json:"services"`
				BedCount      int      `json:"bed_count"`
			}{
				IsNewHospital: s.Hospital.IsNew,
				Services:      s.Hospital.ServicesList,
				BedCount:      s.Hospital.BedCount,
			}
			resp.Settlements[i].Hospital = &h
		}
	}

	return resp
}

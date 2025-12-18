package domain

import (
	"github.com/bits-and-blooms/bitset"
)

type Coordinates struct {
	Lat float64
	Lon float64
}

type Hospital struct {
	IsNew        bool
	Services     *bitset.BitSet
	ServicesList []string
	BedCount     int
}

type Settlement struct {
	ID          int64
	Name        string
	Population  int
	Coordinates Coordinates
	Hospital    *Hospital
}

// OptimizationPrerequisites - входные данные
type OptimizationPrerequisites struct {
	Region   string
	Services []string
}

// OptimizationResult - результат
type OptimizationResult struct {
	Region            string
	TotalSettlements  int
	ExistingHospitals int
	NewHospitals      int
	Settlements       []*Settlement
}

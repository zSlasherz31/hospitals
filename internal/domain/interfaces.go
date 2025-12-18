package domain

import "context"

type GeoProvider interface {
	GetSettlements(ctx context.Context, regionName string) ([]*Settlement, error)
}

type RouteProvider interface {
	GetDurationMatrix(ctx context.Context, sources, destinations []*Settlement) (map[int64]map[int64]float64, error)
}

type OptimizerService interface {
	Optimize(ctx context.Context, prerequisites OptimizationPrerequisites) (*OptimizationResult, error)
}

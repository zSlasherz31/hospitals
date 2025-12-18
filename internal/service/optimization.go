package service

import (
	"context"
	"log/slog"
	"math"
	"sort"

	"github.com/bits-and-blooms/bitset"

	"hospitals/internal/config"
	"hospitals/internal/domain"
)

type Optimizer struct {
	geo    domain.GeoProvider
	route  domain.RouteProvider
	cfg    *config.Config
	logger *slog.Logger
}

func NewOptimizer(
	g domain.GeoProvider,
	r domain.RouteProvider,
	cfg *config.Config,
	l *slog.Logger) *Optimizer {

	return &Optimizer{geo: g, route: r, cfg: cfg, logger: l}
}

func (s *Optimizer) Optimize(
	ctx context.Context,
	req domain.OptimizationPrerequisites) (*domain.OptimizationResult, error) {

	sort.Strings(req.Services)

	settlements, err := s.geo.GetSettlements(ctx, req.Region)
	if err != nil {
		return nil, err
	}

	durations, err := s.route.GetDurationMatrix(ctx, settlements, settlements)
	if err != nil {
		return nil, err
	}

	stMap := make(map[int64]*domain.Settlement)
	for _, st := range settlements {
		stMap[st.ID] = st
	}

	universe := bitset.New(uint(len(req.Services)))
	for i := uint(0); i < universe.Len(); i++ {
		universe.Set(i)
	}

	s.ensureCoverage(settlements, durations, stMap)
	s.distributeServices(settlements, durations, stMap, universe)
	s.calculateBeds(settlements, durations, stMap)

	resp := &domain.OptimizationResult{
		Region:           req.Region,
		TotalSettlements: len(settlements),
		Settlements:      settlements,
	}

	for _, st := range settlements {
		if st.Hospital != nil {
			if st.Hospital.IsNew {
				resp.NewHospitals++
			} else {
				resp.ExistingHospitals++
			}
			st.Hospital.ServicesList = make([]string, 0)
			for i, name := range req.Services {
				if st.Hospital.Services.Test(uint(i)) {
					st.Hospital.ServicesList = append(st.Hospital.ServicesList, name)
				}
			}
		}
	}

	return resp, nil
}

func (s *Optimizer) ensureCoverage(
	list []*domain.Settlement,
	dist map[int64]map[int64]float64,
	m map[int64]*domain.Settlement) {

	covered := make(map[int64]bool)
	maxT := s.cfg.MaxReachabilityMin

	for _, st := range list {
		if st.Hospital != nil {
			covered[st.ID] = true
			for dID, t := range dist[st.ID] {
				if t <= maxT {
					covered[dID] = true
				}
			}
		}
	}

	for {
		var unc []int64
		for _, st := range list {
			if !covered[st.ID] {
				unc = append(unc, st.ID)
			}
		}
		if len(unc) == 0 {
			break
		}

		bestID, maxCov := int64(-1), 0
		var newlyCov []int64

		for _, st := range list {
			if st.Hospital != nil {
				continue
			}
			cnt := 0
			var curr []int64
			for _, uID := range unc {
				if t, ok := dist[st.ID][uID]; ok && t <= maxT {
					cnt++
					curr = append(curr, uID)
				}
			}
			if cnt > maxCov {
				maxCov = cnt
				bestID = st.ID
				newlyCov = curr
			}
		}

		if bestID == -1 {
			bestID = unc[0]
			newlyCov = []int64{bestID}
		}

		m[bestID].Hospital = &domain.Hospital{IsNew: true, Services: bitset.New(0)}
		for _, id := range newlyCov {
			covered[id] = true
		}
	}
}

func (s *Optimizer) distributeServices(
	list []*domain.Settlement,
	dist map[int64]map[int64]float64,
	m map[int64]*domain.Settlement,
	u *bitset.BitSet) {
		
	type dep struct {
		ID int64
		H  []int64
	}
	var targets []dep
	maxT := s.cfg.MaxReachabilityMin

	for _, st := range list {
		if st.Hospital != nil {
			if st.Hospital.Services == nil {
				st.Hospital.Services = bitset.New(u.Len())
			}
			continue
		}
		var h []int64
		for dID, t := range dist[st.ID] {
			if t <= maxT {
				if hSt, ok := m[dID]; ok && hSt.Hospital != nil {
					h = append(h, dID)
				}
			}
		}
		if len(h) > 0 {
			targets = append(targets, dep{ID: st.ID, H: h})
		}
	}

	sort.Slice(targets, func(i, j int) bool { return len(targets[i].H) > len(targets[j].H) })

	viewed := make(map[int64]bool)
	for _, t := range targets {
		hasV, hasUV := false, false
		var vDeps, uvDeps []int64
		for _, hID := range t.H {
			if viewed[hID] {
				hasV = true
				vDeps = append(vDeps, hID)
			} else {
				hasUV = true
				uvDeps = append(uvDeps, hID)
			}
		}

		if hasV {
			union := bitset.New(u.Len())
			for _, hID := range vDeps {
				union.InPlaceUnion(m[hID].Hospital.Services)
			}
			needed := u.Clone().Difference(union)
			if hasUV {
				s.roundRobin(needed, uvDeps, m)
			} else {
				s.roundRobin(needed, vDeps, m)
			}
		} else {
			s.roundRobin(u, uvDeps, m)
		}
		for _, hID := range t.H {
			viewed[hID] = true
		}
	}
}

func (s *Optimizer) roundRobin(
	bits *bitset.BitSet,
	hosps []int64,
	m map[int64]*domain.Settlement) {

	if len(hosps) == 0 {
		return
	}
	idx := 0
	for i, e := bits.NextSet(0); e; i, e = bits.NextSet(i + 1) {
		m[hosps[idx%len(hosps)]].Hospital.Services.Set(i)
		idx++
	}
}

func (s *Optimizer) calculateBeds(
	list []*domain.Settlement,
	dist map[int64]map[int64]float64,
	m map[int64]*domain.Settlement) {

	hPop := make(map[int64]float64)
	maxT := s.cfg.MaxReachabilityMin

	for _, st := range list {
		if st.Hospital != nil {
			hPop[st.ID] += float64(st.Population)
			continue
		}
		var hIDs []int64
		var weights []float64
		var totW float64

		for dID, t := range dist[st.ID] {
			if t <= maxT {
				if hSt, ok := m[dID]; ok && hSt.Hospital != nil {
					w := 1.0 / math.Max(t*t, 0.01)
					hIDs = append(hIDs, dID)
					weights = append(weights, w)
					totW += w
				}
			}
		}
		for i, hID := range hIDs {
			hPop[hID] += float64(st.Population) * (weights[i] / totW)
		}
	}
	for hID, pop := range hPop {
		beds := max(int(math.Ceil(pop / float64(s.cfg.PopulationPerBed))), 1)
		m[hID].Hospital.BedCount = beds
	}
}

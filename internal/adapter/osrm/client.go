package osrm

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync"

	"golang.org/x/sync/errgroup"
	"hospitals/internal/config"
	"hospitals/internal/domain"
)

type tableResponse struct {
	Code      string      `json:"code"`
	Durations [][]float64 `json:"durations"`
}

type OSRMClient struct {
	baseURL   string
	client    *http.Client
	batchSize int
	logger    *slog.Logger
}

func NewOSRMClient(cfg *config.Config, logger *slog.Logger) *OSRMClient {
	return &OSRMClient{
		baseURL:   cfg.OSRMBaseURL,
		batchSize: cfg.OSRMBatchSize,
		logger:    logger,
		client:    &http.Client{Timeout: cfg.RequestTimeout},
	}
}

func (c *OSRMClient) GetDurationMatrix(
	ctx context.Context,
	sources, destinations []*domain.Settlement) (map[int64]map[int64]float64, error) {
		
	matrix := make(map[int64]map[int64]float64)
	var mu sync.Mutex

	for _, src := range sources {
		matrix[src.ID] = make(map[int64]float64)
	}

	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(4)

	for i := 0; i < len(sources); i += c.batchSize {
		for j := 0; j < len(destinations); j += c.batchSize {
			idxI, idxJ := i, j
			g.Go(func() error {
				endI := min(idxI+c.batchSize, len(sources))
				endJ := min(idxJ+c.batchSize, len(destinations))

				part, err := c.fetchReal(ctx, sources[idxI:endI], destinations[idxJ:endJ])
				if err != nil {
					return err
				}

				mu.Lock()
				defer mu.Unlock()
				for sID, row := range part {
					for dID, val := range row {
						matrix[sID][dID] = val
					}
				}
				return nil
			})
		}
	}
	if err := g.Wait(); err != nil {
		return nil, err
	}
	return matrix, nil
}

func (c *OSRMClient) fetchReal(
	ctx context.Context,
	srcs, dsts []*domain.Settlement) (map[int64]map[int64]float64, error) {

	coords := make([]string, 0, len(srcs)+len(dsts))
	for _, s := range srcs {
		coords = append(coords, fmt.Sprintf("%f,%f", s.Coordinates.Lon, s.Coordinates.Lat))
	}
	for _, d := range dsts {
		coords = append(coords, fmt.Sprintf("%f,%f", d.Coordinates.Lon, d.Coordinates.Lat))
	}

	srcInd := make([]string, len(srcs))
	for i := range srcs {
		srcInd[i] = fmt.Sprintf("%d", i)
	}
	dstInd := make([]string, len(dsts))
	for i := range dsts {
		dstInd[i] = fmt.Sprintf("%d", len(srcs)+i)
	}

	urlStr := fmt.Sprintf("%s/table/v1/driving/%s?sources=%s&destinations=%s&annotations=duration",
		c.baseURL, strings.Join(coords, ";"), strings.Join(srcInd, ";"), strings.Join(dstInd, ";"))

	req, err := http.NewRequestWithContext(ctx, "GET", urlStr, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("osrm статус %d", resp.StatusCode)
	}

	var res tableResponse
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return nil, err
	}
	if res.Code != "Ok" {
		return nil, fmt.Errorf("osrm ошибка %s", res.Code)
	}

	m := make(map[int64]map[int64]float64)
	for i, row := range res.Durations {
		if i >= len(srcs) {
			break
		}
		srcID := srcs[i].ID
		m[srcID] = make(map[int64]float64)
		for j, sec := range row {
			if j >= len(dsts) {
				break
			}
			if sec >= 0 {
				m[srcID][dsts[j].ID] = sec / 60.0
			}
		}
	}
	return m, nil
}

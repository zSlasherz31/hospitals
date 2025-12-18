package osm

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/paulmach/osm"

	"hospitals/internal/config"
	"hospitals/internal/domain"
)

const HospitalSearchRadiusKM = 3.0

type OSMClient struct {
	apiURL string
	client *http.Client
}

func NewOSMClient(cfg *config.Config) *OSMClient {
	return &OSMClient{
		apiURL: cfg.OSMBaseURL,
		client: &http.Client{Timeout: 120 * time.Second},
	}
}

type osmItem struct {
	ID   int64
	Lat  float64
	Lon  float64
	Tags osm.Tags
}

func (c *OSMClient) GetSettlements(
	ctx context.Context,
	regionName string) ([]*domain.Settlement, error) {

	query := fmt.Sprintf(`
		[out:json][timeout:90];
		area["name"="%s"]->.searchArea;
		(
		  node["place"~"city|town|village|hamlet"](area.searchArea);
		);
		out;
		(
		  node["amenity"="hospital"](area.searchArea);
		);
		out;
	`, regionName)

	respData, err := c.executeQuery(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("ошибка запроса к overpass: %w", err)
	}

	var osmData osm.OSM
	if err := json.Unmarshal(respData, &osmData); err != nil {
		return nil, fmt.Errorf("ошибка парсинга osm данных: %w", err)
	}

	var rawSettlements []osmItem
	var rawHospitals []osmItem

	for _, n := range osmData.Nodes {
		item := osmItem{
			ID:   int64(n.ID),
			Lat:  n.Lat,
			Lon:  n.Lon,
			Tags: n.Tags,
		}
		if item.Tags.Find("place") != "" {
			rawSettlements = append(rawSettlements, item)
		} else if item.Tags.Find("amenity") == "hospital" {
			rawHospitals = append(rawHospitals, item)
		}
	}

	results := make([]*domain.Settlement, 0, len(rawSettlements))
	for _, sObj := range rawSettlements {
		name := sObj.Tags.Find("name")
		if name == "" {
			continue
		}

		st := &domain.Settlement{
			ID:         sObj.ID,
			Name:       name,
			Population: parsePopulation(sObj.Tags),
			Coordinates: domain.Coordinates{
				Lat: sObj.Lat,
				Lon: sObj.Lon,
			},
		}

		for _, hObj := range rawHospitals {
			dist := haversine(sObj.Lat, sObj.Lon, hObj.Lat, hObj.Lon)
			if dist <= HospitalSearchRadiusKM {
				st.Hospital = &domain.Hospital{IsNew: false}
				break
			}
		}
		results = append(results, st)
	}

	if len(results) == 0 {
		return nil, fmt.Errorf("населенные пункты не найдены в регионе: %s", regionName)
	}
	return results, nil
}

func (c *OSMClient) executeQuery(
	ctx context.Context,
	query string) ([]byte, error) {
		
	vals := url.Values{}
	vals.Set("data", query)
	req, err := http.NewRequestWithContext(ctx, "POST", c.apiURL, strings.NewReader(vals.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ошибка api %d", resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}

func parsePopulation(tags osm.Tags) int {
	popStr := tags.Find("population")
	if popStr != "" {
		cleanVal := strings.Map(func(r rune) rune {
			if r >= '0' && r <= '9' {
				return r
			}
			return -1
		}, popStr)
		if val, err := strconv.Atoi(cleanVal); err == nil && val > 0 {
			return val
		}
	}
	switch tags.Find("place") {
	case "city":
		return 100000
	case "town":
		return 15000
	case "village":
		return 1000
	default:
		return 100
	}
}

func haversine(lat1, lon1, lat2, lon2 float64) float64 {
	const R = 6371.0
	dLat := (lat2 - lat1) * (math.Pi / 180.0)
	dLon := (lon2 - lon1) * (math.Pi / 180.0)
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Sin(dLon/2)*math.Sin(dLon/2)*math.Cos(lat1*(math.Pi/180.0))*math.Cos(lat2*(math.Pi/180.0))
	return R * 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
}

package config

import (
	"os"
	"time"
)

type Config struct {
	HTTPServerPort string
	OSRMBaseURL    string
	OSMBaseURL     string
	RedisAddr      string

	MaxReachabilityMin float64
	PopulationPerBed   int

	RequestTimeout time.Duration
	OSRMBatchSize  int
	CacheTTL       time.Duration
}

func Load() *Config {
	return &Config{
		HTTPServerPort: getEnv("HTTP_PORT", ":8080"),
		OSRMBaseURL:    getEnv("OSRM_URL", "http://localhost:5000"),
		OSMBaseURL:     "https://maps.mail.ru/osm/tools/overpass/api/interpreter",
		RedisAddr:      getEnv("REDIS_ADDR", "localhost:6379"),

		MaxReachabilityMin: 60.0,
		PopulationPerBed:   500,
		RequestTimeout:     120 * time.Second,
		OSRMBatchSize:      50,
		CacheTTL:           24 * time.Hour,
	}
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return fallback
}

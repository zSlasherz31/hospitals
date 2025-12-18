package osm

import (
	"context"
	"errors"
	"hospitals/internal/domain"
	"hospitals/pkg/cache"
	"log/slog"
)

type CacheStorage[V any] interface {
	Get(ctx context.Context, key string) (V, error)
	Set(ctx context.Context, key string, value V) error
}

type CachedOSMClient struct {
	inner  domain.GeoProvider
	cache  CacheStorage[[]*domain.Settlement]
	logger *slog.Logger
}

func NewCachedOSMClient(
	inner domain.GeoProvider,
	storage CacheStorage[[]*domain.Settlement],
	l *slog.Logger) *CachedOSMClient {

	return &CachedOSMClient{inner: inner, cache: storage, logger: l}
}

func (c *CachedOSMClient) GetSettlements(
	ctx context.Context,
	regionName string) ([]*domain.Settlement, error) {
		
	cached, err := c.cache.Get(ctx, regionName)
	if err == nil {
		c.logger.Info("OSM попадание в кэш", "регион", regionName)
		return cached, nil
	}
	if !errors.Is(err, cache.ErrCacheMiss) {
		c.logger.Warn("Ошибка Redis", "ошибка", err)
	}

	data, err := c.inner.GetSettlements(ctx, regionName)
	if err != nil {
		return nil, err
	}

	_ = c.cache.Set(ctx, regionName, data)
	return data, nil
}

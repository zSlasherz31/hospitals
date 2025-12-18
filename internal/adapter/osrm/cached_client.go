package osrm

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log/slog"
	"sort"
	"strconv"
	"strings"

	"hospitals/internal/domain"
	"hospitals/pkg/cache"
)

type CachedOSRMClient struct {
	inner  domain.RouteProvider
	cache  *cache.RedisCache[map[int64]map[int64]float64]
	logger *slog.Logger
}

func NewCachedOSRMClient(
	inner domain.RouteProvider,
	storage *cache.RedisCache[map[int64]map[int64]float64],
	l *slog.Logger) *CachedOSRMClient {

	return &CachedOSRMClient{inner: inner, cache: storage, logger: l}
}

func (c *CachedOSRMClient) GetDurationMatrix(
	ctx context.Context,
	src, dst []*domain.Settlement) (map[int64]map[int64]float64, error) {
		
	key := c.key(src, dst)
	if val, err := c.cache.Get(ctx, key); err == nil {
		c.logger.Info("OSRM попадание в кэш", "ключ", key)
		return val, nil
	}

	val, err := c.inner.GetDurationMatrix(ctx, src, dst)
	if err != nil {
		return nil, err
	}

	_ = c.cache.Set(ctx, key, val)
	return val, nil
}

func (c *CachedOSRMClient) key(src, dst []*domain.Settlement) string {
	return fmt.Sprintf("mat_%s_%s", hashIDs(src), hashIDs(dst))
}

func hashIDs(list []*domain.Settlement) string {
	ids := make([]int, len(list))
	for i, s := range list {
		ids[i] = int(s.ID)
	}
	sort.Ints(ids)
	var sb strings.Builder
	for _, id := range ids {
		sb.WriteString(strconv.Itoa(id))
		sb.WriteByte(',')
	}
	h := sha256.Sum256([]byte(sb.String()))
	return hex.EncodeToString(h[:])
}

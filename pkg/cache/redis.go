package cache

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

var ErrCacheMiss = errors.New("cache miss")

type RedisCache[V any] struct {
	client *redis.Client
	ttl    time.Duration
}

func NewRedisCache[V any](client *redis.Client, ttl time.Duration) *RedisCache[V] {
	return &RedisCache[V]{
		client: client,
		ttl:    ttl,
	}
}

func (c *RedisCache[V]) Set(ctx context.Context, key string, value V) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return c.client.Set(ctx, key, data, c.ttl).Err()
}

func (c *RedisCache[V]) Get(ctx context.Context, key string) (V, error) {
	var dest V
	val, err := c.client.Get(ctx, key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return dest, ErrCacheMiss
		}
		return dest, err
	}
	if err := json.Unmarshal(val, &dest); err != nil {
		return dest, err
	}
	return dest, nil
}

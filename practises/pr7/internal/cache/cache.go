package cache

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

type Cache struct{ client *redis.Client }

func New(addr string) *Cache {
	return &Cache{redis.NewClient(&redis.Options{Addr: addr, ContextTimeoutEnabled: true})}
}
func (c *Cache) Close() error                   { return c.client.Close() }
func (c *Cache) Ping(ctx context.Context) error { return c.client.Ping(ctx).Err() }
func (c *Cache) Set(ctx context.Context, key, val string, ttl time.Duration) error {
	return c.client.Set(ctx, key, val, ttl).Err()
}
func (c *Cache) Get(ctx context.Context, key string) (string, error) {
	return c.client.Get(ctx, key).Result()
}
func (c *Cache) TTL(ctx context.Context, key string) (time.Duration, error) {
	ttl, e := c.client.TTL(ctx, key).Result()
	if e == nil && ttl == -2 {
		return 0, redis.Nil
	}
	return ttl, e
}

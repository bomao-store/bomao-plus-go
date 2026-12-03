// Package cache wraps Redis for verification codes, rate limits and locks.
package cache

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"

	"bomaos-admin-api-go/internal/config"
)

type Client struct {
	*redis.Client
}

func New(cfg *config.Config) *Client {
	return &Client{Client: redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Addr,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})}
}

func (c *Client) Ping(ctx context.Context) error {
	return c.Client.Ping(ctx).Err()
}

func (c *Client) SetCode(ctx context.Context, key, value string, ttl time.Duration) error {
	return c.Set(ctx, key, value, ttl).Err()
}

func (c *Client) GetCode(ctx context.Context, key string) (string, bool) {
	value, err := c.Get(ctx, key).Result()
	if err != nil {
		return "", false
	}
	return value, true
}

// IncrementCounter increments a counter and applies the TTL on the first
// increment. It is used for login attempt limits and is safe across processes.
func (c *Client) IncrementCounter(ctx context.Context, key string, ttl time.Duration) (int64, error) {
	value, err := c.Incr(ctx, key).Result()
	if err != nil {
		return 0, err
	}
	if value == 1 {
		_ = c.Expire(ctx, key, ttl).Err()
	}
	return value, nil
}

// SetIfAbsent sets a key only when it does not already exist.
func (c *Client) SetIfAbsent(ctx context.Context, key, value string, ttl time.Duration) (bool, error) {
	return c.SetNX(ctx, key, value, ttl).Result()
}

func (c *Client) Delete(ctx context.Context, keys ...string) {
	c.Del(ctx, keys...)
}

// Lock acquires a Redis lock with SET NX EX. It returns a release function.
func (c *Client) Lock(ctx context.Context, key string, ttl time.Duration) (func(), bool) {
	ok, err := c.SetNX(ctx, key, "1", ttl).Result()
	if err != nil || !ok {
		return func() {}, false
	}
	return func() { c.Del(context.Background(), key) }, true
}

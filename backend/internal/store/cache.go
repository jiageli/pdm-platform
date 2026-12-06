package store

import (
	"context"
	"strconv"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

// Cache is the small Redis surface used by P0-A (JWT denylist, org closure,
// import reports, login rate limiting). MemoryCache is a local-development
// fallback; compose always supplies Redis 7.
type Cache interface {
	Get(ctx context.Context, key string) (string, error)
	// GetDelete atomically reads and removes a key. It is the one-time-ticket
	// primitive behind SSO state/nonce/code/ticket replay protection.
	GetDelete(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key, value string, ttl time.Duration) error
	Delete(ctx context.Context, keys ...string) error
	Incr(ctx context.Context, key string, ttl time.Duration) (int64, error)
	Ping(ctx context.Context) error
	Close() error
}

type redisCache struct{ c *redis.Client }

func NewRedisCache(addr, password string, db int) Cache {
	return &redisCache{c: redis.NewClient(&redis.Options{Addr: addr, Password: password, DB: db})}
}

func (r *redisCache) Get(ctx context.Context, key string) (string, error) {
	return r.c.Get(ctx, key).Result()
}
func (r *redisCache) GetDelete(ctx context.Context, key string) (string, error) {
	return r.c.GetDel(ctx, key).Result()
}
func (r *redisCache) Set(ctx context.Context, key, value string, ttl time.Duration) error {
	return r.c.Set(ctx, key, value, ttl).Err()
}
func (r *redisCache) Delete(ctx context.Context, keys ...string) error {
	return r.c.Del(ctx, keys...).Err()
}
func (r *redisCache) Incr(ctx context.Context, key string, ttl time.Duration) (int64, error) {
	n, err := r.c.Incr(ctx, key).Result()
	if err != nil {
		return 0, err
	}
	if n == 1 {
		_ = r.c.Expire(ctx, key, ttl).Err()
	}
	return n, nil
}
func (r *redisCache) Ping(ctx context.Context) error { return r.c.Ping(ctx).Err() }
func (r *redisCache) Close() error                   { return r.c.Close() }

type memEntry struct {
	value string
	exp   time.Time
}

type MemoryCache struct {
	mu   sync.Mutex
	data map[string]memEntry
}

func NewMemoryCache() *MemoryCache { return &MemoryCache{data: map[string]memEntry{}} }

func (m *MemoryCache) Get(_ context.Context, key string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	e, ok := m.data[key]
	if !ok {
		return "", redis.Nil
	}
	if !e.exp.IsZero() && time.Now().After(e.exp) {
		delete(m.data, key)
		return "", redis.Nil
	}
	return e.value, nil
}

func (m *MemoryCache) GetDelete(_ context.Context, key string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	e, ok := m.data[key]
	if !ok {
		return "", redis.Nil
	}
	delete(m.data, key)
	if !e.exp.IsZero() && time.Now().After(e.exp) {
		return "", redis.Nil
	}
	return e.value, nil
}

func (m *MemoryCache) Set(_ context.Context, key, value string, ttl time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	e := memEntry{value: value}
	if ttl > 0 {
		e.exp = time.Now().Add(ttl)
	}
	m.data[key] = e
	return nil
}

func (m *MemoryCache) Delete(_ context.Context, keys ...string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, k := range keys {
		delete(m.data, k)
	}
	return nil
}

func (m *MemoryCache) Incr(_ context.Context, key string, ttl time.Duration) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	cur := int64(0)
	if e, ok := m.data[key]; ok && (e.exp.IsZero() || time.Now().Before(e.exp)) {
		cur, _ = strconv.ParseInt(e.value, 10, 64)
	}
	cur++
	e := memEntry{value: strconv.FormatInt(cur, 10)}
	if ttl > 0 {
		e.exp = time.Now().Add(ttl)
	}
	m.data[key] = e
	return cur, nil
}

func (m *MemoryCache) Ping(context.Context) error { return nil }
func (m *MemoryCache) Close() error               { return nil }

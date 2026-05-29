package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/voltpm/projects-svc/internal/domain"
)

const (
	rollupTTL    = 30 * time.Second
	projectTTL   = 60 * time.Second
)

// Cache wraps Redis for portfolio / project caching.
type Cache struct {
	rdb *redis.Client
}

// NewCache creates a Cache from a Redis client.
func NewCache(rdb *redis.Client) *Cache {
	return &Cache{rdb: rdb}
}

func portfolioKey(id int64) string {
	return fmt.Sprintf("portfolio:rollup:%d", id)
}

func projectKey(id int64) string {
	return fmt.Sprintf("project:%d", id)
}

func portfolioListKey() string {
	return "portfolio:list"
}

// GetPortfolioRollup retrieves a cached rollup. Returns nil, nil on miss.
func (c *Cache) GetPortfolioRollup(ctx context.Context, id int64) (*domain.Portfolio, error) {
	data, err := c.rdb.Get(ctx, portfolioKey(id)).Bytes()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var pf domain.Portfolio
	if err := json.Unmarshal(data, &pf); err != nil {
		return nil, err
	}
	return &pf, nil
}

// SetPortfolioRollup stores a portfolio rollup for 30 seconds.
func (c *Cache) SetPortfolioRollup(ctx context.Context, pf *domain.Portfolio) error {
	data, err := json.Marshal(pf)
	if err != nil {
		return err
	}
	return c.rdb.Set(ctx, portfolioKey(pf.ID), data, rollupTTL).Err()
}

// InvalidatePortfolio removes the cached rollup for a portfolio.
func (c *Cache) InvalidatePortfolio(ctx context.Context, id int64) {
	c.rdb.Del(ctx, portfolioKey(id))
	c.rdb.Del(ctx, portfolioListKey())
}

// GetProject retrieves a cached project. Returns nil, nil on miss.
func (c *Cache) GetProject(ctx context.Context, id int64) (*domain.Project, error) {
	data, err := c.rdb.Get(ctx, projectKey(id)).Bytes()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var p domain.Project
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, err
	}
	return &p, nil
}

// SetProject caches a project for 60 seconds.
func (c *Cache) SetProject(ctx context.Context, p *domain.Project) error {
	data, err := json.Marshal(p)
	if err != nil {
		return err
	}
	return c.rdb.Set(ctx, projectKey(p.ID), data, projectTTL).Err()
}

// InvalidateProject removes a cached project.
func (c *Cache) InvalidateProject(ctx context.Context, id int64) {
	c.rdb.Del(ctx, projectKey(id))
}

// PublishEvent publishes a JSON event to a Redis pub/sub channel.
func (c *Cache) PublishEvent(ctx context.Context, channel string, payload any) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return c.rdb.Publish(ctx, channel, data).Err()
}

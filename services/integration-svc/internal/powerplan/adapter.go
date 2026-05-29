// Package powerplan provides an adapter for PowerPlan capital forecasting.
package powerplan

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/rs/zerolog"
)

// ForecastItem represents a capital forecast entry from PowerPlan.
type ForecastItem struct {
	ProjectID    string  `json:"project_id"`
	FiscalYear   int     `json:"fiscal_year"`
	FiscalPeriod int     `json:"fiscal_period"`
	Approved     float64 `json:"approved_budget"`
	Forecast     float64 `json:"forecast"`
	Committed    float64 `json:"committed"`
}

// Adapter syncs PowerPlan capital forecast data.
type Adapter struct {
	baseURL    string
	token      string
	httpClient *http.Client
	nc         *nats.Conn
	logger     zerolog.Logger
}

// New creates a PowerPlan adapter. Returns nil if POWERPLAN_URL is not set.
func New(nc *nats.Conn, logger zerolog.Logger) *Adapter {
	baseURL := os.Getenv("POWERPLAN_URL")
	if baseURL == "" {
		logger.Info().Msg("POWERPLAN_URL not set — PowerPlan integration disabled")
		return nil
	}
	return &Adapter{
		baseURL:    baseURL,
		token:      os.Getenv("POWERPLAN_TOKEN"),
		httpClient: &http.Client{Timeout: 30 * time.Second},
		nc:         nc,
		logger:     logger,
	}
}

// Run starts the PowerPlan sync loop.
func (a *Adapter) Run(ctx context.Context, interval time.Duration) {
	a.logger.Info().Dur("interval", interval).Msg("PowerPlan adapter sync started")
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if err := a.syncForecasts(ctx); err != nil {
				a.logger.Warn().Err(err).Msg("PowerPlan sync error")
			}
		case <-ctx.Done():
			return
		}
	}
}

func (a *Adapter) syncForecasts(ctx context.Context) error {
	items, err := a.fetchForecasts(ctx)
	if err != nil {
		return err
	}

	for _, item := range items {
		data, _ := json.Marshal(map[string]any{
			"source":       "powerplan",
			"project_id":   item.ProjectID,
			"fiscal_year":  item.FiscalYear,
			"period":       item.FiscalPeriod,
			"approved":     item.Approved,
			"forecast":     item.Forecast,
			"committed":    item.Committed,
			"ts":           time.Now().UnixMilli(),
		})
		if a.nc != nil {
			a.nc.Publish("voltpm.integration.powerplan.forecast", data)
		}
	}
	a.logger.Debug().Int("count", len(items)).Msg("PowerPlan forecasts synced")
	return nil
}

func (a *Adapter) fetchForecasts(ctx context.Context) ([]ForecastItem, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		fmt.Sprintf("%s/api/v1/capital-forecasts", a.baseURL), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+a.token)
	req.Header.Set("Accept", "application/json")

	resp, err := a.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("powerplan request: %w", err)
	}
	defer resp.Body.Close()

	var items []ForecastItem
	if err := json.NewDecoder(resp.Body).Decode(&items); err != nil {
		return nil, err
	}
	return items, nil
}

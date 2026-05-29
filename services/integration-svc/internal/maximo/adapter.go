// Package maximo provides an adapter for IBM Maximo Asset Management.
// It polls Maximo work orders and publishes status changes to NATS.
package maximo

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/rs/zerolog"
)

// WorkOrder represents a simplified Maximo work order.
type WorkOrder struct {
	WONUM      string `json:"wonum"`
	SITEID     string `json:"siteid"`
	Description string `json:"description"`
	Status     string `json:"status"`
	ActualCost float64 `json:"actualcost"`
	ActualHours float64 `json:"actualhours"`
}

// Adapter polls Maximo and emits NATS events for changes.
type Adapter struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
	nc         *nats.Conn
	logger     zerolog.Logger
}

// New creates a Maximo adapter. Returns nil if MAXIMO_BASE_URL is not set.
func New(nc *nats.Conn, logger zerolog.Logger) *Adapter {
	baseURL := os.Getenv("MAXIMO_BASE_URL")
	if baseURL == "" {
		logger.Info().Msg("MAXIMO_BASE_URL not set — Maximo integration disabled")
		return nil
	}
	return &Adapter{
		baseURL: baseURL,
		apiKey:  os.Getenv("MAXIMO_API_KEY"),
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		nc:     nc,
		logger: logger,
	}
}

// Run starts the polling loop. Blocking — run in a goroutine.
func (a *Adapter) Run(ctx context.Context, interval time.Duration) {
	a.logger.Info().Dur("interval", interval).Msg("Maximo adapter polling started")
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if err := a.poll(ctx); err != nil {
				a.logger.Warn().Err(err).Msg("Maximo poll error")
			}
		case <-ctx.Done():
			return
		}
	}
}

func (a *Adapter) poll(ctx context.Context) error {
	orders, err := a.fetchRecentWorkOrders(ctx)
	if err != nil {
		return err
	}
	for _, wo := range orders {
		if err := a.publish(wo); err != nil {
			a.logger.Warn().Err(err).Str("wonum", wo.WONUM).Msg("publish work order")
		}
	}
	a.logger.Debug().Int("count", len(orders)).Msg("Maximo work orders polled")
	return nil
}

// fetchRecentWorkOrders calls the Maximo REST API.
// Maximo OSLC/JSON API: GET /maximo/oslc/os/mxwo?oslc.where=...
func (a *Adapter) fetchRecentWorkOrders(ctx context.Context) ([]WorkOrder, error) {
	url := fmt.Sprintf(
		"%s/maximo/oslc/os/mxwo?oslc.select=wonum,siteid,description,status,actualcost,actualhours&oslc.orderBy=-changedate&oslc.pageSize=100",
		a.baseURL,
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("apikey", a.apiKey)
	req.Header.Set("Accept", "application/json")

	resp, err := a.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("maximo request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("maximo %d: %s", resp.StatusCode, body)
	}

	// Maximo OSLC response has rdfs:member array
	var result struct {
		Members []WorkOrder `json:"rdfs:member"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode maximo response: %w", err)
	}
	return result.Members, nil
}

func (a *Adapter) publish(wo WorkOrder) error {
	if a.nc == nil {
		return nil
	}
	payload, err := json.Marshal(map[string]any{
		"source":       "maximo",
		"wonum":        wo.WONUM,
		"site":         wo.SITEID,
		"status":       wo.Status,
		"actual_cost":  wo.ActualCost,
		"actual_hours": wo.ActualHours,
		"ts":           time.Now().UnixMilli(),
	})
	if err != nil {
		return err
	}
	return a.nc.Publish("voltpm.integration.maximo.workorder", payload)
}

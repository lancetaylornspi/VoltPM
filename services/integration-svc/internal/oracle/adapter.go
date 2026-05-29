// Package oracle provides an adapter for Oracle Fusion Financials.
// It imports budget actuals from the General Ledger and publishes to NATS.
package oracle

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

// BudgetActual represents GL actuals for a cost center / project.
type BudgetActual struct {
	ProjectCode  string  `json:"project_code"`
	CostCenter   string  `json:"cost_center"`
	Period       string  `json:"period"`
	ActualAmount float64 `json:"actual_amount"`
	BudgetAmount float64 `json:"budget_amount"`
	Variance     float64 `json:"variance"`
}

// Adapter syncs Oracle Fusion GL actuals into VoltPM.
type Adapter struct {
	baseURL      string
	clientID     string
	clientSecret string
	token        string
	tokenExpiry  time.Time
	httpClient   *http.Client
	nc           *nats.Conn
	logger       zerolog.Logger
}

// New creates an Oracle Fusion adapter. Returns nil if ORACLE_FUSION_URL is not set.
func New(nc *nats.Conn, logger zerolog.Logger) *Adapter {
	baseURL := os.Getenv("ORACLE_FUSION_URL")
	if baseURL == "" {
		logger.Info().Msg("ORACLE_FUSION_URL not set — Oracle Fusion integration disabled")
		return nil
	}
	return &Adapter{
		baseURL:      baseURL,
		clientID:     os.Getenv("ORACLE_CLIENT_ID"),
		clientSecret: os.Getenv("ORACLE_CLIENT_SECRET"),
		httpClient:   &http.Client{Timeout: 30 * time.Second},
		nc:           nc,
		logger:       logger,
	}
}

// Run starts the actuals sync loop.
func (a *Adapter) Run(ctx context.Context, interval time.Duration) {
	a.logger.Info().Dur("interval", interval).Msg("Oracle Fusion adapter sync started")
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if err := a.syncActuals(ctx); err != nil {
				a.logger.Warn().Err(err).Msg("Oracle sync error")
			}
		case <-ctx.Done():
			return
		}
	}
}

func (a *Adapter) syncActuals(ctx context.Context) error {
	if err := a.ensureToken(ctx); err != nil {
		return fmt.Errorf("oracle auth: %w", err)
	}

	actuals, err := a.fetchActuals(ctx)
	if err != nil {
		return err
	}

	for _, act := range actuals {
		data, _ := json.Marshal(map[string]any{
			"source":        "oracle_fusion",
			"project_code":  act.ProjectCode,
			"cost_center":   act.CostCenter,
			"period":        act.Period,
			"actual_amount": act.ActualAmount,
			"budget_amount": act.BudgetAmount,
			"variance":      act.Variance,
			"ts":            time.Now().UnixMilli(),
		})
		if a.nc != nil {
			a.nc.Publish("voltpm.integration.oracle.actuals", data)
		}
	}
	a.logger.Debug().Int("count", len(actuals)).Msg("Oracle GL actuals synced")
	return nil
}

func (a *Adapter) ensureToken(ctx context.Context) error {
	if time.Now().Before(a.tokenExpiry.Add(-60 * time.Second)) {
		return nil // still valid
	}
	// OAuth2 client credentials
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost,
		a.baseURL+"/oauth2/v1/token", nil)
	req.SetBasicAuth(a.clientID, a.clientSecret)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := a.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	var tokenResp struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return err
	}
	a.token = tokenResp.AccessToken
	a.tokenExpiry = time.Now().Add(time.Duration(tokenResp.ExpiresIn) * time.Second)
	return nil
}

func (a *Adapter) fetchActuals(ctx context.Context) ([]BudgetActual, error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet,
		a.baseURL+"/fscmRestApi/resources/11.13.18.05/budgetaryControlResults", nil)
	req.Header.Set("Authorization", "Bearer "+a.token)
	req.Header.Set("Accept", "application/json")

	resp, err := a.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("oracle request: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		Items []BudgetActual `json:"items"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return result.Items, nil
}

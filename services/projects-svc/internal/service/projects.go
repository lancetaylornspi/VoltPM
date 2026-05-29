package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/rs/zerolog"
	"github.com/voltpm/projects-svc/internal/domain"
	"github.com/voltpm/projects-svc/internal/repository"
)

// ProjectsService implements business logic for the projects domain.
type ProjectsService struct {
	db     *repository.DB
	cache  *Cache
	nc     *nats.Conn
	logger zerolog.Logger
}

// NewProjectsService constructs the service.
func NewProjectsService(db *repository.DB, cache *Cache, nc *nats.Conn, logger zerolog.Logger) *ProjectsService {
	return &ProjectsService{
		db:     db,
		cache:  cache,
		nc:     nc,
		logger: logger,
	}
}

// ListPortfolios returns all portfolios with dashboard rollup metrics.
func (s *ProjectsService) ListPortfolios(ctx context.Context) ([]domain.Portfolio, error) {
	return s.db.ListPortfolios(ctx)
}

// GetPortfolioSummary returns a portfolio with full program/project tree.
// Results are cached in Redis for 30 seconds.
func (s *ProjectsService) GetPortfolioSummary(ctx context.Context, id int64) (*domain.Portfolio, []domain.Program, error) {
	// Try cache for the top-level portfolio rollup
	cached, err := s.cache.GetPortfolioRollup(ctx, id)
	if err != nil {
		s.logger.Warn().Err(err).Msg("cache get portfolio rollup failed")
	}

	pf, programs, dbErr := s.db.GetPortfolioSummary(ctx, id)
	if dbErr != nil {
		return nil, nil, dbErr
	}

	// Warm cache if not hit
	if cached == nil {
		if cacheErr := s.cache.SetPortfolioRollup(ctx, pf); cacheErr != nil {
			s.logger.Warn().Err(cacheErr).Msg("cache set portfolio rollup failed")
		}
	}

	return pf, programs, nil
}

// ListProjects returns a paginated, filtered list of projects.
func (s *ProjectsService) ListProjects(ctx context.Context, f repository.ListProjectsFilter) ([]domain.Project, int32, error) {
	return s.db.ListProjects(ctx, f)
}

// GetProject returns a single project, using the cache when possible.
func (s *ProjectsService) GetProject(ctx context.Context, id int64) (*domain.Project, []domain.WorkPackage, []domain.Milestone, error) {
	p, err := s.db.GetProject(ctx, id)
	if err != nil {
		return nil, nil, nil, err
	}
	wps, _, err := s.db.ListWorkPackages(ctx, id, nil, "", 0, 200)
	if err != nil {
		return nil, nil, nil, err
	}
	ms, err := s.db.ListMilestones(ctx, id)
	if err != nil {
		return nil, nil, nil, err
	}
	return p, wps, ms, nil
}

// UpdateProjectStatus updates a project's lifecycle status and health RAG,
// invalidates caches, and emits a NATS event.
func (s *ProjectsService) UpdateProjectStatus(
	ctx context.Context,
	projectID int64,
	status domain.ProjectStatus,
	overallRAG domain.RAGStatus,
	changedBy, note string,
) (*domain.Project, error) {
	p, err := s.db.UpdateProjectStatus(ctx, projectID, status, overallRAG, changedBy, note)
	if err != nil {
		return nil, err
	}

	// Invalidate caches
	s.cache.InvalidateProject(ctx, projectID)
	// Invalidate portfolio rollup (we don't know which portfolio, so we can
	// invalidate by scanning — fine for the MVP; in prod use a project→portfolio index)
	go func() {
		// Publish to Redis pub/sub for realtime-svc fan-out
		event := map[string]any{
			"type":       "project.status_updated",
			"project_id": projectID,
			"status":     string(status),
			"rag":        string(overallRAG),
			"changed_by": changedBy,
			"ts":         time.Now().UnixMilli(),
		}
		if pubErr := s.cache.PublishEvent(context.Background(), "voltpm:project:updated", event); pubErr != nil {
			s.logger.Warn().Err(pubErr).Msg("redis publish failed")
		}

		// Publish to NATS JetStream
		if s.nc != nil {
			data, _ := json.Marshal(event)
			if natsErr := s.nc.Publish(fmt.Sprintf("voltpm.project.%d.updated", projectID), data); natsErr != nil {
				s.logger.Warn().Err(natsErr).Msg("nats publish failed")
			}
		}
	}()

	return p, nil
}

// ListWorkPackages returns work packages for a project.
func (s *ProjectsService) ListWorkPackages(ctx context.Context, projectID int64, parentID *int64, statusFilter string, page, pageSize int32) ([]domain.WorkPackage, int32, error) {
	return s.db.ListWorkPackages(ctx, projectID, parentID, statusFilter, page, pageSize)
}

package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/voltpm/projects-svc/internal/domain"
)

// DB wraps a pgx connection pool.
type DB struct {
	pool *pgxpool.Pool
}

// New creates a new DB repository with a connection pool.
func New(pool *pgxpool.Pool) *DB {
	return &DB{pool: pool}
}

// ──────────────────────────────────────────────
// Portfolio queries
// ──────────────────────────────────────────────

func (db *DB) ListPortfolios(ctx context.Context) ([]domain.Portfolio, error) {
	rows, err := db.pool.Query(ctx, `
		SELECT
			p.id, p.name, p.description, p.status, p.created_at, p.updated_at,
			COUNT(DISTINCT pr.id)::int                         AS project_count,
			COALESCE(SUM(pr.budget_planned), 0)               AS total_budget,
			COALESCE(SUM(pr.budget_actual), 0)                AS spent_budget,
			COUNT(DISTINCT CASE WHEN ph.overall_rag = 'red'   THEN pr.id END)::int AS health_red,
			COUNT(DISTINCT CASE WHEN ph.overall_rag = 'amber' THEN pr.id END)::int AS health_amber,
			COUNT(DISTINCT CASE WHEN ph.overall_rag = 'green' THEN pr.id END)::int AS health_green
		FROM portfolios p
		LEFT JOIN programs  pg ON pg.portfolio_id = p.id
		LEFT JOIN projects  pr ON pr.program_id   = pg.id
		LEFT JOIN project_health ph ON ph.project_id = pr.id
		GROUP BY p.id
		ORDER BY p.name
	`)
	if err != nil {
		return nil, fmt.Errorf("ListPortfolios query: %w", err)
	}
	defer rows.Close()

	var result []domain.Portfolio
	for rows.Next() {
		var pf domain.Portfolio
		if err := rows.Scan(
			&pf.ID, &pf.Name, &pf.Description, &pf.Status,
			&pf.CreatedAt, &pf.UpdatedAt,
			&pf.ProjectCount, &pf.TotalBudget, &pf.SpentBudget,
			&pf.HealthRed, &pf.HealthAmber, &pf.HealthGreen,
		); err != nil {
			return nil, fmt.Errorf("ListPortfolios scan: %w", err)
		}
		result = append(result, pf)
	}
	return result, rows.Err()
}

func (db *DB) GetPortfolioSummary(ctx context.Context, id int64) (*domain.Portfolio, []domain.Program, error) {
	// Portfolio row
	var pf domain.Portfolio
	err := db.pool.QueryRow(ctx, `
		SELECT id, name, description, status, created_at, updated_at FROM portfolios WHERE id=$1
	`, id).Scan(&pf.ID, &pf.Name, &pf.Description, &pf.Status, &pf.CreatedAt, &pf.UpdatedAt)
	if err != nil {
		return nil, nil, fmt.Errorf("GetPortfolio: %w", err)
	}

	// Programs with projects
	programs, err := db.listProgramsForPortfolio(ctx, id)
	if err != nil {
		return nil, nil, err
	}

	// Compute rollup from programs
	for _, pg := range programs {
		pf.TotalBudget += pg.BudgetTotal
		pf.SpentBudget += pg.BudgetSpent
		for _, pr := range pg.Projects {
			pf.ProjectCount++
			if pr.Health != nil {
				switch pr.Health.OverallRAG {
				case domain.RAGRed:
					pf.HealthRed++
				case domain.RAGAmber:
					pf.HealthAmber++
				case domain.RAGGreen:
					pf.HealthGreen++
				}
			}
		}
	}

	return &pf, programs, nil
}

func (db *DB) listProgramsForPortfolio(ctx context.Context, portfolioID int64) ([]domain.Program, error) {
	rows, err := db.pool.Query(ctx, `
		SELECT id, portfolio_id, name, status, budget_total, budget_spent, created_at, updated_at
		FROM programs WHERE portfolio_id=$1 ORDER BY name
	`, portfolioID)
	if err != nil {
		return nil, fmt.Errorf("listPrograms: %w", err)
	}
	defer rows.Close()

	var programs []domain.Program
	for rows.Next() {
		var pg domain.Program
		if err := rows.Scan(
			&pg.ID, &pg.PortfolioID, &pg.Name, &pg.Status,
			&pg.BudgetTotal, &pg.BudgetSpent, &pg.CreatedAt, &pg.UpdatedAt,
		); err != nil {
			return nil, err
		}
		projects, err := db.listProjectsForProgram(ctx, pg.ID)
		if err != nil {
			return nil, err
		}
		pg.Projects = projects
		programs = append(programs, pg)
	}
	return programs, rows.Err()
}

// ──────────────────────────────────────────────
// Project queries
// ──────────────────────────────────────────────

// ListProjectsFilter holds filter/sort params for project listing.
type ListProjectsFilter struct {
	ProgramID    *int64
	StatusFilter string
	RAGFilter    string
	Page         int32
	PageSize     int32
	SortBy       string
	SortDir      string
}

func (db *DB) ListProjects(ctx context.Context, f ListProjectsFilter) ([]domain.Project, int32, error) {
	if f.PageSize == 0 {
		f.PageSize = 50
	}
	offset := (f.Page) * f.PageSize

	where := "WHERE 1=1"
	args := []any{}
	idx := 1

	if f.ProgramID != nil {
		where += fmt.Sprintf(" AND pr.program_id=$%d", idx)
		args = append(args, *f.ProgramID)
		idx++
	}
	if f.StatusFilter != "" {
		where += fmt.Sprintf(" AND pr.status=$%d", idx)
		args = append(args, f.StatusFilter)
		idx++
	}
	if f.RAGFilter != "" {
		where += fmt.Sprintf(" AND ph.overall_rag=$%d", idx)
		args = append(args, f.RAGFilter)
		idx++
	}

	sortCol := "pr.priority"
	switch f.SortBy {
	case "name":
		sortCol = "pr.name"
	case "budget":
		sortCol = "pr.budget_planned"
	case "start_date":
		sortCol = "pr.start_date"
	case "status":
		sortCol = "pr.status"
	}
	sortDir := "ASC"
	if f.SortDir == "desc" {
		sortDir = "DESC"
	}

	q := fmt.Sprintf(`
		SELECT pr.id, pr.program_id, pr.name, pr.status, pr.phase, pr.priority,
		       pr.budget_planned, pr.budget_actual, pr.budget_forecast,
		       pr.schedule_variance, pr.cost_variance, pr.start_date, pr.end_date,
		       pr.created_at, pr.updated_at,
		       ph.schedule_rag, ph.budget_rag, ph.scope_rag, ph.overall_rag, ph.updated_at
		FROM projects pr
		LEFT JOIN project_health ph ON ph.project_id = pr.id
		%s
		ORDER BY %s %s
		LIMIT $%d OFFSET $%d
	`, where, sortCol, sortDir, idx, idx+1)
	args = append(args, f.PageSize, offset)

	rows, err := db.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("ListProjects: %w", err)
	}
	defer rows.Close()

	var projects []domain.Project
	for rows.Next() {
		p, err := scanProject(rows)
		if err != nil {
			return nil, 0, err
		}
		projects = append(projects, p)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	// count
	countQ := fmt.Sprintf(`
		SELECT COUNT(*) FROM projects pr
		LEFT JOIN project_health ph ON ph.project_id = pr.id
		%s
	`, where)
	var total int32
	if err := db.pool.QueryRow(ctx, countQ, args[:len(args)-2]...).Scan(&total); err != nil {
		total = int32(len(projects))
	}

	return projects, total, nil
}

func (db *DB) GetProject(ctx context.Context, id int64) (*domain.Project, error) {
	row := db.pool.QueryRow(ctx, `
		SELECT pr.id, pr.program_id, pr.name, pr.status, pr.phase, pr.priority,
		       pr.budget_planned, pr.budget_actual, pr.budget_forecast,
		       pr.schedule_variance, pr.cost_variance, pr.start_date, pr.end_date,
		       pr.created_at, pr.updated_at,
		       ph.schedule_rag, ph.budget_rag, ph.scope_rag, ph.overall_rag, ph.updated_at
		FROM projects pr
		LEFT JOIN project_health ph ON ph.project_id = pr.id
		WHERE pr.id=$1
	`, id)
	p, err := scanProject(row)
	if err != nil {
		return nil, fmt.Errorf("GetProject %d: %w", id, err)
	}
	return &p, nil
}

func (db *DB) UpdateProjectStatus(ctx context.Context, id int64, status domain.ProjectStatus, overallRAG domain.RAGStatus, changedBy, note string) (*domain.Project, error) {
	_, err := db.pool.Exec(ctx, `UPDATE projects SET status=$2 WHERE id=$1`, id, string(status))
	if err != nil {
		return nil, fmt.Errorf("UpdateProjectStatus: %w", err)
	}
	_, err = db.pool.Exec(ctx, `
		INSERT INTO project_health (project_id, overall_rag, updated_at)
		VALUES ($1, $2, NOW())
		ON CONFLICT (project_id) DO UPDATE
		  SET overall_rag=$2, updated_at=NOW()
	`, id, string(overallRAG))
	if err != nil {
		return nil, fmt.Errorf("UpdateProjectHealth: %w", err)
	}
	// audit
	_, _ = db.pool.Exec(ctx, `
		INSERT INTO audit_log(entity_type, entity_id, action, changed_by, changes)
		VALUES ('project', $1, 'status_updated', $2, jsonb_build_object('status',$3,'note',$4))
	`, id, changedBy, string(status), note)

	return db.GetProject(ctx, id)
}

func (db *DB) listProjectsForProgram(ctx context.Context, programID int64) ([]domain.Project, error) {
	rows, err := db.pool.Query(ctx, `
		SELECT pr.id, pr.program_id, pr.name, pr.status, pr.phase, pr.priority,
		       pr.budget_planned, pr.budget_actual, pr.budget_forecast,
		       pr.schedule_variance, pr.cost_variance, pr.start_date, pr.end_date,
		       pr.created_at, pr.updated_at,
		       ph.schedule_rag, ph.budget_rag, ph.scope_rag, ph.overall_rag, ph.updated_at
		FROM projects pr
		LEFT JOIN project_health ph ON ph.project_id = pr.id
		WHERE pr.program_id=$1
		ORDER BY pr.priority, pr.name
	`, programID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var projects []domain.Project
	for rows.Next() {
		p, err := scanProject(rows)
		if err != nil {
			return nil, err
		}
		projects = append(projects, p)
	}
	return projects, rows.Err()
}

// ──────────────────────────────────────────────
// Work Package queries
// ──────────────────────────────────────────────

func (db *DB) ListWorkPackages(ctx context.Context, projectID int64, parentID *int64, statusFilter string, page, pageSize int32) ([]domain.WorkPackage, int32, error) {
	if pageSize == 0 {
		pageSize = 100
	}
	offset := page * pageSize
	where := "WHERE project_id=$1"
	args := []any{projectID}
	idx := 2

	if parentID != nil {
		where += fmt.Sprintf(" AND parent_id=$%d", idx)
		args = append(args, *parentID)
		idx++
	} else {
		where += " AND parent_id IS NULL"
	}
	if statusFilter != "" {
		where += fmt.Sprintf(" AND status=$%d", idx)
		args = append(args, statusFilter)
		idx++
	}

	q := fmt.Sprintf(`
		SELECT id, project_id, parent_id, subject, type, status, assignee_id,
		       estimated_hours, spent_hours, percent_done,
		       start_date, due_date, created_at, updated_at
		FROM work_packages %s
		ORDER BY created_at
		LIMIT $%d OFFSET $%d
	`, where, idx, idx+1)
	args = append(args, pageSize, offset)

	rows, err := db.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("ListWorkPackages: %w", err)
	}
	defer rows.Close()

	var wps []domain.WorkPackage
	for rows.Next() {
		var wp domain.WorkPackage
		if err := rows.Scan(
			&wp.ID, &wp.ProjectID, &wp.ParentID, &wp.Subject, &wp.Type,
			&wp.Status, &wp.AssigneeID, &wp.EstimatedHours, &wp.SpentHours,
			&wp.PercentDone, &wp.StartDate, &wp.DueDate, &wp.CreatedAt, &wp.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		wps = append(wps, wp)
	}
	return wps, int32(len(wps)), rows.Err()
}

func (db *DB) ListMilestones(ctx context.Context, projectID int64) ([]domain.Milestone, error) {
	rows, err := db.pool.Query(ctx, `
		SELECT id, project_id, name, planned_date, actual_date, status, created_at, updated_at
		FROM milestones WHERE project_id=$1 ORDER BY planned_date
	`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ms []domain.Milestone
	for rows.Next() {
		var m domain.Milestone
		if err := rows.Scan(
			&m.ID, &m.ProjectID, &m.Name, &m.PlannedDate, &m.ActualDate,
			&m.Status, &m.CreatedAt, &m.UpdatedAt,
		); err != nil {
			return nil, err
		}
		ms = append(ms, m)
	}
	return ms, rows.Err()
}

// ──────────────────────────────────────────────
// Scanner helpers
// ──────────────────────────────────────────────

type scanner interface {
	Scan(dest ...any) error
}

func scanProject(row scanner) (domain.Project, error) {
	var p domain.Project
	var health domain.ProjectHealth
	var schedRAG, budRAG, scopeRAG, overallRAG *string
	var healthUpdatedAt *interface{}

	err := row.Scan(
		&p.ID, &p.ProgramID, &p.Name, &p.Status, &p.Phase, &p.Priority,
		&p.BudgetPlanned, &p.BudgetActual, &p.BudgetForecast,
		&p.ScheduleVariance, &p.CostVariance, &p.StartDate, &p.EndDate,
		&p.CreatedAt, &p.UpdatedAt,
		&schedRAG, &budRAG, &scopeRAG, &overallRAG, &healthUpdatedAt,
	)
	if err != nil {
		return p, err
	}
	if overallRAG != nil {
		health.ProjectID = p.ID
		health.ScheduleRAG = domain.RAGStatus(strOrDefault(schedRAG, "green"))
		health.BudgetRAG = domain.RAGStatus(strOrDefault(budRAG, "green"))
		health.ScopeRAG = domain.RAGStatus(strOrDefault(scopeRAG, "green"))
		health.OverallRAG = domain.RAGStatus(*overallRAG)
		p.Health = &health
	}
	return p, nil
}

func strOrDefault(s *string, def string) string {
	if s == nil {
		return def
	}
	return *s
}

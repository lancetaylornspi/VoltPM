package domain

import "time"

// RAGStatus represents a Red/Amber/Green health indicator.
type RAGStatus string

const (
	RAGGreen RAGStatus = "green"
	RAGAmber RAGStatus = "amber"
	RAGRed   RAGStatus = "red"
)

// ProjectStatus represents the lifecycle state of a project.
type ProjectStatus string

const (
	StatusPlanning  ProjectStatus = "planning"
	StatusActive    ProjectStatus = "active"
	StatusOnHold    ProjectStatus = "on_hold"
	StatusCompleted ProjectStatus = "completed"
	StatusCancelled ProjectStatus = "cancelled"
)

// WPStatus represents work package lifecycle state.
type WPStatus string

const (
	WPNew        WPStatus = "new"
	WPInProgress WPStatus = "in_progress"
	WPBlocked    WPStatus = "blocked"
	WPDone       WPStatus = "done"
	WPCancelled  WPStatus = "cancelled"
)

// Portfolio is the top-level container for programs and projects.
type Portfolio struct {
	ID           int64     `json:"id"`
	Name         string    `json:"name"`
	Description  string    `json:"description"`
	Status       string    `json:"status"`
	ProjectCount int32     `json:"project_count"`
	TotalBudget  float64   `json:"total_budget"`
	SpentBudget  float64   `json:"spent_budget"`
	HealthRed    int32     `json:"health_red"`
	HealthAmber  int32     `json:"health_amber"`
	HealthGreen  int32     `json:"health_green"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Program groups related projects within a portfolio.
type Program struct {
	ID          int64     `json:"id"`
	PortfolioID int64     `json:"portfolio_id"`
	Name        string    `json:"name"`
	Status      string    `json:"status"`
	BudgetTotal float64   `json:"budget_total"`
	BudgetSpent float64   `json:"budget_spent"`
	Projects    []Project `json:"projects,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Project represents a capital project.
type Project struct {
	ID               int64         `json:"id"`
	ProgramID        *int64        `json:"program_id,omitempty"`
	Name             string        `json:"name"`
	Status           ProjectStatus `json:"status"`
	Phase            string        `json:"phase"`
	Priority         int32         `json:"priority"`
	BudgetPlanned    float64       `json:"budget_planned"`
	BudgetActual     float64       `json:"budget_actual"`
	BudgetForecast   float64       `json:"budget_forecast"`
	ScheduleVariance float64       `json:"schedule_variance"`
	CostVariance     float64       `json:"cost_variance"`
	StartDate        *time.Time    `json:"start_date,omitempty"`
	EndDate          *time.Time    `json:"end_date,omitempty"`
	Health           *ProjectHealth `json:"health,omitempty"`
	CreatedAt        time.Time     `json:"created_at"`
	UpdatedAt        time.Time     `json:"updated_at"`
}

// ProjectHealth holds the RAG rollup for a project.
type ProjectHealth struct {
	ProjectID   int64     `json:"project_id"`
	ScheduleRAG RAGStatus `json:"schedule_rag"`
	BudgetRAG   RAGStatus `json:"budget_rag"`
	ScopeRAG    RAGStatus `json:"scope_rag"`
	OverallRAG  RAGStatus `json:"overall_rag"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// WorkPackage represents a unit of work within a project.
type WorkPackage struct {
	ID             int64      `json:"id"`
	ProjectID      int64      `json:"project_id"`
	ParentID       *int64     `json:"parent_id,omitempty"`
	Subject        string     `json:"subject"`
	Type           string     `json:"type"`
	Status         WPStatus   `json:"status"`
	AssigneeID     string     `json:"assignee_id"`
	EstimatedHours float64    `json:"estimated_hours"`
	SpentHours     float64    `json:"spent_hours"`
	PercentDone    int32      `json:"percent_done"`
	StartDate      *time.Time `json:"start_date,omitempty"`
	DueDate        *time.Time `json:"due_date,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

// Milestone represents a key date/event in a project.
type Milestone struct {
	ID          int64      `json:"id"`
	ProjectID   int64      `json:"project_id"`
	Name        string     `json:"name"`
	PlannedDate *time.Time `json:"planned_date,omitempty"`
	ActualDate  *time.Time `json:"actual_date,omitempty"`
	Status      RAGStatus  `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// PortfolioRollup is a Redis-cached summary for the dashboard.
type PortfolioRollup struct {
	PortfolioID  int64   `json:"portfolio_id"`
	TotalBudget  float64 `json:"total_budget"`
	SpentBudget  float64 `json:"spent_budget"`
	ProjectCount int32   `json:"project_count"`
	HealthRed    int32   `json:"health_red"`
	HealthAmber  int32   `json:"health_amber"`
	HealthGreen  int32   `json:"health_green"`
	CachedAt     int64   `json:"cached_at"` // unix timestamp
}

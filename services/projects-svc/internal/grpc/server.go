package grpcserver

import (
	"context"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/voltpm/projects-svc/internal/domain"
	"github.com/voltpm/projects-svc/internal/repository"
	"github.com/voltpm/projects-svc/internal/service"

	// In a real build these are generated; we define the interface inline
	// to keep the scaffold self-contained without running protoc.
	pb "github.com/voltpm/projects-svc/gen/projects/v1"
)

// Server implements the gRPC ProjectsServiceServer.
type Server struct {
	pb.UnimplementedProjectsServiceServer
	svc *service.ProjectsService
}

// New returns a new gRPC server wrapping the projects service.
func New(svc *service.ProjectsService) *Server {
	return &Server{svc: svc}
}

func (s *Server) ListPortfolios(ctx context.Context, req *pb.ListPortfoliosRequest) (*pb.ListPortfoliosResponse, error) {
	portfolios, err := s.svc.ListPortfolios(ctx)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "list portfolios: %v", err)
	}
	resp := &pb.ListPortfoliosResponse{Total: int32(len(portfolios))}
	for _, pf := range portfolios {
		resp.Portfolios = append(resp.Portfolios, domainPortfolioToProto(pf))
	}
	return resp, nil
}

func (s *Server) GetPortfolioSummary(ctx context.Context, req *pb.GetPortfolioSummaryRequest) (*pb.GetPortfolioSummaryResponse, error) {
	pf, programs, err := s.svc.GetPortfolioSummary(ctx, req.PortfolioId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "get portfolio summary: %v", err)
	}
	resp := &pb.GetPortfolioSummaryResponse{
		Portfolio: domainPortfolioToProto(*pf),
	}
	for _, pg := range programs {
		ppb := &pb.Program{
			Id:          pg.ID,
			PortfolioId: pg.PortfolioID,
			Name:        pg.Name,
			Status:      pg.Status,
			BudgetTotal: pg.BudgetTotal,
			BudgetSpent: pg.BudgetSpent,
		}
		for _, pr := range pg.Projects {
			ppb.Projects = append(ppb.Projects, domainProjectToProto(pr))
		}
		resp.Programs = append(resp.Programs, ppb)
	}
	return resp, nil
}

func (s *Server) ListProjects(ctx context.Context, req *pb.ListProjectsRequest) (*pb.ListProjectsResponse, error) {
	f := repository.ListProjectsFilter{
		StatusFilter: req.StatusFilter,
		RAGFilter:    req.RagFilter,
		Page:         req.Page,
		PageSize:     req.PageSize,
		SortBy:       req.SortBy,
		SortDir:      req.SortDir,
	}
	if req.ProgramId != 0 {
		pid := req.ProgramId
		f.ProgramID = &pid
	}
	projects, total, err := s.svc.ListProjects(ctx, f)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "list projects: %v", err)
	}
	resp := &pb.ListProjectsResponse{Total: total}
	for _, p := range projects {
		resp.Projects = append(resp.Projects, domainProjectToProto(p))
	}
	return resp, nil
}

func (s *Server) GetProject(ctx context.Context, req *pb.GetProjectRequest) (*pb.GetProjectResponse, error) {
	p, wps, ms, err := s.svc.GetProject(ctx, req.ProjectId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "get project: %v", err)
	}
	resp := &pb.GetProjectResponse{Project: domainProjectToProto(*p)}
	for _, wp := range wps {
		resp.WorkPackages = append(resp.WorkPackages, domainWPToProto(wp))
	}
	for _, m := range ms {
		resp.Milestones = append(resp.Milestones, domainMilestoneToProto(m))
	}
	return resp, nil
}

func (s *Server) UpdateProjectStatus(ctx context.Context, req *pb.UpdateProjectStatusRequest) (*pb.UpdateProjectStatusResponse, error) {
	status_ := domain.ProjectStatus(protoStatusToString(req.Status))
	rag := domain.RAGStatus(protoRAGToString(req.OverallRag))

	p, err := s.svc.UpdateProjectStatus(ctx, req.ProjectId, status_, rag, req.UpdatedBy, req.Note)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "update status: %v", err)
	}
	return &pb.UpdateProjectStatusResponse{Project: domainProjectToProto(*p)}, nil
}

func (s *Server) ListWorkPackages(ctx context.Context, req *pb.ListWorkPackagesRequest) (*pb.ListWorkPackagesResponse, error) {
	var parentID *int64
	if req.ParentId != 0 {
		parentID = &req.ParentId
	}
	wps, total, err := s.svc.ListWorkPackages(ctx, req.ProjectId, parentID, req.StatusFilter, req.Page, req.PageSize)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "list work packages: %v", err)
	}
	resp := &pb.ListWorkPackagesResponse{Total: total}
	for _, wp := range wps {
		resp.WorkPackages = append(resp.WorkPackages, domainWPToProto(wp))
	}
	return resp, nil
}

// ──────────────────────────────────────────────
// Domain → Proto converters
// ──────────────────────────────────────────────

func domainPortfolioToProto(pf domain.Portfolio) *pb.Portfolio {
	return &pb.Portfolio{
		Id:           pf.ID,
		Name:         pf.Name,
		Description:  pf.Description,
		Status:       pf.Status,
		ProjectCount: pf.ProjectCount,
		TotalBudget:  pf.TotalBudget,
		SpentBudget:  pf.SpentBudget,
		HealthRed:    pf.HealthRed,
		HealthAmber:  pf.HealthAmber,
		HealthGreen:  pf.HealthGreen,
		CreatedAt:    timestamppb.New(pf.CreatedAt),
		UpdatedAt:    timestamppb.New(pf.UpdatedAt),
	}
}

func domainProjectToProto(p domain.Project) *pb.Project {
	pb_ := &pb.Project{
		Id:               p.ID,
		Name:             p.Name,
		Phase:            p.Phase,
		Priority:         p.Priority,
		BudgetPlanned:    p.BudgetPlanned,
		BudgetActual:     p.BudgetActual,
		BudgetForecast:   p.BudgetForecast,
		ScheduleVariance: p.ScheduleVariance,
		CostVariance:     p.CostVariance,
		CreatedAt:        timestamppb.New(p.CreatedAt),
		UpdatedAt:        timestamppb.New(p.UpdatedAt),
	}
	if p.ProgramID != nil {
		pb_.ProgramId = *p.ProgramID
	}
	if p.StartDate != nil {
		pb_.StartDate = timestamppb.New(*p.StartDate)
	}
	if p.EndDate != nil {
		pb_.EndDate = timestamppb.New(*p.EndDate)
	}
	if p.Health != nil {
		pb_.Health = &pb.ProjectHealth{
			ProjectId:   p.Health.ProjectID,
			ScheduleRag: ragToProto(p.Health.ScheduleRAG),
			BudgetRag:   ragToProto(p.Health.BudgetRAG),
			ScopeRag:    ragToProto(p.Health.ScopeRAG),
			OverallRag:  ragToProto(p.Health.OverallRAG),
			UpdatedAt:   timestamppb.New(p.Health.UpdatedAt),
		}
	}
	return pb_
}

func domainWPToProto(wp domain.WorkPackage) *pb.WorkPackage {
	pb_ := &pb.WorkPackage{
		Id:             wp.ID,
		ProjectId:      wp.ProjectID,
		Subject:        wp.Subject,
		Type:           wp.Type,
		AssigneeId:     wp.AssigneeID,
		EstimatedHours: wp.EstimatedHours,
		SpentHours:     wp.SpentHours,
		PercentDone:    wp.PercentDone,
		CreatedAt:      timestamppb.New(wp.CreatedAt),
		UpdatedAt:      timestamppb.New(wp.UpdatedAt),
	}
	if wp.ParentID != nil {
		pb_.ParentId = *wp.ParentID
	}
	if wp.StartDate != nil {
		pb_.StartDate = timestamppb.New(*wp.StartDate)
	}
	if wp.DueDate != nil {
		pb_.DueDate = timestamppb.New(*wp.DueDate)
	}
	return pb_
}

func domainMilestoneToProto(m domain.Milestone) *pb.Milestone {
	pb_ := &pb.Milestone{
		Id:        m.ID,
		ProjectId: m.ProjectID,
		Name:      m.Name,
		Status:    ragToProto(m.Status),
	}
	if m.PlannedDate != nil {
		pb_.PlannedDate = timestamppb.New(*m.PlannedDate)
	}
	if m.ActualDate != nil {
		pb_.ActualDate = timestamppb.New(*m.ActualDate)
	}
	return pb_
}

func ragToProto(r domain.RAGStatus) pb.RAGStatus {
	switch r {
	case domain.RAGGreen:
		return pb.RAGStatus_RAG_STATUS_GREEN
	case domain.RAGAmber:
		return pb.RAGStatus_RAG_STATUS_AMBER
	case domain.RAGRed:
		return pb.RAGStatus_RAG_STATUS_RED
	}
	return pb.RAGStatus_RAG_STATUS_UNSPECIFIED
}

func protoStatusToString(s pb.ProjectStatus) string {
	switch s {
	case pb.ProjectStatus_PROJECT_STATUS_PLANNING:
		return "planning"
	case pb.ProjectStatus_PROJECT_STATUS_ACTIVE:
		return "active"
	case pb.ProjectStatus_PROJECT_STATUS_ON_HOLD:
		return "on_hold"
	case pb.ProjectStatus_PROJECT_STATUS_COMPLETED:
		return "completed"
	case pb.ProjectStatus_PROJECT_STATUS_CANCELLED:
		return "cancelled"
	}
	return "planning"
}

func protoRAGToString(r pb.RAGStatus) string {
	switch r {
	case pb.RAGStatus_RAG_STATUS_GREEN:
		return "green"
	case pb.RAGStatus_RAG_STATUS_AMBER:
		return "amber"
	case pb.RAGStatus_RAG_STATUS_RED:
		return "red"
	}
	return "green"
}

func tsOrNil(t *time.Time) *timestamppb.Timestamp {
	if t == nil {
		return nil
	}
	return timestamppb.New(*t)
}

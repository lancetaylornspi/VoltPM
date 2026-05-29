package proxy

import (
	"context"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "github.com/voltpm/gateway/gen/projects/v1"
)

// ProjectsProxy forwards REST requests to the projects-svc gRPC service.
type ProjectsProxy struct {
	client pb.ProjectsServiceClient
}

// NewProjectsProxy dials the projects-svc gRPC endpoint.
func NewProjectsProxy(addr string) (*ProjectsProxy, error) {
	conn, err := grpc.NewClient(addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDefaultCallOptions(grpc.MaxCallRecvMsgSize(16*1024*1024)),
	)
	if err != nil {
		return nil, err
	}
	return &ProjectsProxy{client: pb.NewProjectsServiceClient(conn)}, nil
}

func (p *ProjectsProxy) ctxWithTimeout() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 5*time.Second)
}

// ListPortfolios GET /api/portfolios
func (p *ProjectsProxy) ListPortfolios(c *fiber.Ctx) error {
	ctx, cancel := p.ctxWithTimeout()
	defer cancel()

	resp, err := p.client.ListPortfolios(ctx, &pb.ListPortfoliosRequest{
		Page:     int32(c.QueryInt("page", 0)),
		PageSize: int32(c.QueryInt("page_size", 50)),
	})
	if err != nil {
		return grpcError(c, err)
	}
	return c.JSON(resp)
}

// GetPortfolioSummary GET /api/portfolios/:id
func (p *ProjectsProxy) GetPortfolioSummary(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	ctx, cancel := p.ctxWithTimeout()
	defer cancel()

	resp, err := p.client.GetPortfolioSummary(ctx, &pb.GetPortfolioSummaryRequest{PortfolioId: id})
	if err != nil {
		return grpcError(c, err)
	}
	return c.JSON(resp)
}

// ListProjects GET /api/projects
func (p *ProjectsProxy) ListProjects(c *fiber.Ctx) error {
	ctx, cancel := p.ctxWithTimeout()
	defer cancel()

	req := &pb.ListProjectsRequest{
		Page:         int32(c.QueryInt("page", 0)),
		PageSize:     int32(c.QueryInt("page_size", 50)),
		StatusFilter: c.Query("status"),
		RagFilter:    c.Query("rag"),
		SortBy:       c.Query("sort_by", "priority"),
		SortDir:      c.Query("sort_dir", "asc"),
	}
	if pgID := c.QueryInt("program_id", 0); pgID != 0 {
		req.ProgramId = int64(pgID)
	}

	resp, err := p.client.ListProjects(ctx, req)
	if err != nil {
		return grpcError(c, err)
	}
	return c.JSON(resp)
}

// GetProject GET /api/projects/:id
func (p *ProjectsProxy) GetProject(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	ctx, cancel := p.ctxWithTimeout()
	defer cancel()

	resp, err := p.client.GetProject(ctx, &pb.GetProjectRequest{ProjectId: id})
	if err != nil {
		return grpcError(c, err)
	}
	return c.JSON(resp)
}

// UpdateProjectStatus PATCH /api/projects/:id/status
func (p *ProjectsProxy) UpdateProjectStatus(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}

	var body struct {
		Status     string `json:"status"`
		OverallRAG string `json:"overall_rag"`
		Note       string `json:"note"`
	}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid body"})
	}

	userID, _ := c.Locals("userID").(string)
	ctx, cancel := p.ctxWithTimeout()
	defer cancel()

	resp, err := p.client.UpdateProjectStatus(ctx, &pb.UpdateProjectStatusRequest{
		ProjectId:  id,
		Status:     stringToProtoStatus(body.Status),
		OverallRag: stringToProtoRAG(body.OverallRAG),
		UpdatedBy:  userID,
		Note:       body.Note,
	})
	if err != nil {
		return grpcError(c, err)
	}
	return c.JSON(resp)
}

// ListWorkPackages GET /api/projects/:id/work-packages
func (p *ProjectsProxy) ListWorkPackages(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	ctx, cancel := p.ctxWithTimeout()
	defer cancel()

	req := &pb.ListWorkPackagesRequest{
		ProjectId:    id,
		Page:         int32(c.QueryInt("page", 0)),
		PageSize:     int32(c.QueryInt("page_size", 100)),
		StatusFilter: c.Query("status"),
	}
	if pid := c.QueryInt("parent_id", 0); pid != 0 {
		req.ParentId = int64(pid)
	}

	resp, err := p.client.ListWorkPackages(ctx, req)
	if err != nil {
		return grpcError(c, err)
	}
	return c.JSON(resp)
}

// ──────────────────────────────────────────────
// Helpers
// ──────────────────────────────────────────────

func grpcError(c *fiber.Ctx, err error) error {
	return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
}

func stringToProtoStatus(s string) pb.ProjectStatus {
	switch s {
	case "planning":
		return pb.ProjectStatus_PROJECT_STATUS_PLANNING
	case "active":
		return pb.ProjectStatus_PROJECT_STATUS_ACTIVE
	case "on_hold":
		return pb.ProjectStatus_PROJECT_STATUS_ON_HOLD
	case "completed":
		return pb.ProjectStatus_PROJECT_STATUS_COMPLETED
	case "cancelled":
		return pb.ProjectStatus_PROJECT_STATUS_CANCELLED
	}
	return pb.ProjectStatus_PROJECT_STATUS_UNSPECIFIED
}

func stringToProtoRAG(s string) pb.RAGStatus {
	switch s {
	case "green":
		return pb.RAGStatus_RAG_STATUS_GREEN
	case "amber":
		return pb.RAGStatus_RAG_STATUS_AMBER
	case "red":
		return pb.RAGStatus_RAG_STATUS_RED
	}
	return pb.RAGStatus_RAG_STATUS_UNSPECIFIED
}

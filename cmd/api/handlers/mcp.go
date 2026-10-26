package handlers

import (
	"context"
	"modlet/ent/mcpserver"
	"modlet/internal/application/ai"
	"modlet/internal/application/uow"

	"github.com/gin-gonic/gin"
)

type McpHandler struct {
	uow *uow.Manager
}

func NewMcpHandler(uow *uow.Manager) *McpHandler {
	return &McpHandler{
		uow: uow,
	}
}

func (h *McpHandler) MapEndpoints(group *gin.RouterGroup) {
	mcp := group.Group("mcp")
	read, write := newReadWriteRouters(mcp, h.uow)
	post(write, "/", h.AddMcpServer)
	get(read, "/", h.ListMcpServers)
}

type AddMcpServerRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description" binding:"required"`
	URL         string `json:"url" binding:"required"`
}

// AddMcpServer godoc
// @Summary Add a new MCP server
// @Description Registers a new MCP server in the system to be used by the agent.
// @Tags mcp
// @Accept json
// @Produce json
// @Param report body AddMcpServerRequest true "MCP server to register"
// @Success 201 {object} ai.McpServerDto
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /ai/mcp [post]
func (h *McpHandler) AddMcpServer(ctx context.Context, request *AddMcpServerRequest) (*ai.McpServerDto, error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	mcpServer, err := client.MCPServer.Create().
		SetName(request.Name).
		SetDescription(request.Description).
		SetURL(request.URL).
		Save(ctx)
	if err != nil {
		return nil, err
	}

	return ai.ToMCPServerDto(mcpServer), nil
}

// ListMcpServers godoc
// @Summary List all MCP servers
// @Description Lists all MCP servers registered in the system.
// @Tags mcp
// @Accept json
// @Produce json
// @Param limit query int false "Maximum number of items to return" default(20) minimum(1) maximum(100)
// @Param offset query int false "Number of items to skip" default(0) minimum(0)
// @Success 200 {object} PageResponse[ai.McpServerDto]
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /ai/mcp [get]
func (h *McpHandler) ListMcpServers(ctx context.Context, request *PageRequest) (*PageResponse[*ai.McpServerDto], error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	query := client.MCPServer.Query()
	totalCount, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, err
	}

	mcpServers, err := query.
		Order(mcpserver.ByID()).
		Offset(request.Offset).
		Limit(request.Limit).
		All(ctx)
	if err != nil {
		return nil, err
	}

	mcpServerDtos := make([]*ai.McpServerDto, len(mcpServers))
	for i, mcpServer := range mcpServers {
		mcpServerDtos[i] = ai.ToMCPServerDto(mcpServer)
	}
	return &PageResponse[*ai.McpServerDto]{
		TotalCount: totalCount,
		Items:      mcpServerDtos,
	}, nil
}

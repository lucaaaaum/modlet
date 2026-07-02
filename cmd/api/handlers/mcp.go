package handlers

import (
	"modlet/ent"
	"modlet/internal/application/ai/mcp"

	"github.com/gin-gonic/gin"
)

type AddMcpServerRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description" binding:"required"`
	URL         string `json:"url" binding:"required"`
}

type McpHandler struct {
	client *ent.Client
}

func NewMcpHandler(client *ent.Client) *McpHandler {
	return &McpHandler{
		client: client,
	}
}

// AddMcpServer godoc
// @Summary Add a new MCP server
// @Description Registers a new MCP server in the system to be used by the agent.
// @Tags mcp
// @Accept json
// @Produce json
// @Param report body AddMcpServerRequest true "MCP server to register"
// @Success 201 {object} mcp.McpServerDto
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /ai/mcp [post]
func (h *McpHandler) HandleAddMcpServer(ctx *gin.Context) {
	var request AddMcpServerRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(400, gin.H{"error": err.Error()})
		return
	}

	mcpServer, err := h.client.MCPServer.Create().
		SetName(request.Name).
		SetDescription(request.Description).
		SetURL(request.URL).
		Save(ctx)

	if err != nil {
		ctx.JSON(400, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(201, mcp.FromEntity(mcpServer))
}

// ListMcpServers godoc
// @Summary List all MCP servers
// @Description Lists all MCP servers registered in the system.
// @Tags mcp
// @Accept json
// @Produce json
// @Success 201 {object} []mcp.McpServerDto
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /ai/mcp [get]
func (h *McpHandler) HandleListMcpServers(ctx *gin.Context) {
	mcpServers := h.client.MCPServer.Query().AllX(ctx)
	mcpServerDtos := make([]*mcp.McpServerDto, len(mcpServers))

	for i, mcpServer := range mcpServers {
		mcpServerDtos[i] = mcp.FromEntity(mcpServer)
	}
	ctx.JSON(200, mcpServerDtos)
}

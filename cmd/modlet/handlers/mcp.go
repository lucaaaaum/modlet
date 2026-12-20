package handlers

import (
	"context"
	"modlet/ent/mcpserver"
	"modlet/internal/application/ai"
	"modlet/internal/application/uow"
	domainaccess "modlet/internal/domain/access"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

type McpHandler struct {
	uow *uow.Manager
}

func NewMcpHandler(uow *uow.Manager) *McpHandler {
	return &McpHandler{
		uow: uow,
	}
}

func (h *McpHandler) MapEndpoints(api huma.API) {
	mcp := huma.NewGroup(api, "/mcp")
	mcp.UseSimpleModifier(func(o *huma.Operation) {
		o.Tags = append(o.Tags, "MCP")
	})
	read, write := newReadWriteRouters(mcp, h.uow, domainaccess.ResourceMcpServers)
	post(write, "", h.AddMcpServer, func(o *huma.Operation) {
		o.Summary = "Add a new MCP server"
		o.Description = "Registers a new MCP server in the system to be used by the agent."
		o.DefaultStatus = http.StatusCreated
	})
	get(read, "", h.ListMcpServers, func(o *huma.Operation) {
		o.Summary = "List all MCP servers"
		o.Description = "Lists all MCP servers registered in the system."
	})
}

type AddMcpServerRequest struct {
	Body struct {
		Name        string `json:"name" minLength:"1" maxLength:"100" doc:"Unique name of the MCP server"`
		Description string `json:"description" maxLength:"500" doc:"Free-text description of the MCP server"`
		URL         string `json:"url" format:"uri" maxLength:"200" doc:"Streamable HTTP endpoint of the MCP server"`
	}
}

type McpServerResponse struct {
	Body *ai.McpServerDto
}

func (h *McpHandler) AddMcpServer(ctx context.Context, request *AddMcpServerRequest) (*McpServerResponse, error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	mcpServer, err := client.MCPServer.Create().
		SetName(request.Body.Name).
		SetDescription(request.Body.Description).
		SetURL(request.Body.URL).
		Save(ctx)
	if err != nil {
		return nil, err
	}

	return &McpServerResponse{Body: ai.ToMCPServerDto(mcpServer)}, nil
}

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
		Body: PageBody[*ai.McpServerDto]{
			TotalCount: totalCount,
			Items:      mcpServerDtos,
		},
	}, nil
}

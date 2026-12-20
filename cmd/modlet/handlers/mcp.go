package handlers

import (
	"context"
	"modlet/ent"
	"modlet/ent/mcpserver"
	"modlet/internal/application/ai"
	"modlet/internal/application/uow"
	domainaccess "modlet/internal/domain/access"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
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

// resolveMcpServers turns references to MCP servers, each an Id or a name,
// into Ids, in the order given and without repeats.
func resolveMcpServers(ctx context.Context, client *ent.Client, references []string) ([]uuid.UUID, error) {
	if len(references) == 0 {
		return []uuid.UUID{}, nil
	}
	var ids []uuid.UUID
	var names []string
	for _, reference := range references {
		if id, err := uuid.Parse(reference); err == nil {
			ids = append(ids, id)
		} else {
			names = append(names, reference)
		}
	}
	servers, err := client.MCPServer.Query().
		Where(mcpserver.Or(mcpserver.IDIn(ids...), mcpserver.NameIn(names...))).
		All(ctx)
	if err != nil {
		return nil, err
	}
	byReference := make(map[string]uuid.UUID, 2*len(servers))
	for _, server := range servers {
		byReference[server.ID.String()] = server.ID
		byReference[server.Name] = server.ID
	}

	resolved := make([]uuid.UUID, 0, len(references))
	var unknown []string
	for _, reference := range references {
		key := reference
		if id, err := uuid.Parse(reference); err == nil {
			key = id.String()
		}
		id, found := byReference[key]
		if !found {
			unknown = append(unknown, strconv.Quote(reference))
			continue
		}
		if !slices.Contains(resolved, id) {
			resolved = append(resolved, id)
		}
	}
	if len(unknown) > 0 {
		return nil, huma.Error422UnprocessableEntity("unknown MCP servers: " + strings.Join(unknown, ", "))
	}
	return resolved, nil
}

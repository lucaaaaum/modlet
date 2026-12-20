package ai

import (
	"modlet/ent"
	"modlet/ent/mcpserver"
	"modlet/ent/profile"
	"modlet/ent/provider"
	domainai "modlet/internal/domain/ai"
	"time"

	"github.com/google/uuid"
)

type McpServerDto struct {
	Id          uuid.UUID        `json:"id" doc:"Unique identifier of the MCP server (UUIDv7)"`
	Name        string           `json:"name" doc:"Unique name of the MCP server"`
	Description string           `json:"description,omitempty" doc:"Free-text description of the MCP server"`
	URL         string           `json:"url" doc:"Streamable HTTP endpoint of the MCP server"`
	Status      mcpserver.Status `json:"status" enum:"active,inactive" doc:"Whether the server is offered to the agent"`
	CreatedAt   time.Time        `json:"created_at" doc:"When the server was registered (RFC 3339, UTC)"`
}

func ToMCPServerDto(m *ent.MCPServer) *McpServerDto {
	return &McpServerDto{
		Id:          m.ID,
		Name:        m.Name,
		Description: m.Description,
		URL:         m.URL,
		Status:      m.Status,
		CreatedAt:   m.CreatedAt,
	}
}

type ProviderDto struct {
	Id          uuid.UUID             `json:"id" doc:"Unique identifier of the provider (UUIDv7)"`
	Name        string                `json:"name" doc:"Unique name of the provider, used as the prefix of model references"`
	Kind        domainai.ProviderKind `json:"kind" enum:"openai,anthropic,google,openrouter,openai_compat,ollama" doc:"API the provider speaks"`
	Description string                `json:"description,omitempty" doc:"Free-text description of the provider"`
	BaseURL     string                `json:"base_url,omitempty" doc:"Endpoint of the provider, when it is not the default one"`
	HasAPIKey   bool                  `json:"has_api_key" doc:"Whether an API key is configured; the key itself is never returned"`
	Status      provider.Status       `json:"status" enum:"active,inactive" doc:"Inactive providers are rejected when moderating"`
	CreatedAt   time.Time             `json:"created_at" doc:"When the provider was registered (RFC 3339, UTC)"`
	UpdatedAt   time.Time             `json:"updated_at" doc:"When the provider was last changed (RFC 3339, UTC)"`
}

func ToProviderDto(entity *ent.Provider) *ProviderDto {
	return &ProviderDto{
		Id:          entity.ID,
		Name:        entity.Name,
		Kind:        entity.Kind,
		Description: entity.Description,
		BaseURL:     entity.BaseURL,
		HasAPIKey:   len(entity.EncryptedAPIKey) > 0,
		Status:      entity.Status,
		CreatedAt:   entity.CreatedAt,
		UpdatedAt:   entity.UpdatedAt,
	}
}

type ProfileDto struct {
	Id                   uuid.UUID        `json:"id" doc:"Unique identifier of the profile (UUIDv7)"`
	Name                 string           `json:"name" doc:"Unique name of the profile, used when registering reports"`
	Description          string           `json:"description,omitempty" doc:"Free-text description of the profile"`
	Model                string           `json:"model" doc:"Model the profile moderates with, as \"provider/model\""`
	Effort               *domainai.Effort `json:"effort,omitempty" enum:"none,minimal,low,medium,high,xhigh,max" doc:"Reasoning effort requested for the model; absent means the provider's default"`
	SystemPrompt         string           `json:"system_prompt,omitempty" doc:"Instructions given to the model; absent means the server's default system prompt at the time each report is registered"`
	PromptInjectionGuard *bool            `json:"prompt_injection_guard,omitempty" doc:"Whether the payload reaches the model fenced off as data; absent means the server's setting"`
	MaxSteps             int              `json:"max_steps" doc:"Maximum number of agent steps (model calls) per moderation"`
	McpServers           []uuid.UUID      `json:"mcp_servers" doc:"MCP servers the agent may consult while moderating"`
	Webhooks             []uuid.UUID      `json:"webhooks" doc:"Webhooks told about the events of reports moderated with the profile, besides the global ones"`
	ExtraReviewSchema    *OutputSchemaDto `json:"extra_review_schema,omitempty" doc:"Extra fields the profile's reviews carry, beyond the verdict"`
	Status               profile.Status   `json:"status" enum:"active,inactive" doc:"Inactive profiles can't be used for new reports"`
	CreatedAt            time.Time        `json:"created_at" doc:"When the profile was registered (RFC 3339, UTC)"`
	UpdatedAt            time.Time        `json:"updated_at" doc:"When the profile was last changed (RFC 3339, UTC)"`
}

func ToProfileDto(entity *ent.Profile) *ProfileDto {
	dto := &ProfileDto{
		Id:                   entity.ID,
		Name:                 entity.Name,
		Description:          entity.Description,
		Model:                entity.Model,
		Effort:               entity.Effort,
		SystemPrompt:         entity.SystemPrompt,
		PromptInjectionGuard: entity.PromptInjectionGuard,
		MaxSteps:             entity.MaxSteps,
		McpServers:           make([]uuid.UUID, len(entity.Edges.McpServers)),
		Webhooks:             make([]uuid.UUID, len(entity.Edges.Webhooks)),
		Status:               entity.Status,
		CreatedAt:            entity.CreatedAt,
		UpdatedAt:            entity.UpdatedAt,
		ExtraReviewSchema:    ToOutputSchemaDto(entity.ExtraReviewSchema),
	}
	if entity.Edges.Provider != nil {
		dto.Model = domainai.ModelRef{Provider: entity.Edges.Provider.Name, Model: entity.Model}.String()
	}
	for i, mcpServer := range entity.Edges.McpServers {
		dto.McpServers[i] = mcpServer.ID
	}
	for i, webhook := range entity.Edges.Webhooks {
		dto.Webhooks[i] = webhook.ID
	}
	return dto
}

type OutputSchemaDto struct {
	Type        domainai.SchemaType         `json:"type" enum:"object,array,string,number,integer,boolean" doc:"Type of the value"`
	Description string                      `json:"description,omitempty" doc:"What the value means, as the model is told"`
	Properties  map[string]*OutputSchemaDto `json:"properties,omitempty" doc:"Fields of an object, all of them required"`
	Items       *OutputSchemaDto            `json:"items,omitempty" doc:"Schema of an array's items"`
	Enum        []any                       `json:"enum,omitempty" doc:"Values a string, number or integer is limited to"`
	Minimum     *float64                    `json:"minimum,omitempty" doc:"Smallest number or integer allowed"`
	Maximum     *float64                    `json:"maximum,omitempty" doc:"Largest number or integer allowed"`
	MinLength   *int                        `json:"minLength,omitempty" doc:"Shortest string allowed"`
	MaxLength   *int                        `json:"maxLength,omitempty" doc:"Longest string allowed"`
}

func ToOutputSchemaDto(schema *domainai.OutputSchema) *OutputSchemaDto {
	if schema == nil {
		return nil
	}
	var properties map[string]*OutputSchemaDto
	if schema.Properties != nil {
		properties = make(map[string]*OutputSchemaDto, len(schema.Properties))
		for name, property := range schema.Properties {
			properties[name] = ToOutputSchemaDto(property)
		}
	}
	return &OutputSchemaDto{
		Type:        schema.Type,
		Description: schema.Description,
		Properties:  properties,
		Items:       ToOutputSchemaDto(schema.Items),
		Enum:        schema.Enum,
		Minimum:     schema.Minimum,
		Maximum:     schema.Maximum,
		MinLength:   schema.MinLength,
		MaxLength:   schema.MaxLength,
	}
}

func (d *OutputSchemaDto) ToOutputSchema() *domainai.OutputSchema {
	if d == nil {
		return nil
	}
	var properties map[string]*domainai.OutputSchema
	if d.Properties != nil {
		properties = make(map[string]*domainai.OutputSchema, len(d.Properties))
		for name, property := range d.Properties {
			properties[name] = property.ToOutputSchema()
		}
	}
	return &domainai.OutputSchema{
		Type:        d.Type,
		Description: d.Description,
		Properties:  properties,
		Items:       d.Items.ToOutputSchema(),
		Enum:        d.Enum,
		Minimum:     d.Minimum,
		Maximum:     d.Maximum,
		MinLength:   d.MinLength,
		MaxLength:   d.MaxLength,
	}
}

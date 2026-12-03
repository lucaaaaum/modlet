package fantasy

import (
	"modlet/internal/domain/moderation"
	"slices"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// traceRecorder is shared by the agent's tools, which fantasy may run
// concurrently.
type traceRecorder struct {
	mutex sync.Mutex
	trace moderation.ModerationTrace
}

func (r *traceRecorder) recordListing(server string, tools []*mcp.Tool) {
	listing := moderation.MCPToolListing{Server: server, Tools: make([]moderation.MCPTool, len(tools))}
	for i, tool := range tools {
		inputSchema, _ := tool.InputSchema.(map[string]any)
		listing.Tools[i] = moderation.MCPTool{Name: tool.Name, Description: tool.Description, InputSchema: inputSchema}
	}
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.trace.Listings = append(r.trace.Listings, listing)
}

func (r *traceRecorder) recordCall(call moderation.MCPToolCall) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.trace.Calls = append(r.trace.Calls, call)
}

// snapshot copies the trace, since a tool still running after a failure
// could otherwise append to it while the caller reads it.
func (r *traceRecorder) snapshot() moderation.ModerationTrace {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	return moderation.ModerationTrace{
		Listings: slices.Clone(r.trace.Listings),
		Calls:    slices.Clone(r.trace.Calls),
	}
}

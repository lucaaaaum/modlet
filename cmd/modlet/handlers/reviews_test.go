package handlers

import (
	"modlet/ent"
	"modlet/ent/report"
	"modlet/internal/domain/moderation"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestReportsAndReviewsThroughTheAPI(t *testing.T) {
	client, api := newTestApi(t)
	ctx := t.Context()
	local := call(t, api, http.MethodPost, "/ai/providers", map[string]any{"name": "local", "kind": "ollama"}, http.StatusCreated)["id"].(string)
	sleeping := call(t, api, http.MethodPost, "/ai/providers", map[string]any{"name": "sleeping", "kind": "ollama"}, http.StatusCreated)
	call(t, api, http.MethodPatch, "/ai/providers/"+sleeping["id"].(string), map[string]any{"status": "inactive"}, http.StatusOK)

	register := func(configuration map[string]any, status int) map[string]any {
		return call(t, api, http.MethodPost, "/reports", map[string]any{"configuration": configuration, "payload": map[string]any{"text": "hi"}}, status)
	}
	created := register(map[string]any{"model": "local/llama", "system_prompt": "Be fair.", "max_steps": 3}, http.StatusCreated)
	register(map[string]any{"effort": "high"}, http.StatusUnprocessableEntity)
	register(map[string]any{"model": "sleeping/llama"}, http.StatusUnprocessableEntity)
	register(map[string]any{"model": "nobody/llama"}, http.StatusUnprocessableEntity)
	call(t, api, http.MethodPost, "/reports", map[string]any{"profile": uuid.NewString(), "payload": map[string]any{}}, http.StatusUnprocessableEntity)

	id := created["id"].(string)
	reportId := uuid.MustParse(id)
	if got := call(t, api, http.MethodGet, "/reports/"+id, nil, http.StatusOK); got["status"] != "pending" {
		t.Errorf("GET /reports/%s = %v, want it pending", id, got)
	}
	call(t, api, http.MethodGet, "/reports/"+uuid.NewString(), nil, http.StatusNotFound)
	call(t, api, http.MethodPost, "/reports/"+id+"/reprocess", nil, http.StatusConflict)
	call(t, api, http.MethodPost, "/reports/"+uuid.NewString()+"/reprocess", nil, http.StatusNotFound)
	if page := call(t, api, http.MethodGet, "/reports/"+id+"/attempts", nil, http.StatusOK); len(items(page)) != 0 {
		t.Errorf("attempts before any run = %v, want none", page)
	}
	call(t, api, http.MethodGet, "/reports/"+uuid.NewString()+"/attempts", nil, http.StatusNotFound)

	review := moderate(t, client, reportId)

	attempts := items(call(t, api, http.MethodGet, "/reports/"+id+"/attempts", nil, http.StatusOK))
	if len(attempts) != 1 {
		t.Fatalf("attempts = %v, want one", attempts)
	}
	attemptId := attempts[0].(map[string]any)["id"].(string)
	attempt := call(t, api, http.MethodGet, "/reports/"+id+"/attempts/"+attemptId, nil, http.StatusOK)
	if calls, _ := attempt["mcp_tool_calls"].([]any); len(calls) != 1 {
		t.Errorf("GET attempt = %v, want its tool call", attempt)
	}
	call(t, api, http.MethodGet, "/reports/"+id+"/attempts/"+uuid.NewString(), nil, http.StatusNotFound)

	if page := call(t, api, http.MethodGet, "/reviews?report_id="+id, nil, http.StatusOK); len(items(page)) != 1 {
		t.Errorf("GET /reviews?report_id = %v, want the review", page)
	}
	if page := call(t, api, http.MethodGet, "/reviews", nil, http.StatusOK); page["total_count"] != float64(1) {
		t.Errorf("GET /reviews = %v, want one", page)
	}
	if got := call(t, api, http.MethodGet, "/reviews/"+review.String(), nil, http.StatusOK); got["status"] != "negative" {
		t.Errorf("GET /reviews/%s = %v", review, got)
	}
	call(t, api, http.MethodGet, "/reviews/"+uuid.NewString(), nil, http.StatusNotFound)

	call(t, api, http.MethodPatch, "/ai/providers/"+local, map[string]any{"status": "inactive"}, http.StatusOK)
	call(t, api, http.MethodPost, "/reports/"+id+"/reprocess", nil, http.StatusUnprocessableEntity)
	call(t, api, http.MethodPatch, "/ai/providers/"+local, map[string]any{"status": "active"}, http.StatusOK)
	call(t, api, http.MethodPost, "/reports/"+id+"/reprocess", nil, http.StatusAccepted)
	if status := client.Report.GetX(ctx, reportId).Status; status != report.StatusPending {
		t.Errorf("status after reprocessing = %s, want pending", status)
	}
	call(t, api, http.MethodPost, "/reports/"+id+"/cancel", nil, http.StatusOK)
	call(t, api, http.MethodPost, "/reports/"+id+"/reprocess", nil, http.StatusConflict)
	call(t, api, http.MethodDelete, "/reports/"+id, nil, http.StatusNoContent)
	call(t, api, http.MethodDelete, "/reports/"+id, nil, http.StatusNotFound)
}

// moderate records what a moderation run leaves behind: an attempt with a
// tool call, a negative review, and the report reviewed.
func moderate(t *testing.T, client *ent.Client, reportId uuid.UUID) uuid.UUID {
	t.Helper()
	ctx := t.Context()
	now := time.Now().UTC()
	server := client.MCPServer.Create().SetName("forum").SetURL("https://forum.test/mcp").SaveX(ctx)
	tool := client.MCPTool.Create().SetName("lookup").SetMcpServerID(server.ID).SaveX(ctx)
	attempt := client.ReportAttempt.Create().SetReportID(reportId).SetStatus("succeeded").SetStartedAt(now).SetFinishedAt(now).SaveX(ctx)
	client.MCPToolCall.Create().SetMcpToolID(tool.ID).SetAttemptID(attempt.ID).SetStatus("succeeded").SetResult("spam").
		SetArguments(map[string]any{"user": "ana"}).SetStartedAt(now).SetFinishedAt(now).ExecX(ctx)
	review := client.Review.Create().SetReportID(reportId).SetAttemptID(attempt.ID).SetStatus(moderation.VerdictNegative).SaveX(ctx)
	client.Report.UpdateOneID(reportId).SetStatus(report.StatusReviewed).ExecX(ctx)
	return review.ID
}

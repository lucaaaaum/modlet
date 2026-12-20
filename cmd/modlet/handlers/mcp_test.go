package handlers

import (
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestResolveMcpServersTakesIdsAndNames(t *testing.T) {
	client := newTestClient(t)
	forum := client.MCPServer.Create().SetName("forum").SetURL("https://forum.test/mcp").SaveX(t.Context())
	shop := client.MCPServer.Create().SetName("shop").SetURL("https://shop.test/mcp").SaveX(t.Context())

	tests := []struct {
		name       string
		references []string
		want       []uuid.UUID
	}{
		{"by name", []string{"shop", "forum"}, []uuid.UUID{shop.ID, forum.ID}},
		{"by Id", []string{forum.ID.String()}, []uuid.UUID{forum.ID}},
		{"by Id in upper case", []string{strings.ToUpper(shop.ID.String())}, []uuid.UUID{shop.ID}},
		{"mixed, with repeats", []string{"forum", shop.ID.String(), forum.ID.String()}, []uuid.UUID{forum.ID, shop.ID}},
		{"none", []string{}, []uuid.UUID{}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := resolveMcpServers(t.Context(), client, test.references)
			if err != nil {
				t.Fatalf("resolveMcpServers() error = %v", err)
			}
			if !reflect.DeepEqual(got, test.want) {
				t.Errorf("resolveMcpServers() = %v, want %v", got, test.want)
			}
		})
	}
}

func TestResolveMcpServersRejectsUnknownReferences(t *testing.T) {
	client := newTestClient(t)
	client.MCPServer.Create().SetName("forum").SetURL("https://forum.test/mcp").SaveX(t.Context())
	missing := uuid.New().String()

	_, err := resolveMcpServers(t.Context(), client, []string{"forum", "shop", missing})
	assertStatus(t, err, http.StatusUnprocessableEntity)
	if !strings.Contains(err.Error(), `"shop"`) || !strings.Contains(err.Error(), missing) || strings.Contains(err.Error(), `"forum"`) {
		t.Errorf("error = %q, want it to name shop and %s, and only them", err, missing)
	}
}

package handlers

import (
	"context"
	"errors"
	"modlet/ent"
	_ "modlet/ent/runtime"
	"net/http"
	"testing"

	"github.com/danielgtaylor/huma/v2"
)

func TestToStatusErrorHidesEntFromValidationErrors(t *testing.T) {
	client := ent.NewClient()
	_, err := client.Webhook.Create().
		SetName("alerts").
		SetURL("ftp://example.com/hook").
		SetSecret("whsec_secret").
		Save(context.Background())
	if !ent.IsValidationError(err) {
		t.Fatalf("expected an ent validation error, got %v", err)
	}

	var statusErr huma.StatusError
	if !errors.As(toStatusError(err), &statusErr) {
		t.Fatalf("toStatusError did not return a huma.StatusError")
	}
	if statusErr.GetStatus() != http.StatusUnprocessableEntity {
		t.Errorf("status = %d, want %d", statusErr.GetStatus(), http.StatusUnprocessableEntity)
	}
	want := `Invalid field "url": webhook URLs must use https, or http on localhost, and "ftp://example.com/hook" doesn't`
	if got := statusErr.Error(); got != want {
		t.Errorf("message = %q, want %q", got, want)
	}
}

func TestValidationMessageWithoutCause(t *testing.T) {
	client := ent.NewClient()
	_, err := client.Webhook.Create().SetURL("https://example.com/hook").SetSecret("whsec_secret").Save(context.Background())
	var validationErr *ent.ValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("expected an ent validation error, got %v", err)
	}
	if got, want := validationMessage(validationErr), `Invalid field "name"`; got != want {
		t.Errorf("message = %q, want %q", got, want)
	}
}

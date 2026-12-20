package handlers

import (
	"context"
	"errors"
	"modlet/ent"
	_ "modlet/ent/runtime"
	"net/http"
	"reflect"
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

// TestOperationsRunOnlyInAUnitOfWork calls every operation outside one, as no
// route ever does, to check that none reaches the database on its own.
func TestOperationsRunOnlyInAUnitOfWork(t *testing.T) {
	handlers := []any{
		NewReportHandler(nil, nil, guarded),
		NewReviewHandler(nil),
		NewSystemHandler(nil, guarded),
		NewProviderHandler(nil, nil),
		NewProfileHandler(nil),
		NewMcpHandler(nil),
		NewTokenHandler(nil),
		NewGroupHandler(nil),
		NewWebhookHandler(nil),
	}
	contextType := reflect.TypeFor[context.Context]()
	errorType := reflect.TypeFor[error]()
	for _, handler := range handlers {
		value := reflect.ValueOf(handler)
		for i := range value.NumMethod() {
			method := value.Type().Method(i)
			signature := method.Type
			if signature.NumIn() != 3 || signature.In(1) != contextType || signature.In(2).Kind() != reflect.Pointer ||
				signature.NumOut() != 2 || signature.Out(1) != errorType {
				continue
			}
			t.Run(value.Type().Elem().Name()+"."+method.Name, func(t *testing.T) {
				request := reflect.New(signature.In(2).Elem())
				out := value.Method(i).Call([]reflect.Value{reflect.ValueOf(context.Background()), request})
				if out[1].IsNil() {
					t.Errorf("%s ran outside a unit of work, want an error", method.Name)
				}
			})
		}
	}
}

package system

import (
	"errors"
	"reflect"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"

	"modlet/ent"
	_ "modlet/ent/runtime"
	"modlet/internal/application/retention"
	"modlet/internal/infrastructure/database/databasetest"
)

func TestMain(m *testing.M) {
	databasetest.Main(m)
}

var configured = Configured{
	Settings: Settings{DefaultSystemPrompt: "Be fair.", PromptInjectionGuard: true},
	Locked:   map[Key]bool{},
}

func TestCurrentWithNothingSavedIsTheConfiguration(t *testing.T) {
	client := newTestClient(t)
	settings, err := Current(t.Context(), client, configured)
	if err != nil || settings != configured.Settings {
		t.Errorf("Current() = %+v, %v, want %+v", settings, err, configured.Settings)
	}
}

func TestUpdateSavesTheChangesOnly(t *testing.T) {
	client := newTestClient(t)

	settings, err := Update(t.Context(), client, configured, Changes{PromptInjectionGuard: new(false)})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if want := (Settings{DefaultSystemPrompt: "Be fair.", PromptInjectionGuard: false}); settings != want {
		t.Errorf("after the first change = %+v, want %+v", settings, want)
	}

	settings, err = Update(t.Context(), client, configured, Changes{DefaultSystemPrompt: new("Be strict.")})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if want := (Settings{DefaultSystemPrompt: "Be strict.", PromptInjectionGuard: false}); settings != want {
		t.Errorf("after the second change = %+v, want %+v", settings, want)
	}
	if rows := client.SystemSettings.Query().CountX(t.Context()); rows != 1 {
		t.Errorf("%d settings rows, want one", rows)
	}
}

func TestUpdateRefusesLockedSettings(t *testing.T) {
	client := newTestClient(t)
	locked := Configured{Settings: configured.Settings, Locked: map[Key]bool{KeyPromptInjectionGuard: true}}

	_, err := Update(t.Context(), client, locked, Changes{DefaultSystemPrompt: new("Be strict."), PromptInjectionGuard: new(false)})

	var lockedErr *LockedError
	if !errors.As(err, &lockedErr) || !reflect.DeepEqual(lockedErr.Keys, []Key{KeyPromptInjectionGuard}) {
		t.Fatalf("Update() error = %v, want the guard reported locked", err)
	}
	if client.SystemSettings.Query().ExistX(t.Context()) {
		t.Error("a refused change saved something, want nothing saved")
	}
}

func TestALockedSettingIgnoresWhatWasSavedBefore(t *testing.T) {
	client := newTestClient(t)
	if _, err := Update(t.Context(), client, configured, Changes{PromptInjectionGuard: new(false)}); err != nil {
		t.Fatal(err)
	}
	locked := Configured{Settings: configured.Settings, Locked: map[Key]bool{KeyPromptInjectionGuard: true}}

	settings, err := Current(t.Context(), client, locked)
	if err != nil || !settings.PromptInjectionGuard {
		t.Errorf("Current() = %+v, %v, want the configured guard", settings, err)
	}
}

func TestUpdateRejectsABlankPrompt(t *testing.T) {
	client := newTestClient(t)
	_, err := Update(t.Context(), client, configured, Changes{DefaultSystemPrompt: new("  \n")})
	if !ent.IsValidationError(err) {
		t.Errorf("Update() error = %v, want a validation error", err)
	}
}

func TestUpdateChangesTheRetentionPeriods(t *testing.T) {
	client := newTestClient(t)
	locked := Configured{
		Settings: Settings{Retention: retention.Periods{Unreviewed: 3}},
		Locked:   map[Key]bool{KeyRetentionUnreviewedDays: true},
	}

	settings, err := Update(t.Context(), client, locked, Changes{Retention: RetentionChanges{Positive: new(365), Negative: new(30)}})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if want := (retention.Periods{Positive: 365, Negative: 30, Unreviewed: 3}); settings.Retention != want {
		t.Errorf("retention = %+v, want %+v", settings.Retention, want)
	}

	_, err = Update(t.Context(), client, locked, Changes{Retention: RetentionChanges{Unreviewed: new(7)}})
	var lockedErr *LockedError
	if !errors.As(err, &lockedErr) || !reflect.DeepEqual(lockedErr.Keys, []Key{KeyRetentionUnreviewedDays}) {
		t.Errorf("Update() error = %v, want the unreviewed period reported locked", err)
	}

	_, err = Update(t.Context(), client, locked, Changes{Retention: RetentionChanges{Inconclusive: new(3651)}})
	if !ent.IsValidationError(err) {
		t.Errorf("Update() error = %v, want a validation error for 3651 days", err)
	}
}

func newTestClient(t *testing.T) *ent.Client {
	t.Helper()
	return ent.NewClient(ent.Driver(entsql.OpenDB(dialect.Postgres, databasetest.Open(t))))
}

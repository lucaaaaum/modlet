package system

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"modlet/ent"
)

// Key names a setting that may change while modlet runs, as the configuration
// file spells it.
type Key string

const (
	KeyDefaultSystemPrompt  Key = "moderation.default_system_prompt"
	KeyPromptInjectionGuard Key = "moderation.prompt_injection_guard"
)

// Keys lists every setting that may change while modlet runs.
var Keys = []Key{
	KeyDefaultSystemPrompt,
	KeyPromptInjectionGuard,
}

// Settings are the settings in force.
type Settings struct {
	// DefaultSystemPrompt is the system prompt of reports whose registration
	// and profile leave it unset.
	DefaultSystemPrompt string
	// PromptInjectionGuard is the guard of reports whose registration and
	// profile leave it unset.
	PromptInjectionGuard bool
}

// Configured is what the defaults, the configuration file and the environment
// give, with the keys the file or the environment set: those win over what is
// saved through the API, so declarative deployments stay the source of truth.
type Configured struct {
	Settings Settings
	Locked   map[Key]bool
}

// rowId is the primary key of the one SystemSettings row, so a second row
// cannot exist.
var rowId = uuid.Nil

// Current returns the settings in force: what was saved through the API, for
// the keys the configuration leaves open, and the configured value for the
// rest.
func Current(ctx context.Context, client *ent.Client, configured Configured) (Settings, error) {
	saved, err := client.SystemSettings.Get(ctx, rowId)
	if ent.IsNotFound(err) {
		return configured.Settings, nil
	}
	if err != nil {
		return Settings{}, err
	}
	return withSaved(configured, saved), nil
}

func withSaved(configured Configured, saved *ent.SystemSettings) Settings {
	settings := configured.Settings
	locked := configured.Locked
	override(&settings.DefaultSystemPrompt, saved.DefaultSystemPrompt, locked[KeyDefaultSystemPrompt])
	override(&settings.PromptInjectionGuard, saved.PromptInjectionGuard, locked[KeyPromptInjectionGuard])
	return settings
}

func override[T any](setting *T, saved *T, locked bool) {
	if saved != nil && !locked {
		*setting = *saved
	}
}

// Changes holds the settings to change; nil fields stay as they are.
type Changes struct {
	DefaultSystemPrompt  *string
	PromptInjectionGuard *bool
}

// LockedError reports changes to settings the configuration file or the
// environment set, which the API cannot override.
type LockedError struct {
	Keys []Key
}

func (e *LockedError) Error() string {
	keys := make([]string, len(e.Keys))
	for i, key := range e.Keys {
		keys[i] = string(key)
	}
	return "set by the configuration file or the environment: " + strings.Join(keys, ", ")
}

// Update saves changes to the settings and returns the settings in force
// afterwards. It refuses, as a whole, changes that touch a locked setting.
func Update(ctx context.Context, client *ent.Client, configured Configured, changes Changes) (Settings, error) {
	if locked := lockedBy(configured, changes); len(locked) > 0 {
		return Settings{}, &LockedError{Keys: locked}
	}

	exists, err := client.SystemSettings.Query().Exist(ctx)
	if err != nil {
		return Settings{}, err
	}
	if exists {
		err = client.SystemSettings.UpdateOneID(rowId).
			SetNillableDefaultSystemPrompt(changes.DefaultSystemPrompt).
			SetNillablePromptInjectionGuard(changes.PromptInjectionGuard).
			Exec(ctx)
	} else {
		err = client.SystemSettings.Create().
			SetID(rowId).
			SetNillableDefaultSystemPrompt(changes.DefaultSystemPrompt).
			SetNillablePromptInjectionGuard(changes.PromptInjectionGuard).
			Exec(ctx)
	}
	if err != nil {
		return Settings{}, err
	}
	return Current(ctx, client, configured)
}

func lockedBy(configured Configured, changes Changes) []Key {
	changed := map[Key]bool{
		KeyDefaultSystemPrompt:  changes.DefaultSystemPrompt != nil,
		KeyPromptInjectionGuard: changes.PromptInjectionGuard != nil,
	}
	var locked []Key
	for _, key := range Keys {
		if changed[key] && configured.Locked[key] {
			locked = append(locked, key)
		}
	}
	return locked
}

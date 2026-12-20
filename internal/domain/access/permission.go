package access

import (
	"fmt"
	"slices"
	"strings"
)

// Permission lets a token read or write one resource, written
// "resource:action", such as "reports:write".
type Permission string

type Action string

const (
	ActionRead  Action = "read"
	ActionWrite Action = "write"
)

type Resource string

const (
	ResourceReports    Resource = "reports"
	ResourceReviews    Resource = "reviews"
	ResourceProviders  Resource = "providers"
	ResourceProfiles   Resource = "profiles"
	ResourceMcpServers Resource = "mcp_servers"
	ResourceWebhooks   Resource = "webhooks"
	ResourceTokens     Resource = "tokens"
	ResourceGroups     Resource = "groups"
	ResourceSettings   Resource = "settings"
)

// resources lists each resource with the actions it has: reviews are only
// ever written by moderation itself.
var resources = []struct {
	resource Resource
	writable bool
}{
	{ResourceReports, true},
	{ResourceReviews, false},
	{ResourceProviders, true},
	{ResourceProfiles, true},
	{ResourceMcpServers, true},
	{ResourceWebhooks, true},
	{ResourceTokens, true},
	{ResourceGroups, true},
	{ResourceSettings, true},
}

func NewPermission(resource Resource, action Action) Permission {
	return Permission(string(resource) + ":" + string(action))
}

func (p Permission) Resource() Resource {
	resource, _, _ := strings.Cut(string(p), ":")
	return Resource(resource)
}

func (p Permission) Action() Action {
	_, action, _ := strings.Cut(string(p), ":")
	return Action(action)
}

// AllPermissions lists every permission that exists, reads first.
func AllPermissions() []Permission {
	var permissions []Permission
	for _, entry := range resources {
		permissions = append(permissions, NewPermission(entry.resource, ActionRead))
	}
	for _, entry := range resources {
		if entry.writable {
			permissions = append(permissions, NewPermission(entry.resource, ActionWrite))
		}
	}
	return permissions
}

func (Permission) Values() []string {
	permissions := AllPermissions()
	values := make([]string, len(permissions))
	for i, permission := range permissions {
		values[i] = string(permission)
	}
	return values
}

func (p Permission) Validate() error {
	if !slices.Contains(AllPermissions(), p) {
		return fmt.Errorf("unknown permission %q", p)
	}
	return nil
}

// Permissions is what a group grants. Writing a resource includes reading it.
type Permissions []Permission

func (p Permissions) Validate() error {
	for _, permission := range p {
		if err := permission.Validate(); err != nil {
			return err
		}
	}
	return nil
}

func (p Permissions) Allows(required Permission) bool {
	if slices.Contains(p, required) {
		return true
	}
	return required.Action() == ActionRead && slices.Contains(p, NewPermission(required.Resource(), ActionWrite))
}

// Covers reports whether p allows everything other grants, which a token needs
// to hand other out: otherwise it could issue itself more than it has.
func (p Permissions) Covers(other Permissions) bool {
	for _, permission := range other {
		if !p.Allows(permission) {
			return false
		}
	}
	return true
}

func readsOnly() Permissions {
	var permissions Permissions
	for _, permission := range AllPermissions() {
		if permission.Action() == ActionRead {
			permissions = append(permissions, permission)
		}
	}
	return permissions
}

func everything() Permissions {
	var permissions Permissions
	for _, entry := range resources {
		action := ActionRead
		if entry.writable {
			action = ActionWrite
		}
		permissions = append(permissions, NewPermission(entry.resource, action))
	}
	return permissions
}

const (
	GroupAdministrator = "administrator"
	GroupModeration    = "moderation"
	GroupRead          = "read"
	GroupMaintenance   = "maintenance"
)

// BuiltinGroups are defined here rather than stored, so a resource added later
// reaches them without anyone editing them; their rows exist only for tokens to
// point to.
var BuiltinGroups = map[string]Permissions{
	GroupAdministrator: everything(),
	GroupModeration:    {NewPermission(ResourceReports, ActionWrite), NewPermission(ResourceReviews, ActionRead)},
	GroupRead:          readsOnly(),
	GroupMaintenance: append(Permissions{NewPermission(ResourceReports, ActionWrite), NewPermission(ResourceSettings, ActionWrite)},
		readsOnly()...),
}

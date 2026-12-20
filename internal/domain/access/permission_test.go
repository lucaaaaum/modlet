package access

import "testing"

func TestPermissionsAllows(t *testing.T) {
	granted := Permissions{"reports:write", "reviews:read"}
	tests := []struct {
		required Permission
		want     bool
	}{
		{"reports:write", true},
		{"reports:read", true},
		{"reviews:read", true},
		{"webhooks:read", false},
		{"tokens:write", false},
	}
	for _, test := range tests {
		if got := granted.Allows(test.required); got != test.want {
			t.Errorf("Allows(%s) = %v, want %v", test.required, got, test.want)
		}
	}
}

func TestPermissionsCovers(t *testing.T) {
	maintenance := BuiltinGroups[GroupMaintenance]
	tests := []struct {
		name  string
		other Permissions
		want  bool
	}{
		{"nothing", nil, true},
		{"its own reads", Permissions{"tokens:read", "reports:read"}, true},
		{"a write it has", Permissions{"settings:write"}, true},
		{"a write it lacks", Permissions{"tokens:write"}, false},
		{"the administrator's", BuiltinGroups[GroupAdministrator], false},
		{"the moderation's", BuiltinGroups[GroupModeration], true},
	}
	for _, test := range tests {
		if got := maintenance.Covers(test.other); got != test.want {
			t.Errorf("maintenance covers %s = %v, want %v", test.name, got, test.want)
		}
	}
}

func TestAdministratorCoversEveryPermission(t *testing.T) {
	if !BuiltinGroups[GroupAdministrator].Covers(AllPermissions()) {
		t.Error("the administrator lacks some permission")
	}
	if BuiltinGroups[GroupRead].Covers(Permissions{"reports:write"}) {
		t.Error("the read group can write")
	}
}

func TestPermissionValidate(t *testing.T) {
	for permission, valid := range map[Permission]bool{
		"reports:write": true,
		"reviews:read":  true,
		"reviews:write": false,
		"reports":       false,
		"secrets:read":  false,
	} {
		if err := permission.Validate(); (err == nil) != valid {
			t.Errorf("Validate(%s) = %v, want valid %v", permission, err, valid)
		}
	}
}

package schema

import "testing"

func TestNotAnId(t *testing.T) {
	tests := []struct {
		name  string
		valid bool
	}{
		{"forum", true},
		{"forum-019f3a1c", true},
		{"019f3a1c-6b2e-7c41-9a0e-2f8d5c7b1e04", false},
		{"019F3A1C-6B2E-7C41-9A0E-2F8D5C7B1E04", false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := notAnId(test.name); (err == nil) != test.valid {
				t.Errorf("notAnId(%q) = %v, want valid %t", test.name, err, test.valid)
			}
		})
	}
}

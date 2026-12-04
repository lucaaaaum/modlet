package config

import "testing"

func TestGetPortEnv(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		want    int
		wantErr bool
	}{
		{name: "unset falls back", value: "", want: 8080},
		{name: "valid port", value: "9000", want: 9000},
		{name: "lowest port", value: "1", want: 1},
		{name: "highest port", value: "65535", want: 65535},
		{name: "zero", value: "0", wantErr: true},
		{name: "above range", value: "65536", wantErr: true},
		{name: "not a number", value: "http", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("PORT", tt.value)
			got, err := getPortEnv("PORT", 8080)
			if (err != nil) != tt.wantErr {
				t.Fatalf("getPortEnv() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("getPortEnv() = %d, want %d", got, tt.want)
			}
		})
	}
}

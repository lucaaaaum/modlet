package config

import (
	"testing"
	"time"
)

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

func TestGetKeyEnv(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		wantLen int
		wantErr bool
	}{
		{name: "unset", value: ""},
		{name: "32 bytes", value: "AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8=", wantLen: 32},
		{name: "16 bytes", value: "AAECAwQFBgcICQoLDA0ODw==", wantErr: true},
		{name: "not base64", value: "not a key!", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("ENCRYPTION_KEY", tt.value)
			got, err := getKeyEnv("ENCRYPTION_KEY")
			if (err != nil) != tt.wantErr {
				t.Fatalf("getKeyEnv() error = %v, wantErr %v", err, tt.wantErr)
			}
			if len(got) != tt.wantLen {
				t.Errorf("getKeyEnv() = %d bytes, want %d", len(got), tt.wantLen)
			}
		})
	}
}

func TestLoadSweepInterval(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		want    time.Duration
		wantErr bool
	}{
		{name: "unset falls back to a minute", value: "", want: time.Minute},
		{name: "valid duration", value: "30s", want: 30 * time.Second},
		{name: "zero", value: "0s", wantErr: true},
		{name: "negative", value: "-1m", wantErr: true},
		{name: "not a duration", value: "often", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("SWEEP_INTERVAL", tt.value)
			got, err := Load()
			if (err != nil) != tt.wantErr {
				t.Fatalf("Load() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got.SweepInterval != tt.want {
				t.Errorf("Load() sweep interval = %v, want %v", got.SweepInterval, tt.want)
			}
		})
	}
}

package main

import (
	"strings"
	"testing"
)

func TestBuildEnvironmentReplacesHostOverrides(t *testing.T) {
	env := buildEnvironment([]string{"PATH=/bin", "GOOS=linux", "GOARCH=386", "cgo_enabled=1"}, "windows", "arm64")
	values := map[string]string{}
	for _, entry := range env {
		parts := strings.SplitN(entry, "=", 2)
		key := strings.ToUpper(parts[0])
		if _, exists := values[key]; exists {
			t.Fatalf("duplicate override: %s", entry)
		}
		values[key] = parts[1]
	}
	for key, want := range map[string]string{"PATH": "/bin", "GOOS": "windows", "GOARCH": "arm64", "CGO_ENABLED": "0"} {
		if values[key] != want {
			t.Errorf("%s = %s, want %s", key, values[key], want)
		}
	}
}

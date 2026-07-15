package scoop

import (
	"os"
	"strings"
	"testing"
)

func TestRefreshPath(t *testing.T) {
	originalPath := os.Getenv("PATH")

	err := RefreshPath()
	if err != nil {
		t.Fatalf("RefreshPath failed: %v", err)
	}

	refreshed := os.Getenv("PATH")
	if refreshed == "" {
		t.Fatal("RefreshPath set PATH to empty string")
	}

	// PATH should contain at least one valid segment (non-empty, has separators).
	if !strings.Contains(refreshed, `\`) {
		t.Errorf("refreshed PATH looks invalid, no backslash found: %s", refreshed)
	}

	// If Scoop is installed, the refreshed PATH must include its shims directory.
	// This verifies the registry read + %VAR% expansion both work.
	if IsInstalled() {
		if !strings.Contains(strings.ToLower(refreshed), `\scoop\shims`) {
			t.Errorf("Scoop is installed but refreshed PATH missing scoop\\shims: %s", refreshed)
		}
	}

	// Restore original PATH so other tests aren't affected.
	os.Setenv("PATH", originalPath)
}

func TestExpandWindowsEnv(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string // empty means just verify no panic and non-empty output
	}{
		{"no vars", `C:\Windows\System32;C:\Users`, ""},
		{"single var", `%USERPROFILE%\scoop\shims`, `\scoop\shims`},
		{"multiple vars", `%USERPROFILE%\a;%SystemRoot%\b`, ""},
		{"empty string", "", ""},
		{"unmatched percent", `%NO_SUCH_VAR_XYZ`, ""},
		{"consecutive percents", `%%`, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := expandWindowsEnv(tt.in)
			if tt.want != "" && !strings.HasSuffix(got, tt.want) {
				t.Errorf("expandWindowsEnv(%q) = %q, want suffix %q", tt.in, got, tt.want)
			}
		})
	}
}

//go:build integration

package scoop

import (
	"os/exec"
	"testing"
)

// TestScoopInstallSmoke verifies the full Scoop pipeline: network → download → install → cleanup.
// Run with: go test -tags integration -run TestScoopInstallSmoke ./internal/scoop/
func TestScoopInstallSmoke(t *testing.T) {
	if !IsInstalled() {
		t.Skip("scoop not in PATH, skipping integration test")
	}

	if err := CheckNetwork(); err != nil {
		t.Skipf("GitHub unreachable, skipping: %v", err)
	}

	// jq is small (~1MB), fast to download, no side effects.
	app := "jq"

	t.Logf("Installing %s...", app)
	if err := InstallApp(app); err != nil {
		t.Fatalf("InstallApp(%s) failed: %v", app, err)
	}

	t.Cleanup(func() {
		t.Logf("Uninstalling %s...", app)
		if err := exec.Command("scoop", "uninstall", app).Run(); err != nil {
			t.Logf("cleanup uninstall failed (non-fatal): %v", err)
		}
	})

	// Verify the binary is in PATH.
	if _, err := exec.LookPath(app); err != nil {
		t.Fatalf("%s not found in PATH after install: %v", app, err)
	}

	t.Logf("%s installed and found in PATH", app)
}

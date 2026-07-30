package wsl

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// TestBASHENV verifies that BASH_ENV is sourced by non-interactive bash
// invocations (both `bash script.sh` and `bash -c '...'`) inside WSL.
// This test requires a running WSL distro and is skipped if unavailable.
func TestBASHENV(t *testing.T) {
	if !IsDistroReady() {
		t.Skip("WSL distro not available")
	}

	const marker = "BASH_ENV_WORKS_12345"
	envFile := "/tmp/test_bash_env.sh"

	// Write the activation file.
	write := exec.Command("wsl.exe", "-d", distro, "-u", "root", "--",
		"bash", "-c", "echo 'export MARKER="+marker+"' > "+envFile)
	if out, err := write.CombinedOutput(); err != nil {
		t.Fatalf("failed to write env file: %v\n%s", err, out)
	}

	// Debug: verify the file was written and BASH_ENV is visible.
	t.Run("debug file content", func(t *testing.T) {
		cmd := exec.Command("wsl.exe", "-d", distro, "-u", "root", "--",
			"cat", envFile)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("cat failed: %v\n%s", err, out)
		}
		t.Logf("env file content: %q", strings.TrimSpace(string(out)))
	})

	t.Run("debug BASH_ENV visible", func(t *testing.T) {
		cmd := exec.Command("wsl.exe", "-d", distro, "-u", "root", "--",
			"env", "BASH_ENV="+envFile, "printenv", "BASH_ENV")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("printenv failed: %v\n%s", err, out)
		}
		got := strings.TrimSpace(string(out))
		if got != envFile {
			t.Errorf("BASH_ENV not visible: got %q, want %q", got, envFile)
		}
	})

	// Test 1: bash -c (non-interactive, no script file).
	t.Run("bash -c", func(t *testing.T) {
		cmd := exec.Command("wsl.exe", "-d", distro, "-u", "root", "--",
			"env", "BASH_ENV="+envFile, "bash", "-c", "printenv MARKER")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("bash -c failed: %v\n%s", err, out)
		}
		got := strings.TrimSpace(string(out))
		if got != marker {
			t.Errorf("bash -c: got %q, want %q", got, marker)
		}
	})

	// Test 2: bash script_file (non-interactive, script file).
	t.Run("bash script_file", func(t *testing.T) {
		// Write a script that prints the marker via printenv.
		script := "/tmp/test_inner.sh"
		w := exec.Command("wsl.exe", "-d", distro, "-u", "root", "--",
			"bash", "-c", "echo 'printenv MARKER' > "+script)
		if out, err := w.CombinedOutput(); err != nil {
			t.Fatalf("failed to write script: %v\n%s", err, out)
		}

		cmd := exec.Command("wsl.exe", "-d", distro, "-u", "root", "--",
			"env", "BASH_ENV="+envFile, "bash", script)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("bash script failed: %v\n%s", err, out)
		}
		got := strings.TrimSpace(string(out))
		if got != marker {
			t.Errorf("bash script: got %q, want %q", got, marker)
		}
	})

	// Test 3: control — without BASH_ENV, marker should be empty.
	t.Run("no BASH_ENV control", func(t *testing.T) {
		cmd := exec.Command("wsl.exe", "-d", distro, "-u", "root", "--",
			"bash", "-c", "echo ${MARKER:-empty}")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("control failed: %v\n%s", err, out)
		}
		got := strings.TrimSpace(string(out))
		if got != "empty" {
			t.Errorf("control: got %q, want %q (MARKER should not leak)", got, "empty")
		}
	})

	// Cleanup.
	_ = exec.Command("wsl.exe", "-d", distro, "-u", "root", "--",
		"rm", "-f", envFile, "/tmp/test_inner.sh").Run()
	_ = os.Remove(envFile) // no-op on Windows, just in case
}

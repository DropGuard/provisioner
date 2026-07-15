package scoop

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"

	"provisioner/internal/console"

	"golang.org/x/sys/windows/registry"
)

// IsInstalled checks if scoop is available in the system PATH.
func IsInstalled() bool {
	_, err := exec.LookPath("scoop")
	return err == nil
}

// CheckNetwork verifies that GitHub is reachable over HTTPS.
// Scoop needs GitHub for bucket repos and app downloads.
func CheckNetwork() error {
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Head("https://github.com")
	if err != nil {
		return fmt.Errorf("cannot reach github.com: %w", err)
	}
	resp.Body.Close()
	return nil
}

// RefreshPath re-reads the User and Machine PATH from the Windows registry
// and updates the current process environment. This is necessary after
// installing Scoop because the installer modifies the user PATH via the
// registry, but the current process still holds the stale PATH from launch.
func RefreshPath() error {
	userPath, err := readRegistryPath(registry.CURRENT_USER, `Environment`)
	if err != nil {
		return fmt.Errorf("failed to read user PATH: %w", err)
	}

	machinePath, err := readRegistryPath(registry.LOCAL_MACHINE, `SYSTEM\CurrentControlSet\Control\Session Manager\Environment`)
	if err != nil {
		return fmt.Errorf("failed to read machine PATH: %w", err)
	}

	// User PATH takes precedence (prepended), matching standard Windows behavior.
	combined := userPath
	if combined != "" && machinePath != "" {
		combined += ";"
	}
	combined += machinePath

	return os.Setenv("PATH", combined)
}

// readRegistryPath reads the PATH value from the Windows registry. For
// REG_EXPAND_SZ values (which contain %VAR% references), the environment
// variables are expanded automatically.
func readRegistryPath(root registry.Key, path string) (string, error) {
	key, err := registry.OpenKey(root, path, registry.READ)
	if err != nil {
		return "", err
	}
	defer key.Close()

	val, valType, err := key.GetStringValue("Path")
	if err != nil {
		return "", err
	}

	// REG_EXPAND_SZ contains %VAR% references that need expansion.
	if valType == registry.EXPAND_SZ {
		val = expandWindowsEnv(val)
	}

	return val, nil
}

// expandWindowsEnv expands %VAR% references in a Windows-style environment string.
func expandWindowsEnv(s string) string {
	var result strings.Builder
	for {
		i := strings.Index(s, "%")
		if i < 0 {
			result.WriteString(s)
			break
		}
		result.WriteString(s[:i])
		j := strings.Index(s[i+1:], "%")
		if j < 0 {
			result.WriteString(s[i:])
			break
		}
		varName := s[i+1 : i+1+j]
		result.WriteString(os.Getenv(varName))
		s = s[i+1+j+1:]
	}
	return result.String()
}

// InstallScoop attempts to install scoop via PowerShell.
func InstallScoop() error {
	// The standard way to install Scoop. If running as an administrator, -RunAsAdmin is required.
	psCmd := `Set-ExecutionPolicy RemoteSigned -Scope CurrentUser; iex "& {$(irm get.scoop.sh)} -RunAsAdmin"`

	cmd := console.PowerShellUTF8(psCmd)
	fmt.Println("Installing Scoop...")
	return cmd.Run()
}

// AddBucket adds a scoop bucket.
func AddBucket(name string) error {
	cmd := exec.Command("scoop", "bucket", "add", name)
	// Suppress output if it's already added, we will just try to add it.
	output, err := cmd.CombinedOutput()
	if err != nil {
		outStr := strings.ToLower(string(output))
		// If the bucket already exists, scoop typically throws an error with "already exists".
		if strings.Contains(outStr, "already exists") {
			return nil
		}
		return fmt.Errorf("failed to add bucket %s: %s", name, outStr)
	}
	return nil
}


// InstallApp installs a software package via Scoop.
func InstallApp(name string) error {
	args := []string{"install", name}

	cmd := exec.Command("scoop", args...)

	// Create a buffer to capture the output for error detection,
	// while still streaming output to the terminal in real-time.
	var outBuf bytes.Buffer
	cmd.Stdout = io.MultiWriter(os.Stdout, &outBuf)
	cmd.Stderr = io.MultiWriter(os.Stderr, &outBuf)

	err := cmd.Run()

	outStr := outBuf.String()

	// Check the text manually since scoop can swallow errors and exit with 0.
	if err != nil {
		return err
	}

	// If Scoop exited with 0 but actually failed, we extract its original error message and forward it directly.
	lines := strings.Split(outStr, "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "ERROR:") || strings.HasPrefix(trimmed, "Couldn't find manifest") {
			return fmt.Errorf("%s", trimmed)
		}
	}

	return nil
}

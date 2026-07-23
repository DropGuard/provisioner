package main

import (
	"bufio"
	"fmt"
	"os"

	"provisioner"
	"provisioner/internal/config"
	"provisioner/internal/console"
	"provisioner/internal/scoop"
	"provisioner/internal/wsl"

	"github.com/spf13/cobra"
	"golang.org/x/sys/windows/registry"
)

var Version = "dev"

var rootCmd = &cobra.Command{
	Use:           "provisioner",
	Short:         "Windows App Provisioning Tool",
	Long:          "Automatically installs Scoop, configures environment settings, adds buckets, and provisions configured apps.",
	Version:       Version,
	SilenceUsage:  true,
	SilenceErrors: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runProvisioner()
	},
}

func runProvisioner() error {
	fmt.Println("== Windows Provisioning Tool ==")

	// Precondition: UAC must still be enabled. The user-creation phase
	// (user.exe) should never disable it; if it's off, something went wrong
	// and we refuse to proceed in a weakened security state.
	if err := assertUACEnabled(); err != nil {
		return fmt.Errorf("precondition failed: %w", err)
	}

	fmt.Println("Loading embedded configuration...")
	cfg, err := config.LoadBytes(provisioner.EmbeddedConfig)

	if err != nil {
		return fmt.Errorf("failed to load configuration: %w", err)
	}

	fmt.Printf("Loaded configured apps: %d\n", len(cfg.Apps))
	fmt.Println("--------------------------------")

	// Phase 0: Run Setup Commands
	if len(cfg.SetupCommands) > 0 {
		fmt.Printf("Running %d setup commands...\n", len(cfg.SetupCommands))
		for _, cmdStr := range cfg.SetupCommands {
			fmt.Printf(" -> Executing: %s\n", cmdStr)
			if err := console.PowerShellUTF8(cmdStr).Run(); err != nil {
				fmt.Printf(" -> [WARN] Setup command failed: %v\n", err)
			}
		}
		fmt.Println("--------------------------------")
	}

	// Phase 1: Check and Install Scoop
	if !scoop.IsInstalled() {
		fmt.Println("Scoop is not installed. Attempting to install...")
		if err := scoop.InstallScoop(); err != nil {
			return fmt.Errorf("failed to install Scoop: %w", err)
		}
		fmt.Println("Scoop installed successfully!")

		// The Scoop installer modifies PATH in the registry, but our process
		// still holds the stale PATH from launch. Refresh it so subsequent
		// exec.Command("scoop", ...) calls can find the binary.
		fmt.Println("Refreshing environment PATH...")
		if err := scoop.RefreshPath(); err != nil {
			return fmt.Errorf("failed to refresh PATH: %w; you may need to restart your terminal and run provisioner again", err)
		}
	} else {
		fmt.Println("Scoop is already installed.")
	}

	fmt.Println("--------------------------------")

	// Phase 1.5: Verify network connectivity to GitHub
	fmt.Println("Checking network connectivity to GitHub...")
	if err := scoop.CheckNetwork(); err != nil {
		return fmt.Errorf("network check failed: %w; Scoop needs GitHub to download apps", err)
	}
	fmt.Println("Network OK.")

	fmt.Println("--------------------------------")

	// Phase 2: Add buckets
	buckets := make(map[string]struct{})
	for _, app := range cfg.Apps {
		if app.Bucket != "" && app.Bucket != "main" {
			buckets[app.Bucket] = struct{}{}
		}
	}

	if len(buckets) > 0 {
		fmt.Printf("Adding required buckets (%d)...\n", len(buckets))
		for b := range buckets {
			fmt.Printf(" -> Adding bucket: %s\n", b)
			if err := scoop.AddBucket(b); err != nil {
				fmt.Printf(" -> [WARN] Failed to add bucket %s: %v\n", b, err)
			}
		}
		fmt.Println("--------------------------------")
	}

	// Phase 3: Install Scoop apps
	fmt.Printf("Installing %d Scoop apps...\n", len(cfg.Apps))
	for _, app := range cfg.Apps {
		fmt.Printf(" -> Processing %s...\n", app.Name)
		if err := scoop.InstallApp(app.Name); err != nil {
			fmt.Printf("    [ERROR] Failed to install %s: %v\n", app.Name, err)
			continue
		}

		fmt.Printf("    [OK] Successfully installed %s.\n", app.Name)
		if !app.DesktopShortcut {
			continue
		}

		fmt.Printf("    Creating desktop shortcut for %s...\n", app.Name)
		if err := scoop.CreateDesktopShortcut(app.Name); err != nil {
			fmt.Printf("    [WARN] Failed to create desktop shortcut for %s: %v\n", app.Name, err)
		}
	}

	fmt.Println("--------------------------------")

	// Phase 4: Run Post-Setup Commands
	if len(cfg.PostSetupCommands) > 0 {
		fmt.Printf("Running %d post-setup commands...\n", len(cfg.PostSetupCommands))
		for _, cmdStr := range cfg.PostSetupCommands {
			fmt.Printf(" -> Executing: %s\n", cmdStr)
			if err := console.PowerShellUTF8(cmdStr).Run(); err != nil {
				fmt.Printf(" -> [WARN] Post-setup command failed: %v\n", err)
			}
		}
		fmt.Println("--------------------------------")
	}

	// Phase 5: WSL Provisioning
	fmt.Println("Checking WSL status...")
	wsl.PrintStatus()

	if wsl.IsDistroReady() {
		fmt.Println("Running WSL provisioning...")
		if err := wsl.Provision(wsl.DefaultUser()); err != nil {
			fmt.Printf("[WARN] WSL provisioning failed: %v\n", err)
		} else {
			fmt.Println("[OK] WSL provisioning complete.")
		}
	} else {
		fmt.Println("Installing WSL (this requires a reboot afterwards)...")
		if err := wsl.Install(); err != nil {
			fmt.Printf("[WARN] WSL installation failed: %v\n", err)
		} else {
			fmt.Println("[OK] WSL installed. Please reboot, then run provisioner again to complete WSL setup.")
		}
	}

	fmt.Println("--------------------------------")
	fmt.Println("Provisioning complete!")
	return nil
}

// assertUACEnabled verifies that UAC (EnableLUA) is still turned on.
func assertUACEnabled() error {
	const keyPath = `SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\System`
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, keyPath, registry.READ)
	if err != nil {
		return fmt.Errorf("cannot open registry key %s: %w", keyPath, err)
	}
	defer k.Close()

	val, _, err := k.GetIntegerValue("EnableLUA")
	if err != nil {
		return fmt.Errorf("cannot read EnableLUA: %w", err)
	}
	if val != 1 {
		return fmt.Errorf("UAC is disabled (EnableLUA=%d); expected 1", val)
	}
	return nil
}

func waitAndExit(code int) {
	fmt.Println("\nPress Enter to exit...")
	bufio.NewReader(os.Stdin).ReadBytes('\n')
	os.Exit(code)
}

func main() {
	console.SetUTF8()
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		waitAndExit(1)
	}
	waitAndExit(0)
}

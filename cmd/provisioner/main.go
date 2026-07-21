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
)

var Version = "dev"

var rootCmd = &cobra.Command{
	Use:     "provisioner",
	Short:   "Windows App Provisioning Tool",
	Long:    "Automatically installs Scoop, configures environment settings, adds buckets, and provisions configured apps.",
	Version: Version,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runProvisioner()
	},
}

func runProvisioner() error {
	fmt.Println("== Windows Provisioning Tool ==")

	fmt.Println("Loading embedded configuration...")
	cfg, err := config.LoadBytes(provisioner.EmbeddedConfig)

	if err != nil {
		fmt.Printf("Failed to load configuration: %v\n", err)
		waitAndExit(1)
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
			fmt.Printf("Failed to install Scoop: %v\n", err)
			waitAndExit(1)
		}
		fmt.Println("Scoop installed successfully!")

		// The Scoop installer modifies PATH in the registry, but our process
		// still holds the stale PATH from launch. Refresh it so subsequent
		// exec.Command("scoop", ...) calls can find the binary.
		fmt.Println("Refreshing environment PATH...")
		if err := scoop.RefreshPath(); err != nil {
			fmt.Printf("Warning: Failed to refresh PATH: %v\n", err)
			fmt.Println("You may need to restart your terminal and run provisioner again.")
			waitAndExit(1)
		}
	} else {
		fmt.Println("Scoop is already installed.")
	}

	fmt.Println("--------------------------------")

	// Phase 1.5: Verify network connectivity to GitHub
	fmt.Println("Checking network connectivity to GitHub...")
	if err := scoop.CheckNetwork(); err != nil {
		fmt.Printf("Network check failed: %v\n", err)
		fmt.Println("Scoop needs GitHub to download apps. Please check your network and try again.")
		waitAndExit(1)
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
	waitAndExit(0)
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
		os.Exit(1)
	}
}

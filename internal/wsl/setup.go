package wsl

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"
)

const brewPrefix = "/home/linuxbrew/.linuxbrew"

// userEnvPrefix activates Homebrew and mise shims. Each wsl.exe call is a fresh
// non-interactive shell that does not source .bashrc, so tool commands needing
// brew/mise on PATH must prepend this.
const userEnvPrefix = `eval "$(/home/linuxbrew/.linuxbrew/bin/brew shellenv)" && eval "$($HOME/.local/bin/mise activate bash)" && `

// DefaultUser returns the WSL user to provision, honoring WSL_USERNAME and
// falling back to "dailyuser" (matching the previous script's behavior).
func DefaultUser() string {
	if u := os.Getenv("WSL_USERNAME"); u != "" {
		return u
	}
	return "dailyuser"
}

// Provision runs the full in-WSL provisioning sequence from the Windows side.
// Every action is executed by piping commands into the distro via wsl.exe, so
// no separate Linux binary or cross-compilation is required. The work is split
// into a root phase (system-level) and a user phase (developer tooling owned by
// the daily user).
func Provision(user string) error {
	if err := provisionRoot(user); err != nil {
		return err
	}
	return provisionUser(user)
}

// step runs one independent install step. A failure is logged and skipped so a
// single broken tool can't abort the rest. Foundational steps are called
// directly (and propagate errors) instead of through step.
func step(desc string, fn func() error) {
	fmt.Printf("[*] %s\n", desc)
	if err := fn(); err != nil {
		fmt.Printf("    [WARN] %s - failed (continuing): %v\n", desc, err)
	}
}

func provisionRoot(user string) error {
	fmt.Println("== WSL Provisioning (root phase) ==")

	// Create the daily user (OOBE was skipped via --no-launch).
	fmt.Printf("[*] Ensuring user '%s' exists...\n", user)
	if err := runRoot(fmt.Sprintf(
		"id %s &>/dev/null || useradd -m -s /bin/bash %s", user, user)); err != nil {
		return fmt.Errorf("create user: %w", err)
	}

	// Base packages. procps and file are hard requirements of Homebrew on Linux.
	fmt.Println("[*] Installing base packages...")
	if err := runRoot("apt-get update -qq && apt-get install -y -qq " +
		"build-essential procps curl file git unzip zip " +
		"ripgrep eza docker.io protobuf-compiler > /dev/null"); err != nil {
		return fmt.Errorf("base packages: %w", err)
	}

	// gh (GitHub CLI).
	fmt.Println("[*] Installing GitHub CLI...")
	if err := installGH(); err != nil {
		return fmt.Errorf("github cli: %w", err)
	}

	// cc-switch: independent tool, tolerate failure.
	step("Installing cc-switch", installCCSwitch)

	// Docker: allow non-root usage.
	if err := runRoot("usermod -aG docker " + user); err != nil {
		return fmt.Errorf("add user to docker group: %w", err)
	}

	// wsl.conf: set the default user and auto-start docker on boot. The [user]
	// section is required because OOBE (which normally sets it) was skipped;
	// without it, interactive wsl.exe sessions would land as root.
	fmt.Println("[*] Configuring /etc/wsl.conf...")
	conf := fmt.Sprintf("cat > /etc/wsl.conf << 'WSLCONF'\n"+
		"[user]\ndefault = %s\n\n[boot]\ncommand = service docker start\nWSLCONF", user)
	if err := runRoot(conf); err != nil {
		return fmt.Errorf("write wsl.conf: %w", err)
	}

	// Prepare the Homebrew prefix (brew refuses to run as root).
	fmt.Println("[*] Preparing Homebrew prefix...")
	if err := runRoot(fmt.Sprintf(
		"mkdir -p %s && chown -R %s:%s /home/linuxbrew", brewPrefix, user, user)); err != nil {
		return fmt.Errorf("prepare brew prefix: %w", err)
	}

	return nil
}

func provisionUser(user string) error {
	fmt.Println("== WSL Provisioning (user phase) ==")

	// Homebrew (foundational; brew is trusted, no fallback).
	fmt.Println("[*] Installing Homebrew...")
	if err := run(user,
		`NONINTERACTIVE=1 /bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"`); err != nil {
		return fmt.Errorf("install homebrew: %w", err)
	}

	// mise (foundational).
	fmt.Println("[*] Installing mise...")
	if err := run(user, "curl -fsSL https://mise.run | sh"); err != nil {
		return fmt.Errorf("install mise: %w", err)
	}

	// Independent installs: each tolerates its own failure.
	step("Installing brew packages (yazi, tokei)", func() error {
		return run(user, userEnvPrefix+"brew install yazi tokei")
	})

	step("Installing language runtimes & tools via mise", func() error {
		return run(user, userEnvPrefix+"mise use --global "+
			"node@lts python@latest go@latest rust@stable java@latest "+
			"bun@latest pnpm@latest maven@latest uv@latest ruff@latest")
	})

	step("Installing npm globals (gitnexus, reasonix)", func() error {
		return run(user, userEnvPrefix+"npm install -g gitnexus reasonix")
	})

	step("Setting up gitnexus", func() error {
		return run(user, userEnvPrefix+"npx --yes gitnexus setup")
	})

	step("Installing opencode", func() error {
		return run(user, "curl -fsSL https://opencode.ai/install | bash")
	})

	step("Installing Claude Code", func() error {
		return run(user, "curl -fsSL https://claude.ai/install.sh | bash")
	})

	// Shell activation for interactive sessions (idempotent).
	fmt.Println("[*] Writing shell activation to .bashrc...")
	activation := `grep -q 'brew shellenv' "$HOME/.bashrc" 2>/dev/null || ` +
		`echo 'eval "$(/home/linuxbrew/.linuxbrew/bin/brew shellenv)"' >> "$HOME/.bashrc"` + "\n" +
		`grep -q 'mise activate' "$HOME/.bashrc" 2>/dev/null || ` +
		`echo 'eval "$($HOME/.local/bin/mise activate bash)"' >> "$HOME/.bashrc"`
	if err := run(user, activation); err != nil {
		return fmt.Errorf("write shell activation: %w", err)
	}

	fmt.Println("[*] User phase complete.")
	return nil
}

func installGH() error {
	if err := runRoot("curl -fsSL https://cli.github.com/packages/githubcli-archive-keyring.gpg " +
		"| dd of=/usr/share/keyrings/githubcli-archive-keyring.gpg 2>/dev/null"); err != nil {
		return err
	}
	if err := runRoot(`echo "deb [arch=$(dpkg --print-architecture) signed-by=/usr/share/keyrings/githubcli-archive-keyring.gpg] https://cli.github.com/packages stable main" > /etc/apt/sources.list.d/github-cli.list`); err != nil {
		return err
	}
	return runRoot("apt-get update -qq && apt-get install -y -qq gh > /dev/null")
}

func installCCSwitch() error {
	arch, err := ccSwitchArch()
	if err != nil {
		return err
	}
	url, err := latestReleaseAsset("farion1231/cc-switch", "Linux-"+arch+".deb")
	if err != nil {
		return err
	}
	return runRoot(fmt.Sprintf(
		"curl -fsSL '%s' -o /tmp/cc-switch.deb && "+
			"apt install -y -qq /tmp/cc-switch.deb > /dev/null && "+
			"rm -f /tmp/cc-switch.deb", url))
}

// ccSwitchArch maps the distro's Debian architecture to cc-switch's asset naming.
func ccSwitchArch() (string, error) {
	out, err := exec.Command("wsl.exe", "-d", distro, "-u", "root", "--",
		"dpkg", "--print-architecture").Output()
	if err != nil {
		return "", fmt.Errorf("detect architecture: %w", err)
	}
	switch arch := strings.TrimSpace(string(out)); arch {
	case "amd64":
		return "x86_64", nil
	case "arm64":
		return "arm64", nil
	default:
		return "", fmt.Errorf("unsupported architecture: %s", arch)
	}
}

type releaseAsset struct {
	BrowserDownloadURL string `json:"browser_download_url"`
}

type githubRelease struct {
	Assets []releaseAsset `json:"assets"`
}

// latestReleaseAsset queries the GitHub API for the latest release of repo and
// returns the download URL of the first asset whose name ends with suffix.
func latestReleaseAsset(repo, suffix string) (string, error) {
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Get("https://api.github.com/repos/" + repo + "/releases/latest")
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("github api: %s", resp.Status)
	}
	var rel githubRelease
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return "", err
	}
	for _, a := range rel.Assets {
		if strings.HasSuffix(a.BrowserDownloadURL, suffix) {
			return a.BrowserDownloadURL, nil
		}
	}
	return "", fmt.Errorf("no release asset matching %q", suffix)
}

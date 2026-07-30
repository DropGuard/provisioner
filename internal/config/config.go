package config

// App represents a single piece of software to be installed via Scoop.
type App struct {
	Name            string
	Bucket          string
	DesktopShortcut bool
}

// Config represents the application configuration.
type Config struct {
	SetupCommands     []string
	PostSetupCommands []string
	Apps              []App
}

// Default returns the hardcoded provisioning configuration.
func Default() *Config {
	return &Config{
		Apps: []App{
			// system / utilities
			{Name: "git"},
			{Name: "7zip"},
			{Name: "pwsh"},
			{Name: "windows-terminal", Bucket: "extras", DesktopShortcut: true},
			{Name: "k-lite-codec-pack-basic-np", Bucket: "extras"},
			{Name: "diskgenius", Bucket: "extras", DesktopShortcut: true},
			{Name: "everything", Bucket: "extras", DesktopShortcut: true},

			// daily apps
			{Name: "Readest", Bucket: "extras", DesktopShortcut: true},
			{Name: "googlechrome", Bucket: "extras", DesktopShortcut: true},
			{Name: "firefox", Bucket: "extras", DesktopShortcut: true},
			{Name: "obsidian", Bucket: "extras", DesktopShortcut: true},
			{Name: "localsend", Bucket: "extras", DesktopShortcut: true},
			{Name: "enpass", Bucket: "extras"},
			{Name: "windowsdesktop-runtime-lts", Bucket: "extras"},
			{Name: "stranslate", Bucket: "extras", DesktopShortcut: true},

			// dev tools (Windows-side, needed by IDEs or Windows targets)
			{Name: "rustup"},
			{Name: "flutter"},
			{Name: "ripgrep"},

			// IDEs & AI tools
			{Name: "zed", DesktopShortcut: true},
			{Name: "vscode", Bucket: "extras", DesktopShortcut: true},
			{Name: "idea", Bucket: "extras", DesktopShortcut: true},
		},
		PostSetupCommands: []string{
			`reg import "$env:USERPROFILE\scoop\apps\windows-terminal\current\install-context.reg"`,
		},
	}
}

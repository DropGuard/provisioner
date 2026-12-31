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
			{Name: "ripgrep"},

			// IDEs & AI tools
			{Name: "zed", DesktopShortcut: true},
			{Name: "vscode", Bucket: "extras", DesktopShortcut: true},
			{Name: "idea", Bucket: "extras", DesktopShortcut: true},
		},
		PostSetupCommands: []string{
			`reg import "$env:USERPROFILE\scoop\apps\windows-terminal\current\install-context.reg"`,
			// Scoop's portable Windows Terminal keeps its settings in Scoop's
			// persist dir. Write the minimal config unconditionally; subsequent
			// customisation is the user's (or their agent's) business.
			`$p = "$env:USERPROFILE\scoop\persist\windows-terminal\settings\settings.json"; ` +
				`New-Item -ItemType Directory -Force (Split-Path $p) | Out-Null; ` +
				`[IO.File]::WriteAllText($p, '{"$help":"https://aka.ms/terminal-documentation","$schema":"https://aka.ms/terminal-profiles-schema","defaultProfile":"{574e775e-4f2a-5b96-ac1e-a2962a402336}","profiles":{"defaults":{},"list":[{"commandline":"%USERPROFILE%\\scoop\\shims\\pwsh.exe","guid":"{574e775e-4f2a-5b96-ac1e-a2962a402336}","hidden":false,"name":"PowerShell 7"}]}}')`,
			// WinRust replaces shell components and its installer must be run
			// manually as administrator, so only drop the latest exe into Downloads.
			`$ProgressPreference='SilentlyContinue'; ` +
				`Invoke-WebRequest -Uri 'https://github.com/HuhDept/WinRust/releases/latest/download/WinRust.exe' -OutFile "$env:USERPROFILE\Downloads\WinRust.exe"; ` +
				`Write-Host "WinRust.exe saved to $env:USERPROFILE\Downloads\WinRust.exe (run it as administrator to install)"`,
		},
	}
}

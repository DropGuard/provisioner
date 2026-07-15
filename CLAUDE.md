# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

A Windows system provisioning tool that automates fresh machine setup. It ships as two separate binaries executed in sequence:

1. **`user.exe`** — Creates a "DailyUser" local administrator account via Win32 APIs (`netapi32.dll`).
2. **`provisioner.exe`** — Installs Scoop, adds buckets, installs apps from `config.yaml`, and creates desktop shortcuts.

The two-phase design exists because user creation requires logging off the built-in Administrator before app installation can proceed under the new account.

**Target scope:** personal, single-user Windows machines for day-to-day use — NOT domain-joined or shared/enterprise fleets. Within that scope these choices are intentional:
- The `DailyUser` account is created with an **empty password**.
- Its password is set to **never expire** via `UF_DONT_EXPIRE_PASSWD` (see `cmd/user/main.go`, set both at `NetUserAdd` time and reinforced idempotently by `ensurePasswordNeverExpires`).

Do not "harden" these away without first changing the stated scope.

## Build & Development Commands

| Command | What it does |
|---|---|
| `make build` | Compiles both binaries to `bin/` |
| `make test` | Runs `go test ./...` |
| `make lint` | Runs `gofmt -w .` then `go vet ./...` |
| `make fmt` | Formats code only |
| `make vet` | Vet only |
| `make clean` | Removes `bin/` |
| `make install-user` | Builds and runs `bin/user.exe` |
| `make install-apps` | Builds and runs `bin/provisioner.exe` |

Version is injected at build time via `-ldflags -X main.Version=$(VERSION)` where `VERSION` comes from `git describe --tags --always --dirty`.

## Architecture

**Two binaries, shared internal packages:**

```
cmd/provisioner/main.go   — CLI entry point for app installation (uses Cobra)
cmd/user/main.go          — CLI entry point for user creation (uses Win32 syscalls)
embed.go                  — go:embed bakes config.yaml into the provisioner binary
internal/config/config.go — YAML parser with KnownFields(true) to reject unknown fields
internal/scoop/scoop.go   — Scoop install, bucket add, PATH refresh from registry
internal/scoop/shortcut.go — Desktop shortcut creation from Scoop manifests
```

`internal/` packages are not importable externally. The `config.yaml` at the repo root is embedded at compile time via `//go:embed` in `embed.go`.

## Configuration

`config.yaml` structure:
- `apps[]` — list of `{name, bucket?, desktop_shortcut?}` (bucket defaults to `"main"`)
- `setup_commands[]` — shell commands run before provisioning
- `post_setup_commands[]` — shell commands run after provisioning

The config parser uses `KnownFields(true)`, so any unrecognized key in `config.yaml` will cause a runtime error.

## Testing

- `make test` runs all tests. Tests are Windows-specific (Win32 API calls, Scoop interaction).
- `cmd/user/user_test.go` is CI-only (guarded by `os.Getenv("CI")` check) and creates/cleans up a test user via `NetUserAdd`/`NetUserDel`.
- `internal/scoop/shortcut_test.go` skips if Scoop is not in PATH; installs Git to test shortcut creation.
- In CI, tests only run on amd64 (arm64 runners can't execute the test binaries).
- `make disable-password-policy` runs in CI **before** the tests. It relaxes Windows' local password-complexity and minimum-length policy via `secedit` so the test can create an **empty-password** account. It is **CI-only** and must never be run on a real machine. It is unrelated to password expiry — expiry is controlled per-account by `UF_DONT_EXPIRE_PASSWD` in `cmd/user/main.go`, not by this script.

## CI/CD

GitHub Actions (`.github/workflows/build.yml`):
- Builds for **amd64** and **arm64** on push to `main`, PRs, and tag pushes.
- Tag pushes matching `v*` create GitHub Releases with all four binaries.
- Release binaries are downloaded by PowerShell bootstrap scripts (`scripts/user.ps1`, `scripts/provisioner.ps1`) which auto-detect architecture.

## Key Patterns

- Win32 API access is done via `syscall.NewLazyDLL` / `syscall.Syscall` — no CGo.
- The Administrators group is resolved by SID (`S-1-5-32-544`) to handle localized Windows editions.
- Scoop manifest paths follow `%USERPROFILE%\scoop\apps\<app>\current\manifest.json` and `\<app>.shim`.
- Desktop shortcut creation has a fuzzy fallback for icon resolution when the Scoop manifest doesn't specify one.
- **PATH refresh after install:** Scoop's installer writes the new PATH to the registry, but the current process holds the stale copy from launch. `scoop.RefreshPath()` re-reads User + Machine PATH from the registry via `golang.org/x/sys/windows/registry` and updates the process environment. This must be called after `InstallScoop()` before any subsequent `scoop` commands.
- **UTF-8 at boundary:** `console.SetUTF8()` is called once in each binary's `main()` to set the console output codepage to CP_UTF8 (65001). All child processes (PowerShell, Scoop) inherit this, so no per-call encoding handling is needed.

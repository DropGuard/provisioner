# Windows Provisioning Tool

A fast, lightweight, and automated system setup tool for Windows written in Go. It automates user creation, Scoop configuration, and application installations.

> **Scope:** This tool is built for **personal, single-user Windows machines used day-to-day** (a fresh PC you own and operate yourself). It is **not** designed for domain-joined or shared/enterprise fleets. Two account choices follow from that scope and are intentional, not oversights:
> - The daily account (`DailyUser`) is created with an **empty password**.
> - Its password is set to **never expire** (`UF_DONT_EXPIRE_PASSWD`).
>
> If you intend to use this on a managed/domain machine, revisit both choices before deploying.

---

## 🚀 Quick Start

Setting up a fresh Windows machine is split into **two phases** to handle user account creation and account switching lifecycles cleanly.

### Phase 1: Create Daily Administrator Account
1. Log in to your fresh Windows system with the built-in **Administrator** account.
2. Open **PowerShell** (the script will automatically request Administrator elevation).
3. Copy and run the following command to run the user creation tool:
   ```powershell
   irm https://raw.githubusercontent.com/DropGuard/provisioner/main/scripts/user.ps1 | iex
   ```
4. Follow the prompt to create the account (defaults to `DailyUser`). When prompted, type `y` to log off.

### Phase 2: System Provisioning
1. Log in to your newly created **DailyUser** account.
2. Open **PowerShell** (runs as a standard user).
3. Copy and run the following command to start installing Scoop and all configured applications:
   ```powershell
   irm https://raw.githubusercontent.com/DropGuard/provisioner/main/scripts/provisioner.ps1 | iex
   ```
4. Wait for the installation to complete. The script will automatically configure Scoop, add required buckets, install your apps, create desktop shortcuts, and run post-setup commands.

---

## 🛠️ Local Development

If you want to compile or run your local changes (e.g. modified app list in `internal/config/config.go` or custom source code):

1. **Run Phase 1 (Create User)**:
   ```bash
   make install-user
   ```
   *(This automatically builds the binary and launches `user.exe` under Administrator privileges)*
3. **Run Phase 2 (Provision Apps)**:
   Log in to the newly created user account, open a terminal in the project directory, and run:
   ```bash
   make install-apps
   ```

---

## ⚙️ Custom Configuration

Edit [internal/config/config.go](internal/config/config.go) to customize the software list and commands executed during setup. The configuration is a plain Go struct literal — typos and type mismatches are caught at compile time.

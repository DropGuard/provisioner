package wsl

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"unsafe"
)

const distro = "Ubuntu"

var (
	wslapi         = syscall.NewLazyDLL("wslapi.dll")
	procIsRegistered = wslapi.NewProc("WslIsDistributionRegistered")
)

// IsDistroReady checks if the target distro is registered via the native
// wslapi.dll API. This avoids parsing wsl.exe's UTF-16 console output,
// which varies with codepage settings and breaks in non-interactive contexts.
func IsDistroReady() bool {
	name, err := syscall.UTF16PtrFromString(distro)
	if err != nil {
		return false
	}
	ret, _, _ := procIsRegistered.Call(uintptr(unsafe.Pointer(name)))
	return ret != 0
}

// Install installs WSL and the target distro without launching the OOBE.
// A reboot is needed after this call.
func Install() error {
	cmd := exec.Command("wsl.exe", "--install", "-d", distro, "--no-launch")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// PrintStatus prints the current WSL state for the user.
func PrintStatus() {
	if IsDistroReady() {
		fmt.Printf("[*] WSL (%s) is installed and ready.\n", distro)
	} else {
		fmt.Printf("[*] WSL (%s) is not ready.\n", distro)
	}
}

// run pipes a bash script into the distro via stdin and executes it as the
// given user with `bash -e`. This is the single mechanism behind every action
// in this package: the Windows-side provisioner cannot run Linux commands
// directly, so it feeds them to wsl.exe. Passing the script through stdin
// (rather than as a bash -c argument) sidesteps wsl.exe's argument-quoting
// pitfalls with quotes, $() and redirects.
//
// BASH_ENV is set so that non-interactive bash automatically sources the
// activation script (brew shellenv + mise activate), eliminating the need
// for callers to prepend eval commands manually.
func run(user, script string) error {
	cmd := exec.Command("wsl.exe", "-d", distro, "-u", user, "--",
		"env", "BASH_ENV="+envActivatePath, "bash", "-e")
	cmd.Stdin = strings.NewReader(script)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// runRoot runs a bash script as root inside WSL.
func runRoot(script string) error {
	return run("root", script)
}

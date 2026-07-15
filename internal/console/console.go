package console

import (
	"os"
	"os/exec"
	"syscall"
)

var kernel32 = syscall.NewLazyDLL("kernel32.dll")

// SetUTF8 forces the console output codepage to UTF-8 (65001).
// Call this once in main() before any output so that child processes
// (PowerShell, Scoop) inherit UTF-8 instead of the system default
// (e.g. codepage 936 on zh-CN Windows).
func SetUTF8() {
	proc := kernel32.NewProc("SetConsoleOutputCP")
	proc.Call(65001) // CP_UTF8
}

// PowerShellUTF8 returns an exec.Cmd that runs cmdStr in PowerShell
// with UTF-8 output encoding forced. Stdout/Stderr are inherited.
func PowerShellUTF8(cmdStr string) *exec.Cmd {
	psCmd := "[Console]::OutputEncoding = [Text.Encoding]::UTF8; " + cmdStr
	cmd := exec.Command("powershell.exe", "-NoProfile", "-Command", psCmd)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd
}

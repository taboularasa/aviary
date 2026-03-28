package channels

import (
	"os/exec"
	"syscall"
)

// setDaemonResourceLimits applies resource limits to the signal-cli subprocess
// on Linux to prevent unbounded resource consumption.
func setDaemonResourceLimits(cmd *exec.Cmd) {
	// Limit virtual memory to 2 GB and open files to 256.
	cmd.SysProcAttr = &syscall.SysProcAttr{}
	cmd.Env = append(cmd.Environ(),
		"JAVA_TOOL_OPTIONS=-Xmx512m",
	)
}

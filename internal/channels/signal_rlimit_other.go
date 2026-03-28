//go:build !linux

package channels

import "os/exec"

// setDaemonResourceLimits is a no-op on non-Linux platforms.
// On macOS and Windows, resource limits should be configured at the OS level.
func setDaemonResourceLimits(cmd *exec.Cmd) {
	// Limit JVM heap for signal-cli (Java-based) across all platforms.
	cmd.Env = append(cmd.Environ(),
		"JAVA_TOOL_OPTIONS=-Xmx512m",
	)
}

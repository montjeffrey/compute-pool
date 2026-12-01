//go:build !windows

package sysinfo

import (
	"context"
	"os/exec"
	"time"
)

// commandTimeout bounds each helper command, so one that hangs (a stuck
// D-Bus peer, say) delays a sample instead of stopping sampling for good.
const commandTimeout = 2 * time.Second

// commandOutput runs a helper command and returns its standard output.
func commandOutput(name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), commandTimeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, name, args...).Output()
	return string(out), err
}

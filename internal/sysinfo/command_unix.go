//go:build !windows

package sysinfo

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// commandTimeout bounds each helper command, so one that hangs (a stuck
// D-Bus peer, say) delays a reading instead of stopping readings for good.
const commandTimeout = 2 * time.Second

// commandOutput runs the helper program at path and returns its standard
// output. Callers pass only a path from systemCommand or a fixed absolute
// path, and constant arguments; nothing a job or a remote caller sends
// reaches either.
func commandOutput(path string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), commandTimeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, path, args...).Output() // #nosec G204 -- see above
	return string(out), err
}

// systemDirs are the only places helper programs are taken from. They are
// owned by root, unlike directories a user can put on PATH, so nothing the
// agent's environment controls can stand in for a helper.
var systemDirs = []string{"/usr/bin", "/bin"}

// systemCommand returns the path of the executable name in systemDirs.
func systemCommand(name string) (string, bool) {
	for _, dir := range systemDirs {
		p := filepath.Join(dir, name)
		if fi, err := os.Stat(p); err == nil && fi.Mode().IsRegular() && fi.Mode()&0o111 != 0 {
			return p, true
		}
	}
	return "", false
}

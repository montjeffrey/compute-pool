//go:build !windows && !linux

package sysinfo

import (
	"os/exec"
	"runtime"
	"time"
)

// CPU load needs cgo on macOS and the BSDs; report it as unknown there.
func readCPUTimes() (cpuTimes, error) {
	return cpuTimes{}, errUnsupported
}

// TreeCPUTimes is unknown here, like CPU load itself.
func TreeCPUTimes() (uint64, error) { return 0, errUnsupported }

// readInputIdle returns the time since the last keyboard or mouse input on
// macOS, from the HID system's own counter, which covers whoever is at the
// machine whatever session the agent runs in. Elsewhere input is unknown, so
// it never pauses the agent.
func readInputIdle() (time.Duration, error) {
	if runtime.GOOS != "darwin" {
		return 0, errUnsupported
	}
	// A fixed path, not PATH: see systemDirs.
	out, err := commandOutput("/usr/sbin/ioreg", "-c", "IOHIDSystem", "-r", "-d", "1", "-k", "HIDIdleTime")
	if err != nil {
		return 0, err
	}
	return parseIoregIdle(out)
}

// Free memory is left unknown here, so it never limits jobs.
func readMemory() (Memory, error) { return Memory{}, errUnsupported }

func readPower() (Power, error) {
	if runtime.GOOS != "darwin" {
		return Power{}, errUnsupported
	}
	out, err := exec.Command("pmset", "-g", "batt").Output()
	if err != nil {
		return Power{}, err
	}
	return parsePmset(string(out)), nil
}

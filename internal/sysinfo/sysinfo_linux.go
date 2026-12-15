//go:build linux

package sysinfo

import (
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"
)

// TreeCPUTimes returns the CPU time used so far by this process and every
// live descendant (the agent and its jobs), in /proc/stat's units, so it can
// be compared with system-wide use.
func TreeCPUTimes() (uint64, error) {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return 0, err
	}
	procs := make([]procStat, 0, len(entries))
	for _, e := range entries {
		if _, err := strconv.Atoi(e.Name()); err != nil {
			continue
		}
		b, err := os.ReadFile(filepath.Join("/proc", e.Name(), "stat"))
		if err != nil {
			continue // exited while scanning
		}
		if p, err := parseProcPIDStat(string(b)); err == nil {
			procs = append(procs, p)
		}
	}
	return treeCPU(procs, os.Getpid()), nil
}

func readCPUTimes() (cpuTimes, error) {
	b, err := os.ReadFile("/proc/stat")
	if err != nil {
		return cpuTimes{}, err
	}
	return parseProcStat(string(b))
}

func readMemory() (Memory, error) {
	b, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return Memory{}, err
	}
	return parseMemInfo(string(b))
}

func readPower() (Power, error) {
	return readSysfsPower("/sys/class/power_supply")
}

// inputSourceOnce picks the idle-time source once: the agent's environment
// doesn't change while it runs.
var inputSourceOnce = sync.OnceValue(func() inputSource {
	return linuxInputSource(os.Getenv, func(name string) bool {
		_, ok := systemCommand(name)
		return ok
	})
})

// readInputIdle returns the time since the last keyboard or mouse input in
// the agent's graphical session: from GNOME's compositor, or from xprintidle
// in an X11 session, each taken only from systemDirs. Without a graphical
// session or a reliable source (KDE and other Wayland compositors), input
// is unknown and never pauses the agent.
func readInputIdle() (time.Duration, error) {
	switch inputSourceOnce() {
	case inputMutter:
		gdbus, ok := systemCommand("gdbus")
		if !ok {
			return 0, errUnsupported
		}
		out, err := commandOutput(gdbus, "call", "--session",
			"--dest", "org.gnome.Mutter.IdleMonitor",
			"--object-path", "/org/gnome/Mutter/IdleMonitor/Core",
			"--method", "org.gnome.Mutter.IdleMonitor.GetIdletime")
		if err != nil {
			return 0, err
		}
		return parseMutterIdle(out)
	case inputXprintidle:
		xprintidle, ok := systemCommand("xprintidle")
		if !ok {
			return 0, errUnsupported
		}
		out, err := commandOutput(xprintidle)
		if err != nil {
			return 0, err
		}
		return parseXprintidle(out)
	default:
		return 0, errUnsupported
	}
}

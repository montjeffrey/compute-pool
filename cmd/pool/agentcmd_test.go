package main

import (
	"io"
	"strings"
	"testing"
	"time"

	"github.com/montjeffrey/compute-pool/internal/sysinfo"
)

// TestIdleAfter covers the one value both pool agent and pool install go by:
// install picks the logon task exactly when it is above zero.
func TestIdleAfter(t *testing.T) {
	tests := []struct {
		args []string
		want time.Duration
	}{
		{nil, 5 * time.Minute}, // the default pauses, so install runs at logon
		{[]string{"--idle-minutes", "0"}, 0},
		{[]string{"--idle-minutes", "-2"}, 0},
		{[]string{"--idle-minutes", "0.5"}, 30 * time.Second},
	}
	for _, tt := range tests {
		fs, f := newAgentFlags("install", io.Discard)
		if err := parseFlags(fs, tt.args); err != nil {
			t.Fatalf("%v: %v", tt.args, err)
		}
		if got := f.idleAfter(); got != tt.want {
			t.Errorf("%v: idleAfter() = %v, want %v", tt.args, got, tt.want)
		}
	}
}

func TestDescribeIdlePolicy(t *testing.T) {
	seen := sysinfo.Input{Known: true, IdleFor: time.Minute}
	tests := []struct {
		after time.Duration
		in    sysinfo.Input
		want  string
	}{
		{0, seen, "doesn't pause"},
		{5 * time.Minute, sysinfo.Input{}, "warning: can't see keyboard or mouse input here"},
		{5 * time.Minute, seen, "idle 5m0s"},
	}
	for _, tt := range tests {
		if got := describeIdlePolicy(tt.after, tt.in); !strings.Contains(got, tt.want) {
			t.Errorf("describeIdlePolicy(%v, %+v) = %q, want it to contain %q", tt.after, tt.in, got, tt.want)
		}
	}
}

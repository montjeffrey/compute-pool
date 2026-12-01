package main

import (
	"strings"
	"testing"
	"time"

	"github.com/montjeffrey/compute-pool/internal/sysinfo"
)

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

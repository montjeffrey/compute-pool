//go:build !windows

package agent

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"sync"
	"syscall"
	"testing"
)

// TestWrittenProgramsStartWhileOtherJobsStart has several jobs at once write
// a program the way the agent does (a new file, a cache entry linked into the
// job directory, a copy of a cache entry) and run it. A process another job
// starts while one of those files is still open for writing inherits the
// descriptor until its exec, and Linux then refuses to run the file
// (ETXTBSY). Before the agent held off process starts while writing, about
// ten of its starts failed on every run (WSL2).
func TestWrittenProgramsStartWhileOtherJobsStart(t *testing.T) {
	cache, err := newFileCache(t.TempDir(), 1<<30)
	if err != nil {
		t.Fatal(err)
	}
	// One file and one start per round keeps starts and writes overlapping.
	const workers, rounds = 8, 300
	var wg sync.WaitGroup
	errs := make(chan error, workers*rounds)
	for w := 0; w < workers; w++ {
		dir := t.TempDir()
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < rounds; i++ {
				data := []byte(fmt.Sprintf("#!/bin/sh\n# %d-%d\nexit 0\n", w, i))
				sum := sha256.Sum256(data)
				hash := hex.EncodeToString(sum[:])
				p := filepath.Join(dir, fmt.Sprintf("prog-%d", i))
				var err error
				switch i % 3 {
				case 0: // an input file sent without a hash
					err = writeNew(p, data)
				case 1: // a job's program, stored and then linked
					if err = cache.put(hash, data); err == nil {
						err = cache.linkTo(hash, p)
					}
				case 2: // a cached input file, which a shell job may run
					if err = cache.put(hash, data); err == nil {
						err = cache.copyTo(hash, p)
					}
				}
				if err != nil {
					errs <- err
					return
				}
				if err := exec.Command(p).Run(); err != nil {
					errs <- fmt.Errorf("run %s: %w", filepath.Base(p), err)
				}
			}
		}()
	}
	wg.Wait()
	close(errs)
	busy := 0
	for err := range errs {
		if errors.Is(err, syscall.ETXTBSY) {
			busy++
			continue
		}
		t.Error(err)
	}
	if busy > 0 {
		t.Errorf("%d of %d starts failed with ETXTBSY", busy, workers*rounds)
	}
}

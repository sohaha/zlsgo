//go:build amd64 || arm64 || ppc64 || ppc64le || mips64 || mips64le || s390x || riscv64 || loong64

package zsync

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestRBMutexTwoWritersReleaseAndReuse(t *testing.T) {
	mu := NewRBMutex()
	reader := mu.RLock()
	if reader.p == nil {
		mu.RUnlock(reader)
		t.Fatal("expected an initial biased read")
	}
	if n := atomic.LoadUint64(reader.p); n != 1 {
		mu.RUnlock(reader)
		t.Fatalf("initial reader slot = %d, want 1", n)
	}

	var value int
	var writers sync.WaitGroup
	ready := make(chan struct{})
	for i := 0; i < 2; i++ {
		writers.Add(1)
		go func() {
			defer writers.Done()
			ready <- struct{}{}
			mu.Lock()
			value++
			mu.Unlock()
		}()
	}
	<-ready
	<-ready
	before := value
	mu.RUnlock(reader)
	writers.Wait()
	if before != 0 {
		t.Errorf("value while initial reader held lock = %d, want 0", before)
	}
	for i := range mu.rslots {
		if n := atomic.LoadUint64(&mu.rslots[i].counter); n != 0 {
			t.Fatalf("slot %d after writers finished = %d, want 0", i, n)
		}
	}

	reused := mu.RLock()
	got := value
	mu.RUnlock(reused)
	if reused.p == nil || got != 2 {
		t.Fatalf("read after both writers: biased=%v, value=%d, want true, 2", reused.p != nil, got)
	}
	if n := atomic.LoadUint64(reused.p); n != 0 {
		t.Fatalf("reused reader slot after release = %d, want 0", n)
	}
	mu.Lock()
	value++
	mu.Unlock()
	last := mu.RLock()
	got = value
	mu.RUnlock(last)
	if got != 3 {
		t.Fatalf("value after subsequent write = %d, want 3", got)
	}
}

//go:build amd64 || arm64 || ppc64 || ppc64le || mips64 || mips64le || s390x || riscv64 || loong64

package zsync

import (
	"sync/atomic"
	"testing"
	"testing/synctest"
)

func TestRBMutexOvertakingWriterWaitsForReader(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		mu := NewRBMutex()
		token := mu.RLock()
		if token.p == nil {
			t.Fatal("expected a biased reader")
		}
		// Model a first writer paused between its state CAS and rw.Lock.
		if !atomic.CompareAndSwapUint64(&mu.state, rbiasMask, 1<<writerShift) {
			t.Fatal("unexpected initial writer state")
		}
		entered := make(chan struct{})
		go func() {
			mu.Lock()
			close(entered)
			mu.Unlock()
		}()
		synctest.Wait()
		select {
		case <-entered:
			t.Error("overtaking writer entered while biased reader held its lock")
		default:
		}
		mu.RUnlock(token)
		<-entered
	})
}

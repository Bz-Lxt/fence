package fence_test

import (
	"sync"
	"testing"

	"github.com/Bz-Lxt/fence"
)

func TestOpsMatchesCompletedAdvances(t *testing.T) {
	r := fence.New()
	const n = 200
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			r.Advance()
		}()
	}
	close(start)
	wg.Wait()
	if r.Generation() != 1+uint64(n) {
		t.Fatalf("Generation=%d want %d", r.Generation(), 1+n)
	}
	if r.Ops() != n {
		t.Fatalf("Ops=%d want %d", r.Ops(), n)
	}
}

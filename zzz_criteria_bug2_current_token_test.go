package fence_test

import (
	"sync"
	"testing"

	"github.com/Bz-Lxt/fence"
)

func TestCurrentGenerationTokenAccepted(t *testing.T) {
	r := fence.New()
	const n = 200
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func() {
			defer wg.Done()
			<-start
			r.Advance()
		}()
	}
	close(start)
	wg.Wait()
	if r.Generation() != 201 {
		t.Fatalf("Generation=%d want 201", r.Generation())
	}
	if err := r.Check(fence.Token{Gen: r.Generation()}); err != nil {
		t.Fatalf("current generation token rejected: %v", err)
	}
}

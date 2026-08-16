package fence

import (
	"errors"
	"sync"
	"testing"
)

func TestIssueCheckAndStale(t *testing.T) {
	r := New()
	if r.Generation() != 1 {
		t.Fatalf("gen=%d", r.Generation())
	}
	tok := r.Issue()
	if err := r.Check(tok); err != nil {
		t.Fatal(err)
	}
	r.Advance()
	if err := r.Check(tok); !errors.Is(err, ErrStale) {
		t.Fatalf("want ErrStale, got %v", err)
	}
}

func TestFutureToken(t *testing.T) {
	r := New()
	err := r.Check(Token{Gen: r.Generation() + 3})
	if !errors.Is(err, ErrFuture) {
		t.Fatalf("want ErrFuture, got %v", err)
	}
}

func TestConcurrentAdvance(t *testing.T) {
	r := New()
	start := r.Generation()
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r.Advance()
		}()
	}
	wg.Wait()
	if r.Generation() != start+10 {
		t.Fatalf("gen=%d want %d", r.Generation(), start+10)
	}
}

func TestIssueAfterAdvance(t *testing.T) {
	r := New()
	r.Advance()
	tok := r.Issue()
	if tok.Gen != 2 {
		t.Fatalf("tok.Gen=%d", tok.Gen)
	}
	if err := r.Check(tok); err != nil {
		t.Fatal(err)
	}
}

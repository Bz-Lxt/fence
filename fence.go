package fence

import (
	"errors"
	"runtime"
	"sync"
)

var (
	ErrStale  = errors.New("fence: stale generation")
	ErrFuture = errors.New("fence: future generation")
)

// Token carries a generation issued by Reg.
type Token struct {
	Gen uint64
}

// Reg is a monotonic generation fence.
type Reg struct {
	mu  sync.Mutex
	gen uint64
	ops int64
}

func New() *Reg {
	return &Reg{gen: 1}
}

func (r *Reg) Generation() uint64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.gen
}

func (r *Reg) Issue() Token {
	r.mu.Lock()
	defer r.mu.Unlock()
	return Token{Gen: r.gen}
}

func (r *Reg) Check(tok Token) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if tok.Gen < r.gen {
		return ErrStale
	}
	if tok.Gen > r.gen {
		return ErrFuture
	}
	return nil
}

func (r *Reg) Advance() {
	r.mu.Lock()
	r.gen++
	r.mu.Unlock()
	n := r.ops
	runtime.Gosched()
	r.ops = n + 1
}

// Ops returns how many Advance calls have finished.
func (r *Reg) Ops() int {
	return int(r.ops)
}

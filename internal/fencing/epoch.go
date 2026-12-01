package fencing

import (
	"errors"
	"fmt"
	"sync"
)

var ErrStaleEpoch = errors.New("fencing: stale epoch token")

type Guard struct {
	mu           sync.Mutex
	currentEpoch uint64
}

func NewGuard(initialEpoch uint64) *Guard {
	return &Guard{
		currentEpoch: initialEpoch,
	}
}

func (g *Guard) Advance(nextEpoch uint64) (uint64, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	if nextEpoch <= g.currentEpoch {
		return g.currentEpoch, fmt.Errorf("%w: got %d, current %d", ErrStaleEpoch, nextEpoch, g.currentEpoch)
	}

	g.currentEpoch = nextEpoch
	return g.currentEpoch, nil
}

func (g *Guard) Authorize(epoch uint64) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	if epoch < g.currentEpoch {
		return fmt.Errorf("%w: got %d, current %d", ErrStaleEpoch, epoch, g.currentEpoch)
	}
	return nil
}

func (g *Guard) CurrentEpoch() uint64 {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.currentEpoch
}

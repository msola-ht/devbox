package shellenv

import (
	"context"
	"sync"
)

type profileCommits struct {
	mu       sync.Mutex
	quitting bool
	pending  sync.WaitGroup
}

func (c *profileCommits) begin(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if c.quitting {
		return context.Canceled
	}
	c.pending.Add(1)
	return nil
}

// PrepareQuit closes submission at the same gate used to enter file publication.
func PrepareQuit(s *Service) bool {
	s.commits.mu.Lock()
	defer s.commits.mu.Unlock()
	s.commits.quitting = true
	return true
}

// ResumeAfterCanceledQuit permits writes when another guard cancels app quit.
func ResumeAfterCanceledQuit(s *Service) {
	s.commits.mu.Lock()
	defer s.commits.mu.Unlock()
	s.commits.quitting = false
}

// Stop waits only for publication or recovery, never profile reads or staging.
// Keep these helpers package-level so MyGo does not expose them as RPC methods.
func Stop(s *Service) {
	PrepareQuit(s)
	s.commits.pending.Wait()
}

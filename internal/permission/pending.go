package permission

import "context"

// PendingApprover blocks until Respond is called — for TUI y/n in P7.
type PendingApprover struct {
	ch chan bool
}

// NewPendingApprover creates an approver waiting on Respond.
func NewPendingApprover() *PendingApprover {
	return &PendingApprover{ch: make(chan bool, 1)}
}

// Approve implements Approver.
func (p *PendingApprover) Approve(ctx context.Context, req Request) (bool, error) {
	select {
	case allowed := <-p.ch:
		return allowed, nil
	case <-ctx.Done():
		return false, ctx.Err()
	}
}

// Respond unblocks a waiting Approve call with the user decision.
func (p *PendingApprover) Respond(allowed bool) {
	select {
	case p.ch <- allowed:
	default:
	}
}

// AutoApprove always allows (tests).
type AutoApprove struct{}

func (AutoApprove) Approve(context.Context, Request) (bool, error) { return true, nil }

// AutoDeny always denies (tests).
type AutoDeny struct{}

func (AutoDeny) Approve(context.Context, Request) (bool, error) { return false, nil }

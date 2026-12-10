package service

import (
	"context"
	"slices"
	"sync"
)

// accountGates lets one operation at a time through for each account, and any
// number at once for different accounts. Each use says what it keeps apart and
// why; see TimerService.clocks and TimesheetApplicationService.bookings, which
// ProjectApplicationService.WithGatesOf has the projects share.
//
// In the process rather than in the database, as the directory run's, the
// backup's and the install's locks are: one process serves an installation.
type accountGates struct {
	gates sync.Map
}

// enter waits until the account's gate is free, or until ctx ends, and hands
// back how to free it again.
func (g *accountGates) enter(ctx context.Context, userID uint) (leave func(), err error) {
	gate, _ := g.gates.LoadOrStore(userID, make(chan struct{}, 1))
	held := gate.(chan struct{})

	select {
	case held <- struct{}{}:
		return func() { <-held }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// enterAll enters the gates of several accounts in the order of their ids, so
// two callers that each need several can never wait on each other in a circle.
func (g *accountGates) enterAll(ctx context.Context, userIDs []uint) (leave func(), err error) {
	ids := slices.Clone(userIDs)
	slices.Sort(ids)
	ids = slices.Compact(ids)

	leaves := make([]func(), 0, len(ids))
	leaveAll := func() {
		for _, leave := range slices.Backward(leaves) {
			leave()
		}
	}

	for _, id := range ids {
		leave, err := g.enter(ctx, id)
		if err != nil {
			leaveAll()

			return nil, err
		}

		leaves = append(leaves, leave)
	}

	return leaveAll, nil
}

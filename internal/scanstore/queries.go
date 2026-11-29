package scanstore

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/id/v4"
	"github.com/larsartmann/go-cqrs-lite/metaengine/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
)

// LatestObservation reads one domain's latest observation from its domain
// stream: a point read of the journal, the source of truth, not a read-model
// row. The stream holds only that domain's observations, so it answers in
// microseconds, while the persisted read model can lag behind a tail journaled
// without a running projection host (a Booted reader never folds it). It
// decodes through the same repair path as every journal walk, so a poisoned
// record answers here exactly as `replay` answers it. found is false for
// domains the journal has never seen. The caller passes the domain exactly as
// scans normalize it (domain.Parse → String).
func LatestObservation(ctx context.Context, sys *system.System, domainName string) (ObservationView, bool, error) {
	streamID, err := StreamForDomain(domainName)
	if err != nil {
		return ObservationView{}, false, fmt.Errorf("stream id for domain %q: %w", domainName, err)
	}

	events, err := sys.EventStore().Load(ctx, id.NewStreamRef(StreamTypeDomain, streamID))
	if err != nil {
		if errors.Is(err, event.ErrStreamNotFound) {
			return ObservationView{}, false, nil
		}

		return ObservationView{}, false, fmt.Errorf("load domain stream %s: %w", domainName, err)
	}

	if len(events) == 0 {
		return ObservationView{}, false, nil
	}

	last := events[len(events)-1]

	payload, err := decodeObserved(last)
	if err != nil {
		return ObservationView{}, false, fmt.Errorf("decode %s for %s: %w", evtDomainObserved, domainName, err)
	}

	view := ObservationView{
		Domain:       payload.Domain,
		LastRunID:    payload.RunID,
		Evidence:     payload.Evidence,
		Err:          payload.Err,
		ErrKind:      payload.ErrKind,
		ObservedAt:   payload.ObservedAt.Time(),
		Observations: len(events),
	}

	return view, true, nil
}

// ListRuns reads every run read-model row, newest first. Runs whose
// projections predate the started-at stamp (legacy stores) sort last.
func ListRuns(ctx context.Context, sys *system.System) ([]RunView, error) {
	reader := metaengine.NewReader[RunView](sys.MetaEngine(), CollectionRuns)

	// Unbounded on purpose: Scan silently caps at 100 rows without WithLimit,
	// and every run must be visible — a truncated list would hide runs from
	// --resume/--run selection and the supersession audit.
	views, err := reader.Scan(ctx, metaengine.WithLimit(0))
	if err != nil {
		return nil, fmt.Errorf("scan run views: %w", err)
	}

	slices.SortStableFunc(views, func(a, b RunView) int {
		return b.StartedAt.Compare(a.StartedAt)
	})

	return views, nil
}

package scanstore

import (
	"context"
	"errors"
	"fmt"

	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/id/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
)

// RunByID reads one run's summary from its run stream — a point read, not a
// journal walk. The run stream holds that run's started/completed events and
// nothing else, so this answers in microseconds even on census-scale journals
// (a full walk of the 1.95 GB census journal takes ~50 s).
//
// It composes with Boot: no projection host, no read model, no writes. The
// caller gets the same shape walkRuns builds, ruleset provenance included.
func RunByID(ctx context.Context, sys *system.System, runID string) (RunSummary, error) {
	streamID, err := id.ParseStreamID(runID)
	if err != nil {
		return RunSummary{}, fmt.Errorf("%w: %q", ErrUnknownRun, runID)
	}

	events, err := sys.EventStore().Load(ctx, id.NewStreamRef(StreamTypeScanRun, streamID))
	if err != nil {
		if errors.Is(err, event.ErrStreamNotFound) {
			return RunSummary{}, fmt.Errorf("%w: %q", ErrUnknownRun, runID)
		}

		return RunSummary{}, fmt.Errorf("load run stream %s: %w", runID, err)
	}

	if len(events) == 0 {
		return RunSummary{}, fmt.Errorf("%w: %q", ErrUnknownRun, runID)
	}

	summary := RunSummary{RunID: runID}

	for _, evt := range events {
		switch evt.Type() {
		case evtScanStarted:
			payload, decodeErr := event.DecodePayloadAuto[ScanStartedPayload](evt)
			if decodeErr != nil {
				return RunSummary{}, fmt.Errorf("decode %s: %w", evtScanStarted, decodeErr)
			}

			summary.StartedAt = payload.StartedAt.Time()
			summary.ResumedFrom = payload.ResumedFrom
			summary.Wave = payload.Wave
			summary.Ruleset = payload.Ruleset
		case evtScanCompleted:
			payload, decodeErr := event.DecodePayloadAuto[ScanCompletedPayload](evt)
			if decodeErr != nil {
				return RunSummary{}, fmt.Errorf("decode %s: %w", evtScanCompleted, decodeErr)
			}

			summary.Completed = true
			summary.Counts = payload.Counts
		}
	}

	return summary, nil
}

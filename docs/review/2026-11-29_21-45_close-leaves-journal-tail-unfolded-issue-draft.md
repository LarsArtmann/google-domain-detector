# projectionhost/system: Stop and GracefulClose return with the journal tail unfolded (up to 25 of 200 closes leave the last event unfolded until the next Start)

**Status:** FILED as `go-cqrs-lite#164` on 2026-11-29 21:40 CET, on the owner's instruction. Drafted against `github.com/larsartmann/go-cqrs-lite`
(components `projectionhost/v4`, `system/v4`). Repro and numbers verified
2026-11-29 at v4.7.1 / v4.18.0, v4.7.2 / v4.19.1 and master `59bafc1a6`.
Not a duplicate: #136 is the boot-side half (no readiness drain), #156 the
journal-head probe, #132 the ctx lifetime; none covers the close path.

## Title

projectionhost/system: Stop and GracefulClose return with the journal tail unfolded (up to 25 of 200 closes leave the last event unfolded until the next Start)

## Body

````text
> [!NOTE]
> This filing was drafted by GLM-5.4 via Crush from an AI-run investigation and filed on my instruction; I have not reviewed the text.
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[<date-time>]`

Events appended just before `Stop`, `Close` or `GracefulClose` can stay unfolded: the live handler drops them once stop is signalled and `Stop` waits only for in-flight events, so the read model is behind the journal after the call returns, until the next `Start`. Ask: drain to the journal head before the workers stop, and have `GracefulClose` wait for it.

## Symptom

`google-domain-detector` (`system/v4` v4.18.0, `projectionhost/v4` v4.7.1): `scan` dispatches `scan.started`, `scan.domain_observed` and `scan.completed`, then closes with `GracefulClose` (`internal/cli/eventstore.go:39` and `:59` at `113ad52`). `runs` reads the persisted run ledger afterwards and can show the finished run as not completed.

```
$ go test ./internal/scanstore -run 'TestRunLedgerReadsReadModelThenJournal$' -count=40
--- FAIL: TestRunLedgerReadsReadModelThenJournal (0.11s)
    runbyid_test.go:126: folded ledger = [{RunID:01M8MEEQ72W4Q8Y9HBP4000094 Started:true Completed:false ... Wave:wave-folded ...}]
--- FAIL: TestRunLedgerReadsReadModelThenJournal (0.03s)
    runbyid_test.go:126: folded ledger = [{RunID:01M8MEERHT1ESYF428140000RJ Started:true Completed:false ...}]
```

2 of 40. The same test failed `buildflow` test-coverage on 2026-11-29 21:01 (`-test.shuffle 1795982458868240554`).

Standalone repro below, 200 trials per cell, read model read after the close returned (host-less `system.New`):

| Close | v4.18.0 / v4.7.1 | v4.19.1 / v4.7.2 | master `59bafc1a6` |
| --- | --- | --- | --- |
| `GracefulClose`, right after the last dispatch | 19 stale (1 unfinished, 18 not found) | 4 (1, 3) | 4 (3, 1) |
| `Close`, right after the last dispatch | 25 (4, 21) | 23 (2, 21) | 8 (5, 3) |
| 100 ms pause, then `GracefulClose` | 0 | 0 | 0 |
| `Start` + immediate read, journal written without a host | 200 | 200 | 200 |

"not found": no view row at all. The pause row shows nothing is lost; the tail is only not folded yet. The last row is the boot-side half, already tracked in #136.

## Root cause (source)

`projectionhost/v4@v4.7.1`:

```go
// worker.go:176-178 — the worker goroutine ends once process() returns
err := w.process(ctx)
if err == nil {
	return
}

// worker_drain.go:95-98 — after the catch-up drain, new events arrive only through the live subscriber
if w.opts.subscriber != nil {
	return w.processLive(ctx, afterID)
}

// worker_drain.go:181-188 — the live handler drops an event once stop is signalled or ctx is done
return func(_ context.Context, evt event.Event) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-w.stop:
		return nil
	default:
	}

// host.go:203-227 — Stop signals stop and waits for in-flight events; nothing re-reads the journal
h.cancel()
...
		w.signalStop()
...
return h.awaitWorkers(ctx)
```

`system/v4@v4.18.0`: `Close` calls `s.projHost.Stop()` (`lifecycle.go:96`). `GracefulClose` (`lifecycle.go:127`) runs the resources registered with `RegisterDrainer` (`shutdown.go:179`) and then `Close`; the projection host is not one of them. A drain that is still running returns as soon as its ctx is cancelled (`worker_drain.go:280-281`). The checkpoint does not move past the unhandled events, so the next `Start` folds them in its phase-1 drain (`worker_drain.go:38-93`).

Master `59bafc1a6` moves the handler into `liveSubscription` (`live_subscription.go:38-50`, same early return on ctx or stop) and documents the contract: "the registered handler keeps applying events until the worker's context or stop channel closes it" (`worker_drain.go:168-171`). Reproduced there, last column above.

## Proposal

- [ ] `Host.Stop`: retire the live handler, then run `drainCatchUp` to the journal head under `handleMu` before `signalStop`, bounded by the shutdown timeout.
- [ ] `System.GracefulClose` waits for that drain before the engines close.
- [ ] If `Close` keeps its current behaviour, document that read models can be behind the journal after it returns.

Related: #136 (boot side: `Start` returns before workers are live), #156 (cheap journal-head probe, the position check a drain needs), #132 (ctx-bound worker lifetime).

<details>
<summary>Repro: <code>go run main.go</code></summary>

`go.mod` requires `system/v4 v4.18.0`, `projectionhost/v4 v4.7.1`, `metaengine/sqliteengine/v4 v4.8.0`; re-run at v4.19.1 / v4.7.2 / v4.9.2 and against master `59bafc1a6` with replace directives.

```go
// Repro: System.GracefulClose can return with the journal tail not folded
// into the read model, and nothing in the API waits for projection catch-up.
//
// Domain: one stream per job, two commands back to back (Start, Finish),
// one projection view per job (Started / Completed).
package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/larsartmann/go-cqrs-lite/command/v4"
	"github.com/larsartmann/go-cqrs-lite/decider/v4"
	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/id/v4"
	"github.com/larsartmann/go-cqrs-lite/metaengine/projectionadapter/v4"
	"github.com/larsartmann/go-cqrs-lite/metaengine/v4"
	"github.com/larsartmann/go-cqrs-lite/record/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"

	_ "github.com/larsartmann/go-cqrs-lite/metaengine/sqliteengine/v4" // SQLi
)

const (
	streamType  = "Job"
	evtStarted  = event.Type("job.started")
	evtFinished = event.Type("job.finished")
	cmdStart    = command.Type("job.start")
	cmdFinish   = command.Type("job.finish")
	collection  = "job_views"
)

type JobState struct{ Started, Finished bool }

type StartedPayload struct{}

type FinishedPayload struct{}

type StartCmd struct {
	*command.BasicCommand
}

type FinishCmd struct {
	*command.BasicCommand
}

type JobView struct {
	Started  bool `json:"started"`
	Finished bool `json:"finished"`
}

func domain() system.DomainConfig {
	jobs := metaengine.Query[struct{}, JobView](collection,
		metaengine.OnRecordTyped(string(evtStarted), projectionadapter.EventWithID[StartedPayload]{},
			func(_ record.Record, e projectionadapter.EventWithID[StartedPayload]) (string, JobView) {
				return e.ID, JobView{Started: true}
			}),
		metaengine.OnRecordTyped(string(evtFinished), projectionadapter.EventWithID[FinishedPayload]{},
			func(_ record.Record, _ projectionadapter.EventWithID[FinishedPayload], prev JobView) JobView {
				prev.Finished = true

				return prev
			}),
	)

	return system.DomainConfig{
		Events: []event.Type{evtStarted, evtFinished},
		Commands: func(sys *system.System) {
			system.RegisterDecider(sys, streamType, decider.Decider[JobState]{
				Initial: JobState{},
				Apply: func(s JobState, evt event.Event) (JobState, error) {
					switch evt.Type() {
					case evtStarted:
						s.Started = true
					case evtFinished:
						s.Finished = true
					}

					return s, nil
				},
			})

			system.RegisterCommand(sys, cmdStart,
				func(ctx context.Context, cmd StartCmd) system.Op[JobState] {
					return emit(ctx, cmd.StreamID(), evtStarted, StartedPayload{})
				})

			system.RegisterCommand(sys, cmdFinish,
				func(ctx context.Context, cmd FinishCmd) system.Op[JobState] {
					return emit(ctx, cmd.StreamID(), evtFinished, FinishedPayload{})
				})
		},
		Projections: []system.ProjectionDeclaration{system.RawQuery(jobs)},
		ProjectionTypeDecoder: projectionadapter.NewTypeDecoder(
			projectionadapter.Register(evtStarted, StartedPayload{}),
			projectionadapter.Register(evtFinished, FinishedPayload{}),
		),
	}
}

func emit(ctx context.Context, streamID id.StreamID, typ event.Type, payload any) system.Op[JobState] {
	return system.Execute(ctx, streamID, streamType,
		func(_ JobState, v event.Version) ([]event.Event, error) {
			evt, err := event.New(typ, streamID, streamType, v.Increment(), payload, event.WithSchemaVersion(1))

			return []event.Event{evt}, err
		})
}

func deployment(dsn string) system.DeploymentConfig {
	return system.DeploymentConfig{
		Engines:   map[string]system.EngineConfig{"primary": {Driver: "sqlite", DSN: dsn}},
		Instances: []system.InstanceConfig{{Role: system.RoleSourceOfTruth, Engine: "primary"}, {Role: system.RoleProjections, Engine: "primary"}},
	}
}

func open(ctx context.Context, dsn string) (*system.System, error) {
	sys, err := system.New(ctx, domain(), deployment(dsn))
	if err != nil {
		return nil, err
	}

	if err := sys.Start(ctx); err != nil {
		return nil, err
	}

	return sys, nil
}

// write journals Start + Finish back to back and closes with the given close
// func. With host=false the projection host never runs (a Boot-shaped writer).
func write(ctx context.Context, dsn string, host bool, close func(*system.System) error) id.StreamID {
	sys, err := system.New(ctx, domain(), deployment(dsn))
	if err != nil {
		panic(err)
	}

	if host {
		if err := sys.Start(ctx); err != nil {
			panic(err)
		}
	}

	streamID := id.NewStreamID()

	basic, _ := command.New(cmdStart, streamID)
	if err := sys.CommandDispatcher().Dispatch(ctx, StartCmd{basic}); err != nil {
		panic(err)
	}

	basic, _ = command.New(cmdFinish, streamID)
	if err := sys.CommandDispatcher().Dispatch(ctx, FinishCmd{basic}); err != nil {
		panic(err)
	}

	if err := close(sys); err != nil {
		panic(err)
	}

	return streamID
}

// read opens without the projection host (what a later process would do) and
// reports whether the read model says the job finished.
func read(ctx context.Context, dsn string, streamID id.StreamID) (finished, found bool) {
	sys, err := system.New(ctx, domain(), deployment(dsn))
	if err != nil {
		panic(err)
	}

	defer func() { _ = sys.Close() }()

	view, found, err := metaengine.NewReader[JobView](sys.MetaEngine(), collection).Get(ctx, streamID.Get())
	if err != nil {
		panic(err)
	}

	return view.Finished, found
}

func main() {
	ctx := context.Background()

	dir, err := os.MkdirTemp("", "cqrs-repro-b-")
	if err != nil {
		panic(err)
	}

	defer func() { _ = os.RemoveAll(dir) }()

	const trials = 200

	run := func(label string, close func(*system.System) error) {
		behind, notFound := 0, 0

		for range trials {
			dsn := filepath.Join(dir, fmt.Sprintf("%d-%s.db", time.Now().UnixNano(), label))
			streamID := write(ctx, dsn, true, close)
			finished, found := read(ctx, dsn, streamID)

			switch {
			case !found:
				notFound++
			case !finished:
				behind++
			}
		}

		fmt.Printf("%-58s behind=%3d notFound=%3d of %d\n", label, behind, notFound, trials)
	}

	fmt.Println("read model after the close returned (Finished expected):")
	run("GracefulClose, immediately after the last dispatch", func(s *system.System) error {
		return s.GracefulClose(ctx)
	})
	run("Close, immediately after the last dispatch", func(s *system.System) error {
		return s.Close()
	})
	run("100 ms pause, then GracefulClose", func(s *system.System) error {
		time.Sleep(100 * time.Millisecond)

		return s.GracefulClose(ctx)
	})

	// Open + immediate read on a journal written without a projection host.
	behind := 0

	for range trials {
		dsn := filepath.Join(dir, fmt.Sprintf("%d-unfolded.db", time.Now().UnixNano()))
		streamID := write(ctx, dsn, false, func(s *system.System) error { return s.Close() })
		sys, err := open(ctx, dsn)
		if err != nil {
			panic(err)
		}

		view, found, err := metaengine.NewReader[JobView](sys.MetaEngine(), collection).Get(ctx, streamID.Get())
		if err != nil {
			panic(err)
		}

		if !found || !view.Finished {
			behind++
		}

		_ = sys.GracefulClose(ctx)
	}

	fmt.Printf("%-58s behind=%3d of %d\n", "Open + immediate read on an unfolded journal", behind, trials)

}
```

</details>

💘 Generated with Crush
````

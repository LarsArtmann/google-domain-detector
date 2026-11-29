# sqliteengine: every open scans all of meta_stream_log (typed-WAL backfill: 280 ms per open at 300k rows, 126 s cold on an 866k-row journal)

**Status:** FILED as `go-cqrs-lite#163` on 2026-11-29 21:39 CET, on the owner's instruction. Drafted against `github.com/larsartmann/go-cqrs-lite`
(component `metaengine/sqliteengine/v4`). Repro and numbers verified
2026-11-29 at v4.8.0, v4.9.2 and master `59bafc1a6`; no existing issue
matches (searched open and closed: backfill, ensureTypedStreamLog,
meta_stream_log, typed WAL, startup, boot).

## Title

sqliteengine: every open scans all of meta_stream_log (typed-WAL backfill: 280 ms per open at 300k rows, 126 s cold on an 866k-row journal)

## Body

````text
> [!NOTE]
> This filing was drafted by GLM-5.4 via Crush from an AI-run investigation and filed on my instruction; I have not reviewed the text.
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[<date-time>]`

Every `sqliteengine` open runs the typed-WAL identity backfill, and SQLite plans it as a scan of all of `meta_stream_log` even when no row needs backfilling, so open time grows with the journal: 280 ms per open at 300k rows in a standalone repro, 126 s cold on an 866,931-row journal. Ask: a partial index over the un-backfilled rows, which makes the statement O(1) once everything is backfilled.

## Problem

`ensureTypedStreamLog` runs on every `NewSQLiteEngine` (`metaengine/sqliteengine/v4@v4.8.0/engine.go:203-205`; `engine.go:85` on master `59bafc1a6`):

```go
// Typed WAL migration: guarded ALTER + backfill + unique indexes over
// legacy databases (fresh ones already match — the call is idempotent).
if err := ensureTypedStreamLog(database); err != nil {
```

The backfill inside it is unconditional (`typed_wal.go:156-166`; unchanged in v4.9.2 and on master):

```sql
UPDATE meta_stream_log SET
	event_id       = json_extract(value, '$.id'),
	stream_type    = json_extract(value, '$.stream_type'),
	version        = json_extract(value, '$.version'),
	schema_version = json_extract(value, '$.schema_version'),
	encoding       = json_extract(value, '$.encoding')
WHERE event_id IS NULL
  AND json_valid(value)
  AND json_extract(value, '$.id') IS NOT NULL
  AND json_extract(value, '$.stream_type') IS NOT NULL
```

The current writer fills `event_id`, so on an up-to-date journal this matches nothing. It still costs a full pass. The planner picks the engine's own expression index for that WHERE (`engine.go:134`, `queries.go:78` on master):

```sql
CREATE INDEX IF NOT EXISTS idx_stream_log_event_id ON meta_stream_log(collection, json_extract(value, '$.id')) WHERE json_valid(value);
```

`json_valid(value)` and `json_extract(value, '$.id') IS NOT NULL` are exactly its predicate and key. `event_id IS NULL` has no index, so every index entry needs a table lookup to test it:

```
SCAN meta_stream_log USING INDEX idx_stream_log_event_id
```

The cost grows with row count and with row size (300k rows: 140 ms with 8-byte payloads; 273 ms to 1.03 s with 1 KB payloads across five runs today on a shared host).

## Measured

Standalone repro below (`sqliteengine.NewFromDSN`, two opens per shape, second one quoted; modernc sqlite v1.61.1, shared host, 2026-11-29):

| `meta_stream_log` rows | per open as shipped | with the partial index |
| --- | --- | --- |
| 10,000 | 28 ms | 1 ms |
| 100,000 | 181 ms | 1 ms |
| 300,000 | 280 ms | 1 ms |

Same plan at v4.9.2 and at master `59bafc1a6` (300k rows: 284 ms to 291 ms and 338 ms to 361 ms, then 1 ms to 2 ms with the index). On master `ensureTypedStreamLog` differs from v4.8.0 only in how it reads `occurred_at`.

On the consumer journal (`google-domain-detector`, 866,931 rows, 1.95 GB, `sqlite3 -readonly`):

```
EXPLAIN QUERY PLAN select count(*) from meta_stream_log where event_id is null and json_valid(value)
  and json_extract(value,'$.id') is not null and json_extract(value,'$.stream_type') is not null;
`--SCAN meta_stream_log USING INDEX idx_stream_log_event_id
select count(*) ...   ->  0        (nothing to backfill)
Run Time: real 126.540998 user 0.212158 sys 3.222722
```

That is the cold-boot cost of every command that opens the journal. A CPU profile of `system.New` on it puts 98% of the samples (1.0 s sampled of 3.5 s wall, warm) in `ensureTypedStreamLog`. Boots of that journal today: 3.5 s in-process right after a previous boot, 17 s to 136 s as CLI wall time.

`NewFromDSN` also pins `MaxOpenConns(1)` ("it serializes READS too, so a long scan blocks every other query behind it", `dsl.go:25-26`), so for the length of that scan nothing else runs on the engine.

## Fix

One more index, created in `ensureTypedStreamLog` before the UPDATE:

```sql
CREATE INDEX IF NOT EXISTS idx_stream_log_unbackfilled
	ON meta_stream_log(collection) WHERE event_id IS NULL;
```

The plan becomes `SCAN meta_stream_log USING INDEX idx_stream_log_unbackfilled`, and that index is empty once the journal is backfilled. The repro writes one legacy row after creating the index (identity columns NULL, valid envelope) and opens again: the row gets its `event_id`, so the migration still does its job.

## Scope

Only sqlite measured. The same `ensureTypedStreamLog` exists for the pg, mysql and duckdb engines on master (`metaengine/{pgengine,mysqlengine,duckdbengine}/v4/typed_wal.go`); their planners were not checked.

<details>
<summary>Repro: <code>go run main.go</code></summary>

`go.mod` requires `github.com/larsartmann/go-cqrs-lite/metaengine/sqliteengine/v4 v4.8.0`; re-run at v4.9.2 and against master `59bafc1a6` with replace directives.

```go
// Repro: every sqliteengine open re-runs the typed-WAL identity backfill,
// which scans the whole meta_stream_log even when there is nothing to backfill.
package main

import (
	"database/sql"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/larsartmann/go-cqrs-lite/metaengine/sqliteengine/v4"
)

const backfill = `UPDATE meta_stream_log SET
	event_id = json_extract(value, '$.id'),
	stream_type = json_extract(value, '$.stream_type'),
	version = json_extract(value, '$.version'),
	schema_version = json_extract(value, '$.schema_version'),
	encoding = json_extract(value, '$.encoding')
WHERE event_id IS NULL
  AND json_valid(value)
  AND json_extract(value, '$.id') IS NOT NULL
  AND json_extract(value, '$.stream_type') IS NOT NULL`

func main() {
	dir, err := os.MkdirTemp("", "cqrs-repro-a-")
	if err != nil {
		panic(err)
	}

	defer func() { _ = os.RemoveAll(dir) }()

	for _, rows := range []int{10_000, 100_000, 300_000} {
		journal := filepath.Join(dir, fmt.Sprintf("journal-%d.db", rows))
		seed(journal, rows, 1024)

		fmt.Printf("rows=%d\n", rows)
		timeOpens("as shipped", journal)

		db := open(journal)
		exec(db, `CREATE INDEX IF NOT EXISTS idx_stream_log_unbackfilled
			ON meta_stream_log(collection) WHERE event_id IS NULL`)
		_ = db.Close()

		timeOpens("with partial index idx_stream_log_unbackfilled", journal)

		if rows == 100_000 {
			legacyStillBackfills(journal)
		}
	}
}

// legacyStillBackfills proves the fix keeps the migration working: one row
// written the pre-typed way (identity columns NULL, valid envelope) must be
// backfilled by the next open.
func legacyStillBackfills(dsn string) {
	db := open(dsn)
	value := `{"id":"01LEGACY","stream_type":"Thing","version":1,"schema_version":1,"encoding":"cbor"}`
	exec(db, `INSERT INTO meta_stream_log (collection, stream_id, value) VALUES ('events', 'legacy-1', ?)`, value)
	_ = db.Close()

	db = open(dsn)

	var eventID sql.NullString

	if err := db.QueryRow(`SELECT event_id FROM meta_stream_log WHERE stream_id = 'legacy-1'`).Scan(&eventID); err != nil {
		panic(err)
	}

	_ = db.Close()
	fmt.Printf("  legacy row after next open: event_id=%q\n", eventID.String)
}

// seed writes `rows` fully typed event envelopes (identity columns already
// populated, exactly like the current writer), ~1.5 KB of payload each.
func seed(dsn string, rows, payloadBytes int) {
	_, db, err := sqliteengine.NewFromDSN(dsn)
	if err != nil {
		panic(err)
	}

	payload := base64.StdEncoding.EncodeToString(make([]byte, payloadBytes))

	tx, err := db.Begin()
	if err != nil {
		panic(err)
	}

	stmt, err := tx.Prepare(`INSERT INTO meta_stream_log
		(collection, stream_id, value, event_id, stream_type, version, schema_version, payload, encoding, metadata, occurred_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		panic(err)
	}

	for i := range rows {
		id := fmt.Sprintf("01M%022X", i)
		value := fmt.Sprintf(`{"id":%q,"stream_type":"Thing","version":1,"schema_version":1,"encoding":"cbor","payload":%q,"occurred_at":"2026-11-29T00:00:00Z"}`, id, payload)

		if _, err := stmt.Exec("events", fmt.Sprintf("thing-%d", i), value, id, "Thing", 1, 1, []byte{1}, "cbor", nil, 1); err != nil {
			panic(err)
		}
	}

	if err := tx.Commit(); err != nil {
		panic(err)
	}

	_ = db.Close()
}

func open(dsn string) *sql.DB {
	_, db, err := sqliteengine.NewFromDSN(dsn)
	if err != nil {
		panic(err)
	}

	return db
}

func exec(db *sql.DB, query string, args ...any) sql.Result {
	res, err := db.Exec(query, args...)
	if err != nil {
		panic(err)
	}

	return res
}

// timeOpens times two consecutive opens and prints the plan the backfill runs under.
func timeOpens(label, dsn string) {
	for range 2 {
		start := time.Now()
		eng, db, err := sqliteengine.NewFromDSN(dsn)
		if err != nil {
			panic(err)
		}

		took := time.Since(start)

		rows, err := db.Query("EXPLAIN QUERY PLAN " + backfill)
		if err != nil {
			panic(err)
		}

		var plan []string

		for rows.Next() {
			var a, b, c int

			var detail string

			if err := rows.Scan(&a, &b, &c, &detail); err != nil {
				panic(err)
			}

			plan = append(plan, detail)
		}

		_ = rows.Close()
		_ = eng.Close()
		_ = db.Close()

		fmt.Printf("  %-44s open=%-12v plan=%s\n", label, took.Round(time.Millisecond), join(plan))
	}
}

func join(parts []string) string {
	out := ""

	for i, p := range parts {
		if i > 0 {
			out += " | "
		}

		out += p
	}

	return out
}
```

Output (v4.8.0):

```
rows=10000
  as shipped                                   open=30ms         plan=SCAN meta_stream_log USING INDEX idx_stream_log_event_id
  as shipped                                   open=28ms         plan=SCAN meta_stream_log USING INDEX idx_stream_log_event_id
  with partial index idx_stream_log_unbackfilled open=1ms          plan=SCAN meta_stream_log USING INDEX idx_stream_log_unbackfilled
  with partial index idx_stream_log_unbackfilled open=1ms          plan=SCAN meta_stream_log USING INDEX idx_stream_log_unbackfilled
rows=100000
  as shipped                                   open=157ms        plan=SCAN meta_stream_log USING INDEX idx_stream_log_event_id
  as shipped                                   open=181ms        plan=SCAN meta_stream_log USING INDEX idx_stream_log_event_id
  with partial index idx_stream_log_unbackfilled open=2ms          plan=SCAN meta_stream_log USING INDEX idx_stream_log_unbackfilled
  with partial index idx_stream_log_unbackfilled open=1ms          plan=SCAN meta_stream_log USING INDEX idx_stream_log_unbackfilled
  legacy row after next open: event_id="01LEGACY"
rows=300000
  as shipped                                   open=280ms        plan=SCAN meta_stream_log USING INDEX idx_stream_log_event_id
  as shipped                                   open=273ms        plan=SCAN meta_stream_log USING INDEX idx_stream_log_event_id
  with partial index idx_stream_log_unbackfilled open=1ms          plan=SCAN meta_stream_log USING INDEX idx_stream_log_unbackfilled
  with partial index idx_stream_log_unbackfilled open=1ms          plan=SCAN meta_stream_log USING INDEX idx_stream_log_unbackfilled
```

</details>

💘 Generated with Crush
````

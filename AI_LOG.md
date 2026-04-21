# AI_LOG.md

## Tools Used

- **Claude** — primary AI pair programmer throughout the build

## Approximate Split

- ~40% hand-written (foder structure,architectural decisions, transaction ownership design, test assertions, debugging compile errors)
- ~60% AI-generated (boilerplate repo implementations, controller wiring, HTML templates, seed data)

## Most Useful Prompts

1. **"Write the CompleteCourse usecase method where a single pgx.Tx must wrap CourseCompletion insert, enrollment update, certificate creation, and candidate status update. The certificate usecase must accept the tx as a parameter, not open its own."**
   → Generated the correct atomic pattern with `defer tx.Rollback(ctx)` as safety net. One transaction owns all four writes — if any step fails, nothing is persisted.

2. **"Gaps i saw: 1. Assessment status transition is slightly ambiguous — The plan inserts an extra 'enrolled' status on pass that isn't in the doc's enum. This should just stay as assessment_pending cleared, and only move to in_training after the enrollment POST. 2. candidate_usecase.go is a new addition not in the doc — The plan adds a candidate_usecase.go for status queries and timeline. The doc assigns the timeline to the event log section, not a separate candidate usecase. 3. GET /candidates isn't in the doc — It's a reasonable design call but it's an addition, not a direct doc trace. 4. Framework — use Gin not Echo. 5. MongoDB transactions require a replica set — need to handle this or switch DB."**
   → This prompt caught 5 real gaps in the AI's plan before any code was written. The AI corrected all 5 in the plan. Reviewing the plan saved hours of rework.

3. **"Write the cooldown enforcement test as a real integration test against a live DB — seed a candidate, fail an attempt, immediately retry (expect block), expire the cooldown in the DB directly, retry again (expect success)."**
   → Generated clean test structure with `truncateTables` isolation. Directly manipulates DB state to simulate time progression instead of relying on `time.Sleep` or mocked clocks.

4. **"Generate the PostgreSQL schema with proper FK constraints, enums, and indexes for the hot query paths."**
   → Schema was correct on first pass — proper `candidate_status` enum, composite unique constraints, and indexes on every column used in a `WHERE` clause. Saved ~30 minutes of manual DDL writing.

## One Thing the AI Got Wrong (That I Caught)

**The DBTX interface definition.** Claude initially defined a shared `DBTX` interface to abstract over both `*pgxpool.Pool` and `pgx.Tx`. This won't work in Go because `*pgxpool.Pool.Exec` returns `pgconn.CommandTag`, not `interface{ RowsAffected() int64 }`. Go's structural typing requires exact return type signatures — you can't return a concrete type where an interface return type is expected, even if the concrete type implements that interface.

**Fix applied:** Replaced the DBTX interface entirely with explicit `pgx.Tx` parameters on methods that need transaction support. Pool-based methods use the embedded pool directly. Cleaner and no type system fighting.

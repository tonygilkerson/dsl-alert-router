# Alert Router DSL (Hello World Experiment)

A minimal, zero-I/O Go DSL exercise for learning how LLMs interact with typed ASTs, semantic validators, bounded repair loops, and pure evaluators before investing in custom lexers or full code generation.

## What We Built So Far

1. **Moved from abstract DSL theory to a pure starter domain:** Skipped a REST/file todo app in favor of an alert-routing spec (`alert_router.yaml`) with three semantic invariants:
   - Unique rule names and valid routes (`silent`, `digest`, `page`).
   - Type-safe conditions (`muted` with bool, `severity` with `info`/`warning`/`critical`, `age_minutes` with non-negative numbers).
   - No unreachable rules after a catch-all (`age_minutes >= 0` or `> 0`).
2. **Implemented `routerdsl.go`:**
   - AST types: `RouterSpec`, `AlertRule`, `Condition`, and `Alert`.
   - `ParseRouterSpec`: strict YAML decoding (`KnownFields(true)`) to reject unknown/hallucinated keys.
   - `ValidateRouterSpec`: returns path-scoped `[]string` diagnostics suitable for repair prompts.
   - `Evaluate` + `matchNum`: pure rule evaluator with `, ok` type guards.
3. **Added tests and a CLI gate (`routerdsl_test.go`, `main.go`):**
   - Verified `go test ./...` passes on the invariant-catching test case.
   - Wired `main.go` to gate evaluation on `ValidateRouterSpec` and accept either `-json` or `-muted` / `-severity` / `-age` flags.
4. **Ran an initial LLM repair check:** Handed a broken fixture and diagnostics to the Pi coding agent. It read `routerdsl.go` directly—useful for repo-grounded coding, though an isolated/no-tools run is better if you want to test diagnostic clarity in isolation.

## File Layout

- `routerdsl.go` — AST structs, `ParseRouterSpec`, `ValidateRouterSpec`, `Evaluate`, `toFloat64`, `matchNum`.
- `routerdsl_test.go` — Invariant tests (and room for table-driven `Evaluate` tests).
- `main.go` — CLI wrapper (`-spec`, `-json`, `-muted`, `-severity`, `-age`).
- `alert_router.yaml` — Sample valid routing spec.
- `bad_router.yaml` — Sample fixture violating uniqueness, enum/type rules, and catch-all ordering.

## Quick Commands

```bash
go test ./...
go run routerdsl.go main.go -spec alert_router.yaml -severity critical -age 2
go run routerdsl.go main.go -spec alert_router.yaml -json '{"Muted":false,"Severity":"warning","AgeMinutes":45}'
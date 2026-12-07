---
name: go-idioms
description: The Go conventions this code base follows, including what is new in Go 1.27. Read it before writing or reviewing Go here, especially if your instinct comes from another language or from older Go.
---

# Go in this repository

The developer comes from another stack and the entry is judged on how
idiomatic the Go is. Prefer the plain construct a Go reviewer expects over a
pattern carried in from elsewhere.

## Packages and names

- A package is named for what it provides (`catalog`, `planner`), never
  `util`, `common`, `models` or `helpers`. Everything lives under
  `internal/`; only `cmd/` builds a binary.
- Names do not repeat the package: `catalog.Skill`, not `catalog.CatalogSkill`.
  No `Get` prefix on getters. Short names for short scopes.
- Dependencies point inward: packages that talk to HTTP, SQL or the LLM
  import the domain packages, never the reverse.
- An interface is declared by the package that uses it, with the few methods
  that package needs. Constructors return concrete types.
- Every exported identifier has a doc comment that starts with its name and
  says what it is for, not how it works.

## Values and errors

- Make the zero value useful, or make it invalid in an obvious way and
  validate at the boundary. Small immutable values are passed by value.
- A closed set of values is a named type with constants. When the values
  are ordered it is an integer type with `String`, `MarshalText` and
  `UnmarshalText`, so that JSON, the database and templates all read the same
  names (see `catalog.Level`). When they are only labels, a string type is
  enough (see `catalog.PresetKind`).
- Return errors; panic only on a programming error at start-up, such as
  embedded data that fails validation.
- Wrap with `fmt.Errorf("package: doing what: %w", err)`. Callers test with
  `errors.Is` or `errors.AsType[T]`, never by comparing strings.
- Handle an error once: either return it or log it.

## Standard library, Go 1.27

Reach for these before writing a loop or adding a module:

- `slices`, `maps`, `cmp`, `min`, `max`, `for i := range n`, and iterators
  (`iter.Seq`, `slices.Collect`, `slices.Sorted(maps.Keys(m))`). Never let
  map iteration order reach output: sort first.
- `encoding/json/v2` with explicit wire types at the edges and
  `json.RejectUnknownMembers(true)` for input we own. `uuid` for IDs.
- `net/http` routing with method patterns (`mux.HandleFunc("GET /p/{id}", h)`)
  and `r.PathValue`; `http.NewCrossOriginProtection` for form posts.
- `log/slog` with key-value pairs; no formatted strings in log messages.
- `context` as the first parameter of anything that does I/O, and
  `signal.NotifyContext` for shutdown. `sync.WaitGroup.Go` for goroutines
  that must be waited for.
- `time.Duration` and `time.Time` in domain types; convert to numbers only
  at the edges. Code that needs the current time takes a clock.

`go fix -diff ./...` is part of the gate and reports constructs that have a
newer form.

## Tests

- Tests live in the `_test` package and use only the exported API, unless
  the thing under test is unexported for a reason.
- Table-driven with named cases and `t.Run`; `t.Parallel()` in tests and
  subtests; `t.Context()` where a context is needed.
- No sleeping and no real network: `testing/synctest` for time,
  `net/http/httptest` for HTTP, a temporary directory for SQLite.
- Compare whole values and print `got` then `want`. A test that cannot fail
  is worse than no test.

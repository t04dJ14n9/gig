# CLAUDE.md

Guidance for Claude Code when working in this repository.

## Project Overview

**Gig** is a Go interpreter for embedding Go source in Go applications, for rule engines and scripting. Pipeline:

```
Go source -> go/parser -> go/types (type check) -> go/ssa -> direct SSA interpreter (internal/interp)
```

The root module depends on `golang.org/x/tools` (SSA), plus `google/uuid`, `spf13/cast` and `tidwall/gjson`, which only the tests and examples import.

## Commands

```bash
# Build and test the root module
go build ./...
go test -race ./...

# Run one test
go test -run TestName ./tests/

# Gig-only benchmarks. BenchmarkStress_* runs for hours; leave it out.
go test -bench='^BenchmarkGig_' -benchmem -count=6 -run='^$' -timeout=60m ./tests/

# Nested modules have their own go.mod files and are not covered by ./...
(cd cmd/gig && go test -race ./...)        # the CLI pins a published gig release
(cd benchmarks && go vet ./...)
(cd examples/custom && go run .)

# Lint. CI pins golangci-lint v2.4.0 for the root module and for cmd/gig.
golangci-lint run --timeout=5m
(cd cmd/gig && golangci-lint run --timeout=5m)

# Regenerate dependency wrappers (examples/custom/mydep/packages).
# Use go1.23.1 so the generated code only uses APIs in the declared minimum Go version.
(cd cmd/gig && GOTOOLCHAIN=go1.23.1 go run . gen ../../examples/custom/mydep)
```

Run the pinned lint with `GOTOOLCHAIN=go1.23.1` when the local Go is newer than the one the linter binary was built with. Otherwise it fails to load export data.

## Architecture

| Package | Role |
|---|---|
| `gig.go` | Public API: `Build`, `Run`, `RunWithContext`, `WithRegistry`, `WithAllowPanic` |
| `internal/frontend/` | Parsing, type checking, auto-import, banned-import checks |
| `internal/interp/` | SSA interpreter: frames, instruction dispatch (`ops.go`), goroutines, defer/panic/recover, host calls, closures |
| `importer/` | Registry of host packages (`ExternalPackage`). Bridges registered host types into `go/types` (`typeconv.go`) |
| `host/` | `host.Environment`: lookup of registered packages, types and functions for the frontend and the interpreter |
| `value/` | `value.Value`, a 32-byte tagged union, and the converter between `Value`, reflect and `any` |
| `model/external/` | `ExternalObject` metadata for registered package members |
| `cmd/gig/` | Separate module. CLI with `init`, `gen` and `dump`. `gentool/` generates DirectCall wrappers |
| `stdlib/packages/` | Generated wrappers for the standard library. Do not edit by hand |
| `examples/custom/mydep/packages/` | Generated wrappers for the example. Regenerate with `gig gen` |

### Public API

```go
prog, err := gig.Build(source, opts...)  // compile Go source
result, err := prog.Run("main")          // 10s default timeout
result, err := prog.RunWithContext(ctx, "main", args...)

gig.WithRegistry(r)    // custom package registry
gig.WithAllowPanic()   // allow panic() in interpreted code
```

### Value System

`value.Value` is a tagged union of `kind`, `size`, `num` and `obj` (`value/value.go`). Scalars are stored in `num`. Composite values go through `obj`.

### External Packages

1. `importer.RegisterPackage(path, name)` returns an `*ExternalPackage`. Add members with `AddFunction`, `AddType`, `AddVariable` and `AddConstant` (`importer/external.go`).
2. `cmd/gig gen <dir>` generates DirectCall wrappers that call without reflection. Generated files go under `packages/` in the target directory.

Type identity: a host type is declared in the package scope under the name it was registered with. That name can differ from the reflect name when a host package exports an alias (for example `encoding/json.RawMessage` on newer Go toolchains).

## Security and Limits

- The frontend rejects imports of `unsafe` and `reflect` (`DefaultBannedImports`, `internal/frontend/builder.go`). `panic()` is rejected unless `WithAllowPanic()` is set.
- The interpreter polls the context every 1024 instructions (`cancelCheckInterval`, `internal/interp/frame.go`) and observes it in blocking channel operations. Host functions must handle their own cancellation through an explicit `context.Context` argument.
- Call depth is capped at 1024 (`defaultMaxDepth`, `internal/interp/engine.go`).

### Known Limitations

These are current behaviour, not design intent. Remove an entry once it is fixed and tested.

- Recursion that re-enters the interpreter through a host callback or an interface method does not count toward the depth cap. Unbounded recursion like this crashes the process with a fatal Go stack overflow that `recover` cannot catch.
- A panic in an interpreted goroutine that nothing recovers is discarded, and `Run` returns `nil`.
- Package-level globals are shared by every `Call` on a `Program` and are not synchronized. Running one `Program` concurrently is a data race on globals. Compile one `Program` per concurrent user.

## Testing

- `tests/` holds the correctness, strange-syntax, concurrency, stress, fuzz and known-issue suites. Interpreted sources live in `tests/testdata/`.
- `gig_test.go` and `cancellation_test.go` test the public API. Package unit tests are alongside their packages.
- `benchmarks/` holds cross-interpreter benchmarks against Yaegi and GopherLua. It is a separate module.

## Documentation

- `docs/PLAN.md` is the rationale for the direct SSA interpreter.
- `docs/superpowers/specs/` and `docs/superpowers/plans/` hold dated design specs and plans. Their status lines can be out of date.
- Other files in `docs/` predate the current interpreter. Check the date and the code before relying on them.

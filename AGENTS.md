# AGENTS.md — go-testgen

Go CLI tool that generates unit test scaffolding in "padiazg style".

## Project state

Initialized and released (see `CHANGELOG.md`; releases are cut with `git tag v*.*.*` + push, which triggers `.github/workflows/release.yml` via goreleaser). Requires Go 1.27+ (`go.mod`); release binaries are built with the same Go version pinned in the release workflow.

## Quick start

```bash
# Build (stamps version via ldflags)
make build

# Test / lint / all pre-push checks
make test        # go test -race ./...
make lint        # golangci-lint run ./...
make preflight   # lint + test + fieldalignment (runs automatically in .git/hooks/pre-push)

# Install locally
make install
```

Note: prebuilt dev tools (golangci-lint, fieldalignment) must be built with a Go version >= the one whose export data they decode, or they fail with `export data version N is greater than maximum supported version M` — reinstall them with `go install ...@latest` after a Go upgrade.

## Architecture

```
go-testgen/
├── main.go                  # package main entrypoint
├── cmd/                     # Cobra commands (package cmd): gen, gen-cases, inspect, report, version
├── internal/
│   ├── analyzer/            # go/packages-based analysis: FuncInfo, scanner, interface resolution
│   ├── astreader/           # AST helpers
│   ├── config/              # YAML/JSON config loader (.go-testgen.yaml)
│   ├── generator/           # generators (simple/table/mock), style selection, suggestions
│   ├── spec/                # .testspec.yaml parsing for gen-cases
│   └── testdata/
├── pkg/
│   ├── utils/               # parsing helpers
│   └── version/             # ldflags-stamped version info
├── doc/                     # mkdocs site (published to GitHub Pages)
├── skills/                  # AI agent skills (WIP)
├── .goreleaser.yml
├── Makefile
└── go.mod
```

## Commands

```bash
# Generate test scaffolding
go-testgen gen <./pkg/path> <FuncName>
go-testgen gen <./pkg/path> <ReceiverType.MethodName>

# Materialize test cases from a .testspec.yaml
go-testgen gen-cases <spec-file>

# Debug: inspect parsed FuncInfo
go-testgen inspect <./pkg/path> <FuncSpec>

# Package test coverage overview
go-testgen report <./pkg/path>

# gen flags
-o, --output <file>   # output file (default: auto-detect; '-' for stdout)
-v, --verbose         # show parsed FuncInfo
--config <path>       # config file path
--style <style>       # check | table | simple (default: from config or check)
--mock-from <spec>    # generate mocks from an interface spec
--pkg <name>          # package name for generated mock files (standalone mode)
```

## Style conventions (must match)

- Check function type alias: `type checkXxxFn func(*testing.T, *Receiver, *Result)`
- Check var: `var checkXxx = func(fns ...checkXxxFn) []checkXxxFn { return fns }`
- Table field `before func(*Receiver)` for mock injection
- Error check: `checkXxxError(want string) checkXxxFn`
- Test cases have `wantErr bool` when function returns error

## Config

`.go-testgen.yaml` search order: flag → cwd (`.go-testgen.yaml`, `.go-testgen.yml`, `.go-testgen.json`) → `$HOME` → defaults.

## Reference repos

- `github.com/padiazg/notifier` — `engine/engine_test.go`, `connector/webhook/webhook_test.go`
- `github.com/padiazg/ollama-tools` — `models/ollama/model_test.go`

## Known limitations

- A binary built with Go X cannot type-check projects whose `go.mod` declares a newer Go version (go/types hard-fails: `package requires newer Go version`). The CLI prints a rebuild hint when this happens (issue #26).
- No generics support (show warning)
- No gRPC/proto reflection
- Formatting uses `go/format.Source` only (no goimports integration)

## Future enhancements (v2)

### Interface return type detection
Functions returning interfaces should suggest `check` style (not `table`), because:
- Interfaces are hard to compare as whole values
- Check-functions allow asserting individual aspects

**Implementation:**
- Add `ReturnsInterface bool` to `FuncSummary` in `internal/analyzer/scan_types.go`
- Populate in `scanner.go:buildFuncSummary` using `types` package to detect interface types
- Update `suggest.go` to return `StyleCheck` when `ReturnsInterface` is true

### Variadic parameter display
Variadic parameters (`args ...any`) should display correctly in signatures.

**Implementation:**
- Update `typeToString` in `analyzer/analyzer.go` to handle `*ast.Ellipsis`:
  ```go
  case *ast.Ellipsis:
      return "..." + typeToString(t.Elt)
  ```
- Sync the same fix to `scanner.go:typeToString`

### Unexported functions (black/white box tests)
Include unexported functions in reports, identified by a marker. This enables:
- **Black box tests**: Test exported functions only
- **White box tests**: Test unexported functions for internal behavior

**Implementation:**
- Add `IsExported bool` field to `FuncSummary` (done)
- Scanner now includes all functions, both exported and unexported
- Future: add marker in report output to distinguish exported vs unexported

## Stage 8 — VSCode Extension

Optional. TypeScript extension that calls `go-testgen` CLI as child process.

**Architecture:** extension calls `go-testgen gen <pkgPath> <FuncSpec> --output <file>` via `child_process.execFile`.

**Prerequisite:** `go-testgen` must be installed:
```bash
go install github.com/padiazg/go-testgen@latest
# or locally
cd go-testgen && make install
```

**Project location:** `go-testgen-vscode/` (sibling to `go-testgen/`).

**Key files:**
- `package.json` — manifest with `go-testgen.binaryPath` config
- `src/funcDetector.ts` — regex-based Go func detection at cursor
- `src/go-testgenCli.ts` — child process wrapper
- `src/extension.ts` — registers command + Code Action provider

**Publish:**
```bash
npm install -g @vscode/vsce
vsce package
vsce publish  # requires Microsoft account
```

## Future enhancements (v2)

### X_test (external test package) generation
Currently `go-testgen` generates new test files in the same package as the source. When merging into an existing `package X_test` file, same-package refs are qualified (option A, v1). A future enhancement would generate new test files in `package X_test` (option B) via config/flag, for repos that prefer external test packages. Would require: auto-detecting existing `X_test` sibling files, emitting `package X_test`, qualifying all same-package types/constructors, and injecting the source package import.
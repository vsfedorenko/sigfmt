# CLAUDE.md

**Context & Guidelines for AI Assistants**

## Project: `sigfmt`
- **Type:** formatter for Go function signatures (Go 1.26+): a gofmt-style
  command, a library and a `golangci-lint` plugin.
- **Goal:** format signatures of functions, methods, literals, interface
  methods, func-typed struct fields and other func types: named, of a
  variable, in a map or slice type. Nothing else in a file is touched.

## Core Logic
1.  **Collapse:** If a multi-line signature fits `line-length` -> collapse to one line.
2.  **Pack:** If it doesn't fit:
    - **Funcs** (declarations, methods, literals, func types): a one-param-per-line layout is kept;
      any other layout is packed (many params per line). Always packed when
      `param-groups` is set.
      A packed one may close on a line of its own (`) error {`), gofumpt's form.
    - **Interface methods / struct fields:** packed when `pack-interface-methods` /
      `pack-struct-fields` is on (default); otherwise handled like funcs.
3.  **gofmt:** in a gofmt-formatted file the result stays gofmt-formatted:
    the spacing gofmt changes around a rewritten signature is part of the fix.

## Architecture
Modelled on gofmt / gofumpt: one formatter package, thin front ends.
- **`format/`** (standard library only): `Source(src, opts)` and
  `Fixes(fset, file, src, opts)`. `signature.go` finds signatures,
  `layout.go` decides (one line / packed / keep), `pack.go` packs, `print.go`
  writes types on one line, `source.go` reads the line around a signature,
  `gofmt.go` folds gofmt's respacing into the fixes, `converge.go` makes one
  run final, `crlf.go` handles `\r\n` sources.
- **`cmd/sigfmt/`**: the command, like `cmd/gofmt` (`-l`, `-w`, `-d`, stdin).
  `main.go` has the flags, `files.go` formats files side by side and prints
  them in order.
- **`analyzer.go`, `plugin.go`**: `NewAnalyzer()` and the golangci-lint module
  plugin `New()`. Both only report `format.Fixes`. *Diag:* "Signature can be
  formatted more compactly", *Fix:* "Format signature" (constants in
  `analyzer.go`).
- **`internal/config/`** (standard library only): `Settings`, the settings
  under their one set of names, how they merge and are checked.
- **`internal/configfile/`**: the command's `.sigfmt.yml` and `.editorconfig`
  reading, and the per-file resolution (flags > .sigfmt.yml > .editorconfig >
  defaults). The plugin does not use it.
- **`internal/flags/`**: the setting flags shared by command, analyzer and tests.

## Configuration
`config.Settings` -> `format.Options`. Defaults: `line-length: 120`,
`tab-width: 8`, `pack-struct-fields: true`, `pack-interface-methods: true`,
`param-groups: []`, `ignore-tests: false`; `editorconfig: true` in the
command only. Same names in `.sigfmt.yml`, golangci-lint settings and flags;
`max-line-len` is the deprecated alias of `line-length`. A new setting goes
in `config.Settings`, `internal/flags`, `schema/sigfmt.schema.json` (a test
checks it matches) and the README table.

## Testing & Workflow
- **Asserts:** the standard `testing` package only, table-driven.
- **Golden tests:** `format/testdata/**/*.input` -> `.golden`; flags on the
  first line of an input (`//sigfmt -line-length=80`). Every case is also
  checked for idempotence, gofmt-cleanliness and `Fixes` == `Source`.
- **Documentation:** `format/docs_test.go` runs the `diff` examples of
  `README.md` and `docs/` through sigfmt.
- **Analyzer tests:** `testdata/src/` via `analysistest` (`// want "msg"`).
- **Run:** `make test` (or `go test ./...`). Fuzz: `make fuzz`.
- **Changing output:** edit `format/`, run `make test`, then
  `make test-update-golden` and review the `.golden` diff.
- **CI/CD:** GitHub Actions for tests (`ci.yml`), releases (`release.yml`), dependencies (`dependabot.yml`).

## Guidelines
1.  **Tests:** Run `make test` after changes.
2.  **Golden Files:** review `.golden` diffs; they are the spec.
3.  **Style:** English comments; idiomatic Go; keep `format/` free of
    dependencies outside the standard library.
4.  **Perf:** Minimize allocations, avoid type loading.

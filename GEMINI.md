# GEMINI.md

**Context & Guidelines for AI Assistants**

## Project: `sigfmt`
- **Type:** `golangci-lint` plugin (Go 1.26+).
- **Goal:** Check/format function signatures (declarations, methods, literals, interfaces, struct fields).

## Core Logic
1.  **Collapse:** If a multi-line signature fits `max-line-len` -> collapse to one line.
2.  **Pack:** If it doesn't fit:
    - **Funcs** (declarations, methods, literals): a one-param-per-line layout is kept;
      any other layout is packed (many params per line). Always packed when
      `param-groups` is set.
    - **Interface methods / struct fields:** packed when `pack-interface-methods` /
      `pack-struct-fields` is on (default); otherwise handled like funcs.
- *Diag:* "Signature can be formatted more compactly", *Fix:* "Format signature"
  (constants in `internal/format/formatter.go`).

## Architecture
- **`linter.go`**: AST-based, syntax-only (fast). Custom rendering (no `go/printer`).
  Picks a formatter per kind of signature.
- **`internal/format`**: one formatter per kind — `Func` (declarations and
  literals), `InterfaceMethod`, `StructField` — sharing collapse, packing
  (`pack.go`) and the comment/no-op guards (`formatter.go`).
- **`linter_test.go`**: `analysistest` framework. Tests use `// want "msg"` and `.golden` files.

## Configuration
Passed to `New()`. Defaults: `max-line-len: 120`, `tab-width: 8`, `pack-struct-fields: true`, `pack-interface-methods: true`, `ignore-tests: false`, `param-groups: []`. The CLI (`cmd/sigfmt`) takes the same settings as flags.

## Testing & Workflow
- **Asserts:** testify (`assert`/`require`).
- **Dir:** `testdata/src/{features,limits,settings}`.
- **Run:** `make test` (or `go test ./...`).
- **Update Diagnostics:**
    1. Modify the constants in `internal/format/formatter.go`.
    2. Update test files (`.go`) and expectations (`.golden`).
    3. Run `make test-update-golden`.
- **CI/CD:** GitHub Actions for tests (`ci.yml`), releases (`release.yml`), dependencies (`dependabot.yml`).

## Guidelines
1.  **Tests:** Run `make test` after changes.
2.  **Golden Files:** Sync `.go` comments and `.golden` content when changing logic.
3.  **Style:** English comments, constants for strings.
4.  **Perf:** Minimize allocations, avoid type loading.
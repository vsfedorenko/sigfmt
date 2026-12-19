# Contributing to sigfmt

Thank you for your interest in contributing to **sigfmt**! This document covers
the basics of getting set up and the expectations for contributions.

## Getting Started

1. **Fork** the repository and clone your fork.
2. Ensure you have **Go 1.26+** installed ([downloads](https://go.dev/dl/)).
3. Optionally install [`golangci-lint`](https://golangci-lint.run/usage/install/).
4. Create a feature branch: `git checkout -b my-feature`.

## Development Setup

The full project context for AI assistants and contributors is documented in
[`CLAUDE.md`](./CLAUDE.md). It covers the architecture, core logic, and testing
workflow. Read it first if you plan to change the formatter.

## Building & Testing

Common tasks are provided via the `Makefile`:

| Command                     | Description                              |
|-----------------------------|------------------------------------------|
| `make test`                 | Run all tests                            |
| `make test-race`            | Run tests with the race detector         |
| `make test-coverage`        | Generate an HTML coverage report         |
| `make test-update-golden`   | Regenerate `.golden` expected files      |
| `make test-clean`           | Run tests without cache                  |
| `make bench`                | Run the benchmark suite                  |
| `make fuzz`                 | Fuzz the formatter for 60s               |
| `make fmt`                  | Format code (`gofmt -s`)                 |
| `make lint`                 | Run `golangci-lint`                      |
| `make vet`                  | Run `go vet`                             |
| `make check`                | Run fmt + vet + lint + test              |

## Golden Files Workflow

The formatter is tested the way gofmt is: every `format/testdata/**/*.input`
file is formatted and compared with the `.golden` file next to it. The first
line of an input may give flags, for example `//sigfmt -max-line-len=80`.

When you change the output:

1. Add or change an `.input` file under `format/testdata/`.
2. Regenerate the expected output:

   ```bash
   make test-update-golden
   ```

3. Review the diff carefully — `.golden` changes should match your intent, not
   just make the tests pass.
4. Run the full suite to confirm:

   ```bash
   make test
   ```

The analyzer and the golangci-lint plugin are tested with
[`analysistest`](https://pkg.go.dev/golang.org/x/tools/go/analysis/analysistest)
on the packages under `testdata/src/`, which carry `// want "..."` comments.

## Code Style

- Run `gofmt -s -w .` (or `make fmt`) before committing.
- Keep comments in English.
- Tests use the standard `testing` package, table-driven.
- Keep `format/` free of dependencies outside the standard library.
- Minimize allocations; the formatter should stay fast.

## Pull Requests

1. Ensure `make test` passes locally.
2. Update `.golden` files if you changed the output (see above).
3. Verify `gofmt -s -l .` produces no output (code is formatted).
4. Add tests for new behavior.
5. Keep commits focused; use clear commit messages.

See the pull request template for the full checklist.

## Reporting Issues

Use the [issue templates](https://github.com/vsfedorenko/sigfmt/issues/new/choose)
to file bug reports or feature requests. For security vulnerabilities, see
[SECURITY.md](./SECURITY.md) — **do not open a public issue**.

## Code of Conduct

By participating in this project you agree to abide by the
[Code of Conduct](./CODE_OF_CONDUCT.md).

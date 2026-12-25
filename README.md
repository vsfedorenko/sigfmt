# sigfmt — Linter for Go Function Signatures

[![Go Reference](https://pkg.go.dev/badge/github.com/vsfedorenko/sigfmt.svg)](https://pkg.go.dev/github.com/vsfedorenko/sigfmt)
[![GitHub Release](https://img.shields.io/github/v/release/vsfedorenko/sigfmt)](https://github.com/vsfedorenko/sigfmt/releases)
[![Go Version](https://img.shields.io/badge/Go-%3E%3D%201.26-blue)](https://golang.org/dl/)
[![CI](https://github.com/vsfedorenko/sigfmt/actions/workflows/ci.yml/badge.svg)](https://github.com/vsfedorenko/sigfmt/actions/workflows/ci.yml)
[![codecov](https://codecov.io/gh/vsfedorenko/sigfmt/branch/main/graph/badge.svg)](https://codecov.io/gh/vsfedorenko/sigfmt)
[![Go Report Card](https://goreportcard.com/badge/github.com/vsfedorenko/sigfmt)](https://goreportcard.com/report/github.com/vsfedorenko/sigfmt)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

`sigfmt` is a **formatter for Go function signatures**: a command that works
like `gofmt`, a Go library, and a **golangci-lint plugin**. It collapses
multi-line signatures that fit on one line and packs long signatures compactly,
keeping diffs clean and code readable. It touches nothing else in a file.

## 🎯 Motivation

### The Problem

The standard `gofmt` formatter provides basic formatting but leaves freedom of choice when breaking long function signatures across multiple lines. This often leads to inconsistency, poor readability, and polluted git history.

**1. Polluted git history:**
Unnecessary changes appear in diffs when different developers format code differently.

```diff
- func Save(data []byte,
-     path string) error {
+ func Save(data []byte, path string) error {
```

**2. Bloated interfaces and structs:**
Without parameter packing, interfaces and structs take up excessive vertical space.

```go
// Takes 16 lines for just three simple methods!
type UserService interface {
    Create(
        name string,
        email string,
        age int,
    ) error
    // ...
}
```

### The Solution

`sigfmt` solves these problems by enforcing strict but reasonable rules:
- **Compactness**: If a signature fits on one line (considering the limit), it *must* be on one line.
- **Structure**: If a signature is long, it should be formatted to use vertical space most efficiently.
- **Automation**: The linter points out problems and suggests automatic fixes.

## 🚀 Features

The linter analyzes:
- **Function declarations** (`func Foo(...)`)
- **Type methods** (`func (s *S) Bar(...)`)
- **Anonymous functions / Literals** (`var f = func(...)`)
- **Methods in interfaces** (`type I interface { Method(...) }`)
- **Struct fields with function type** (`type S struct { Callback func(...) }`)
- **Named func types** (`type Handler func(...)`), formatted like functions;
  the name and any type params before `func` stay as written
- **Struct and interface types written inline**: a table-test struct
  (`tests := []struct { run func(...) }`), a `var x interface { ... }`, a
  struct nested in another struct. One inside a signature is formatted
  together with that signature
- A struct or interface type written on one line (`struct{ F func() }`,
  named or not) is left as is: gofmt keeps that form only for a short single
  field, and wrapping the field would make it spread the whole type
- **Generics (Go 1.18+)**: Correct handling of type parameters `[T any]`.
  Type parameters too long for the first line are wrapped onto their own
  lines

## 🛠 Installation

`sigfmt` is a plugin for `golangci-lint` **v2** (it uses the
[`plugin-module-register`](https://github.com/golangci/plugin-module-register)
module API introduced in v2.0.0). You build a custom `golangci-lint` binary that
includes the plugin, either from a released module version or from a local checkout.

### Option 1: From a released version (Recommended)

1.  Create a `.custom-gcl.yml` file in your project root:
    ```yaml
    version: v2.16.0 # any golangci-lint v2 release, see matrix below
    plugins:
      - module: 'github.com/vsfedorenko/sigfmt'
        version: v1.9.0 # Replace with the latest released tag
    ```

2.  Run the command to build the custom binary:
    ```bash
    golangci-lint custom
    ```
    This downloads `sigfmt` from the Go module proxy and produces a `custom-gcl`
    binary in the current directory.

### Option 2: From a local checkout

Useful while developing the plugin, or to test an unreleased commit:

1.  Create a `.custom-gcl.yml` next to your project (the `path` is relative to it):
    ```yaml
    version: v2.16.0
    plugins:
      - module: 'github.com/vsfedorenko/sigfmt'
        path: ../sigfmt # relative path to the plugin module root
    ```
2.  Run `golangci-lint custom`.

### Supported golangci-lint versions

sigfmt works with golangci-lint **v2**, through the module-plugin API. Building
the custom binary needs Go ≥ 1.26. These versions were tried end to end, with
sigfmt from the module proxy and from a local checkout: the plugin loads,
reports, `--fix` applies the fixes and a second run is clean.

| golangci-lint | sigfmt |
|---|---|
| v2.16.0 | v1.7.0 |
| v2.13.1, v2.12.2, v2.7.1 | v1.5 |

CI runs the newest of them on every change.

v1 (`golangci-lint` ≤ 1.x) is **not** supported: the v1 plugin API predates
`plugin-module-register`. If `golangci-lint custom` reports an unknown command,
upgrade golangci-lint to v2 first.

> **Build note (Linux, newer binutils):** if the custom build fails at link time
> with `collect2: fatal error: cannot find 'ld'` and the gcc command line contains
> `-fuse-ld=gold`, your binutils no longer ships the gold linker (dropped in
> binutils ≥ 2.44 on some distros). Build with `CGO_ENABLED=0` — the linter is
> pure Go and needs no cgo:
> ```bash
> CGO_ENABLED=0 golangci-lint custom
> ```

## ⚙️ Configuration

sigfmt has one set of settings, under the same names everywhere: in a
`.sigfmt.yml` file, in the golangci-lint plugin's settings and, with a leading
dash, as flags of the `sigfmt` command. The names follow golangci-lint
(`line-length` and `tab-width` are those of its `lll` linter).

| Setting | Type | Default | Description |
|---|---|---|---|
| `line-length` | int | `120` | Longest line a signature may sit on, in columns |
| `tab-width` | int | `8` | Columns a tab counts for |
| `pack-struct-fields` | bool | `true` | Pack func-typed struct fields that do not fit one line |
| `pack-interface-methods` | bool | `true` | Pack interface methods that do not fit one line |
| `param-groups` | list of lists | `[]` | Parameter types kept together on one line, such as `[["context.Context", "*sql.Tx"]]` |
| `ignore-tests` | bool | `false` | Skip `_test.go` files. Test files are often table-driven with intentionally wide signatures |
| `editorconfig` | bool | `true` | Command only: read `max_line_length` and `tab_width` from `.editorconfig` |

`max-line-len`, the name of `line-length` up to sigfmt 1.6, still works
everywhere; the command prints a note when it meets it.

### `.sigfmt.yml`: one file for the command, pre-commit and editors

Commit a `.sigfmt.yml` (or `.sigfmt.yaml`) at the root of the repository:

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/vsfedorenko/sigfmt/main/schema/sigfmt.schema.json
version: 1
line-length: 100
param-groups:
  - [context.Context, "*sql.Tx"]
```

The [JSON schema](schema/sigfmt.schema.json) gives editors completion and
validation. For each file, the `sigfmt` command takes its settings from, in
order:

1.  the flags on the command line;
2.  the nearest `.sigfmt.yml` in the file's directory or above it (a
    subdirectory of a monorepo can have its own), or the file named by
    `-config`;
3.  `.editorconfig`: `max_line_length` and `tab_width` (or `indent_size`, as
    the [EditorConfig](https://editorconfig.org) specification says), unless
    `editorconfig: false`;
4.  the defaults.

`sigfmt -print-config [path]` prints the settings that apply to a path and
the file they came from. A key sigfmt does not know, a value of the wrong
type, a line length of 0 or an unknown `version` is an error that names it, and
so is a second YAML document in the file.

### golangci-lint

Configure the linter in your project's `.golangci.yml` **v2 format** (note the
top-level `version: "2"` and `linters.settings` nesting — a v1-style top-level
`linters-settings` key is rejected by golangci-lint v2 with
`unsupported version of the configuration`). The settings go under
`linters.settings.custom.sigfmt.settings`, with the same keys as
`.sigfmt.yml` (but `version` and `editorconfig`).

The plugin reads only these settings, not `.sigfmt.yml` or `.editorconfig`,
so golangci-lint's configuration and its cache stay the single source of
truth. To keep the command and the plugin in step, give both the same
values: `sigfmt -print-config` prints the ones that apply, under the keys the
plugin takes (leave out `editorconfig`, which it does not).

**Generated files are skipped automatically.** Files carrying the
conventional [`Code generated ... DO NOT EDIT.`](https://go.dev/s/generatedcode)
header before the package clause (e.g. `*.pb.go` output, mocks, `zz_*`
stringers) produce no diagnostics — generated code is not hand-maintained.
There is no setting for this: it always applies, matching the behaviour of
golangci-lint core linters.

**Unknown settings are errors.** A setting sigfmt does not know, or one whose
value has the wrong type or cannot be used, stops golangci-lint with a message
that names it, so a typo is not silently ignored.

Files with `//line` directives are processed normally: layout goes by where
the text really is, and the directive survives any fix.

**Example `.golangci.yml`** (the `param-groups` shape included):

```yaml
version: "2"

linters:
  default: none
  enable:
    - sigfmt
  settings:
    custom:
      sigfmt:
        type: "module"
        description: "Advanced function signature formatter"
        settings:
          line-length: 120
          tab-width: 8
          pack-struct-fields: true
          pack-interface-methods: true
          param-groups:
            - ["context.Context", "*sql.Tx"] # Group ctx and tx together
            - ["context.Context"]            # Ensure ctx is on its own line (if no tx)
```

## 💡 Usage

### The `sigfmt` command

`sigfmt` works like `gofmt`: the same flags, the same output, the same exit
codes.

```bash
go install github.com/vsfedorenko/sigfmt/cmd/sigfmt@latest
```

Release builds are published for `linux`, `darwin` and `windows` on
`amd64`/`arm64` on the [releases page](https://github.com/vsfedorenko/sigfmt/releases),
and the repository doubles as a Homebrew tap:

```bash
brew tap vsfedorenko/sigfmt https://github.com/vsfedorenko/sigfmt
brew install vsfedorenko/sigfmt/sigfmt
```

Then run it on files or directories:

```bash
# List the files whose signatures would change
sigfmt -l .

# Rewrite them in place
sigfmt -w .

# Show what would change as a diff; exits 1 when there is one (use this in CI)
sigfmt -d .

# Format standard input to standard output (editors), with the settings of
# the file it belongs to
sigfmt < file.go
sigfmt -stdin-filename internal/api/file.go < file.go

# With options
sigfmt -l -line-length 100 -tab-width 4 .

# Settings from a file other than the nearest .sigfmt.yml, and what applies
sigfmt -l -config ci/sigfmt.yml .
sigfmt -print-config ./internal
sigfmt -w -param-groups "context.Context,*sql.Tx;io.Reader,io.Writer" .
```

Given a directory, `sigfmt` formats the `.go` files of the whole tree. Like the
go command's `./...`, it skips `vendor` and `testdata` directories, those whose
names begin with `.` or `_`, and those named by an
[`ignore` directive](https://go.dev/ref/mod) in `go.mod`,
unless you name them on the command line.
Without `-l`, `-w` or `-d` it prints the formatted source to standard output.

| Flag | Default | Description |
|---|---|---|
| `-l` | | List the files whose formatting differs from sigfmt's |
| `-w` | | Write the result to the source file instead of standard output |
| `-d` | | Display diffs instead of rewriting files; exit status 1 if any file differs |
| `-line-length` | `120` | Longest line a signature may sit on |
| `-tab-width` | `8` | Columns a tab counts for |
| `-pack-struct-fields` | `true` | Pack func-typed struct fields that do not fit one line |
| `-pack-interface-methods` | `true` | Pack interface methods that do not fit one line |
| `-param-groups` | _(none)_ | Parameter types kept together on one line: groups separated by `;`, types by `,` |
| `-ignore-tests` | `false` | Skip `_test.go` files |
| `-config` | | Read settings from this file instead of the nearest `.sigfmt.yml` |
| `-editorconfig` | `true` | Read `max_line_length` and `tab_width` from `.editorconfig` |
| `-stdin-filename` | | Format standard input as the file of this name: its settings and messages go by the name. For editors |
| `-print-config` | | Print the settings that apply to the path and exit |
| `-version` | | Print the version and exit |

The exit status is 0 on success, 1 when `-d` found a difference and 2 when a
file could not be read, parsed or written.

> **Coming from sigfmt 1.5?** The command used to be built on the `go vet`
> driver: `sigfmt ./...` printed diagnostics and exited 3. It now follows
> gofmt instead. `-fix` and `-diff` still work as aliases of `-w` and `-d`
> (and `-fix -diff` still only shows the diff), and `./...` still names the
> tree. What changed: a bare `sigfmt path` prints the formatted source and
> exits 0, so a check in CI should be `sigfmt -d .` or
> `test -z "$(sigfmt -l .)"`. The command no longer needs the Go toolchain at
> run time, and formats every `.go` file it is given whatever its build
> constraints.

### As a golangci-lint plugin

Build the custom binary (see [Installation](#-installation)), then:

```bash
# Run analysis
./custom-gcl run

# Automatically fix issues
./custom-gcl run --fix
```

Each signature sigfmt would rewrite is reported as
`Signature can be formatted more compactly`, on the line where the signature
closes, with the rewrite as the fix `Format signature`.

### As a library

Package [`format`](https://pkg.go.dev/github.com/vsfedorenko/sigfmt/format)
is the formatter itself. It depends only on the standard library and mirrors
`go/format`:

```go
import "github.com/vsfedorenko/sigfmt/format"

out, err := format.Source(src, format.DefaultOptions())
```

`format.Fixes` returns the same changes as text edits, one fix per signature,
for analyzers and editors. `sigfmt.NewAnalyzer()` wraps it as a standard
`analysis.Analyzer` for `singlechecker`, `multichecker` or `go vet -vettool`.

### In CI and in a team

`sigfmt -d` prints what would change and fails when there is something, so a
check needs no action or image, only Go. With GitHub Actions:

```yaml
- uses: actions/checkout@v7
- uses: actions/setup-go@v7
  with:
    go-version: stable
- run: go run github.com/vsfedorenko/sigfmt/cmd/sigfmt@v1.9.0 -d .
```

To give everyone on a project the same version, make it a
[tool](https://go.dev/doc/modules/managing-dependencies) of the module.
`go.mod` then holds the version:

```bash
go get -tool github.com/vsfedorenko/sigfmt/cmd/sigfmt@v1.9.0
go tool sigfmt -w .
```

### Pre-commit integration

The repo ships [`.pre-commit-hooks.yaml`](.pre-commit-hooks.yaml). Add to your
`.pre-commit-config.yaml`:

```yaml
repos:
  - repo: https://github.com/vsfedorenko/sigfmt
    rev: v1.9.0  # use the latest released tag
    hooks:
      - id: sigfmt        # check only: shows the diff and blocks the commit
      - id: sigfmt-fix    # manual stage: pre-commit run --hook-stage manual sigfmt-fix
```

### Editor integration

`sigfmt` reads standard input and writes standard output, so it plugs into
anything that can run a formatter. Give it the path of the file with
`-stdin-filename`, so that the nearest `.sigfmt.yml` and `.editorconfig`
apply. It can also rewrite the saved file (`sigfmt -w file.go`).

**VS Code** — with the
[Run on Save](https://marketplace.visualstudio.com/items?itemName=emeraldwalk.RunOnSave)
extension, append to `settings.json`:

```json
{
  "emeraldwalk.runonsave": {
    "commands": [
      {
        "match": "\\.go$",
        "cmd": "sigfmt -w '${file}'"
      }
    ]
  }
}
```

**Neovim** — with [conform.nvim](https://github.com/stevearc/conform.nvim),
after gofmt:

```lua
require("conform").setup({
  formatters_by_ft = { go = { "gofmt", "sigfmt" } },
  formatters = {
    sigfmt = { command = "sigfmt", args = { "-stdin-filename", "$FILENAME" }, stdin = true },
  },
  format_on_save = { timeout_ms = 500 },
})
```

Without a plugin, format the current buffer on save:

```lua
vim.api.nvim_create_autocmd("BufWritePost", {
  pattern = "*.go",
  callback = function(args)
    -- sigfmt -w edits the file in place; reload it into the buffer.
    vim.fn.system({ "sigfmt", "-w", vim.api.nvim_buf_get_name(args.buf) })
    vim.cmd("edit!")
  end,
})
```

**Other editors** — if your editor cannot run a command on save, use the
pre-commit hooks above: `sigfmt-fix` on the manual stage
(`pre-commit run --hook-stage manual sigfmt-fix`) applies the same changes
before every commit.

## 🧠 How It Works

`sigfmt` parses each file (no type information) and formats every signature by
the rule for its kind:

| Kind | Covers | When the signature doesn't fit on one line |
|---|---|---|
| **Functions** | declarations, methods, function literals | keeps a one-parameter-per-line layout; repacks any other layout |
| **Interface methods** | methods of interfaces declared with `type` | packs parameters (`pack-interface-methods`, on by default) |
| **Struct fields** | function-typed fields of structs declared with `type` | packs parameters (`pack-struct-fields`, on by default); counts the struct tag |

All three share the same two steps and the same guards.

#### 1. Collapse
**Goal:** Maximize compactness for short signatures.

The linter calculates the visual width of a signature if it were on a single line. If it fits within `line-length` (default 120), the signature **must** be collapsed. This applies to every kind of signature.

```diff
- func Sum(
-     a int,
-     b int,
- ) int { ... }
+ func Sum(a int, b int) int { ... }
```

#### 2. Pack
**Goal:** Use vertical space well for signatures that don't fit.

Packing puts as many parameters on each line as `line-length` allows. The
first parameters stay on the line with the opening `(`, wrapped lines are
indented one level, and the results stay on the last line. Whether a long
signature is packed depends on its kind.

##### A. Functions (respect a vertical layout)
When every parameter already sits on its own line, `sigfmt` leaves the
signature as written: that layout is a deliberate choice. Any other multi-line
layout is repacked, and so is a signature still on one line that runs past the
limit, even with a single parameter field (unless the params' `(` is itself
past the limit, as for a func literal deep in a call):

```diff
- func ProcessData(ctx context.Context, sourcePath string, destinationPath string,
-     overwriteExisting bool,
-     retryAttempts int, timeoutSeconds int) error {
+ func ProcessData(ctx context.Context, sourcePath string, destinationPath string, overwriteExisting bool,
+     retryAttempts int, timeoutSeconds int) error {
      // ...
  }
```

When `param-groups` is configured, long functions are always packed, so the
groups take effect.

A packed function may also close on a line of its own, `) error {`, the way
[gofumpt](https://github.com/mvdan/gofumpt) writes it. `sigfmt` accepts both
forms, so the two tools can run on the same code.

##### B. Interface Methods & Struct Fields (pack by default)
Interfaces and structs often hold many similar signatures, so packing them
keeps type definitions short:

```diff
  type Storage interface {
-     CopyObject(
-         ctx context.Context,
-         sourceBucket string,
-         sourceKey string,
-         destinationBucket string,
-         destinationKey string,
-     ) error
+     CopyObject(ctx context.Context, sourceBucket string, sourceKey string, destinationBucket string,
+         destinationKey string) error
  }
```

With `pack-interface-methods: false` (or `pack-struct-fields: false`) these
signatures are handled like functions: they still collapse when they fit, and
a one-parameter-per-line layout is kept.

##### C. Parameter Groups (Advanced)
When configured with `param-groups`, the linter keeps semantically related
parameters together. Groups are matched in order against consecutive
parameter types; after a group, the rest of the parameters move to the next
line unless they all fit on the current one.

```yaml
param-groups:
  - ["context.Context", "*sql.Tx"]  # Always group ctx and tx
  - ["context.Context"]              # If no tx, keep ctx on its own line
```

<!-- sigfmt -param-groups=context.Context,*sql.Tx;context.Context -->
```diff
- func QueryWithRetries(
-     ctx context.Context,
-     tx *sql.Tx,
-     query string,
-     maxRetries int,
-     backoffMillis int,
-     args ...interface{},
- ) error {
+ func QueryWithRetries(ctx context.Context, tx *sql.Tx,
+     query string, maxRetries int, backoffMillis int, args ...interface{}) error {
      // ...
  }
```

#### Comment Preservation

Signatures containing comments (`//` or `/* */`) inside the rewritten range
are **left untouched**: a signature's new text is built from the syntax tree,
and a rewrite would silently drop those comments. Doc comments above a
signature are outside the rewrite range and never affected — such signatures
are formatted normally. The fuzz test checks on every input that formatting
loses no comment.

A signature whose formatted text equals what is already there is not touched.

A signature that holds a struct or interface literal gofmt always keeps on
several lines (two or more fields or methods, a tag, or one entry over gofmt's
30-column one-line size) is also left alone: `sigfmt` writes types on one
line, and gofmt would undo the fix. Smaller literals collapse the gofmt way,
for example `cfg struct{ A int }`.

A signature inside a block written on one line, such as a func literal in
`func (s *S) Each() { s.walk(func(n *Node) { n.seen = true }) }`, is left
alone too: wrapping it would make gofmt spread the block, which moves
everything on the line.

#### gofmt-Formatted Files Stay gofmt-Formatted
gofmt lays code out by its surroundings. It pads consecutive lines into
columns (trailing comments, struct field types, the bodies of one-line
functions), and keeps a body on one line only after a one-line signature. So
once a signature is rewritten, gofmt would respace the code around it. In a
file that was gofmt-formatted, sigfmt does that itself, so the result needs no
gofmt run, whether it comes from `sigfmt -w` or from
`golangci-lint run --fix`:

```go
// Before (gofmt-formatted)
type T struct {
	Name string                                               // the name
	Runs func(firstArgument string, secondArgument int) error // the runner
}

func Alpha(firstArgument string, secondArgument int) error { return nil }

// After (line-length 40)
type T struct {
	Name string // the name
	Runs func(firstArgument string,
		secondArgument int,
	) error // the runner
}

func Alpha(firstArgument string,
	secondArgument int) error {
	return nil
}
```

Only spacing changes outside the signatures, and only in files gofmt already
keeps as they are: sigfmt never formats code it did not touch.

#### Width Calculation
The linter measures the whole line the signature sits on, considering:
- Tab expansion (`tab-width`, default 8)
- Code before the signature on its first line, such as `handler := ` before a
  function literal or the call it is passed to
- Code after the signature on its last line: a function body's ` {`, a struct
  tag, the `)` closing a call. A trailing comment does not count, nor does
  the padding gofmt puts before the bodies of aligned one-line functions. A signature
  already on one line that fits up to its last character is left alone even if
  a one-line body after it runs past the limit; a body's ` {` with nothing
  after it always counts, since it cannot leave the signature's line
- gofmt's alignment padding before the signature, such as the spaces after a
  name in a `var` block, only as far as the lines above it call for. Once a
  signature spans several lines, gofmt no longer aligns it with the lines
  below, and a key's value in a composite literal not at all, so that padding
  would go away after the fix
- Receiver length (for methods)
- Type parameter length (for generics)
- Return type length
- Struct tags on function-typed fields
- When packing: the closing `)`, the results after it and the comma that ends
  each wrapped line. A packed parameter line never runs past `line-length`;
  when `)` and the results don't fit after the last parameter, that parameter
  moves to a new line, and if they don't fit there either, `)` gets a line of
  its own
- Comment preservation: signatures with internal comments are skipped entirely (see Comment Preservation above)

**Example:**
```go
// Visual width = len("func Map[T any, R any](items []T, fn func(T) R) []R")
func Map[T any, R any](items []T, fn func(T) R) []R  // 54 chars (fits in 120)
```

## 📸 Examples Gallery

### 1. Basic Function Collapsing

**Simple Functions:**
```diff
- func ShortFunction(
-     a int,
-     b string,
- ) error {
+ func ShortFunction(a int, b string) error {
      return nil
  }

- func Sum(
-     nums ...int,
- ) int {
+ func Sum(nums ...int) int {
      total := 0
      for _, n := range nums {
          total += n
      }
      return total
  }
```

**Multiple Return Values:**
```diff
- func MultipleReturns(
-     x int,
-     y int,
- ) (int, error) {
+ func MultipleReturns(x int, y int) (int, error) {
      return x + y, nil
  }

- func NamedReturns(
-     a int,
-     b int,
- ) (sum int, err error) {
+ func NamedReturns(a int, b int) (sum int, err error) {
      return a + b, nil
  }
```

**Mixed Parameters (shorthand notation):**
```diff
- func MixedParams(
-     a, b int,
-     c string,
- ) error {
+ func MixedParams(a, b int, c string) error {
      return nil
  }
```

### 2. Methods

**Type Methods:**
```diff
  type Calculator struct{}

- func (c *Calculator) Add(
-     a int,
-     b int,
- ) int {
+ func (c *Calculator) Add(a int, b int) int {
      return a + b
  }
```

**Anonymous Functions / Closures:**
```diff
- var myFunc = func(
-     a int,
-     b int,
- ) int {
+ var myFunc = func(a int, b int) int {
      return a + b
  }

  group.Go(
-     func(
-         ctx context.Context,
-     ) error {
+     func(ctx context.Context) error {
          // ...
      },
  )
```

### 3. Interfaces (Aggressive Packing)

**Simple Interface Methods:**
```diff
  type MyInterface interface {
-     Method(
-         ctx context.Context,
-     ) error
+     Method(ctx context.Context) error

-     Get(
-         id string,
-     ) error
+     Get(id string) error

-     GetMultiple(
-         id string,
-     ) (string, error)
+     GetMultiple(id string) (string, error)
  }
```

**Complex Interfaces (Packing Multiple Parameters Per Line):**
```diff
  type ComplexInterface interface {
-     ProcessWithVeryLongNameAndManyParameters(
-         parameterOne string,
-         parameterTwo string,
-         parameterThree string,
-         parameterFour string,
-     ) error
+     ProcessWithVeryLongNameAndManyParameters(parameterOne string, parameterTwo string, parameterThree string,
+         parameterFour string) error

-     ProcessManyParams(
-         parameterOne string,
-         parameterTwo string,
-         parameterThree string,
-         parameterFour string,
-         parameterFive string,
-         parameterSix string,
-         parameterSeven string,
-         parameterEight string,
-     ) error
+     ProcessManyParams(parameterOne string, parameterTwo string, parameterThree string, parameterFour string,
+         parameterFive string, parameterSix string, parameterSeven string, parameterEight string) error
  }
```

**Service Interfaces (Real-World Example):**
```diff
  type UserRepository interface {
-     Create(
-         ctx context.Context,
-         name string,
-         email string,
-     ) (*User, error)
+     Create(ctx context.Context, name string, email string) (*User, error)

-     Update(
-         ctx context.Context,
-         id int,
-         name string,
-         email string,
-     ) error
+     Update(ctx context.Context, id int, name string, email string) error

-     Delete(
-         ctx context.Context,
-         id int,
-     ) error
+     Delete(ctx context.Context, id int) error
  }
```

**Variadic Interface Methods:**
```diff
  type VariadicInterface interface {
-     Process(
-         items ...string,
-     ) error
+     Process(items ...string) error
  }
```

**Handler Interfaces (Functional Parameters):**
```diff
  type HandlerInterface interface {
-     Handle(
-         ctx context.Context,
-         handler func(string) error,
-     ) error
+     Handle(ctx context.Context, handler func(string) error) error

      HandleMultiple(ctx context.Context, handlers ...func(string) error) error
  }
```

### 4. Struct Fields with Function Types

**Simple Handlers:**
```diff
  type Handler struct {
-     Process func(
-         ctx context.Context,
-     ) error
+     Process func(ctx context.Context) error
  }
```

**Multiple Function Fields:**
```diff
  type MultiHandler struct {
-     OnStart func(
-         id string,
-     ) error
+     OnStart func(id string) error

      OnStop func() error

-     OnProcessWithVeryLongNameAndManyParameters func(
-         parameterOne string,
-         parameterTwo string,
-         parameterThree string,
-         parameterFour string,
-     ) error
+     OnProcessWithVeryLongNameAndManyParameters func(parameterOne string, parameterTwo string, parameterThree string,
+         parameterFour string) error

-     GetData func(
-         key string,
-     ) (string, error)
+     GetData func(key string) (string, error)
  }
```

**Variadic and Named Returns:**
```diff
  type VariadicHandler struct {
-     Process func(
-         items ...string,
-     ) error
+     Process func(items ...string) error
  }

  type NamedReturnsHandler struct {
-     Process func(
-         id string,
-     ) (result string, err error)
+     Process func(id string) (result string, err error)
  }
```

**Higher-Order Functions:**
```diff
  type HigherOrderHandler struct {
-     GetHandler func(
-         config string,
-     ) func(string) error
+     GetHandler func(config string) func(string) error
  }

  type CallbackHandler struct {
-     Process func(
-         callback func(string) error,
-     ) error
+     Process func(callback func(string) error) error

      ProcessMultiple func(callback func(string) error, fallback func() error) error
  }
```

**Struct Tags Are Budgeted, Never Rewritten:**
```diff
  type Registry struct {
-     Handler func(
-         w int,
-         r string,
-     ) error `json:"handler"`
+     Handler func(w int, r string) error `json:"handler"`
  }
```

The tag stays on the collapsed line, so its width counts against
`line-length`: a signature collapses only when signature + tag fit. When
the tag is too long for any single line, the field keeps the hand-written
split shape (params one per line, `)` at the parent indent) and the tag is
left exactly where it was — sigfmt never edits tags and never fights
gofmt's tag alignment.

### 5. Generics (Go 1.18+)

**Basic Generics:**
```diff
- func Generic[
-     T any,
- ](
-     val T,
- ) {
+ func Generic[T any](val T) {
      // ...
  }
```

**Multiple Type Parameters:**
```diff
- func Map[
-     T any,
-     R any,
- ](
-     items []T,
-     fn func(T) R,
- ) []R {
+ func Map[T any, R any](items []T, fn func(T) R) []R {
      result := make([]R, len(items))
      for i, item := range items {
          result[i] = fn(item)
      }
      return result
  }
```

**Long Type Parameter Lists:**

When the type parameters alone push the line past `line-length` (with no
parameters: together with `()` and the results), packing the parameters
can't help, so the type parameters are wrapped the way gofmt allows: `[` ends
the first line, they are packed on indented lines, and `]` closes them before
the parameters. This applies even when the parameters are written one per
line. Type parameters that you already wrapped are kept wrapped. With
`line-length: 80`:

<!-- sigfmt -line-length=80 -->
```diff
- func Reduce[KeyTypeParameter comparable, ValueTypeParameter any, AccumulatorTypeParameter Number](keys []KeyTypeParameter, acc AccumulatorTypeParameter) ValueTypeParameter {
+ func Reduce[
+     KeyTypeParameter comparable, ValueTypeParameter any,
+     AccumulatorTypeParameter Number,
+ ](keys []KeyTypeParameter, acc AccumulatorTypeParameter) ValueTypeParameter {
```

**Long Result Lists:**

Results in parentheses that don't fit even after a `)` on a line of its own
are wrapped the same way: `(` ends the line, the results are packed on
indented lines, and `)` closes them on the signature's indent. Only the
body's ` {` counts after them, since gofmt moves a one-line body to its own
lines once the signature spans several. Results you already wrapped are kept
wrapped. With no params, a declaration's results follow `()` on its first
line, so they are wrapped as soon as that line runs past the limit. With
`line-length: 80`:

<!-- sigfmt -line-length=80 -->
```diff
- func Load(path string, mode int) (configurationByName map[string]string, warningsSeenWhileLoading []string, loadedFromPathOnDisk string, err error) {
+ func Load(path string, mode int) (
+     configurationByName map[string]string,
+     warningsSeenWhileLoading []string, loadedFromPathOnDisk string,
+     err error,
+ ) {
```

**Long Func-Typed Results:**

A single func-typed result has no parentheses to break after (gofmt
removes them), so when it does not fit, its own params are wrapped the same
way: `func(` ends the line, the params are packed on indented lines, and `)`
and its results close them. That is done only when the result cannot fit
even after a `)` on a line of its own, and when its own results fit after
the new `)`.
```diff
- func NewHandler(name string) func(ctx context.Context, request *Request, options map[string]string, timeout time.Duration, retries int) (*Response, error) {
+ func NewHandler(name string) func(
+     ctx context.Context, request *Request, options map[string]string, timeout time.Duration, retries int,
+ ) (*Response, error) {
```

**Generic Interfaces:**
```diff
  type GenericInterface[T any] interface {
-     Process(
-         item T,
-     ) error
+     Process(item T) error

      GetAll() []T
  }

  type MultiGenericInterface[K comparable, V any] interface {
-     Get(
-         key K,
-     ) (V, bool)
+     Get(key K) (V, bool)

-     Set(
-         key K,
-         value V,
-     ) error
+     Set(key K, value V) error

      Delete(key K)
  }
```

**Generic Struct Fields:**
```diff
  type GenericHandler[T any] struct {
-     Process func(
-         item T,
-     ) error
+     Process func(item T) error

      Transform func(item T) T
  }
```

### 6. Complex Type Definitions

**Channel Types:**
```diff
- func Stream(
-     ctx context.Context,
-     in <-chan Item,
-     out chan<- Result,
- ) error {
+ func Stream(ctx context.Context, in <-chan Item, out chan<- Result) error {
      // ...
  }
```

**API Handlers:**
```diff
- func CreateUser(
-     w http.ResponseWriter,
-     r *http.Request,
- ) {
+ func CreateUser(w http.ResponseWriter, r *http.Request) {
      // ...
  }

- func UpdateUser(w http.ResponseWriter, r *http.Request, id string,
-     name string, email string) {
+ func UpdateUser(w http.ResponseWriter, r *http.Request, id string, name string, email string) {
      // ...
  }
```

**Complex Order Processing:**
```diff
- func ProcessOrder(ctx context.Context, orderID string, items []Item, shippingAddress *Address, paymentMethod PaymentMethod, options ...Option) (*Order, error) {
+ func ProcessOrder(ctx context.Context, orderID string, items []Item, shippingAddress *Address,
+     paymentMethod PaymentMethod, options ...Option) (*Order, error) {
      // ...
  }
```

### 7. Parameter Grouping (Advanced Feature)

When using `param-groups` configuration, related parameters are kept together for better semantic organization. The examples in this section use this configuration:

```yaml
line-length: 80
param-groups:
  - ["context.Context", "*sql.Tx"]
  - ["context.Context"]
```

**Database Operations (context.Context + *sql.Tx grouping):**
<!-- sigfmt -line-length=80 -param-groups=context.Context,*sql.Tx;context.Context -->
```diff
- func LongQueryFunctionWithManyArguments(
-     ctx context.Context,
-     tx *sql.Tx,
-     query string,
-     args ...interface{},
- ) error {
+ func LongQueryFunctionWithManyArguments(ctx context.Context, tx *sql.Tx,
+     query string, args ...interface{}) error {
      return nil
  }
```

**Repository Interface with Grouping:**
<!-- sigfmt -line-length=80 -param-groups=context.Context,*sql.Tx;context.Context -->
```diff
  type Repository interface {
-     Create(
-         ctx context.Context,
-         tx *sql.Tx,
-         userID int,
-         displayName string,
-         emailAddress string,
-     ) error
+     Create(ctx context.Context, tx *sql.Tx,
+         userID int, displayName string, emailAddress string) error

-     Update(
-         ctx context.Context,
-         data []byte,
-     ) error
+     Update(ctx context.Context, data []byte) error
  }
```

**Handler Functions with Grouping:**
<!-- sigfmt -line-length=80 -param-groups=context.Context,*sql.Tx;context.Context -->
```diff
  type Handler struct {
-     OnCreate func(
-         ctx context.Context,
-         tx *sql.Tx,
-         payload []byte,
-         metadata map[string]string,
-     ) error
+     OnCreate func(ctx context.Context, tx *sql.Tx,
+         payload []byte, metadata map[string]string) error

-     OnUpdate func(
-         ctx context.Context,
-         id int,
-     ) error
+     OnUpdate func(ctx context.Context, id int) error
  }
```

A group stays together as long as it fits on its line. When even the first
line is too short for it (a very long function name with a small
`line-length`), the group is wrapped like any other parameters.

### 8. Long Signatures (Reformatting Strategy)

When a function doesn't fit on one line and isn't laid out one parameter per
line, `sigfmt` packs it: as many parameters per line as fit, with the results
on the last line:

```diff
- func ComplexCalculation(inputMatrix [][]float64, weights []float64, bias float64, activationFunc func(float64) float64, learningRate float64, epochs int, dropoutRate float64) error {
+ func ComplexCalculation(inputMatrix [][]float64, weights []float64, bias float64, activationFunc func(float64) float64,
+     learningRate float64, epochs int, dropoutRate float64) error {
      // ...
  }
```

The same function written one parameter per line is left as it is (see
[How It Works](#-how-it-works)).

### 9. Local Structs in Functions

```diff
  func ComplexCase() {
      type LocalStruct struct {
-         Handler func(
-             ctx context.Context,
-             id string,
-         ) error
+         Handler func(ctx context.Context, id string) error

          Simple func() error

-         VeryLongHandler func(
-             parameterWithVeryLongName string,
-             anotherParameterWithVeryLongName string,
-             yetAnotherParameterWithVeryLongName string,
-         ) error
+         VeryLongHandler func(parameterWithVeryLongName string, anotherParameterWithVeryLongName string,
+             yetAnotherParameterWithVeryLongName string) error
      }
      _ = LocalStruct{}
  }
```

## ⚖️ Comparison: sigfmt vs gofumpt vs golines vs wsl

sigfmt is a **focused** tool — it formats function signatures and nothing else.
The other tools cover broader or adjacent domains. Use this matrix to decide
when to reach for each.

| Feature | `sigfmt` | `gofumpt` | `golines` | `wsl` |
|---|---|---|---|---|
| **Domain** | Function signatures only | General Go formatting (strict gofmt) | Long-line shortening (any code) | Whitespace / cuddling rules |
| Collapse multi-line sigs that fit | ✅ | ❌ | ❌ | partial |
| Pack multiple params per line | ✅ | ❌ | ❌ | ❌ |
| Semantic parameter grouping (`param-groups`) | ✅ | ❌ | ❌ | ❌ |
| Aggressive interface/struct packing | ✅ | ❌ | ❌ | ❌ |
| Configurable line length (`line-length`) | ✅ | ❌ | ✅ | ❌ |
| Shortens non-signature long lines | ❌ | ❌ | ✅ | ❌ |
| Enforces block cuddling / blank lines | ❌ | ❌ | ❌ | ✅ |
| `golangci-lint` plugin with `--fix` | ✅ | ✅ | ✅ | ✅ |

### When to use sigfmt

- You want **consistent function signatures** — collapsed when they fit,
  semantically packed when they don't.
- You have **interface-heavy** or **struct-with-callbacks** code and want to
  minimize vertical bloat.
- You need **semantic grouping** (e.g. `context.Context` always paired with a
  transaction handle).

### When to combine sigfmt with other tools

- **sigfmt + gofumpt**: gofumpt for general formatting, sigfmt for signatures,
  in either order. gofumpt moves the `)` of a wrapped signature to a line of
  its own, and sigfmt leaves it there.
- **sigfmt + golines**: golines to shorten non-signature long lines
  (struct literals, call chains), sigfmt to own signatures.
- **sigfmt + wsl**: wsl for block cuddling and blank-line rules, sigfmt for
  signature packing. wsl's single-line/multi-line heuristic for signatures is
  coarser than sigfmt's packing strategy — let sigfmt own that domain.

> **Bottom line:** sigfmt is complementary, not a replacement. It fills the gap
> that gofumpt, golines, and wsl leave open: intelligent, semantic formatting of
> Go function signatures. For full migration recipes and side-by-side examples,
> see the **[Configuration Cookbook](docs/cookbook.md)**.

## ⚡ Performance

- **Fast**: syntax only, no type loading (`register.LoadModeSyntax`). A
  signature already in shape costs one comparison of its text.
- **Parallel**: golangci-lint runs the analyzer on packages in parallel.

### Benchmarks

`make bench` (`go test ./format -bench . -benchmem`) formats the 18 files of
`format/testdata/features` (26 KB) with `format.Source`,
parsing included, next to `go/format` on the same files for scale.

Measured on Go 1.27 / linux-amd64 (4 vCPU):

| Benchmark | Files | Time/op | Allocs/op |
|---|---|---|---|
| `BenchmarkSource/formatted` | already in shape | ~0.95 ms | ~10 k |
| `BenchmarkSource/unformatted` | every file needs fixes | ~4.5 ms | ~34 k |
| `BenchmarkGofmt` | already in shape | ~1.6 ms | ~12 k |

A file with nothing to fix, the usual case, costs about **0.6× a gofmt run**.
A file with fixes costs about three: its own pass plus the two gofmt runs that
keep the result gofmt-formatted. Numbers depend on the machine, so compare
runs on the same host.

## 🤔 FAQ

**Why not use `gofmt` or `gofumpt?**
They provide basic formatting but lack strict rules for line length and parameter packing. `sigfmt` complements them.

**Can parameter packing be disabled?**
Yes, use `pack-struct-fields: false` and `pack-interface-methods: false`.

**Why is my long function with one parameter per line left alone?**
That layout is a deliberate, readable choice, so `sigfmt` keeps it for
functions. It still collapses the function when it fits on one line. Interface
methods and struct fields are packed instead, unless you turn packing off.

**How to handle special cases?**
Put `//nolint:sigfmt` right above a declaration, or at the end of the line its
signature closes on. Both golangci-lint and the `sigfmt` command then leave it
as written. A comment inside a signature has the same effect.

## 💻 Development

The project uses `Makefile` for common development tasks:

*   `make test`: Run all tests.
*   `make test-race`: Run tests with the race detector.
*   `make test-coverage`: Generate a test coverage report.
*   `make test-update-golden`: Rewrite the golden files from the current output.
*   `make bench`: Run the benchmarks (see [Performance](#-performance)).
*   `make fuzz`: Fuzz the formatter for 60s (see below).
*   `make fmt`: Format Go code.
*   `make vet`: Run `go vet`.
*   `make lint`: Run linters.
*   `make check`: Run all checks (fmt, vet, lint, test).
*   `make build-example`: Build the example custom `golangci-lint` binary.
*   `make run-example`: Run the linter on the example project.
*   `make clean`: Clean up build artifacts.

### Code Layout

The layout follows gofmt and gofumpt: one formatter package, and thin front
ends over it.

*   `format/`: the formatter, standard library only. `format.go` has the API
    (`Source`, `Fixes`, `Options`); `signature.go` finds the signatures of a
    file; `layout.go` decides between one line, packed lines and leaving a
    signature alone; `pack.go` packs; `print.go` writes types on one line;
    `source.go` reads the text around a signature; `gofmt.go` keeps
    gofmt-formatted files gofmt-formatted; `converge.go` makes one run final;
    `crlf.go` handles Windows line endings.
*   `cmd/sigfmt/`: the command, modelled on `cmd/gofmt`. `main.go` has the
    flags, `files.go` walks and formats files side by side, `ignore.go` reads
    the `ignore` directives of `go.mod`.
*   `analyzer.go`, `plugin.go`: the `analysis.Analyzer` and the golangci-lint
    module plugin. Both only turn `format.Fixes` into diagnostics.
*   `internal/config/`, `internal/configfile/`: the settings, and where the
    command reads them from.
*   `internal/flags/`: the option flags shared by the command, the analyzer
    and the tests.

### Tests

*   `format/testdata/**/*.input` and `.golden`: each input is formatted and
    compared with its golden file, as in gofmt's own tests. The first line of
    an input may give flags: `//sigfmt -line-length=80`. Every case is also
    checked for what must always hold: the result parses, formatting it again
    changes nothing, a gofmt-formatted input stays gofmt-formatted, and
    `Fixes` agrees with `Source`.
*   `format/*_test.go`: table tests for the layout rules and the helpers.
*   `format/readme_test.go`: the `diff` examples of this file, run through
    `sigfmt`. An HTML comment before an example gives its flags:
    `<!-- sigfmt -line-length=80 -->`.
*   `testdata/src/`: packages run through `analysistest`, with `// want`
    comments for the diagnostics.
*   `cmd/sigfmt/main_test.go`: the command, flag by flag.
*   `example/`: an end-to-end test that builds a custom golangci-lint binary.

### Fuzzing

`FuzzSource` (`format/fuzz_test.go`) checks the same invariants on any input
that parses, at two line limits, and that no comment is lost.

```bash
make fuzz                                       # 60-second campaign
go test ./format -fuzz=FuzzSource -fuzztime=10m # longer campaign
go test ./format -run=FuzzSource                # replay seeds and saved failures
```

Inputs that make an invariant fail are written to
`format/testdata/fuzz/FuzzSource/` and must be committed together with the
fix: they become permanent regression cases.

### Changing the Output

1.  Change the code in `format/`.
2.  Run `make test`: the golden tests show what changed.
3.  When the new output is what you want, run `make test-update-golden` and
    review the diff of the `.golden` files.

## ❤️ Community & Acknowledgements

This project is made with ❤️ for the open-source community by [Vadim Fedorenko](https://github.com/vsfedorenko).

## 🤝 Contributing

Contributions are welcome!
1.  Fork the repository.
2.  Create a branch.
3.  Ensure tests pass (`make test`).
4.  Submit a Pull Request.

## 📝 License

MIT License

## 🔗 Useful Links

- [golangci-lint documentation](https://golangci-lint.run/)
- [Developing custom linters](https://golangci-lint.run/contributing/new-linters/)
# sigfmt — Linter for Go Function Signatures

[![Go Reference](https://pkg.go.dev/badge/github.com/vsfedorenko/sigfmt.svg)](https://pkg.go.dev/github.com/vsfedorenko/sigfmt)
[![GitHub Release](https://img.shields.io/github/v/release/vsfedorenko/sigfmt)](https://github.com/vsfedorenko/sigfmt/releases)
[![Go Version](https://img.shields.io/badge/Go-%3E%3D%201.26-blue)](https://golang.org/dl/)
[![CI](https://github.com/vsfedorenko/sigfmt/actions/workflows/ci.yml/badge.svg)](https://github.com/vsfedorenko/sigfmt/actions/workflows/ci.yml)
[![codecov](https://codecov.io/gh/vsfedorenko/sigfmt/branch/main/graph/badge.svg)](https://codecov.io/gh/vsfedorenko/sigfmt)
[![Go Report Card](https://goreportcard.com/badge/github.com/vsfedorenko/sigfmt)](https://goreportcard.com/report/github.com/vsfedorenko/sigfmt)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

`sigfmt` is a **golangci-lint plugin** and **Go function formatter** that
automatically checks and formats function, method, and field signatures —
enforcing consistent **code style** across your Go codebase. It collapses
multi-line signatures that fit on one line and packs long signatures compactly,
keeping diffs clean and code readable.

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
  struct nested in another struct. A type written on one line
  (`struct{ F func() }`) is left as is, and one inside a signature is
  formatted together with that signature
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
    version: v2.12.2 # any golangci-lint v2 release, see matrix below
    plugins:
      - module: 'github.com/vsfedorenko/sigfmt'
        version: v1.5.3 # Replace with the latest released tag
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
    version: v2.12.2
    plugins:
      - module: 'github.com/vsfedorenko/sigfmt'
        path: ../sigfmt # relative path to the plugin module root
    ```
2.  Run `golangci-lint custom`.

### Supported golangci-lint versions

sigfmt targets the v2 module-plugin API. Both build paths were exercised
end-to-end (plugin loads, diagnostics produced, `--fix` applies, settings decoded):

| golangci-lint | plugin API | From proxy | Local path | Notes |
|---|---|---|---|---|
| v2.7.1  | `plugin-module-register` | ✅ | ✅ | Oldest v2 tested |
| v2.12.2 | `plugin-module-register` | ✅ | ✅ | Go ≥ 1.24 |
| v2.13.1 | `plugin-module-register` | ✅ | ✅ | Newest v2 tested; requires Go ≥ 1.26 to **build** the custom binary |

sigfmt itself needs Go ≥ 1.26 to build from the next release on (it follows
`golang.org/x/tools`). The rows above were verified with v1.5.x.

The From-proxy column was verified against the **published** `v1.5.0` tag
(`go run …/golangci-lint@v2.13.1 custom` with `version: v1.5.0` in
`.custom-gcl.yml`), the local-path column against a `path:` checkout —
both produce a working custom binary: diagnostics fire, `--fix` applies,
a re-run is clean.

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

Configure the linter in your project's `.golangci.yml` **v2 format** (note the
top-level `version: "2"` and `linters.settings` nesting — a v1-style top-level
`linters-settings` key is rejected by golangci-lint v2 with
`unsupported version of the configuration`).

**Parameters** (under `linters.settings.custom.sigfmt.settings`):
*   `max-line-len` (int): Maximum allowed line length. Default: `120`.
*   `tab-width` (int): Tab width for visual calculation. Default: `8`.
*   `pack-struct-fields` (bool): Enable packing of struct fields. Default: `true`.
*   `pack-interface-methods` (bool): Enable packing of interface methods. Default: `true`.
*   `param-groups` (list of lists): Define groups of parameter types that should be kept together on the same line.
*   `ignore-tests` (bool): Skip `_test.go` files entirely. Test files are frequently table-driven with intentionally wide signatures; many teams prefer formatting them manually. Default: `false`.

**Generated files are skipped automatically.** Files carrying the
conventional [`Code generated ... DO NOT EDIT.`](https://go.dev/s/generatedcode)
header before the package clause (e.g. `*.pb.go` output, mocks, `zz_*`
stringers) produce no diagnostics — generated code is not hand-maintained.
There is no setting for this: it always applies, matching the behaviour of
golangci-lint core linters.

**Build-excluded files are skipped too.** A file whose build constraint
excludes it from the current build (`//go:build ignore`, `//go:build windows`
on Linux) is skipped even when passed directly as a file argument
(`sigfmt gen.go`) — the same tolerance `go vet` has. Constraints are
evaluated with the toolchain's default context, so `//go:build linux`
and `//go:build unix` stay lintable on Linux. A tag the toolchain can't
know about, such as `integration` or `e2e`, never excludes a file on its
own: the file is skipped only if no choice of those tags would satisfy
the constraint. Files the package loader already left out are never seen,
so golangci-lint's `run.build-tags` still decides which tagged files get
linted. Files with `//line` directives are processed
normally: the directive text survives any suggested fix.

**Example `.golangci.yml`** (verified against a custom v2.12.2 binary — including
the `param-groups` shape below):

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
          max-line-len: 120
          tab-width: 8
          pack-struct-fields: true
          pack-interface-methods: true
          param-groups:
            - ["context.Context", "*sql.Tx"] # Group ctx and tx together
            - ["context.Context"]            # Ensure ctx is on its own line (if no tx)
```

## 💡 Usage

### As a golangci-lint plugin

To run the linter, use your custom binary:

```bash
# Run analysis
./custom-gcl run

# Automatically fix issues
./custom-gcl run --fix
```

### Standalone CLI

The `sigfmt` binary can also be used directly without golangci-lint. Release
builds are published for `linux`, `darwin`, and `windows` on `amd64`/`arm64`:

```bash
# From a release archive (see https://github.com/vsfedorenko/sigfmt/releases)
curl -sSL https://github.com/vsfedorenko/sigfmt/releases/latest/download/sigfmt_linux_amd64.tar.gz | tar xz
sudo install sigfmt /usr/local/bin/

# Or build from source (any Go >= 1.26 toolchain)
go install github.com/vsfedorenko/sigfmt/cmd/sigfmt@latest
```

#### Homebrew (macOS / Linux)

The repository doubles as a Homebrew tap — the formula installs the
prebuilt release binary:

```bash
brew tap vsfedorenko/sigfmt https://github.com/vsfedorenko/sigfmt
brew install vsfedorenko/sigfmt/sigfmt
```

The formula declares `go` as a test-only dependency: the analyzer shells
out to the `go` toolchain at runtime even in single-file mode, but your
own project toolchain is used for real runs. Updates land automatically:
every release regenerates `Formula/sigfmt.rb` from the published
checksums and commits it to `main`.

Then run it on your project:

```bash
# Run analysis on a package
sigfmt ./...

# Automatically fix issues in-place
sigfmt -fix ./...

# Preview the changes a -fix would make, without writing anything
sigfmt -diff ./...

# With custom settings
sigfmt -max-line-len 100 -tab-width 4 ./...

# With parameter groups
sigfmt -param-groups "context.Context,error;io.Reader,io.Writer" ./...
```

#### Pre-commit integration

The repo ships [`.pre-commit-hooks.yaml`](.pre-commit-hooks.yaml). Add to your
`.pre-commit-config.yaml`:

```yaml
repos:
  - repo: https://github.com/vsfedorenko/sigfmt
    rev: v1.5.3  # use the latest released tag
    hooks:
      - id: sigfmt        # check only, blocks the commit on violations
      - id: sigfmt-fix    # manual stage: pre-commit run --hook-stage manual sigfmt-fix
```

Available CLI flags:

| Flag | Default | Description |
|---|---|---|
| `-max-line-len` | `120` | Maximum line length before multi-line signatures are required |
| `-tab-width` | `8` | Visual width of a tab character for length calculations |
| `-pack-struct-fields` | `true` | Aggressively pack function-type struct fields |
| `-pack-interface-methods` | `true` | Aggressively pack method signatures in interfaces |
| `-param-groups` | _(none)_ | Semicolon-separated parameter type groups (e.g. `"context.Context,error;io.Reader,io.Writer"`) |
| `-fix` | `false` | Apply suggested fixes automatically (provided by `singlechecker`) |
| `-diff` | `false` | Preview fixes as a unified diff without applying them. Works standalone (`sigfmt -diff ./...`, like `gofmt -d`) or combined with `-fix`; a lone `-diff` is promoted to `-fix -diff` by the sigfmt entry point |
| `-V` | _(version)_ | Print analyzer version and exit |

#### Editor integration

The standalone CLI edits a single file in place (`sigfmt -fix file.go`), which
makes format-on-save easy to wire up. sigfmt is not a language server, and
gopls does not run third-party analyzers, so the pattern is always the same:
invoke the binary on the saved file and reload the buffer.

**VS Code** — with the
[Run on Save](https://marketplace.visualstudio.com/items?itemName=emeraldwalk.RunOnSave)
extension, append to `settings.json`:

```json
{
  "emeraldwalk.runonsave": {
    "commands": [
      {
        "match": "\\.go$",
        "cmd": "sigfmt -fix '${file}'"
      }
    ]
  }
}
```

**Neovim** — format the current buffer on save:

```lua
vim.api.nvim_create_autocmd("BufWritePre", {
  pattern = "*.go",
  callback = function(args)
    -- sigfmt -fix edits the file in place; reload it into the buffer.
    vim.fn.system({ "sigfmt", "-fix", vim.api.nvim_buf_get_name(args.buf) })
    vim.cmd("edit!")
  end,
})
```

**Other editors** — if your editor cannot run a command on save, use the
pre-commit hooks above: `sigfmt-fix` on the manual stage
(`pre-commit run --hook-stage manual sigfmt-fix`) applies the same fixes
before every commit.

## 🧠 How It Works

`sigfmt` parses each file (no type information) and hands every signature to
the formatter for its kind:

| Formatter | Covers | When the signature doesn't fit on one line |
|---|---|---|
| **Functions** | declarations, methods, function literals | keeps a one-parameter-per-line layout; repacks any other layout |
| **Interface methods** | methods of interfaces declared with `type` | packs parameters (`pack-interface-methods`, on by default) |
| **Struct fields** | function-typed fields of structs declared with `type` | packs parameters (`pack-struct-fields`, on by default); counts the struct tag |

All three share the same two steps, the same comment and no-op guards, and the
same messages: the diagnostic is `"Signature can be formatted more compactly"`
and the suggested fix is `"Format signature"`.

#### 1. Collapse
**Goal:** Maximize compactness for short signatures.

The linter calculates the visual width of a signature if it were on a single line. If it fits within `max-line-len` (default 120), the signature **must** be collapsed. This applies to every kind of signature.

```diff
- func Sum(
-     a int,
-     b int,
- ) int { ... }
+ func Sum(a int, b int) int { ... }
```

#### 2. Pack
**Goal:** Use vertical space well for signatures that don't fit.

Packing puts as many parameters on each line as `max-line-len` allows. The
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
are **left untouched**: the renderer rebuilds signatures from the AST, and a
rewrite would silently drop those comments. Doc comments above a signature
are outside the rewrite range and never affected — such signatures are
formatted normally. This invariant is enforced by a black-box test
(`TestCommentPreservationZeroLoss`) over a corpus of commented signatures in
unusual positions: applying all suggested fixes must lose zero comments and
keep the file parseable.

A signature whose formatted text equals what is already there (ignoring the
indentation of its first line) gets no diagnostic.

A signature that holds a struct or interface literal gofmt always keeps on
several lines (two or more fields or methods, a tag, or one entry over gofmt's
30-column one-line size) is also left alone: `sigfmt` writes types on one
line, and gofmt would undo the fix. Smaller literals collapse the gofmt way,
for example `cfg struct{ A int }`.

#### Neighbouring Lines
gofmt pads consecutive lines into one column: trailing comments, struct
field types, the bodies of one-line functions. When a fix spreads one of
those lines over several, gofmt pads the lines around it less. In a file that
was gofmt-clean, the fix also takes the old padding off those lines, so the
file stays gofmt-clean after `golangci-lint run --fix`, which applies fixes
without running gofmt:

```go
// Before (gofmt-clean)
type T struct {
	Name string                                               // the name
	Runs func(firstArgument string, secondArgument int) error // the runner
}

// After --fix (max-line-len 40)
type T struct {
	Name string // the name
	Runs func(firstArgument string,
		secondArgument int,
	) error // the runner
}
```

Only spacing outside the fixes changes, and only in files gofmt already
keeps as they are: sigfmt never formats code it did not touch.

#### Width Calculation
The linter measures the whole line the signature sits on, considering:
- Tab expansion (`tab-width`, default 8)
- Code before the signature on its first line, such as `handler := ` before a
  function literal or the call it is passed to
- Code after the signature on its last line: a function body's ` {`, a struct
  tag, the `)` closing a call. A trailing comment does not count. A signature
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
  each wrapped line. A packed parameter line never runs past `max-line-len`;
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
- type UserRepository interface {
-     Create(
-         ctx context.Context,
-         name string,
-         email string,
-     ) (*User, error)
-
-     Update(
-         ctx context.Context,
-         id int,
-         name string,
-         email string,
-     ) error
-
-     Delete(
-         ctx context.Context,
-         id int,
-     ) error
- }
+ type UserRepository interface {
+     Create(ctx context.Context, name string, email string) (*User, error)
+     Update(ctx context.Context, id int, name string, email string) error
+     Delete(ctx context.Context, id int) error
+ }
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
`max-line-len`: a signature collapses only when signature + tag fit. When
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

When the type parameters alone push the line past `max-line-len` (with no
parameters: together with `()` and the results), packing the parameters
can't help, so the type parameters are wrapped the way gofmt allows: `[` ends
the first line, they are packed on indented lines, and `]` closes them before
the parameters. This applies even when the parameters are written one per
line. Type parameters that you already wrapped are kept wrapped.
```diff
- func Reduce[KeyTypeParameter comparable, ValueTypeParameter any, AccumulatorTypeParameter Number](keys []KeyTypeParameter, acc AccumulatorTypeParameter) ValueTypeParameter {
+ func Reduce[
+     KeyTypeParameter comparable, ValueTypeParameter any, AccumulatorTypeParameter Number,
+ ](keys []KeyTypeParameter, acc AccumulatorTypeParameter) ValueTypeParameter {
```

**Long Result Lists:**

Results in parentheses that don't fit even after a `)` on a line of its own
are wrapped the same way: `(` ends the line, the results are packed on
indented lines, and `)` closes them on the signature's indent. Only the
body's ` {` counts after them, since gofmt moves a one-line body to its own
lines once the signature spans several. Results you already wrapped are kept
wrapped.
```diff
- func Load(path string, mode int) (configurationByName map[string]string, warningsSeenWhileLoading []string, loadedFromPathOnDisk string, err error) {
+ func Load(path string, mode int) (
+     configurationByName map[string]string, warningsSeenWhileLoading []string, loadedFromPathOnDisk string,
+     err error,
+ ) {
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
max-line-len: 80
param-groups:
  - ["context.Context", "*sql.Tx"]
  - ["context.Context"]
```

**Database Operations (context.Context + *sql.Tx grouping):**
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
`max-line-len`), the group is wrapped like any other parameters.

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
| Configurable line length (`max-line-len`) | ✅ | ❌ | ✅ | ❌ |
| Shortens non-signature long lines | ❌ | ❌ | ✅ | ❌ |
| Enforces block cuddling / blank lines | ❌ | ❌ | ❌ | ✅ |
| `golangci-lint` plugin with `--fix` | ✅ | ✅ | ✅ | ✅ |
| Suggested fixes (diagnostics + autofix) | ✅ | ✅ | ✅ (rewrites files) | ✅ |

### When to use sigfmt

- You want **consistent function signatures** — collapsed when they fit,
  semantically packed when they don't.
- You have **interface-heavy** or **struct-with-callbacks** code and want to
  minimize vertical bloat.
- You need **semantic grouping** (e.g. `context.Context` always paired with a
  transaction handle).

### When to combine sigfmt with other tools

- **sigfmt + gofumpt**: gofumpt for general formatting, sigfmt for signatures.
  They don't conflict.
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

- **Fast**: Does not require type loading (`register.LoadModeSyntax`). AST-only analysis, no type information.
- **Parallel**: Supports parallel execution via `golangci-lint`.

### Benchmark suite

`go test -bench . -benchmem` (or `make bench`) measures the analyzer through its
public API on a deterministic generated corpus — 12 files × 40 signatures,
cycling collapsible / packable / interface / struct-field shapes. Every corpus
file is guarded to be a `gofmt` fixed point, so runs are comparable.

Measured numbers, Go 1.27 / linux-amd64 (4 vCPU), medians of 3 × 5s runs:

| Benchmark                        | Profile      | Time/op   | Allocs/op |
|----------------------------------|--------------|-----------|-----------|
| `BenchmarkAnalyzer`              | violations   | ~1.9 ms   | ~16.0 k   |
| `BenchmarkAnalyzer`              | clean        | ~0.66 ms  | ~5.3 k    |
| `BenchmarkSigfmtWithParse`       | violations   | ~5.6 ms   | ~46.2 k   |
| `BenchmarkSigfmtWithParse`       | clean        | ~2.9 ms   | ~28.4 k   |
| `BenchmarkGofmtBaseline` (gofmt) | violations   | ~6.7 ms   | ~29.8 k   |
| `BenchmarkGofmtBaseline` (gofmt) | clean        | ~5.0 ms   | ~24.3 k   |

Including parsing, sigfmt now runs at **~0.85× gofmt on unformatted code** and
**~0.6× on already-clean code**, inside the original <2× target. The analysis
itself costs ~4µs per signature (1.9 ms for 480 signatures), which is
negligible next to package loading in a real golangci-lint run. Numbers depend
on the machine, so compare runs on the same host.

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
Use `//nolint:sigfmt` to ignore specific functions.

## 💻 Development

The project uses `Makefile` for common development tasks:

*   `make test`: Run all tests.
*   `make test-race`: Run tests with the race detector.
*   `make test-coverage`: Generate a test coverage report.
*   `make test-update-golden`: Update golden files (use when diagnostic messages or expected fixes change).
*   `make bench`: Run the benchmark suite (see [Performance](#-performance)).
*   `make fuzz`: Fuzz the analyzer for 60s over hostile signatures (see below).
*   `make fmt`: Format Go code.
*   `make vet`: Run `go vet`.
*   `make lint`: Run linters.
*   `make check`: Run all checks (fmt, vet, lint, test).
*   `make build-example`: Build the example custom `golangci-lint` binary.
*   `make run-example`: Run the linter on the example project.
*   `make clean`: Clean up build artifacts.

### Code Layout

*   `linter.go`: the analyzer. It walks the syntax tree and sends each
    signature to the formatter for its kind.
*   `internal/astinfo`: turns AST nodes into signatures (head, one-line text,
    positions).
*   `internal/format`: one formatter per kind of signature (`Func`,
    `InterfaceMethod`, `StructField`). They share the collapse and pack steps
    (`formatter.go`, `pack.go`) and the comment and no-op guards.
*   `internal/render`: renders AST nodes to text without `go/printer`.
*   `cmd/sigfmt`: the standalone CLI.

### Fuzzing

The analyzer ships a native Go fuzzing harness, `FuzzFixInvariants`
(`fuzz_test.go`). It mutates hostile signatures and asserts the three
invariants the glitch corpus pins, on every input that parses:

1. the applied fix output still parses,
2. gofmt-clean input stays gofmt-clean (a signature formatter must never
   break formatting — making unformatted files formatted is gofmt's job),
3. a second pass proposes nothing (idempotence).

```bash
make fuzz                                # 60-second campaign
go test -fuzz=FuzzFixInvariants -fuzztime=10m   # longer campaign
go test -run=FuzzFixInvariants           # replay seeds + committed crashers
```

Inputs that make an invariant fail are written to
`testdata/fuzz/FuzzFixInvariants/` and must be committed together with the
fix — they become permanent regression cases. The seed corpus is derived
from the glitch corpus (extreme parameter counts, nested generics,
pointer-of-pointer types, variadic func chains).

### Updating Diagnostic Messages

When updating diagnostic messages or changing the expected output of the linter, follow these steps:
1.  Update the message constants in `internal/format/formatter.go` (`DiagnosticMessage`, `FixMessage`); the analyzer description is in `linter.go`.
2.  Run tests (`make test`). They will likely fail, indicating where the messages need to be updated.
3.  Update diagnostic messages in test files: `find testdata/src -name "*.go" -exec sed -i '' 's/OLD_MESSAGE/NEW_MESSAGE/g' {} \;` (replace `OLD_MESSAGE` and `NEW_MESSAGE` accordingly).
4.  Update golden files: `make test-update-golden`
5.  Verify all tests pass: `make test`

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
# Changelog

All notable changes to **sigfmt** are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

**Upgrading from 1.9:** the types of variables and the func types in map and
slice types are now formatted, so some code that 1.9 left alone changes. Run
`sigfmt -w .` once.

### Added
- **Func types of variables, maps and slices are formatted.** `var f
  func(...)`, `map[string]func(...)` and `[]func(...)` follow the rules of
  functions: collapsed when they fit on one line, packed when they do not, and
  kept when written one parameter per line. They were left as written before.
- **The command honours `//nolint:sigfmt`.** It used to rewrite functions that
  golangci-lint skipped because of the comment. It now leaves them alone, by
  the same rules: a `//nolint` that names `sigfmt`, `all` or no linter covers
  its own line and the declaration, field or statement right below it. In the
  library this is the option `Options.Nolint`, off by default.

### Fixed
- **Wrong examples in the documentation.** Three examples of the README and one
  of the cookbook showed a result that sigfmt does not give. The examples are
  now checked by a test. Most of them moved from the README to
  `docs/examples.md`.

## [1.9.0] — 2026-12-25

sigfmt gets along with the tools around it: gofumpt and the `ignore`
directives of `go.mod`. What it writes is unchanged.

**Upgrading from 1.8:** nothing is required. Fewer files may be reported:
code in gofumpt's form is accepted, and ignored directories are skipped. A
`.sigfmt.yml` with more than one YAML document is now an error.

### Changed
- **The `ignore` directives of `go.mod` are honoured.** Given a directory, the
  command skips the directories they name, as the go command's `./...` does.
  A directory or file named on the command line is still formatted.

### Fixed
- **sigfmt and gofumpt no longer undo each other.** gofumpt moves the `)` of a
  wrapped function signature to a line of its own, and sigfmt moved it back.
  A signature packed as sigfmt packs it is now accepted in both forms. Code
  that has the gofumpt form is no longer reported or rewritten; what sigfmt
  itself writes is unchanged.
- **A second YAML document in `.sigfmt.yml` is an error.** Settings after a
  `---` were dropped without a word.

## [1.8.0] — 2026-12-24

The command is faster and fits editors better, and files with Windows line
endings are formatted properly. Signatures are laid out as before.

**Upgrading from 1.7:** nothing is required. In a file with `\r\n` line
endings, 1.8 may change signatures that 1.7 left with mixed endings.

### Added
- **`-stdin-filename name`** formats standard input as the file of that name,
  which need not exist: the nearest `.sigfmt.yml` and `.editorconfig`,
  `ignore-tests` and the messages go by it. Editors that pipe a buffer
  through sigfmt no longer get the settings of the directory they run in.

### Changed
- **The command is faster on several CPUs.** It formats as many files at once
  as there are CPUs; what it prints, and in which order, is the same. On the
  Go standard library with 4 CPUs, `sigfmt -l` takes 1.6 s instead of 4.1 s.
- **`-w` keeps the source when writing fails**, on a full disk for example.
  The file used to be emptied before it was written.

### Fixed
- **Files with Windows line endings keep them.** A signature that was
  wrapped in a file with `\r\n` endings got `\n` inside, which left the file
  with both. Such a file is now formatted exactly as its `\n` twin is, with
  every line ending in `\r\n`, and the code around a rewritten signature is
  respaced there too, as gofmt would.

## [1.7.0] — 2026-12-21

Settings get one layout: the same names in a new `.sigfmt.yml`, in the
golangci-lint plugin and as flags, plus `.editorconfig` support. Nothing is
removed: `max-line-len` still works.

**Upgrading from 1.6:**
- Nothing is required. To share settings between the command, pre-commit
  and editors, move them into a `.sigfmt.yml`, and rename `max-line-len` to
  `line-length` when convenient.
- If your `.editorconfig` sets `max_line_length` for Go files, the command
  now uses it; set `editorconfig: false` to keep 1.6's behaviour.
- The plugin now rejects a `line-length` or `tab-width` of 0 or less.

### Added
- **`.sigfmt.yml`: one settings file for the command, pre-commit and
  editors.** The `sigfmt` command reads the nearest `.sigfmt.yml` (or
  `.sigfmt.yaml`) in each file's directory or above it, so a repository
  sets its options once and a monorepo can set them per directory.
  `-config file` names another file. Its keys are the plugin's settings,
  plus `version: 1`. Unknown keys, wrong types, unusable values (a line
  length of 0, an empty parameter group) and other versions are errors.
- **`.editorconfig` is honoured.** Where neither a flag nor `.sigfmt.yml`
  sets them, the command takes `max_line_length` and `tab_width` (or
  `indent_size`) from `.editorconfig`, the way editors do. `editorconfig:
  false` or `-editorconfig=false` turns this off. The golangci-lint plugin
  reads neither file, so golangci-lint's configuration and cache stay the
  single source of truth there.
- **`sigfmt -print-config [path]`** prints the settings that apply to a
  path and the file they came from.
- **A JSON schema for the settings**, `schema/sigfmt.schema.json`, for
  completion and validation in editors. A test keeps it in step with the
  code.

### Changed
- **`line-length` is the name of the line limit**, as in golangci-lint's
  `lll` linter, in `.sigfmt.yml`, in the plugin settings and as a flag.
  `max-line-len` still works everywhere: the command prints a note that it
  is deprecated, and setting both to different values is an error. The
  plugin now also rejects a `line-length` or `tab-width` of 0 or less,
  which it used to replace with the default.
- Settings are one type (`internal/config`), checked the same way wherever
  they come from; reading files is `internal/configfile`, which the plugin
  does not link.

## [1.6.0] — 2026-12-21

The `sigfmt` command is now a formatter with gofmt's interface, and the
formatter is a library, `format`. Signatures are laid out as before; the
golangci-lint plugin and its settings are the same.

**Upgrading from 1.5:**
- **CI:** `sigfmt ./...` no longer fails on unformatted code; it prints the
  formatted source and exits 0. Use `sigfmt -d .` (exits 1 when a file
  would change) or `test -z "$(sigfmt -l .)"`. `-fix` and `-diff` still work.
- **golangci-lint plugin:** set `version: v1.6.0` in `.custom-gcl.yml`.
  Settings are unchanged, but an unknown or mistyped one now stops
  golangci-lint with a message instead of being ignored.
- **pre-commit:** set `rev: v1.6.0`; the hooks run `sigfmt -d` and
  `sigfmt -w`.
- **Homebrew:** `brew upgrade sigfmt`. The formula no longer needs Go.
- **Go:** 1.26 or later.
- **Go API:** the exported `PluginLineWrap` type is gone; `New` and
  `NewAnalyzer` are unchanged.

### Breaking
- **The `sigfmt` command works like gofmt.** It was built on the `go vet`
  driver: `sigfmt ./...` loaded packages, printed diagnostics and exited 3.
  It is now a formatter with gofmt's interface: `-l` lists the files that
  would change, `-w` rewrites them, `-d` prints a diff and exits 1 when
  there is one, and without a path it formats standard input. Without `-l`,
  `-w` or `-d` it prints the formatted source and exits 0, so a CI check
  must become `sigfmt -d .` or `test -z "$(sigfmt -l .)"`. `-fix` and
  `-diff` still work as aliases of `-w` and `-d` (`-fix -diff` still only
  shows the diff), and a path may still end in `/...`. The driver's other
  flags (`-V`, `-json`, `-c`, `-tags`, `-test`) are gone; `-version` prints
  the version. The command no longer needs the Go toolchain at run time. It
  formats every `.go` file it is given, whatever its build constraints,
  and walks directories as `./...` does (no `vendor`, `testdata`, `.x` or
  `_x` directories). The pre-commit hooks now run `sigfmt -d` and
  `sigfmt -w`.
- **Unknown plugin settings are errors.** A setting the golangci-lint plugin
  does not know, or one whose value has the wrong type, used to be ignored
  and the default used. It now stops golangci-lint with a message that
  names it.

### Added
- **Package `format`: the formatter as a library.**
  `format.Source(src, opts)` formats the signatures of a file's text, as
  `go/format` does for the whole file; `format.Fixes` returns the same
  changes as text edits, one fix per signature. The package depends only on
  the standard library. The command and the plugin are thin layers over it,
  so they cannot disagree.
- **gofmt-formatted files stay gofmt-formatted.** gofmt pads consecutive
  lines into columns and keeps a body on one line only after a one-line
  signature, so a rewritten signature used to leave the code around it for
  gofmt to redo: a one-line body after a wrapped signature, the padding of
  neighbouring trailing comments and struct fields. In a file that was
  gofmt-formatted the fix now includes that respacing, with
  `golangci-lint run --fix` as well as with `sigfmt -w`. Files that were
  not gofmt-formatted get their signatures formatted and nothing else.
- **Named func types are formatted.** A type declared as a func type
  (`type ParseFunc func(...) (Elem, error)`) was never checked, however long.
  It is now formatted like a function: collapsed when it fits, packed when it
  does not, and kept when its params are one per line. The name and type
  params before `func` stay as written (3 types in golang.org/x/tools and
  golang.org/x/net at a limit of 80).
- **Struct and interface types written inline are checked.** Only named
  types (`type S struct { ... }`) used to be checked, so a func field in a
  table-test struct, a `var x interface { ... }` or a struct nested in
  another struct was never reported. Inline types spread over several lines
  are now checked the same way. A type written on one line is left alone,
  and one inside a function signature is still formatted as part of that
  signature, so two fixes never overlap.
- **Long type parameter lists are wrapped.** When a generic function's type
  parameters alone ran past the limit, the type parameters stayed on the
  first line and every fix still left that line too long. They are now
  wrapped gofmt-style (`[` ends the line, the type parameters are packed on
  indented lines, `]` sits before the parameters). Type parameters that fit
  stay on the first line, as before.
- **Long result lists are wrapped.** Results in parentheses that did not fit
  even after a `)` on its own line used to stay on one line, so the fixed
  signature still ran past the limit and the params were split for nothing.
  They are now wrapped the same way as long type parameters (`(` ends the
  line, the results are packed on indented lines, `)` closes them), and the
  params stay on the first line when they fit there.
- **A long func-typed result is wrapped inside.** A single result such as
  `func(ctx context.Context, req *Request) (*Response, error)` has no
  parentheses of its own (gofmt removes them), so it was never wrapped: the
  params were split for nothing and the line still ran past the limit. Its
  own params are now wrapped gofmt-style (`func(` ends the line, they are
  packed on indented lines, `)` and its results close them), when its
  results then fit after that `)`. The params of the signature stay on the
  first line when they fit there (49 signatures in the standard library at
  a limit of 60, most in `cmd/compile`).

### Changed
- **Rewritten after gofmt and gofumpt.** One formatter package (`format`),
  a gofmt-style command (`cmd/sigfmt`) and a thin analyzer and plugin
  replace the analyzer-centred layout and its six internal packages. The
  tests follow gofmt's: `format/testdata/**/*.input` files with `.golden`
  files next to them, each also checked for idempotence and gofmt
  cleanliness, plus a fuzz test (`FuzzSource`). They use the standard
  `testing` package only; testify is no longer a dependency. The command's
  diffs come from `github.com/rogpeppe/go-internal/diff`, the diff gofmt
  uses. The golden files are the same as before, apart from the `// want`
  comments they no longer need.
- **Code cleanup toward idiomatic Go.** The plugin type is unexported
  (`plugin`; `New` already returns `register.LinterPlugin`). Settings use
  `any`, the `-param-groups` flag is split with `strings.SplitSeq`, the
  build-tag search ranges over an int, and the source loader drops a lock
  that a single pass never needs. Every package and exported name has a doc
  comment. No behaviour changes.
- **Minimum Go is now 1.26.** Go 1.25 left upstream support in August 2026,
  and `golang.org/x/tools` v0.50+ requires Go 1.26, which blocked every
  dependency update since then. `go.mod` now declares `go 1.26.0`.
- Bumped `golang.org/x/tools` v0.49.0 → v0.54.0 (with `x/mod` v0.44.0,
  `x/sync` v0.25.0).
- CI tests on Go 1.26.x and 1.27.x; lint, example build and release use 1.27.x.
- **One formatter per kind of signature.** The single formatter with a
  chain of four strategies and a shared builder is split into `Func`,
  `InterfaceMethod` and `StructField` formatters. Each states its own
  rules (packing switch, struct-tag guard); the head of the signature
  (`func (r T) Name`, `Method`, `A, B func`) is computed once by the
  extractor. Output is unchanged: the golden suites pass as before and
  `sigfmt -diff` gives byte-identical results on the Go standard library
  across several settings profiles. The mockery setup is removed since
  no interface needs a mock anymore. Allocations drop about 8% per
  analyzer pass (clean and violations benchmark profiles); time is
  unchanged within noise.

### Documentation
- README "How It Works" now describes the three formatters and the real
  packing rules: a function written one parameter per line is kept, other
  long layouts are packed, and `param-groups` always packs. Every README
  example was checked against the tool; the ones that showed output sigfmt
  does not produce (grouping, long signatures, packed interfaces and
  struct fields) were regenerated.
- Benchmark numbers refreshed (Go 1.27, linux-amd64); including parsing,
  sigfmt is now faster than gofmt on the benchmark corpus.
- Cookbook: the standalone CLI does support `-param-groups` and
  `-ignore-tests`; examples regenerated from real output.
- `CLAUDE.md`, `GEMINI.md` and `CONTRIBUTING.md` point to the current
  message constants, describe the formatter split, and say Go 1.26+.
- Package docs (`doc.go`) show the golangci-lint v2 configuration shape
  and the real packing rules.

### Fixed
- **One run gives the final result.** A rewritten signature can change the
  line of another one: a second func literal on the line of one that is
  wrapped starts a line of its own, and a wrapped signature in an aligned
  `var` block ends the padding gofmt gave its neighbours. Such a signature
  was laid out against the old line, so a second run changed the file
  again (2 files in the standard library at a limit of 40). Formatting now
  repeats until nothing changes and returns that result, as `sigfmt -w`,
  as `format.Source` and as one fix per signature for
  `golangci-lint run --fix`.
- **Code that does not compile is no longer broken further.** A single
  result is written without parentheses, as gofmt writes it. For
  `func f() (A[0])`, where the index is no type, that gave `A[0]`, which no
  longer parses. Such a signature is now left as it is. Found by fuzzing;
  valid Go is not affected.
- **Results after empty params are wrapped.** With no params and no type
  params nothing can move to another line before the results: they follow
  `()` on the first line. A declaration or interface method whose line runs
  past the limit that way now has its results wrapped.
- **A one-line signature whose `(` is itself past the limit is left alone.**
  Packing breaks lines only after the params' `(`, so wrapping a func
  literal deep in a call could not shorten its first line, whatever the
  number of params.
- **A named struct or interface type written on one line is left as is.**
  Wrapping a field inside `type T struct{ F func(...) }` gave code gofmt
  rewrites. Unnamed one-line types were already left alone.
- **A type split over lines is joined the way gofmt writes it.** A break
  inside an expression (`[N *\n 4]int`) was replaced with a space, which is
  not always gofmt's spacing.
- **A signature inside a one-line block is left alone.** Wrapping a func
  literal in `func (s *S) Each() { s.walk(func(n *Node) { ... }) }` made
  gofmt spread the outer body, after which the literal fitted one line
  again and the next run collapsed it.
- **Padding no longer counts where gofmt removes it.** The spaces gofmt puts
  before the bodies of aligned one-line functions, and after a string key
  in a composite literal, go away once the signature is wrapped. Counting
  them wrapped signatures that the next run collapsed again.
- **A second `-fix` run no longer undoes the first in aligned blocks.** In a
  `var` block or a composite literal, gofmt pads a name to the longest one
  around it, and that padding counted against the limit. A signature pushed
  past the limit only by padding for a line below it was wrapped, gofmt then
  dropped the padding, and the next run collapsed it again. Padding now
  counts only as far as the lines above still call for it once the
  signature spans several lines (none for a composite literal's value). Seen
  in golang.org/x/tools at a limit of 60.
- **A one-line body no longer pushes `)` onto a line of its own.** When a
  signature with a one-line body was packed, the body still counted against
  the last params line, so `)` and the results were moved down for room the
  body never takes: gofmt puts the body on its own lines once the signature
  spans several. Only the body's ` {` counts now, as it already did for
  wrapping results.
- **A body's ` {` just past the limit is no longer ignored.** A one-line
  signature that fit the limit exactly was left alone even when the ` {`
  opening its body ran one or two columns past it, so those lines were never
  fixed (19 functions in golang.org/x/tools at a limit of 100). The brace
  now counts; a one-line body after it still does not.
- **One-line signatures with a single parameter field are wrapped.** A
  signature on one line past the limit was taken for the vertical layout
  when its params were one field (`(pattern, query string)`, `(r *Reader)`),
  so it was never reported (52 files in golang.org/x/tools at a limit of 80,
  11 at 100). It is now wrapped after its `(`, unless that `(` is itself
  past the limit.
- **Fixes no longer push a line past `max-line-len` because of the code
  around the signature.** Widths were measured from the line's indentation
  to the end of the signature, so the code before a function literal
  (`handler := func(`, `http.HandleFunc("/", func(`) and the ` {` after a
  body were not counted. A multi-line literal could be collapsed into a line
  well over the limit, and a declaration whose line came to the limit plus
  ` {` was collapsed one or two columns over it. The whole line now counts,
  trailing comments aside. Function literals whose line already runs past
  the limit are now reported and packed like declarations.
- **Fixes no longer produce invalid Go for multi-line type literals.** A
  signature with a struct or interface literal written on several lines,
  such as a constraint `[N interface {\n\t*S\n\tast.Node\n}, S any]` or a
  `cfg struct { A int; B string }` parameter, was collapsed with spaces
  between the elements (`interface { *S ast.Node }`), which does not
  compile. Such signatures are now left alone when gofmt would keep the
  literal on several lines anyway, and smaller literals collapse the gofmt
  way (`struct{ A int }`, `interface{}`). A multi-line func-typed parameter
  collapses to `func(a int, b string)` instead of `func( a int, b string, )`,
  and raw-string tags keep their spaces. Found by running `sigfmt -fix` on
  `golang.org/x/tools`, where it broke `go/ast/inspector/iter.go`.
- **Files with `//go:build unix` or a custom tag were silently skipped.**
  The build-constraint check evaluated tags against the default build
  context, which never sets `unix` or user tags such as `integration`, so
  those files produced no diagnostics even when golangci-lint loaded them
  with `run.build-tags`. A file is now skipped only when no value of the
  unknown tags satisfies its constraint (`//go:build ignore` and
  `//go:build windows` on Linux are still skipped). Generated-file
  detection now uses `ast.IsGenerated` from the standard library. (Since
  the rewrite above no file is skipped for its build constraints.)
- **Packed signatures no longer run past `max-line-len`.** The packer did
  not count the closing `)` and the results on the last line, nor the comma
  that ends a wrapped line, so a packed line could end up several columns
  over the limit, and a one-line signature just over the limit could be left
  as it was. Now the last parameter moves to a new line when `)` and the
  results don't fit after it, and `)` gets a line of its own when they don't
  fit there either. Some packed signatures change shape: run `sigfmt -fix`
  once after upgrading. On `golang.org/x/tools` at `max-line-len: 100` the
  old fixes left 6 lines over the limit; the new ones leave none.
- CI coverage upload never ran: its condition compared the matrix value
  `1.25.13` against `1.25`.
- A packed function literal is emitted as `func(` instead of `func (`, so
  `--fix` output no longer needs a gofmt pass for literals.

## [1.5.3] — 2026-08-25

### Changed
- **Performance: render results once per signature.** The packing builder
  asked for the same results-list rendering three times per signature
  (packing budgets in `renderFieldListGrouped` and `trailerLen`, plus the
  final append) — each a full AST walk with string building. The rendering
  is computed once in `BuildReformattedSignature` and threaded through the
  packing paths. Benchmarks (interleaved against `main`, 3 rounds):
  violations profile −4% time / −600 allocs per op; clean profile
  unchanged (±0 within noise). This closes the roadmap's result-caching
  item: measured memoization variants (per-node map cache, DTO fields on
  `domain.Signature`) were tried and rejected — both cost more than the
  duplicate renders they saved on the clean (incremental) profile most
  real runs hit; see PR for numbers.

### Fixed
- Zero-comment-loss corpus extended to the newer renderer branches:
  generics (func and interface method), multi-name field groups,
  variadic parameters, methods with receivers, tagged fields, and the
  plain-type fast path. For every entry the full fix cycle asserts three
  invariants — the applied output parses, stays gofmt-fixed, and loses
  zero comments vs the original. The probe found no rendering bugs:
  the comment veto already guards all newer branches (#75).

## [1.5.2] — 2026-08-24

### Added
- Package documentation (`doc.go`) with the settings reference, and
  runnable godoc examples: plugin configuration via `New`, the standalone
  analyzer's CLI flags via `NewAnalyzer`, and a full analysis pass with
  suggested fixes applied (`example_test.go`). Examples are
  exercise-verified: each `// Output:` block is asserted against a real
  analyzer run.

## [1.5.1] — 2026-08-23

### Changed
- **Performance: one source read per analyzer pass.** Profiling the
  packed-renderer roadmap item found the real hotspot was not the
  renderer: every indentation lookup (`source.GetIndent`) re-read the
  whole file from disk — up to 4 reads per signature (3 indent lookups +
  the no-op guard), 50% of analyzer CPU in syscalls and 78% of allocated
  bytes. A new `source.Loader` (wired over `analysis.Pass.ReadFile`,
  caching per filename) hands every strategy and guard the same
  `source.File`. Benchmarks: violations corpus at gofmt parity (1.81× →
  0.98×), clean corpus faster than gofmt (1.98× → 0.62×), analyzer-only
  3.7×/8.2× faster, allocations −61%. Behavior-neutral: golden files
  byte-identical, full suite green. (#64)
- golangci-lint compatibility matrix extended to v2.13.1 (both integration
  paths live-verified: proxy build against the published v1.5.0 tag and the
  local `path:` build — diagnostics, `--fix`, idempotent re-run). CI's
  plugin-path e2e now builds with v2.13.1 on Go 1.26 (v2.13 requires
  Go ≥ 1.26 to build the custom binary); CGO disabled to dodge the
  binutils gold-linker drop.

### Added
- Native Go fuzzing harness (`FuzzFixInvariants`): hostile-signature
  mutation over the public analyzer with the same three invariants the
  glitch corpus pins — the applied output parses, stays a gofmt fixed
  point whenever the input was one, and a second pass is a no-op.
  Seeded from the glitch corpus; `go test -fuzz=FuzzFixInvariants
  -fuzztime=60s` grows it further. A 2-minute campaign (1.9M execs)
  found no linter defects; it did surface and pin the correct
  gofmt-preservation semantics (a signature formatter must never break
  formatting, not fix pre-existing unformatted files).

## [1.5.0] — 2026-08-23

### Added
- Standalone `sigfmt -diff ./...` dry-run mode: a lone `-diff` is promoted
  to `-fix -diff` by the CLI entry point, so it previews all proposed
  changes as a unified diff without writing files and exits 0 (the
  `gofmt -d` behavior). Previously `-diff` without `-fix` silently
  degraded to a plain check run — the upstream singlechecker only honors
  `-diff` in combination with `-fix`.

## [1.4.2] — 2026-08-22

### Changed
- Renderer fast path for plain type expressions (identifiers, qualified
  names, pointers, slices, maps, channels, ellipses): rendered by string
  construction instead of go/printer. Profiling attributed ~68% of
  analyzer allocations to printer.Fprint's tabwriter machinery for types
  that print identically either way. Benchmarks: violations corpus
  8.25ms → 4.0ms/op and 53.9k → 20.7k allocs/op (-62%); clean corpus
  -68% allocs. Against the gofmt baseline the analyzer drops from 2.2×
  slower to ~1.2×. Golden files byte-identical; full suite green.

## [1.4.1] — 2026-08-21

### Fixed
- `make test-update-golden` corrupted goldens for files analyzed in more
  than one pass (a package and its external test variant): identical
  suggested-fix edits were applied twice — the second application ran on
  rewritten bytes with stale offsets (`") error { // want"` became
  `") error/ want"`). Edits are now deduplicated by
  (path, pos, end, newText).

### Added
- Struct-tag budget edge case pinned: a one-line func field whose
  signature alone exceeds max-line-len (unlike a small signature
  outweighed by its tag) must be unpacked with the tag budgeted into the
  closing-paren line.

### Changed
- OSSF scorecard on main pushes (supply-chain hygiene metrics in the
  Security tab); scorecard-action pinned after the upstream moving `v2`
  tag was unpublished.

## [1.4.0] — 2026-08-20

### Added
- Struct-tag awareness for func-typed struct fields: a field's tag
  (`json:"…"`, `validate:"…"`, …) is never rewritten, but its width now
  counts against `max-line-len` — a signature collapses only when
  signature + tag fit on one line, and the packing path budgets results
  + tag into the last line (closing `)` moves to the parent indent when
  needed). Tagged one-liners whose overflow is the tag's doing are left
  alone instead of being split uselessly. Black-box corpus
  (`TestStructTagLineBudget`) pins the invariants: no new overflow, tag
  survival, whitespace-only gofmt disagreement, idempotence.

### Security
- CI security suite (`.github/workflows/security.yml`): govulncheck on
  every push/PR plus a daily cron, CodeQL analysis (Go), gitleaks over
  the full history, dependency review on PRs (fails on high/critical).
- `go` directive bumped 1.25.0 → 1.25.13: govulncheck reported 4
  reachable stdlib vulnerabilities — fixed by the toolchain patch.

## [1.3.0] — 2026-08-20

### Added
- Homebrew install: the repository doubles as a tap (`brew tap
  vsfedorenko/sigfmt <repo-url>`), with the formula auto-regenerated
  from release checksums at publish time.
- testify + mockery testing infrastructure (default configs): generated
  mock for the `format.Strategy` port; formatter orchestrator tests
  (first-applied-wins, no-strategy, nil-params short-circuit).

### Changed
- All test assertions migrated to testify exclusively: `assert`/`require`
  (want-first), mocks driven via `EXPECT()` only — no manual `if+Fatal`
  comparisons remain.
- golangci-lint: the empty config replaced with a full tuned suite
  (staticcheck, govet, gosec, revive, goconst, errcheck, errorlint, …
  plus gci/gofumpt formatters). Real findings fixed; zero issues on the
  expanded suite.
- `.mockery.yml` minimized to the `packages` selection — defaults are
  owned by the tool, not mirrored (regeneration byte-identical).

## [1.2.1] - 2026-08-19

### Fixed
- Multi-name func-typed struct fields (`Handler, Fallback func(...)`) no
  longer lose all names but the first when rewritten: the fix used to
  silently delete struct fields. Found by hand-probing the released CLI
  (`A, B func(a string) error` became `A func(...)`); pinned by a
  black-box corpus (collapse, packing, tag, three-name cases) plus an
  analysistest fixture — every declared name must survive the full fix
  cycle, idempotence included. (#36)

### Added
- Plugin-path e2e suite (`example/gcl_e2e_test.go`): builds the custom
  golangci-lint binary (`golangci-lint custom`, the same command as
  `make build-example`) and runs it against a throwaway third-party
  module. Pins the integration contracts found by hand-probing:
  the linter activates only when the target config declares it under
  `linters.settings.custom` (bare `enable:` yields "unknown linters" —
  golangci v2 behavior worth documenting in the test);
  `--fix` applies in place and a re-run is clean (idempotence through
  golangci); comment preservation (#29) holds through the plugin path;
  a 30-file bulk package reports every diagnostic once golangci's
  default caps (`max-same-issues=3`) are lifted. CI runs the suite in
  the Build Example job.

### Added
- Glitch corpus (8 hostile signatures): extreme parameter counts, nested
  generics with unions, generic receivers, pointer-of-pointer types,
  variadic map/slice/func chains, curried returns, struct fields and
  interface methods. For every entry the full fix cycle asserts three
  invariants — the applied output parses, is a gofmt fixed point, and a
  second pass is a no-op (idempotence) — plus a `go vet` type-check of
  the fixed output (a semantic-breaking rewrite would parse fine but
  fail the build; this catches it).

### Added
- CLI smoke test suite (`cmd/sigfmt/cli_smoke_test.go`, 7 tests): the
  released binary surface exercised end-to-end — clean package exits 0,
  violations exit non-zero with the diagnostic, `-fix -diff` is a
  preview mode (prints the patch, leaves files untouched, exits 0),
  `-fix` rewrites in place and the re-check passes, comment-preservation
  (#29) holds through the CLI (byte-identical file after `-fix`),
  unknown flags fail loudly, and `-max-line-len` reaches the analyzer
  through singlechecker (tight limit disables the collapse diagnostic).

### Added
- **Release binaries via GoReleaser.** Tags now build cross-platform
  archives (`linux`/`darwin`/`windows` × `amd64`/`arm64`, tar.gz — zip for
  windows) with `checksums.txt` attached to the GitHub Release. The release
  workflow also runs the test suite before building. First binary-bearing
  release will be the next tag (previous releases shipped source only).
  Foundation for the planned Homebrew tap / aqua entry.

### Fixed
- **`//line` directives no longer crash the analyzer.** `GetIndent` called
  `File.LineStart(File.Line(pos))`, which panics with `invalid line number`
  when a `//line` (or `/*line*/`) directive maps a position beyond the
  physical end of the file — the token line table is sparse under such
  directives. The indent is now resolved by a backward scan to the start of
  the physical line, which is directive-agnostic. Formatting still works on
  such files: collapsible signatures after a `//line` directive are collapsed,
  the directive text survives the fix, and a second run is a no-op
  (`TestLineDirectivesDoNotCrash`, `TestLineDirectiveCollapseAndStability`).
- **`//go:build ignore` files are skipped in file-argument mode.** Package
  patterns (`sigfmt ./...`) never load build-excluded files, but passing a
  file directly (`sigfmt gen.go`) bypasses the package loader and previously
  produced diagnostics on `go run` scripts. The analyzer now evaluates the
  file's build constraints with the toolchain's default context (GOOS,
  GOARCH, compiler, cgo, release tags) and skips files excluded from the
  current build — the same tolerance `go vet` has. `//go:build linux`
  remains lintable on Linux (`TestBuildIgnoredFileSkipped`).

### Changed
- **Documentation: golangci-lint v2 plugin path end-to-end.** The README
  previously showed the v1-era build (`version: v1.64.6`, manual blank-import)
  and a v1-format `.golangci.yml` (`linters-settings:` at top level) that
  golangci-lint v2 rejects with `unsupported version of the configuration`.
  Both README and docs/cookbook.md now document the v2 module-plugin path:
  `.custom-gcl.yml` from a released tag or a local `path:`, a verified
  `version: "2"` config example, and a tested-versions matrix
  (v2.7.1, v2.12.2 — proxy and local builds, `--fix`, settings decoding all
  exercised). Added a build note for Linux binutils ≥ 2.44 systems where the
  gold linker was removed (`CGO_ENABLED=0 golangci-lint custom`). Example
  directory bumped to v2.12.2 with corrected expected output; stale
  pre-commit `rev` in README updated to the latest tag.
- **Comment preservation (zero loss)**: signatures containing comments
  inside the rewritten range are now left untouched instead of being
  collapsed with the comments silently dropped. The renderer rebuilds
  signatures from the AST, so any `//` or `/* */` comment between the
  signature start and end would be lost by a rewrite; the analyzer now
  skips such signatures entirely. Doc comments above a signature are
  outside the rewrite range and unaffected. Enforced by the black-box
  `TestCommentPreservationZeroLoss` corpus test: applying all suggested
  fixes must lose zero comments and keep the output parseable. Existing
  comment fixtures updated to the new semantics.

### Added
- Performance benchmark suite (`make bench`): black-box benchmarks through
  the public analyzer API on a deterministic generated corpus (12 files × 40
  signatures, four signature shapes), with two profiles — `violations`
  (worst case: every signature needs formatting) and `clean` (incremental
  rerun of a formatted codebase). `BenchmarkGofmtBaseline` runs the exact
  `go/format.Source` call the gofmt binary makes over the same corpus, so
  the ratio is apples-to-apples. Corpus files are guarded to be gofmt fixed
  points. Measured on Go 1.25/linux-arm64: sigfmt with parsing is ~3.0×
  gofmt on violations and ~2.2× on clean code; analysis alone is ~7.2 ms /
  480 signatures (~15µs per signature). The <2× target remains open —
  CPU profiles point at allocation pressure in extraction/rendering.
- `gofmt -s` compatibility contract: `TestGoldenFilesAreGofmtSFixedPoints`
  verifies every golden file (the exact bytes sigfmt's suggested fixes
  produce) is a `gofmt -s` fixed point, checked against the real gofmt
  binary of the running toolchain. New `gofmt_compat` fixture covers
  simplified syntax around rewritten signatures (elided composite literal
  types, range over int).
- `.pre-commit-hooks.yaml` — official [pre-commit](https://pre-commit.com/)
  hooks `sigfmt` (check) and `sigfmt-fix` (manual in-place reformat) for the
  standalone CLI; documented in README.
- "Editor integration" README section — VS Code (Run on Save) and Neovim
  (`BufWritePre` autocmd) format-on-save recipes for the standalone CLI, plus
  the `-diff` flag in the CLI reference table.
- CHANGELOG.md — version history in Keep a Changelog format.
- `docs/cookbook.md` — real-world configuration cookbook with side-by-side
  migration examples for `golines` and `wsl` users.
- "Comparison" section in README — decision matrix: `sigfmt` vs `gofumpt` vs
  `golines` vs `wsl`.

## [1.0.0] — 2025-12-07

### Added
- **Collapse stage**: multi-line signatures that fit within `max-line-len`
  (default `120`) are collapsed to a single line.
- **Reformat / packing stage**: long signatures that do not fit on one line are
  packed with context-aware strategies:
  - *Regular functions* — conservative packing that preserves logical parameter
    grouping.
  - *Interfaces* — aggressive packing (`pack-interface-methods`, default `on`)
    that places multiple parameters per line.
  - *Structs* — aggressive packing (`pack-struct-fields`, default `on`) for
    function-type fields.
- **Generics (Go 1.18+) support**: correct handling of type parameters
  `[T any]` in width calculations.
- **Anonymous functions / closures**: collapsing of multi-line `func` literals,
  including inline callbacks (e.g. `group.Go(func(ctx) error { ... })`).
- **`param-groups` configuration**: keep semantically related parameter types on
  the same line (e.g. always pair `context.Context` with `*sql.Tx`).
- **Standalone CLI** (`cmd/sigfmt`) for running the linter without
  `golangci-lint`, with the same analysis logic and CLI flags
  (`-max-line-len`, `-tab-width`, `-pack-struct-fields`,
  `-pack-interface-methods`).
- AST-based, syntax-only analysis — fast (`register.LoadModeSyntax`), no type
  loading required.
- Suggested fixes (`--fix`) with a single unified diagnostic message:
  *"Signature can be formatted more compactly"*.
- `//nolint:sigfmt` directive support.
- GitHub Actions CI (`ci.yml`), release workflow (`release.yml`), and
  Dependabot configuration.
- Codecov integration.
- Issue templates and community health files.
- MIT License.
- Comprehensive README with examples gallery, FAQ, and performance notes.

### Changed
- Simplified diagnostic messages to a single unified message across all
  signature kinds (functions, methods, interfaces, structs).

## [0.2.0] — 2025-12-07

### Added
- Settings system (`internal/config`) with `max-line-len`, `tab-width`,
  `pack-struct-fields`, `pack-interface-methods`, and `param-groups`.
- Makefile for common development tasks (`test`, `test-race`, `test-coverage`,
  `test-update-golden`, `fmt`, `lint`, `build-example`, `run-example`).
- Godoc comments for public package API.

### Changed
- Translations migrated to English.
- README refactored for clarity and structure.

## [0.1.0] — 2025-12-06

### Added
- Initial release: `sigfmt` golangci-lint plugin for function signature
  formatting.
- Project structure: `linter.go`, `internal/config`, `internal/format`,
  `internal/astinfo`, `internal/domain`, `internal/render`.
- `analysistest`-based test suite with `.golden` files under
  `testdata/src/{features,limits,settings}`.
- Basic function/method declaration collapsing.
- Interface method and struct field support.

[Unreleased]: https://github.com/vsfedorenko/sigfmt/compare/v1.9.0...HEAD
[1.9.0]: https://github.com/vsfedorenko/sigfmt/compare/v1.8.0...v1.9.0
[1.8.0]: https://github.com/vsfedorenko/sigfmt/compare/v1.7.0...v1.8.0
[1.7.0]: https://github.com/vsfedorenko/sigfmt/compare/v1.6.0...v1.7.0
[1.6.0]: https://github.com/vsfedorenko/sigfmt/compare/v1.5.3...v1.6.0
[1.0.0]: https://github.com/vsfedorenko/sigfmt/releases/tag/v1.0.0
[0.2.0]: https://github.com/vsfedorenko/sigfmt/releases/tag/v0.2.0
[0.1.0]: https://github.com/vsfedorenko/sigfmt/releases/tag/v0.1.0

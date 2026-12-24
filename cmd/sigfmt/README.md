# sigfmt

The `sigfmt` command formats the function signatures of Go files. It works
like `gofmt`: the same flags, the same output, the same exit codes.

```bash
go install github.com/vsfedorenko/sigfmt/cmd/sigfmt@latest
```

```bash
sigfmt -l .          # list the files whose signatures would change
sigfmt -w .          # rewrite them in place
sigfmt -d .          # show the changes as a diff; exits 1 when there is one
sigfmt < file.go     # format standard input to standard output
```

Given a directory, it formats the `.go` files of the whole tree, skipping
`vendor` and `testdata` directories, those whose names begin with `.` or `_`,
and those that an `ignore` directive of `go.mod` names. Without `-l`, `-w` or `-d` it prints the formatted source.

| Flag | Default | Description |
| --- | --- | --- |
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

For each file, settings come from the flags, then from the nearest
`.sigfmt.yml` (or `.sigfmt.yaml`) in its directory or above, then from
`.editorconfig`, then from the defaults. A `.sigfmt.yml` uses the names of the
flags:

```yaml
version: 1
line-length: 100
param-groups:
  - [context.Context, "*sql.Tx"]
```

Standard input is formatted as a file of the current directory, or as the file
`-stdin-filename` names, which need not exist.

`-max-line-len`, the name of `-line-length` up to sigfmt 1.6, still works.
See [Configuration](../../README.md#%EF%B8%8F-configuration) for the details.

The exit status is 2 when a file cannot be read, parsed or written, or a
setting cannot be used.

`-fix` and `-diff`, the flags of sigfmt 1.5 and earlier, still work as aliases
of `-w` and `-d`, and a path may still end in `/...`.

The command, the [golangci-lint plugin](../..) and the
[`format`](../../format) package share one formatter, so they always agree.
See the [main README](../..) for the formatting rules.

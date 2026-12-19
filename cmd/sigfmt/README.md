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
`vendor` and `testdata` directories and those whose names begin with `.` or
`_`. Without `-l`, `-w` or `-d` it prints the formatted source.

| Flag | Default | Description |
| --- | --- | --- |
| `-l` | | List the files whose formatting differs from sigfmt's |
| `-w` | | Write the result to the source file instead of standard output |
| `-d` | | Display diffs instead of rewriting files; exit status 1 if any file differs |
| `-max-line-len` | `120` | Longest line a signature may sit on |
| `-tab-width` | `8` | Columns a tab counts for |
| `-pack-struct-fields` | `true` | Pack func-typed struct fields that do not fit one line |
| `-pack-interface-methods` | `true` | Pack interface methods that do not fit one line |
| `-param-groups` | _(none)_ | Parameter types kept together on one line: groups separated by `;`, types by `,` |
| `-ignore-tests` | `false` | Skip `_test.go` files |
| `-version` | | Print the version and exit |

The exit status is 2 when a file cannot be read, parsed or written.

`-fix` and `-diff`, the flags of sigfmt 1.5 and earlier, still work as aliases
of `-w` and `-d`, and a path may still end in `/...`.

The command, the [golangci-lint plugin](../..) and the
[`format`](../../format) package share one formatter, so they always agree.
See the [main README](../..) for the formatting rules.

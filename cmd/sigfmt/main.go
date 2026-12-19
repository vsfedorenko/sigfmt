// Sigfmt formats the function signatures of Go programs.
//
// A signature spread over several lines is collapsed to one line when it
// fits the line limit; one that cannot fit is packed, several parameters
// per line. Nothing else in a file is touched.
//
// Usage:
//
//	sigfmt [flags] [path ...]
//
// The command works like gofmt. Without a path it reads standard input.
// Given a file, it operates on that file; given a directory, it operates
// on the .go files in that directory tree, skipping vendor and testdata
// directories and those whose names begin with "." or "_". By default
// sigfmt prints the reformatted sources to standard output.
//
// The flags are:
//
//	-d
//		Do not print reformatted sources to standard output.
//		If a file's formatting is different than sigfmt's, print diffs
//		to standard output and exit with status 1.
//	-l
//		Do not print reformatted sources to standard output.
//		If a file's formatting is different than sigfmt's, print its
//		name to standard output.
//	-w
//		Do not print reformatted sources to standard output.
//		If a file's formatting is different than sigfmt's, overwrite it
//		with sigfmt's version.
//	-max-line-len n
//		The longest line a signature may sit on (default 120).
//	-tab-width n
//		The number of columns a tab counts for (default 8).
//	-pack-struct-fields
//		Pack func-typed struct fields that do not fit one line
//		(default true).
//	-pack-interface-methods
//		Pack interface methods that do not fit one line (default true).
//	-param-groups types
//		Parameter types kept together on one line when a signature is
//		packed: groups separated by ';', types by ','.
//	-ignore-tests
//		Skip files whose names end in _test.go.
//	-version
//		Print the version and exit.
//
// The exit status is 2 when a file cannot be read, parsed or written.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"go/scanner"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"

	"github.com/rogpeppe/go-internal/diff"

	"github.com/vsfedorenko/sigfmt/format"
	"github.com/vsfedorenko/sigfmt/internal/flags"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

const usage = `usage: sigfmt [flags] [path ...]

Sigfmt formats the function signatures of Go source files. Like gofmt, it
prints the result to standard output unless told otherwise, and reads
standard input when no path is given.

`

// command is one run of sigfmt.
type command struct {
	list, write, diff bool
	ignoreTests       bool
	opts              format.Options

	stdout, stderr io.Writer
	status         int
}

// run executes sigfmt with the given arguments and returns its exit status.
func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	c := &command{opts: format.DefaultOptions(), stdout: stdout, stderr: stderr}

	fs := flag.NewFlagSet("sigfmt", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprint(stderr, usage)
		fs.PrintDefaults()
	}
	fs.BoolVar(&c.list, "l", false, "list files whose formatting differs from sigfmt's")
	fs.BoolVar(&c.write, "w", false, "write result to (source) file instead of stdout")
	fs.BoolVar(&c.diff, "d", false, "display diffs instead of rewriting files")
	fs.BoolVar(&c.ignoreTests, "ignore-tests", false, "skip _test.go files")
	flags.Register(fs, &c.opts)
	version := fs.Bool("version", false, "print the version and exit")
	// The flags of sigfmt 1.5 and earlier, which was built on the go vet
	// driver. A diff asked for the old way never rewrites files.
	oldFix := fs.Bool("fix", false, "deprecated: use -w")
	oldDiff := fs.Bool("diff", false, "deprecated: use -d")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if *version {
		fmt.Fprintln(stdout, "sigfmt", buildVersion())
		return 0
	}
	c.write = c.write || *oldFix
	if *oldDiff {
		c.diff, c.write = true, false
	}

	if fs.NArg() == 0 {
		if c.write {
			fmt.Fprintln(stderr, "sigfmt: cannot use -w with standard input")
			return 2
		}
		c.report(c.formatStdin(stdin))
		return c.status
	}
	for _, arg := range fs.Args() {
		c.report(c.formatPath(arg))
	}
	return c.status
}

// formatStdin formats standard input to standard output.
func (c *command) formatStdin(stdin io.Reader) error {
	src, err := io.ReadAll(stdin)
	if err != nil {
		return err
	}
	return c.format("<standard input>", src, 0)
}

// formatPath formats a file, or every Go file of a directory tree. The
// `dir/...` form of the go command names the tree under dir.
func (c *command) formatPath(path string) error {
	if dir, ok := strings.CutSuffix(path, "..."); ok {
		path = filepath.Clean(dir)
	}
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return c.formatFile(path, info)
	}
	return filepath.WalkDir(path, func(name string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case d.IsDir():
			if name != path && skipDir(d.Name()) {
				return filepath.SkipDir
			}
		case isGoFile(d):
			info, err := d.Info()
			if err != nil {
				return err
			}
			c.report(c.formatFile(name, info))
		}
		return nil
	})
}

// skipDir reports whether a directory is left out of a walk, as the go
// command leaves it out of `./...`.
func skipDir(name string) bool {
	return name == "vendor" || name == "testdata" || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_")
}

func isGoFile(d fs.DirEntry) bool {
	name := d.Name()
	return !d.IsDir() && !strings.HasPrefix(name, ".") && strings.HasSuffix(name, ".go")
}

func (c *command) formatFile(name string, info fs.FileInfo) error {
	if c.ignoreTests && strings.HasSuffix(name, "_test.go") {
		return nil
	}
	src, err := os.ReadFile(name)
	if err != nil {
		return err
	}
	return c.format(name, src, info.Mode().Perm())
}

// format formats src, the content of the named file, and does with the
// result what the flags ask for.
func (c *command) format(name string, src []byte, perm fs.FileMode) error {
	res, err := format.Source(src, c.opts)
	if err != nil {
		return parseError{name, err}
	}
	if !bytes.Equal(src, res) {
		if c.list {
			fmt.Fprintln(c.stdout, name)
		}
		if c.write {
			if err := os.WriteFile(name, res, perm); err != nil {
				return err
			}
		}
		if c.diff {
			slash := filepath.ToSlash(name)
			if _, err := c.stdout.Write(diff.Diff(slash+".orig", src, slash, res)); err != nil {
				return err
			}
			c.status = max(c.status, 1)
		}
	}
	if !c.list && !c.write && !c.diff {
		_, err = c.stdout.Write(res)
	}
	return err
}

// report prints an error and sets the exit status.
func (c *command) report(err error) {
	if err == nil {
		return
	}
	fmt.Fprintln(c.stderr, err)
	c.status = 2
}

// parseError is a syntax error in a named file.
type parseError struct {
	name string
	err  error
}

// Error lists every syntax error on a line of its own, each with the
// file name in front of its position, as gofmt prints them.
func (e parseError) Error() string {
	var list scanner.ErrorList
	if !errors.As(e.err, &list) {
		return e.name + ": " + e.err.Error()
	}
	lines := make([]string, len(list))
	for i, err := range list {
		lines[i] = e.name + ":" + err.Error()
	}
	return strings.Join(lines, "\n")
}

// buildVersion is the module version the binary was built from.
func buildVersion() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "(devel)"
}

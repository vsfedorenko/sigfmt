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
//	-line-length n
//		The longest line a signature may sit on (default 120).
//		-max-line-len, its name up to sigfmt 1.6, still works.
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
//	-config file
//		Read the settings from file instead of the nearest .sigfmt.yml.
//	-editorconfig
//		Read max_line_length and tab_width from .editorconfig files
//		(default true).
//	-print-config
//		Print the settings that apply to the path, or to the current
//		directory, and exit.
//	-version
//		Print the version and exit.
//
// Settings come, for each file, from the flags, then from the nearest
// .sigfmt.yml (or .sigfmt.yaml) in the file's directory or above it, then
// from .editorconfig, then from the defaults. A .sigfmt.yml holds the
// settings under the names of the flags:
//
//	version: 1
//	line-length: 100
//	param-groups:
//	  - [context.Context, "*sql.Tx"]
//
// The exit status is 2 when a file cannot be read, parsed or written, or
// a setting cannot be used.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"

	"github.com/rogpeppe/go-internal/diff"

	"github.com/vsfedorenko/sigfmt/format"
	"github.com/vsfedorenko/sigfmt/internal/config"
	"github.com/vsfedorenko/sigfmt/internal/configfile"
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
	settings          *configfile.Resolver

	stdout, stderr io.Writer
	status         int
	warned         map[string]bool // deprecation notes already printed
}

// run executes sigfmt with the given arguments and returns its exit status.
func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	c := &command{stdout: stdout, stderr: stderr, warned: map[string]bool{}}

	var (
		flagSettings config.Settings
		configFile   string
		printConfig  bool
	)
	fs := flag.NewFlagSet("sigfmt", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprint(stderr, usage)
		fs.PrintDefaults()
	}
	fs.BoolVar(&c.list, "l", false, "list files whose formatting differs from sigfmt's")
	fs.BoolVar(&c.write, "w", false, "write result to (source) file instead of stdout")
	fs.BoolVar(&c.diff, "d", false, "display diffs instead of rewriting files")
	flags.Register(fs, &flagSettings)
	fs.StringVar(&configFile, "config", "", "read settings from this `file` instead of the nearest .sigfmt.yml")
	flags.RegisterEditorConfig(fs, &flagSettings)
	fs.BoolVar(&printConfig, "print-config", false, "print the settings that apply to the path (or the current directory) and exit")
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
	if err := flagSettings.Validate(); err != nil {
		fmt.Fprintln(stderr, "sigfmt:", err)
		return 2
	}
	c.warn("flags", flagSettings)
	c.settings = configfile.NewResolver(flagSettings, configFile)
	c.write = c.write || *oldFix
	if *oldDiff {
		c.diff, c.write = true, false
	}

	if printConfig {
		c.report(c.printConfig(fs.Args()))
		return c.status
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

// stdinName is the name standard input is resolved as: a Go file in the
// current directory.
const stdinName = "<standard input>.go"

// resolve returns the settings that apply to the named file.
func (c *command) resolve(name string) (config.Settings, error) {
	s, file, err := c.settings.Resolve(name)
	if err != nil {
		return config.Settings{}, err
	}
	if file != "" {
		c.warn(file, c.settings.File(file))
	}
	return s, nil
}

// warn prints the deprecation notes of settings from the given source,
// once per source.
func (c *command) warn(source string, s config.Settings) {
	if c.warned[source] {
		return
	}
	c.warned[source] = true
	for _, note := range s.Deprecated() {
		fmt.Fprintf(c.stderr, "sigfmt: %s: %s\n", source, note)
	}
}

// printConfig prints the settings that apply to a file of the given path,
// or of the current directory, as a .sigfmt.yml would hold them.
func (c *command) printConfig(paths []string) error {
	name := stdinName
	if len(paths) > 0 {
		name = paths[0]
		if info, err := os.Stat(name); err == nil && info.IsDir() {
			name = filepath.Join(name, "sigfmt.go")
		}
	}
	s, file, err := c.settings.Resolve(name)
	if err != nil {
		return err
	}
	if file == "" {
		file = "none"
	}
	_, err = fmt.Fprintf(c.stdout, "# config file: %s\n%s", file, configfile.YAML(s.Effective()))
	return err
}

// formatStdin formats standard input to standard output.
func (c *command) formatStdin(stdin io.Reader) error {
	src, err := io.ReadAll(stdin)
	if err != nil {
		return err
	}
	s, err := c.resolve(stdinName)
	if err != nil {
		return err
	}
	return c.format("<standard input>", src, s.Options())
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
		return c.formatFile(path)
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
			c.report(c.formatFile(name))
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

func (c *command) formatFile(name string) error {
	s, err := c.resolve(name)
	if err != nil {
		return err
	}
	if s.SkipsTests() && strings.HasSuffix(name, "_test.go") {
		return nil
	}
	src, err := os.ReadFile(name)
	if err != nil {
		return err
	}
	return c.format(name, src, s.Options())
}

// format formats src, the content of the named file, and does with the
// result what the flags ask for.
func (c *command) format(name string, src []byte, opts format.Options) error {
	res, err := format.Source(src, opts)
	if err != nil {
		// A syntax error carries its line and column; the name goes in front.
		return fmt.Errorf("%s:%w", name, err)
	}
	if !bytes.Equal(src, res) {
		if c.list {
			fmt.Fprintln(c.stdout, name)
		}
		if c.write {
			// The file exists, so it keeps its permissions.
			if err := os.WriteFile(name, res, 0o644); err != nil {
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

// buildVersion is the module version the binary was built from.
func buildVersion() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "(devel)"
}

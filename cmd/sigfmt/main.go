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
// directories, those whose names begin with "." or "_", and those that an
// ignore directive of go.mod names. By default sigfmt prints the
// reformatted sources to standard output.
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
//	-stdin-filename name
//		Format standard input as the file of this name, which need not
//		exist: the settings that apply to it, -ignore-tests and the
//		messages go by the name. For editors.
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
// A signature is left as it is when a //nolint:sigfmt comment covers it, by
// the rules of golangci-lint: the comment is at the end of the line the
// signature closes on, or right above the declaration.
//
// The exit status is 2 when a file cannot be read, parsed or written, or
// a setting cannot be used.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
	"sync"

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

	// writing is held to rewrite a file and, shared, to read one, so that
	// no file is read half written: a link or a path given twice can lead
	// to a file that is being rewritten.
	writing sync.RWMutex
}

// run executes sigfmt with the given arguments and returns its exit status.
func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	c := &command{stdout: stdout, stderr: stderr, warned: map[string]bool{}}

	var (
		flagSettings config.Settings
		configFile   string
		stdinName    string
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
	fs.StringVar(&stdinName, "stdin-filename", "", "format standard input as the file of this `name`, which need not exist")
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
		c.formatStdin(stdin, stdinName)
		return c.status
	}
	if stdinName != "" {
		fmt.Fprintln(stderr, "sigfmt: cannot use -stdin-filename with paths")
		return 2
	}
	c.formatPaths(fs.Args())
	return c.status
}

// unnamed stands for a Go file in the current directory: the file that
// standard input without a name is, as far as settings go.
const unnamed = "<standard input>.go"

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
	name := unnamed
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

// formatStdin formats standard input, as the file of the given name when
// there is one, to standard output.
func (c *command) formatStdin(stdin io.Reader, name string) {
	src, err := io.ReadAll(stdin)
	if err != nil {
		c.report(err)
		return
	}
	title := name
	if name == "" {
		title, name = "<standard input>", unnamed
	}
	res := &result{}
	s, err := res.resolve(c.settings, name)
	switch {
	case err != nil:
	case !skipped(s, name):
		err = c.format(res, title, src, s.Options())
	case c.prints():
		res.stdout.Write(src) // an editor replaces its text with what it gets
	}
	res.err = err
	c.emit(res)
}

// prints reports whether the formatted source goes to standard output.
func (c *command) prints() bool { return !c.list && !c.write && !c.diff }

// emit prints what came out of one file.
func (c *command) emit(res *result) {
	if res.config != "" {
		c.warn(res.config, c.settings.File(res.config))
	}
	if res.stdout.Len() > 0 {
		_, err := c.stdout.Write(res.stdout.Bytes())
		c.report(err)
	}
	if res.differs && c.diff {
		c.status = max(c.status, 1)
	}
	c.report(res.err)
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

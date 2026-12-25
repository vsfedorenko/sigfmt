package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/rogpeppe/go-internal/diff"

	"github.com/vsfedorenko/sigfmt/format"
	"github.com/vsfedorenko/sigfmt/internal/config"
	"github.com/vsfedorenko/sigfmt/internal/configfile"
)

// result is what came out of one file, kept until the files before it are
// printed.
type result struct {
	config  string // the config file its settings came from, or ""
	stdout  bytes.Buffer
	differs bool // its formatting differs from sigfmt's
	err     error
}

// resolve returns the settings that apply to the named file and notes
// where they came from.
func (res *result) resolve(settings *configfile.Resolver, name string) (s config.Settings, err error) {
	s, res.config, err = settings.Resolve(name)
	return s, err
}

// formatPaths formats the files, and the Go files of the directory trees,
// at the given paths. Files are formatted side by side, and their results
// printed in the order of the walk, as if one after the other.
func (c *command) formatPaths(paths []string) {
	// The queue holds a slot for each file, in order. It is long enough
	// for the other files to go on while a large one is formatted, and
	// bounds how many results wait for it.
	queue := make(chan chan *result, 512)
	working := make(chan struct{}, runtime.GOMAXPROCS(0))
	go func() {
		defer close(queue)
		visit := func(name string) {
			slot := make(chan *result, 1)
			queue <- slot
			working <- struct{}{}
			go func() {
				slot <- c.formatFile(name)
				<-working
			}()
		}
		mods := modules{}
		for _, path := range paths {
			if err := walk(path, mods, visit); err != nil {
				slot := make(chan *result, 1)
				slot <- &result{err: err}
				queue <- slot
			}
		}
	}()
	for slot := range queue {
		c.emit(<-slot)
	}
}

// walk calls visit with the file at path, or with every Go file of the
// directory tree there. The `dir/...` form of the go command names the
// tree under dir.
func walk(path string, mods modules, visit func(name string)) error {
	if dir, ok := strings.CutSuffix(path, "..."); ok {
		path = filepath.Clean(dir)
	}
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		visit(path)
		return nil
	}
	return filepath.WalkDir(path, func(name string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case d.IsDir():
			if name != path && (skipDir(d.Name()) || mods.ignores(name)) {
				return filepath.SkipDir
			}
		case isGoFile(d):
			visit(name)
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

// skipped reports whether the settings of the named file leave it out.
func skipped(s config.Settings, name string) bool {
	return s.SkipsTests() && strings.HasSuffix(name, "_test.go")
}

// formatFile formats the named file.
func (c *command) formatFile(name string) *result {
	res := &result{}
	s, err := res.resolve(c.settings, name)
	if err != nil {
		res.err = err
		return res
	}
	if skipped(s, name) {
		return res
	}
	c.writing.RLock()
	src, err := os.ReadFile(name)
	c.writing.RUnlock()
	if err != nil {
		res.err = err
		return res
	}
	res.err = c.format(res, name, src, s.Options())
	return res
}

// format formats src, the content of the named file, and does with the
// result what the flags ask for. What it prints goes to res. A signature
// that golangci-lint would not report because of a //nolint comment stays
// as it is, so that the two agree on a file.
func (c *command) format(res *result, name string, src []byte, opts format.Options) error {
	opts.Nolint = true
	out, err := format.Source(src, opts)
	if err != nil {
		// A syntax error carries its line and column; the name goes in front.
		return fmt.Errorf("%s:%w", name, err)
	}
	if c.prints() {
		res.stdout.Write(out)
		return nil
	}
	if bytes.Equal(src, out) {
		return nil
	}
	res.differs = true
	if c.list {
		fmt.Fprintln(&res.stdout, name)
	}
	if c.write {
		if err := c.rewrite(name, src, out); err != nil {
			return err
		}
	}
	if c.diff {
		slash := filepath.ToSlash(name)
		res.stdout.Write(diff.Diff(slash+".orig", src, slash, out))
	}
	return nil
}

// rewrite replaces the content of the named file, which is src, with out.
func (c *command) rewrite(name string, src, out []byte) error {
	c.writing.Lock()
	defer c.writing.Unlock()

	// The file is written in place: it keeps its permissions and its
	// owner, and stays the same file for the links to it.
	f, err := os.OpenFile(name, os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	return errors.Join(overwrite(f, src, out), f.Close())
}

// file is the part of an [os.File] that overwrite uses.
type file interface {
	io.WriterAt
	Truncate(size int64) error
}

// overwrite replaces the content of f, which is src, with out. When that
// fails, on a full disk for example, it puts src back.
func overwrite(f file, src, out []byte) error {
	err := setContent(f, out)
	if err == nil {
		return nil
	}
	if undo := setContent(f, src); undo != nil {
		return errors.Join(err, fmt.Errorf("restoring the file: %w", undo))
	}
	return err
}

func setContent(f file, data []byte) error {
	if _, err := f.WriteAt(data, 0); err != nil {
		return err
	}
	return f.Truncate(int64(len(data)))
}

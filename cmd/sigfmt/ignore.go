package main

import (
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/mod/modfile"
)

// modules finds the directories that the ignore directives of go.mod files
// leave out of `./...`.
type modules map[string]*module // by directory, nil for one outside any module

// module is what the walk needs of a go.mod file.
type module struct {
	root   string
	ignore []string // the paths of its ignore directives
}

// ignores reports whether the module around dir ignores it. As for the go
// command, `ignore ./x` names the directory x of the module root, and
// `ignore x` a directory x at any depth.
//
// Only the ignored directory itself matches, not those below it: a walk
// leaves them out with it, unless it was told to start there.
func (ms modules) ignores(dir string) bool {
	if abs, err := filepath.Abs(dir); err == nil {
		dir = abs
	}
	m := ms.find(filepath.Dir(dir))
	if m == nil || len(m.ignore) == 0 {
		return false
	}
	rel := "/" + strings.TrimPrefix(filepath.ToSlash(dir[len(m.root):]), "/") // m.root is above dir
	for _, path := range m.ignore {
		name, atRoot := strings.CutPrefix(path, "./")
		name = "/" + strings.Trim(name, "/")
		if rel == name || !atRoot && strings.HasSuffix(rel, name) {
			return true
		}
	}
	return false
}

// find returns the module that dir, an absolute path, belongs to, or nil.
func (ms modules) find(dir string) *module {
	if m, ok := ms[dir]; ok {
		return m
	}
	m := readModule(dir)
	if parent := filepath.Dir(dir); m == nil && parent != dir {
		m = ms.find(parent)
	}
	ms[dir] = m
	return m
}

// readModule returns the module whose go.mod is in dir, or nil when there
// is none. A go.mod that does not parse is for the go command to report:
// here it ignores nothing.
func readModule(dir string) *module {
	name := filepath.Join(dir, "go.mod")
	data, err := os.ReadFile(name)
	if err != nil {
		return nil
	}
	m := &module{root: dir}
	if f, err := modfile.ParseLax(name, data, nil); err == nil {
		for _, ignore := range f.Ignore {
			m.ignore = append(m.ignore, ignore.Path)
		}
	}
	return m
}

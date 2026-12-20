package configfile

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/editorconfig/editorconfig-core-go/v2"

	"github.com/vsfedorenko/sigfmt/internal/config"
)

// A Resolver works out the settings of each file from the places that set
// them (see the package documentation). It caches what it reads, and is
// safe for concurrent use.
type Resolver struct {
	flags  config.Settings
	config string // the -config file, or "" to look for one
	cwd    string // what relative file names are relative to

	editorConfig *editorconfig.Config

	mu    sync.Mutex
	files map[string]config.Settings // config files by path, "" for none
	found map[string]string          // the config file found for a directory
}

// NewResolver returns a Resolver that lays flags over everything else and
// reads the config file at path, or looks for the nearest one when path
// is "".
func NewResolver(flags config.Settings, path string) *Resolver {
	cwd, _ := os.Getwd() // without it the search stops at the top of a relative path
	return &Resolver{
		flags:        flags,
		config:       path,
		cwd:          cwd,
		editorConfig: &editorconfig.Config{Name: editorconfig.ConfigNameDefault, Parser: editorconfig.NewCachedParser()},
		files:        map[string]config.Settings{"": {}},
		found:        map[string]string{},
	}
}

// Resolve returns the settings of the named file, which need not exist,
// and the config file they came from ("" when none).
func (r *Resolver) Resolve(filename string) (s config.Settings, configFile string, err error) {
	if !filepath.IsAbs(filename) {
		filename = filepath.Join(r.cwd, filename)
	}
	configFile = r.configFor(filepath.Dir(filename))
	s, err = r.load(configFile)
	if err != nil {
		return config.Settings{}, "", err
	}
	s = s.Merge(r.flags)
	if s.ReadsEditorConfig() {
		ec, err := editorConfig(r.editorConfig, filename)
		if err != nil {
			return config.Settings{}, "", fmt.Errorf("%s: .editorconfig: %w", filename, err)
		}
		s = ec.Merge(s)
	}
	return s, configFile, nil
}

// configFor returns the config file that applies in dir.
func (r *Resolver) configFor(dir string) string {
	if r.config != "" {
		return r.config
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	path, ok := r.found[dir]
	if !ok {
		path = Find(dir)
		r.found[dir] = path
	}
	return path
}

// File returns the settings of a config file Resolve has read, or none.
func (r *Resolver) File(path string) config.Settings {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.files[path]
}

// load returns the settings of a config file, reading it once.
func (r *Resolver) load(path string) (config.Settings, error) {
	r.mu.Lock()
	s, ok := r.files[path]
	r.mu.Unlock()
	if ok {
		return s, nil
	}
	s, err := Load(path)
	if err != nil {
		return config.Settings{}, err
	}
	r.mu.Lock()
	r.files[path] = s
	r.mu.Unlock()
	return s, nil
}

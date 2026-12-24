// Package configfile reads sigfmt's settings from files: .sigfmt.yml and
// .editorconfig. It resolves the settings of each file for the sigfmt
// command, the most specific first:
//
//  1. flags given on the command line;
//  2. the nearest .sigfmt.yml (or .sigfmt.yaml) above the file, or the
//     file named by -config;
//  3. .editorconfig: max_line_length and tab_width (or indent_size), as
//     editors read them;
//  4. the defaults.
package configfile

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"go.yaml.in/yaml/v3"

	"github.com/vsfedorenko/sigfmt/internal/config"
)

// FileNames are the names of a config file, in the order they are looked
// for in each directory.
var FileNames = []string{".sigfmt.yml", ".sigfmt.yaml"}

// fileVersion is the only version of the config file format so far.
const fileVersion = 1

// file is the content of a config file: the settings, and the version of
// the format they are written in.
type file struct {
	Version         *int `yaml:"version,omitempty"`
	config.Settings `yaml:",inline"`
}

// YAML returns s as a .sigfmt.yml holds it.
func YAML(s config.Settings) []byte {
	out, _ := yaml.Marshal(s) // numbers, booleans and strings always marshal
	return out
}

// Load reads the config file at path. An unknown key, a value of the
// wrong type or an unusable value is an error, as it is in the plugin
// settings, and so is a second YAML document.
func Load(path string) (config.Settings, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return config.Settings{}, err
	}
	s, err := parse(data)
	if err != nil {
		return config.Settings{}, fmt.Errorf("%s: %w", path, err)
	}
	return s, nil
}

func parse(data []byte) (config.Settings, error) {
	var f file
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&f); err != nil && !errors.Is(err, io.EOF) {
		return config.Settings{}, err
	}
	// Decode reads one document. Settings in another would be dropped
	// without a word.
	if err := dec.Decode(new(yaml.Node)); !errors.Is(err, io.EOF) {
		if err == nil {
			err = errors.New("the file holds more than one YAML document: put the settings in one")
		}
		return config.Settings{}, err
	}
	if f.Version != nil && *f.Version != fileVersion {
		return config.Settings{}, fmt.Errorf("version %d is not supported: this sigfmt reads version %d", *f.Version, fileVersion)
	}
	if err := f.Validate(); err != nil {
		return config.Settings{}, err
	}
	return f.Settings, nil
}

// Find returns the path of the config file nearest to dir: in dir or in
// the closest directory above it, up to the root of an absolute dir. It
// returns "" when there is none. A file that cannot be read counts as
// there, and Load reports why.
func Find(dir string) string {
	for {
		for _, name := range FileNames {
			path := filepath.Join(dir, name)
			if _, err := os.Lstat(path); err == nil {
				return path
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

package configfile

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/vsfedorenko/sigfmt/format"
	"github.com/vsfedorenko/sigfmt/internal/config"
)

// tree writes files, given as path and content pairs, under a new
// directory and returns it.
func tree(t *testing.T, files ...string) string {
	t.Helper()
	dir := t.TempDir()
	for i := 0; i < len(files); i += 2 {
		path := filepath.Join(dir, filepath.FromSlash(files[i]))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(files[i+1]), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestEffectiveYAML(t *testing.T) {
	out := YAML(config.Settings{MaxLineLen: new(100), EditorConfig: new(false)}.Effective())
	const want = "line-length: 100\ntab-width: 8\npack-struct-fields: true\npack-interface-methods: true\n" +
		"param-groups: []\nignore-tests: false\neditorconfig: false\n"
	if string(out) != want {
		t.Errorf("got\n%s\nwant\n%s", out, want)
	}
	// What is printed reads back as the same settings.
	s, err := parse(out)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(s.Options(), config.Settings{MaxLineLen: new(100)}.Options()) {
		t.Errorf("read back as %+v", s.Options())
	}
}

func TestLoad(t *testing.T) {
	dir := tree(t,
		"ok.yml", "# yaml-language-server: $schema=x\nversion: 1\nline-length: 100\nparam-groups:\n  - [context.Context, \"*sql.Tx\"]\n",
		"empty.yml", "",
		"unknown.yml", "max-line-length: 100\n",
		"type.yml", "line-length: wide\n",
		"version.yml", "version: 2\n",
		"value.yml", "tab-width: 0\n",
		"start.yml", "---\nline-length: 100\n...\n",
		"two.yml", "line-length: 100\n---\ntab-width: 4\n",
		"after.yml", "line-length: 100\n---\n[\n",
	)
	s, err := Load(filepath.Join(dir, "ok.yml"))
	if err != nil {
		t.Fatal(err)
	}
	want := config.Settings{LineLength: new(100), ParamGroups: &[][]string{{"context.Context", "*sql.Tx"}}}
	if !reflect.DeepEqual(s, want) {
		t.Errorf("got %+v, want %+v", s, want)
	}
	if s, err := Load(filepath.Join(dir, "empty.yml")); err != nil || !reflect.DeepEqual(s, config.Settings{}) {
		t.Errorf("empty file: %+v, %v", s, err)
	}
	if s, err := Load(filepath.Join(dir, "start.yml")); err != nil || !reflect.DeepEqual(s, config.Settings{LineLength: new(100)}) {
		t.Errorf("one document between markers: %+v, %v", s, err)
	}
	for _, name := range []string{"unknown.yml", "type.yml", "version.yml", "value.yml", "two.yml", "after.yml", "missing.yml"} {
		if _, err := Load(filepath.Join(dir, name)); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func TestFind(t *testing.T) {
	dir := tree(t,
		".sigfmt.yml", "",
		"a/b/c.go", "",
		"x/.sigfmt.yaml", "",
		"x/y/z.go", "",
	)
	for _, tt := range []struct{ from, want string }{
		{"a/b", ".sigfmt.yml"},
		{".", ".sigfmt.yml"},
		{"x/y", "x/.sigfmt.yaml"},
	} {
		got := Find(filepath.Join(dir, tt.from))
		if want := filepath.Join(dir, filepath.FromSlash(tt.want)); got != want {
			t.Errorf("from %s: found %s, want %s", tt.from, got, want)
		}
	}
}

func TestEditorConfig(t *testing.T) {
	dir := tree(t,
		".editorconfig", "root = true\n\n[*]\nindent_size = 2\n\n[*.go]\nmax_line_length = 100\nindent_style = tab\n\n"+
			"[gen/*.go]\nmax_line_length = off\ntab_width = 4\n",
		"a.go", "",
		"gen/b.go", "",
	)
	r := NewResolver(config.Settings{}, "")
	for _, tt := range []struct {
		file       string
		line, tabs int
	}{
		{"a.go", 100, 2},     // tab_width defaults to indent_size
		{"gen/b.go", 120, 4}, // off is no limit to read: the default stays
		{"a.txt", 120, 2},
	} {
		s, _, err := r.Resolve(filepath.Join(dir, tt.file))
		if err != nil {
			t.Fatal(err)
		}
		if opts := s.Options(); opts.MaxLineLen != tt.line || opts.TabWidth != tt.tabs {
			t.Errorf("%s: line-length %d, tab-width %d; want %d, %d", tt.file, opts.MaxLineLen, opts.TabWidth, tt.line, tt.tabs)
		}
	}

	bad := tree(t, ".editorconfig", "root = true\n[*.go\nmax_line_length = 100\n")
	if _, _, err := r.Resolve(filepath.Join(bad, "a.go")); err == nil {
		t.Error("no error for a broken .editorconfig")
	}
}

// Flags win over the nearest config file, which wins over .editorconfig.
func TestResolve(t *testing.T) {
	dir := tree(t,
		".editorconfig", "root = true\n[*.go]\nmax_line_length = 100\ntab_width = 4\n",
		".sigfmt.yml", "line-length: 90\nignore-tests: true\n",
		"sub/.sigfmt.yml", "editorconfig: false\n",
		"other.yml", "tab-width: 2\n",
	)
	r := NewResolver(config.Settings{IgnoreTests: new(false)}, "")
	s, file, err := r.Resolve(filepath.Join(dir, "a.go"))
	if err != nil {
		t.Fatal(err)
	}
	if file != filepath.Join(dir, ".sigfmt.yml") {
		t.Errorf("config file %s", file)
	}
	if opts := s.Options(); opts.MaxLineLen != 90 || opts.TabWidth != 4 || s.SkipsTests() {
		t.Errorf("got %+v, ignore-tests %v", opts, s.SkipsTests())
	}
	if !reflect.DeepEqual(r.File(file), config.Settings{LineLength: new(90), IgnoreTests: new(true)}) {
		t.Errorf("File(%s) = %+v", file, r.File(file))
	}

	// The nearest file stands alone, and turns .editorconfig off here.
	s, _, err = r.Resolve(filepath.Join(dir, "sub", "b.go"))
	if err != nil {
		t.Fatal(err)
	}
	if opts := s.Options(); opts.MaxLineLen != format.DefaultMaxLineLen || opts.TabWidth != format.DefaultTabWidth {
		t.Errorf("sub: got %+v", opts)
	}

	// A file named by -config applies everywhere.
	r = NewResolver(config.Settings{}, filepath.Join(dir, "other.yml"))
	s, _, err = r.Resolve(filepath.Join(dir, "sub", "b.go"))
	if err != nil {
		t.Fatal(err)
	}
	if opts := s.Options(); opts.MaxLineLen != 100 || opts.TabWidth != 2 {
		t.Errorf("-config: got %+v", opts)
	}
	// Resolving again uses what was read.
	if _, _, err := r.Resolve(filepath.Join(dir, "sub", "c.go")); err != nil {
		t.Fatal(err)
	}

	if _, _, err := NewResolver(config.Settings{}, filepath.Join(dir, "missing.yml")).Resolve("a.go"); err == nil {
		t.Error("no error for a missing -config file")
	}

	// A relative name is found from the current directory.
	t.Chdir(filepath.Join(dir, "sub"))
	if _, file, err := NewResolver(config.Settings{}, "").Resolve("b.go"); err != nil || file != filepath.Join(dir, "sub", ".sigfmt.yml") {
		t.Errorf("relative name: config file %q, %v", file, err)
	}
}

// The JSON schema that editors validate .sigfmt.yml with names exactly the
// keys a config file may hold.
func TestSchema(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "schema", "sigfmt.schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	var schema struct {
		AdditionalProperties bool `json:"additionalProperties"`
		Properties           map[string]struct {
			Type    string `json:"type"`
			Default any    `json:"default"`
		} `json:"properties"`
	}
	if err := json.Unmarshal(data, &schema); err != nil {
		t.Fatal(err)
	}
	if schema.AdditionalProperties {
		t.Error("the schema allows unknown keys; sigfmt does not")
	}

	keys := map[string]string{} // key -> JSON type
	types := reflect.TypeFor[file]()
	settings := reflect.TypeFor[config.Settings]()
	fields := []reflect.StructField{types.Field(0)}
	for i := range settings.NumField() {
		fields = append(fields, settings.Field(i))
	}
	for _, f := range fields {
		key, _, _ := strings.Cut(f.Tag.Get("yaml"), ",")
		switch t := f.Type.Elem(); t.Kind() {
		case reflect.Int:
			keys[key] = "integer"
		case reflect.Bool:
			keys[key] = "boolean"
		default:
			keys[key] = "array"
		}
	}
	for key, typ := range keys {
		prop, ok := schema.Properties[key]
		switch {
		case !ok:
			t.Errorf("the schema has no %q", key)
		case prop.Type != typ:
			t.Errorf("%q is a %s in the schema, a %s in sigfmt", key, prop.Type, typ)
		}
	}
	for key := range schema.Properties {
		if _, ok := keys[key]; !ok {
			t.Errorf("the schema has %q, which sigfmt does not read", key)
		}
	}

	// The defaults it shows are sigfmt's.
	def, err := parse(YAML(config.Settings{}.Effective()))
	if err != nil {
		t.Fatal(err)
	}
	effective, _ := json.Marshal(def.Effective())
	var want map[string]any
	if err := json.Unmarshal(effective, &want); err != nil {
		t.Fatal(err)
	}
	for key, value := range want {
		if got := schema.Properties[key].Default; !reflect.DeepEqual(got, value) {
			t.Errorf("%q defaults to %v in the schema, %v in sigfmt", key, got, value)
		}
	}
}

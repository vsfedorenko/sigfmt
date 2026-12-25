package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"testing/iotest"
)

const (
	unformatted = "package p\n\nfunc F(\n\ta int,\n\tb string,\n) error {\n\treturn nil\n}\n"
	formatted   = "package p\n\nfunc F(a int, b string) error {\n\treturn nil\n}\n"
)

// sigfmt runs the command in dir and returns what it printed and its
// exit status.
func sigfmt(t *testing.T, dir, stdin string, args ...string) (stdout, stderr string, status int) {
	t.Helper()
	t.Chdir(dir)
	var out, errs bytes.Buffer
	status = run(args, strings.NewReader(stdin), &out, &errs)
	return out.String(), errs.String(), status
}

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

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestStdin(t *testing.T) {
	stdout, stderr, status := sigfmt(t, t.TempDir(), unformatted)
	if stdout != formatted || stderr != "" || status != 0 {
		t.Errorf("got stdout %q, stderr %q, status %d", stdout, stderr, status)
	}

	// -l names standard input the way gofmt does.
	stdout, _, status = sigfmt(t, t.TempDir(), unformatted, "-l")
	if stdout != "<standard input>\n" || status != 0 {
		t.Errorf("-l: got stdout %q, status %d", stdout, status)
	}

	_, stderr, status = sigfmt(t, t.TempDir(), unformatted, "-w")
	if status != 2 || !strings.Contains(stderr, "standard input") {
		t.Errorf("-w: got stderr %q, status %d, want an error", stderr, status)
	}
}

// Standard input with a name is formatted as that file would be, whether
// or not it exists.
func TestStdinFilename(t *testing.T) {
	dir := tree(t,
		".sigfmt.yml", "ignore-tests: true\n",
		"narrow/.sigfmt.yml", "line-length: 60\n",
		"narrow/bad/.sigfmt.yml", "line-width: 60\n",
	)
	name := filepath.Join("narrow", "new", "i.go")
	stdout, stderr, status := sigfmt(t, dir, method, "-stdin-filename", name)
	if !packed(stdout) || stderr != "" || status != 0 {
		t.Errorf("status %d, stderr %q, stdout:\n%s", status, stderr, stdout)
	}
	if stdout, _, _ := sigfmt(t, dir, method, "-l", "-stdin-filename", name); stdout != name+"\n" {
		t.Errorf("-l: got %q", stdout)
	}
	if _, stderr, status := sigfmt(t, dir, "package p\n\nfunc F( {\n", "-stdin-filename=a.go"); status != 2 || !strings.HasPrefix(stderr, "a.go:3:9: ") {
		t.Errorf("a syntax error: status %d, stderr %q", status, stderr)
	}
	if _, stderr, status := sigfmt(t, dir, method, "-stdin-filename=narrow/bad/a.go"); status != 2 || !strings.Contains(stderr, "line-width") {
		t.Errorf("a bad config file: status %d, stderr %q", status, stderr)
	}

	// An ignored file comes back as it is.
	if stdout, _, status := sigfmt(t, dir, unformatted, "-stdin-filename=a_test.go"); stdout != unformatted || status != 0 {
		t.Errorf("an ignored file: status %d, stdout %q", status, stdout)
	}
	if stdout, _, status := sigfmt(t, dir, unformatted, "-d", "-stdin-filename=a_test.go"); stdout != "" || status != 0 {
		t.Errorf("-d of an ignored file: status %d, stdout %q", status, stdout)
	}

	if _, stderr, status := sigfmt(t, dir, "", "-stdin-filename=a.go", "."); status != 2 || !strings.Contains(stderr, "-stdin-filename") {
		t.Errorf("with a path: status %d, stderr %q", status, stderr)
	}
}

func TestPrint(t *testing.T) {
	dir := tree(t, "a.go", unformatted)
	stdout, _, status := sigfmt(t, dir, "", "a.go")
	if stdout != formatted || status != 0 {
		t.Errorf("got stdout %q, status %d", stdout, status)
	}
	if read(t, filepath.Join(dir, "a.go")) != unformatted {
		t.Error("the file was rewritten without -w")
	}
}

func TestList(t *testing.T) {
	dir := tree(t, "a.go", unformatted, "b.go", formatted)
	stdout, _, status := sigfmt(t, dir, "", "-l", ".")
	if stdout != "a.go\n" || status != 0 {
		t.Errorf("got stdout %q, status %d, want only a.go listed and status 0", stdout, status)
	}
}

func TestWrite(t *testing.T) {
	dir := tree(t, "a.go", unformatted, "sub/b.go", unformatted)
	stdout, _, status := sigfmt(t, dir, "", "-l", "-w", ".")
	if stdout != "a.go\n"+filepath.Join("sub", "b.go")+"\n" || status != 0 {
		t.Errorf("got stdout %q, status %d", stdout, status)
	}
	for _, name := range []string{"a.go", "sub/b.go"} {
		if read(t, filepath.Join(dir, name)) != formatted {
			t.Errorf("%s was not rewritten", name)
		}
	}
	if stdout, _, _ := sigfmt(t, dir, "", "-l", "."); stdout != "" {
		t.Errorf("a second run still lists %q", stdout)
	}
}

func TestDiff(t *testing.T) {
	dir := tree(t, "a.go", unformatted, "b.go", formatted)
	stdout, _, status := sigfmt(t, dir, "", "-d", ".")
	if status != 1 {
		t.Errorf("status %d, want 1: a file differs", status)
	}
	for _, want := range []string{"--- a.go.orig\n", "+++ a.go\n", "-func F(\n", "+func F(a int, b string) error {\n"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("the diff lacks %q:\n%s", want, stdout)
		}
	}
	if strings.Contains(stdout, "b.go") {
		t.Errorf("the diff mentions a formatted file:\n%s", stdout)
	}
	if read(t, filepath.Join(dir, "a.go")) != unformatted {
		t.Error("-d rewrote the file")
	}

	if _, _, status := sigfmt(t, dir, "", "-d", "b.go"); status != 0 {
		t.Errorf("status %d for a formatted file, want 0", status)
	}
}

// A directory is walked the way the go command walks `./...`.
func TestWalk(t *testing.T) {
	dir := tree(t,
		"a.go", unformatted,
		"a_test.go", unformatted,
		"notgo.txt", unformatted,
		".hidden.go", unformatted,
		"vendor/v.go", unformatted,
		"testdata/t.go", unformatted,
		"_tools/u.go", unformatted,
		".git/g.go", unformatted,
		"sub/vendor/w.go", unformatted,
		"sub/b.go", unformatted,
	)
	sub := filepath.Join("sub", "b.go")

	stdout, _, _ := sigfmt(t, dir, "", "-l", ".")
	if want := "a.go\na_test.go\n" + sub + "\n"; stdout != want {
		t.Errorf("walk listed %q, want %q", stdout, want)
	}

	stdout, _, _ = sigfmt(t, dir, "", "-l", "-ignore-tests", "./...")
	if want := "a.go\n" + sub + "\n"; stdout != want {
		t.Errorf("-ignore-tests ./... listed %q, want %q", stdout, want)
	}

	// A directory or file named on the command line is never skipped.
	stdout, _, _ = sigfmt(t, dir, "", "-l", "vendor", filepath.Join("testdata", "t.go"))
	if want := filepath.Join("vendor", "v.go") + "\n" + filepath.Join("testdata", "t.go") + "\n"; stdout != want {
		t.Errorf("explicit paths listed %q, want %q", stdout, want)
	}
}

// A walk leaves out what the ignore directives of go.mod name, as the go
// command does.
func TestWalkGoModIgnore(t *testing.T) {
	dir := tree(t,
		"go.mod", "module m\n\ngo 1.26\n\nignore (\n\t./gen\n\tnode_modules\n\tweb/dist\n)\n",
		"a.go", unformatted,
		"gen/g.go", unformatted,
		"gen/sub/g.go", unformatted,
		"sub/gen/g.go", unformatted, // ./gen is the one at the root only
		"sub/node_modules/n.go", unformatted,
		"sub/web/dist/d.go", unformatted,
		"dist/d.go", unformatted,
		"my_node_modules/n.go", unformatted,
		"nested/go.mod", "module n\n",
		"nested/node_modules/n.go", unformatted, // another module, which ignores nothing
		"broken/go.mod", "modul b\nignore\n",
		"broken/b.go", unformatted,
	)
	list := func(files ...string) string { return filepath.FromSlash(strings.Join(files, "\n") + "\n") }
	tests := []struct {
		dir  string // where it runs
		args []string
		want string
	}{
		{".", []string{"."}, list("a.go", "broken/b.go", "dist/d.go", "my_node_modules/n.go",
			"nested/node_modules/n.go", "sub/gen/g.go")},
		{"sub", []string{"./..."}, list("gen/g.go")},
		{".", []string{"gen"}, list("gen/g.go", "gen/sub/g.go")},
		{".", []string{"gen/sub", filepath.Join("gen", "g.go")}, list("gen/sub/g.go", "gen/g.go")},
	}
	for _, tt := range tests {
		stdout, stderr, status := sigfmt(t, filepath.Join(dir, tt.dir), "", append([]string{"-l"}, tt.args...)...)
		if stdout != tt.want || stderr != "" || status != 0 {
			t.Errorf("in %s, %v: status %d, stderr %q, listed\n%swant\n%s", tt.dir, tt.args, status, stderr, stdout, tt.want)
		}
	}
}

func TestOptions(t *testing.T) {
	const src = "package p\n\ntype I interface {\n\tDo(ctx context.Context, tx *sql.Tx, query string, args []any) error\n}\n"
	tests := []struct {
		args []string
		want string // the method as formatted
	}{
		{nil, "\tDo(ctx context.Context, tx *sql.Tx, query string, args []any) error\n"},
		{[]string{"-line-length=60"}, "\tDo(ctx context.Context, tx *sql.Tx, query string,\n\t\targs []any) error\n"},
		{[]string{"-max-line-len=60"}, "\tDo(ctx context.Context, tx *sql.Tx, query string,\n\t\targs []any) error\n"},
		{[]string{"-line-length=60", "-tab-width=2"}, "\tDo(ctx context.Context, tx *sql.Tx, query string,\n\t\targs []any) error\n"},
		{[]string{"-line-length=60", "-pack-interface-methods=false"}, "\tDo(ctx context.Context, tx *sql.Tx, query string,\n\t\targs []any) error\n"},
		{[]string{"-line-length=60", "-param-groups=context.Context,*sql.Tx"}, "\tDo(ctx context.Context, tx *sql.Tx,\n\t\tquery string, args []any) error\n"},
	}
	for _, tt := range tests {
		stdout, stderr, status := sigfmt(t, t.TempDir(), src, tt.args...)
		if status != 0 || !strings.Contains(stdout, tt.want) {
			t.Errorf("%v: status %d, stderr %q, stdout:\n%s", tt.args, status, stderr, stdout)
		}
	}
}

func TestErrors(t *testing.T) {
	dir := tree(t, "bad.go", "package p\n\nfunc F( {\n", "a.go", unformatted)

	stdout, stderr, status := sigfmt(t, dir, "", "-l", ".")
	if status != 2 || !strings.Contains(stderr, "bad.go:3:9: ") {
		t.Errorf("status %d, stderr %q: want status 2 and the position of the syntax error", status, stderr)
	}
	if stdout != "a.go\n" {
		t.Errorf("stdout %q: the other files must still be handled", stdout)
	}

	if _, stderr, status := sigfmt(t, dir, "", "missing.go"); status != 2 || stderr == "" {
		t.Errorf("a missing file: status %d, stderr %q", status, stderr)
	}
	if _, stderr, status := sigfmt(t, dir, "", "-no-such-flag"); status != 2 || stderr == "" {
		t.Errorf("an unknown flag: status %d, stderr %q", status, stderr)
	}
	if _, stderr, status := sigfmt(t, dir, "", "-h"); status != 0 || !strings.Contains(stderr, "usage: sigfmt") {
		t.Errorf("-h: status %d, stderr %q", status, stderr)
	}

	// A file that cannot be read is reported, and the walk goes on.
	if err := os.Symlink("nowhere.go", filepath.Join(dir, "dangling.go")); err != nil {
		t.Skip(err)
	}
	stdout, stderr, status = sigfmt(t, dir, "", "-l", ".")
	if status != 2 || !strings.Contains(stderr, "dangling.go") || stdout != "a.go\n" {
		t.Errorf("a dangling link: status %d, stderr %q, stdout %q", status, stderr, stdout)
	}
}

// failing is a writer that cannot be written to.
type failing struct{}

func (failing) Write([]byte) (int, error) { return 0, errors.New("closed pipe") }

func TestIOErrors(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if status := run(nil, iotest.ErrReader(errors.New("no input")), &stdout, &stderr); status != 2 {
		t.Errorf("unreadable standard input: status %d, want 2", status)
	}
	stderr.Reset()
	if status := run([]string{"-d"}, strings.NewReader(unformatted), failing{}, &stderr); status != 2 {
		t.Errorf("-d to a closed output: status %d, want 2", status)
	}
	if !strings.Contains(stderr.String(), "closed pipe") {
		t.Errorf("stderr %q does not say why", stderr.String())
	}
}

// The flags of sigfmt 1.5 keep working: -fix writes, -diff shows a diff
// and never writes, and `./...` names the tree.
func TestOldFlags(t *testing.T) {
	dir := tree(t, "a.go", unformatted)

	stdout, _, status := sigfmt(t, dir, "", "-fix", "-diff", "./...")
	if status != 1 || !strings.Contains(stdout, "+func F(a int, b string) error {") {
		t.Errorf("-fix -diff: status %d, stdout %q", status, stdout)
	}
	if read(t, filepath.Join(dir, "a.go")) != unformatted {
		t.Error("-fix -diff rewrote the file: the old -diff was a preview")
	}

	if _, _, status := sigfmt(t, dir, "", "-fix", "./..."); status != 0 {
		t.Errorf("-fix: status %d", status)
	}
	if read(t, filepath.Join(dir, "a.go")) != formatted {
		t.Error("-fix did not rewrite the file")
	}
}

func TestVersion(t *testing.T) {
	stdout, _, status := sigfmt(t, t.TempDir(), "", "-version")
	if status != 0 || !strings.HasPrefix(stdout, "sigfmt ") {
		t.Errorf("got stdout %q, status %d", stdout, status)
	}
}

func TestWriteKeepsPermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no such permissions")
	}
	dir := tree(t, "a.go", unformatted)
	path := filepath.Join(dir, "a.go")
	if err := os.Chmod(path, 0o600); err != nil {
		t.Fatal(err)
	}
	sigfmt(t, dir, "", "-w", "a.go")
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Errorf("permissions %o after -w, want 600", got)
	}
}

// The interface method of these tests is 68 columns wide on its line.
const method = "package p\n\ntype I interface {\n\tDo(ctx context.Context, tx *sql.Tx, query string, args []any) error\n}\n"

func packed(out string) bool { return strings.Contains(out, "query string,\n\t\targs []any) error") }

// Settings come from flags, then the nearest .sigfmt.yml, then
// .editorconfig.
func TestSettingsSources(t *testing.T) {
	dir := tree(t,
		".editorconfig", "root = true\n[*.go]\nmax_line_length = 60\n",
		"a/i.go", method,
		"b/.sigfmt.yml", "line-length: 100\n",
		"b/i.go", method,
		"c/.sigfmt.yml", "editorconfig: false\n",
		"c/i.go", method,
	)
	stdout, stderr, status := sigfmt(t, dir, "", "-l", ".")
	if want := filepath.FromSlash("a/i.go") + "\n"; stdout != want || status != 0 {
		t.Errorf("listed %q (status %d, stderr %q), want only %q: .editorconfig applies to a, .sigfmt.yml to b and c",
			stdout, status, stderr, want)
	}
	stdout, _, _ = sigfmt(t, dir, "", "-l", "-line-length=60", ".")
	if strings.Count(stdout, "\n") != 3 {
		t.Errorf("-line-length=60 listed %q, want every file: flags win", stdout)
	}
	stdout, _, _ = sigfmt(t, dir, "", "-l", "-editorconfig=false", ".")
	if stdout != "" {
		t.Errorf("-editorconfig=false listed %q, want nothing", stdout)
	}

	// -config names the one file to read.
	cfg := filepath.Join(dir, "narrow.yml")
	if err := os.WriteFile(cfg, []byte("line-length: 60\neditorconfig: false\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout, _, _ = sigfmt(t, dir, "", "-l", "-config", cfg, ".")
	if strings.Count(stdout, "\n") != 3 {
		t.Errorf("-config listed %q, want every file", stdout)
	}

	// Standard input is a file of the current directory.
	stdout, _, _ = sigfmt(t, filepath.Join(dir, "a"), method)
	if !packed(stdout) {
		t.Errorf("standard input in a: got\n%s", stdout)
	}
}

func TestPrintConfig(t *testing.T) {
	dir := tree(t,
		".sigfmt.yml", "max-line-len: 100\nparam-groups: [[context.Context]]\n",
		"sub/x.go", "",
	)
	const want = "line-length: 100\ntab-width: 8\npack-struct-fields: true\npack-interface-methods: true\n" +
		"param-groups:\n    - - context.Context\nignore-tests: false\neditorconfig: true\n"
	for _, args := range [][]string{{"-print-config"}, {"-print-config", "sub"}, {"-print-config", "sub/x.go"}} {
		stdout, stderr, status := sigfmt(t, dir, "", args...)
		head := "# config file: " + filepath.Join(dir, ".sigfmt.yml") + "\n"
		if status != 0 || stdout != head+want {
			t.Errorf("%v: status %d, stderr %q, stdout:\n%s", args, status, stderr, stdout)
		}
	}
	stdout, _, _ := sigfmt(t, t.TempDir(), "", "-print-config", "-tab-width=4")
	if !strings.HasPrefix(stdout, "# config file: none\n") || !strings.Contains(stdout, "tab-width: 4\n") {
		t.Errorf("without a config file: %s", stdout)
	}
}

func TestDeprecatedNames(t *testing.T) {
	dir := tree(t, ".sigfmt.yml", "max-line-len: 60\n", "a.go", method, "b.go", method)
	stdout, stderr, status := sigfmt(t, dir, "", "-l", "-max-line-len=60", ".")
	if status != 0 || stdout != "a.go\nb.go\n" {
		t.Errorf("status %d, stdout %q", status, stdout)
	}
	// One note per source, however many files use it.
	for _, source := range []string{"flags", filepath.Join(dir, ".sigfmt.yml")} {
		if note := "sigfmt: " + source + ": max-line-len is deprecated: use line-length\n"; strings.Count(stderr, note) != 1 {
			t.Errorf("stderr %q, want once %q", stderr, note)
		}
	}
}

func TestSettingsErrors(t *testing.T) {
	dir := tree(t,
		"bad/.sigfmt.yml", "line-width: 100\n",
		"bad/a.go", method,
		"ec/.editorconfig", "root = true\n[*.go\n",
		"ec/a.go", method,
	)
	for _, tt := range []struct {
		args []string
		err  string
	}{
		{[]string{"-l", "bad"}, "line-width"},
		{[]string{"-l", "ec"}, ".editorconfig"},
		{[]string{"-print-config", "bad"}, "line-width"},
		{[]string{"-line-length=0", "."}, "line-length must be"},
		{[]string{"-config", "missing.yml", "."}, "missing.yml"},
	} {
		_, stderr, status := sigfmt(t, dir, "", tt.args...)
		if status != 2 || !strings.Contains(stderr, tt.err) {
			t.Errorf("%v: status %d, stderr %q; want 2 and %q", tt.args, status, stderr, tt.err)
		}
	}
	if _, stderr, status := sigfmt(t, filepath.Join(dir, "bad"), method); status != 2 || !strings.Contains(stderr, "line-width") {
		t.Errorf("standard input: status %d, stderr %q", status, stderr)
	}
}

// Files are formatted side by side, but what is printed for them comes in
// the order of the walk.
func TestOrder(t *testing.T) {
	var files []string
	var want strings.Builder
	for i := range 200 {
		name := fmt.Sprintf("f%03d.go", i)
		if i%50 == 25 {
			files = append(files, name, "package p\n\nfunc F( {\n")
			continue
		}
		// The first files are the largest, so they are done last.
		src := unformatted + strings.Repeat("// filler\n", 20*(200-i))
		files = append(files, name, src)
		want.WriteString(name + "\n")
	}
	dir := tree(t, files...)
	stdout, stderr, status := sigfmt(t, dir, "", "-l", ".")
	if stdout != want.String() {
		t.Errorf("listed out of order:\n%s", stdout)
	}
	if status != 2 || strings.Index(stderr, "f025.go") > strings.Index(stderr, "f175.go") {
		t.Errorf("status %d, stderr %q: want the errors in order", status, stderr)
	}
}

// The same file, given twice or through a link, is never read while it is
// being rewritten.
func TestWriteSameFile(t *testing.T) {
	src := unformatted + strings.Repeat("// filler\n", 1<<12)
	dir := tree(t, "a.go", src)
	args := []string{"-w"}
	for range 20 {
		args = append(args, "a.go")
	}
	if stdout, stderr, status := sigfmt(t, dir, "", args...); stdout != "" || stderr != "" || status != 0 {
		t.Errorf("got stdout %q, stderr %q, status %d", stdout, stderr, status)
	}
	if want := strings.Replace(src, unformatted, formatted, 1); read(t, filepath.Join(dir, "a.go")) != want {
		t.Error("a.go is not formatted")
	}
}

func TestWriteReadOnly(t *testing.T) {
	dir := tree(t, "a.go", unformatted)
	path := filepath.Join(dir, "a.go")
	if err := os.Chmod(path, 0o400); err != nil {
		t.Fatal(err)
	}
	if f, err := os.OpenFile(path, os.O_WRONLY, 0); err == nil {
		f.Close()
		t.Skip("permissions do not stop this user")
	}
	if _, stderr, status := sigfmt(t, dir, "", "-w", "a.go"); status != 2 || !strings.Contains(stderr, "a.go") {
		t.Errorf("status %d, stderr %q", status, stderr)
	}
}

func TestUnreadableDirectory(t *testing.T) {
	dir := tree(t, "a.go", unformatted, "b/c.go", unformatted)
	sub := filepath.Join(dir, "b")
	if err := os.Chmod(sub, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(sub, 0o755) })
	if _, err := os.ReadDir(sub); err == nil {
		t.Skip("permissions do not stop this user")
	}
	stdout, stderr, status := sigfmt(t, dir, "", "-l", ".")
	if status != 2 || stdout != "a.go\n" || !strings.Contains(stderr, "b") {
		t.Errorf("status %d, stdout %q, stderr %q", status, stdout, stderr)
	}
}

// disk is a file on a disk that is full once the file holds size bytes.
type disk struct {
	data []byte
	size int
	err  error // what Truncate returns
}

func (d *disk) WriteAt(p []byte, off int64) (int, error) {
	d.data = d.data[:max(len(d.data), min(int(off)+len(p), d.size))]
	n := copy(d.data[off:], p)
	if n < len(p) {
		return n, errors.New("disk full")
	}
	return n, nil
}

func (d *disk) Truncate(size int64) error {
	d.data = d.data[:size]
	return d.err
}

// A file that cannot be written keeps its content.
func TestOverwrite(t *testing.T) {
	newDisk := func(size int) *disk { return &disk{data: append(make([]byte, 0, 64), "source"...), size: size} }

	for _, out := range []string{"out", "source and more"} {
		d := newDisk(64)
		if err := overwrite(d, []byte("source"), []byte(out)); err != nil || string(d.data) != out {
			t.Errorf("got %q, %v, want %q", d.data, err, out)
		}
	}
	d := newDisk(8)
	if err := overwrite(d, []byte("source"), []byte("a longer text")); err == nil || string(d.data) != "source" {
		t.Errorf("on a full disk: got %q, %v, want the source and an error", d.data, err)
	}
	d = newDisk(64)
	d.err = errors.New("lost")
	if err := overwrite(d, []byte("source"), []byte("out")); err == nil || !strings.Contains(err.Error(), "restoring the file: lost") {
		t.Errorf("when the source cannot be put back: got %v", err)
	}
}

// A signature that a //nolint:sigfmt comment covers is left as it is.
func TestNolint(t *testing.T) {
	src := strings.Replace(unformatted, "func ", "//nolint:sigfmt\nfunc ", 1)
	dir := tree(t, "a.go", src, "b.go", unformatted)
	if stdout, _, _ := sigfmt(t, dir, "", "-l", "."); stdout != "b.go\n" {
		t.Errorf("listed %q, want b.go alone", stdout)
	}
	if stdout, _, _ := sigfmt(t, dir, src); stdout != src {
		t.Errorf("standard input was rewritten:\n%s", stdout)
	}
}

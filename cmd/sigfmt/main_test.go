package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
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

func TestOptions(t *testing.T) {
	const src = "package p\n\ntype I interface {\n\tDo(ctx context.Context, tx *sql.Tx, query string, args []any) error\n}\n"
	tests := []struct {
		args []string
		want string // the method as formatted
	}{
		{nil, "\tDo(ctx context.Context, tx *sql.Tx, query string, args []any) error\n"},
		{[]string{"-max-line-len=60"}, "\tDo(ctx context.Context, tx *sql.Tx, query string,\n\t\targs []any) error\n"},
		{[]string{"-max-line-len=60", "-tab-width=2"}, "\tDo(ctx context.Context, tx *sql.Tx, query string,\n\t\targs []any) error\n"},
		{[]string{"-max-line-len=60", "-pack-interface-methods=false"}, "\tDo(ctx context.Context, tx *sql.Tx, query string,\n\t\targs []any) error\n"},
		{[]string{"-max-line-len=60", "-param-groups=context.Context,*sql.Tx"}, "\tDo(ctx context.Context, tx *sql.Tx,\n\t\tquery string, args []any) error\n"},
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

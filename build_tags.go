package sigfmt

import (
	"go/ast"
	"go/build"
	"go/build/constraint"
	"slices"
	"strings"
)

// isBuildIgnored reports whether the file's build constraint excludes it on
// this host whatever custom tags the build used (e.g. `//go:build ignore`
// or `//go:build windows` on Linux).
//
// Package loads already drop excluded files, but explicit file arguments
// (`sigfmt ignored.go`) bypass the loader and reach the analyzer. go vet
// tolerates such files; so does sigfmt: they are scripts driven by
// `go run` or code for another platform, so reporting on them is noise.
//
// The analyzer cannot see the -tags the loader used (golangci-lint's
// build-tags, GOFLAGS), so a custom tag such as `integration` may be
// either true or false. A file is skipped only when no choice of custom
// tags satisfies its constraint: `//go:build integration` and
// `//go:build !integration` files stay linted.
func isBuildIgnored(f *ast.File) bool {
	for _, group := range f.Comments {
		if group.Pos() >= f.Package {
			break // build constraints live before the package clause
		}
		for _, c := range group.List {
			if !constraint.IsGoBuild(c.Text) && !constraint.IsPlusBuild(c.Text) {
				continue
			}
			expr, err := constraint.Parse(c.Text)
			if err != nil {
				continue
			}
			if excluded(&build.Default, expr) {
				return true
			}
		}
	}
	return false
}

// maxFreeTags bounds the custom tags tried in every combination. A
// constraint with more is assumed satisfiable (the file is linted).
const maxFreeTags = 8

// excluded reports whether expr is false in the build context for every
// assignment of its custom tags.
func excluded(ctx *build.Context, expr constraint.Expr) bool {
	var free []string
	walkTags(expr, func(tag string) {
		if !isKnownTag(tag) && !slices.Contains(free, tag) {
			free = append(free, tag)
		}
	})
	if len(free) > maxFreeTags {
		return false
	}
	for mask := 0; mask < 1<<len(free); mask++ {
		ok := expr.Eval(func(tag string) bool {
			if i := slices.Index(free, tag); i >= 0 {
				return mask&(1<<i) != 0
			}
			return hostTag(ctx, tag)
		})
		if ok {
			return false
		}
	}
	return true
}

func walkTags(expr constraint.Expr, visit func(string)) {
	switch e := expr.(type) {
	case *constraint.TagExpr:
		visit(e.Tag)
	case *constraint.NotExpr:
		walkTags(e.X, visit)
	case *constraint.AndExpr:
		walkTags(e.X, visit)
		walkTags(e.Y, visit)
	case *constraint.OrExpr:
		walkTags(e.X, visit)
		walkTags(e.Y, visit)
	}
}

// Known GOOS values (go/build's syslist), each marked with whether it
// satisfies the "unix" tag, and known GOARCH values.
var (
	knownOS = map[string]bool{
		"aix": true, "android": true, "darwin": true, "dragonfly": true, "freebsd": true,
		"hurd": true, "illumos": true, "ios": true, "js": false, "linux": true, "nacl": false,
		"netbsd": true, "openbsd": true, "plan9": false, "solaris": true, "wasip1": false,
		"windows": false, "zos": false,
	}
	// impliedOS maps a GOOS to the GOOS tag it also satisfies.
	impliedOS = map[string]string{"android": "linux", "ios": "darwin", "illumos": "solaris"}
	knownArch = []string{
		"386", "amd64", "amd64p32", "arm", "armbe", "arm64", "arm64be", "loong64",
		"mips", "mipsle", "mips64", "mips64le", "mips64p32", "mips64p32le", "ppc",
		"ppc64", "ppc64le", "riscv", "riscv64", "s390", "s390x", "sparc", "sparc64", "wasm",
	}
)

// isKnownTag reports whether the tag's value on this host is fixed by the
// toolchain rather than by -tags.
func isKnownTag(tag string) bool {
	switch {
	case tag == "unix", tag == "cgo", tag == "gc", tag == "gccgo", tag == "ignore":
		return true
	case strings.HasPrefix(tag, "go1."):
		return true
	}
	_, isOS := knownOS[tag]
	return isOS || slices.Contains(knownArch, tag)
}

// hostTag reports whether a known tag holds in the build context,
// following the go command: GOOS (android implies linux, ios implies
// darwin, illumos implies solaris), "unix" on Unix systems, GOARCH, the
// compiler, "cgo" when enabled and the release tags (go1.1 ... go1.N).
func hostTag(ctx *build.Context, tag string) bool {
	switch {
	case tag == ctx.GOOS, tag == ctx.GOARCH, tag == ctx.Compiler:
		return true
	case tag == "cgo":
		return ctx.CgoEnabled
	case tag == "unix":
		return knownOS[ctx.GOOS]
	case impliedOS[ctx.GOOS] == tag:
		return true
	}
	return slices.Contains(ctx.ReleaseTags, tag)
}

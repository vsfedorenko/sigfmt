package sigfmt

import (
	"go/build"
	"go/build/constraint"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExcluded(t *testing.T) {
	linux := &build.Context{GOOS: "linux", GOARCH: "amd64", Compiler: "gc", CgoEnabled: true, ReleaseTags: []string{"go1.1", "go1.26"}}
	android := &build.Context{GOOS: "android", GOARCH: "arm64", Compiler: "gc"}
	ios := &build.Context{GOOS: "ios", GOARCH: "arm64", Compiler: "gc"}
	illumos := &build.Context{GOOS: "illumos", GOARCH: "amd64", Compiler: "gc"}
	windows := &build.Context{GOOS: "windows", GOARCH: "amd64", Compiler: "gc"}

	tests := []struct {
		name string
		ctx  *build.Context
		line string
		want bool
	}{
		{"ignore", linux, "//go:build ignore", true},
		{"host os", linux, "//go:build linux", false},
		{"other os", linux, "//go:build windows", true},
		{"unix on linux", linux, "//go:build unix", false},
		{"unix on windows", windows, "//go:build unix", true},
		{"not unix on linux", linux, "//go:build !unix", true},
		{"arch", linux, "//go:build amd64", false},
		{"other arch", linux, "//go:build arm64", true},
		{"compiler", linux, "//go:build gc", false},
		{"gccgo", linux, "//go:build gccgo", true},
		{"cgo", linux, "//go:build cgo", false},
		{"cgo disabled", windows, "//go:build cgo", true},
		{"release tag", linux, "//go:build go1.26", false},
		{"future release", linux, "//go:build go1.99", true},
		{"android is linux", android, "//go:build linux", false},
		{"ios is darwin", ios, "//go:build darwin", false},
		{"illumos is solaris", illumos, "//go:build solaris", false},
		{"custom tag may be set", linux, "//go:build integration", false},
		{"negated custom tag may be unset", linux, "//go:build !integration", false},
		{"custom tag on another os", linux, "//go:build windows && integration", true},
		{"contradiction", linux, "//go:build integration && !integration", true},
		{"old syntax", linux, "// +build windows", true},
		{"either other os", linux, "//go:build windows || darwin", true},
		{"host os or custom tag", linux, "//go:build plan9 || integration", false},
		{"too many custom tags", linux, "//go:build windows && a && b && c && d && e && f && g && h && i", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			expr, err := constraint.Parse(tt.line)
			require.NoError(t, err)
			assert.Equal(t, tt.want, excluded(tt.ctx, expr))
		})
	}
}

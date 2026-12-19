package format_test

import (
	gofmt "go/format"
	"os"
	"path/filepath"
	"testing"

	"github.com/vsfedorenko/sigfmt/format"
)

// benchSources returns the golden inputs, which need formatting, and
// their golden outputs, which do not: the common case in a code base that
// already uses sigfmt.
func benchSources(b *testing.B, ext string) [][]byte {
	b.Helper()
	paths, _ := filepath.Glob("testdata/features/*" + ext)
	if len(paths) == 0 {
		b.Fatal("no testdata")
	}
	var sources [][]byte
	size := 0
	for _, path := range paths {
		src, err := os.ReadFile(path)
		if err != nil {
			b.Fatal(err)
		}
		sources = append(sources, src)
		size += len(src)
	}
	b.SetBytes(int64(size))
	return sources
}

func BenchmarkSource(b *testing.B) {
	for name, ext := range map[string]string{"unformatted": ".input", "formatted": ".golden"} {
		b.Run(name, func(b *testing.B) {
			sources := benchSources(b, ext)
			opts := format.DefaultOptions()
			b.ReportAllocs()
			for b.Loop() {
				for _, src := range sources {
					if _, err := format.Source(src, opts); err != nil {
						b.Fatal(err)
					}
				}
			}
		})
	}
}

// BenchmarkGofmt formats the same files with go/format, for scale.
func BenchmarkGofmt(b *testing.B) {
	sources := benchSources(b, ".golden")
	b.ReportAllocs()
	for b.Loop() {
		for _, src := range sources {
			if _, err := gofmt.Source(src); err != nil {
				b.Fatal(err)
			}
		}
	}
}

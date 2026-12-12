package sigfmt

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"sort"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
)

const (
	goldenFileExt               = ".golden"
	goldenFilePerms             = 0o644
	defaultLineLimit            = 120
	settingMaxLineLen           = "max-line-len"
	settingPackStructFields     = "pack-struct-fields"
	settingPackInterfaceMethods = "pack-interface-methods"
)

var update = flag.Bool("update", false, "update golden files")

// fileEdit represents a single text replacement in a file
type fileEdit struct {
	pos     int    // start position
	end     int    // end position
	newText []byte // new text to replace with
}

// TestLineWrap_Features tests the linter with various Go language constructs
// (functions, interfaces, structs) using the default line length (120).
func TestLineWrap_Features(t *testing.T) {
	runTestWithSettings(t, map[string]interface{}{
		settingMaxLineLen: float64(defaultLineLimit),
	}, "features")
}

// TestLineWrap_Limits tests the linter with various line length limits.
func TestLineWrap_Limits(t *testing.T) {
	tests := []struct {
		name  string
		limit int
		pkg   string
	}{
		{"Limit_80", 80, "limits/length80"},
		{"Limit_100", 100, "limits/length100"},
		{"Limit_120", 120, "limits/length120"},
		{"Limit_140", 140, "limits/length140"},
		{"Limit_160", 160, "limits/length160"},
		{"Limit_60_Boundary", 60, "limits/length60exact"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runTestWithSettings(t, map[string]interface{}{
				settingMaxLineLen: float64(tt.limit),
			}, tt.pkg)
		})
	}
}

// TestLineWrap_GofmtCompat tests the linter on signatures surrounded by
// gofmt -s simplified syntax (composite literals, range over int): the
// suggested fixes must leave such files as gofmt -s fixed points.
func TestLineWrap_GofmtCompat(t *testing.T) {
	runTestWithSettings(t, map[string]interface{}{}, "gofmt_compat")
}

// TestLineWrap_Settings tests the linter with different configuration settings.
func TestLineWrap_Settings(t *testing.T) {
	tests := []struct {
		name     string
		settings map[string]interface{}
		pkg      string
	}{
		{
			name:     "Defaults",
			settings: map[string]interface{}{settingMaxLineLen: float64(defaultLineLimit)},
			pkg:      "settings/defaults",
		},
		{
			name: "NoPack",
			settings: map[string]interface{}{
				settingPackStructFields:     false,
				settingPackInterfaceMethods: false,
			},
			pkg: "settings/no_pack",
		},
		{
			name: "PackStructsOnly",
			settings: map[string]interface{}{
				settingPackStructFields:     true,
				settingPackInterfaceMethods: false,
			},
			pkg: "settings/pack_structs",
		},
		{
			name: "PackInterfacesOnly",
			settings: map[string]interface{}{
				settingPackStructFields:     false,
				settingPackInterfaceMethods: true,
			},
			pkg: "settings/pack_interfaces",
		},
		{
			name: "IgnoreTests",
			settings: map[string]interface{}{
				settingMaxLineLen: float64(defaultLineLimit),
				"ignore-tests":    true,
			},
			pkg: "settings/ignore_tests",
		},
		{
			name: "ParamGroups",
			settings: map[string]interface{}{
				settingMaxLineLen: 50.0,
				"param-groups": []interface{}{
					[]interface{}{"context.Context", "*sql.Tx"},
					[]interface{}{"context.Context"},
				},
			},
			pkg: "settings/param_groups",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runTestWithSettings(t, tt.settings, tt.pkg)
		})
	}
}

// runTestWithSettings is a helper function to run tests with specific settings.
func runTestWithSettings(t *testing.T, settings map[string]interface{}, pkgs ...string) {
	t.Helper()

	plugin, err := New(settings)
	require.NoError(t, err, "Failed to create plugin")

	analyzers, err := plugin.BuildAnalyzers()
	require.NoError(t, err, "Failed to build analyzers")
	require.Len(t, analyzers, 1, "Expected exactly one analyzer")

	testData := analysistest.TestData()
	if *update {
		updateGoldenFiles(t, analyzers[0], testData, pkgs...)
		return
	}

	analysistest.RunWithSuggestedFixes(t, testData, analyzers[0], pkgs...)
}

// updateGoldenFiles updates the golden files with suggested fixes from the analyzer.
func updateGoldenFiles(t *testing.T, a *analysis.Analyzer, dir string, pkgs ...string) {
	t.Helper()

	results := analysistest.Run(t, dir, a, pkgs...)
	fileEdits := collectEditsFromResults(results)

	for path, edits := range fileEdits {
		applyEditsToFile(t, path, edits)
	}
}

// collectEditsFromResults groups all text edits by file path.
// It initializes entries for all analyzed files to ensure golden files are created even with no edits.
func collectEditsFromResults(results []*analysistest.Result) map[string][]fileEdit {
	fileEdits := make(map[string][]fileEdit)

	// Initialize all files with empty edits
	for _, res := range results {
		for _, file := range res.Pass.Files {
			tokenFile := res.Pass.Fset.File(file.Pos())
			if tokenFile != nil {
				fileEdits[tokenFile.Name()] = []fileEdit{}
			}
		}
	}

	// The same file may be analyzed more than once (a package and its
	// external test variant both surface the non-test sources), which
	// yields identical diagnostics and fixes. Deduplicate by
	// (path, pos, end, newText): applying the same edit twice corrupts
	// the golden — the second application runs on rewritten bytes with
	// stale offsets (observed: ") error { // want" became ") error/ want").
	seen := make(map[string]struct{})
	for _, res := range results {
		for _, diag := range res.Diagnostics {
			for _, fix := range diag.SuggestedFixes {
				for _, edit := range fix.TextEdits {
					file := res.Pass.Fset.File(edit.Pos)
					path := file.Name()

					fe := fileEdit{
						pos:     file.Offset(edit.Pos),
						end:     file.Offset(edit.End),
						newText: edit.NewText,
					}
					key := fmt.Sprintf("%s:%d:%d:%s", path, fe.pos, fe.end, fe.newText)
					if _, dup := seen[key]; dup {
						continue
					}
					seen[key] = struct{}{}
					fileEdits[path] = append(fileEdits[path], fe)
				}
			}
		}
	}

	return fileEdits
}

// applyEditsToFile applies a list of edits to a file and writes the golden file.
func applyEditsToFile(t *testing.T, path string, edits []fileEdit) {
	t.Helper()

	goldenPath := path + goldenFileExt

	src, err := os.ReadFile(path)
	if err != nil {
		t.Logf("Error reading %s: %v", path, err)
		return
	}

	// Sort edits in reverse order (from end of file) to avoid offset disruption
	sort.Slice(edits, func(i, j int) bool {
		return edits[i].pos > edits[j].pos
	})

	// Apply edits sequentially
	result := src
	for _, edit := range edits {
		result = applyEdit(result, edit)
	}

	if err := os.WriteFile(goldenPath, result, goldenFilePerms); err != nil {
		t.Logf("Error writing %s: %v", goldenPath, err)
		return
	}

	t.Logf("Updated: %s", goldenPath)
}

// applyEdit applies a single edit to the source bytes.
func applyEdit(src []byte, edit fileEdit) []byte {
	var buf bytes.Buffer
	buf.Write(src[:edit.pos])
	buf.Write(edit.newText)
	buf.Write(src[edit.end:])
	return buf.Bytes()
}

// GetLoadMode advertises the syntax-only load mode — pluginmodule requires
// it and a change here alters the analysis cost contract.
func TestGetLoadMode(t *testing.T) {
	p, err := New(nil)
	require.NoError(t, err, "New(nil) must build with defaults")
	assert.Equal(t, "syntax", p.GetLoadMode(), "must stay syntax-only: the linter promises no type loading")
}

// A signature the extractor could not build (nil) is skipped without
// touching the pass or the formatter.
func TestCheckAndReport_NilSignature(t *testing.T) {
	p := &PluginLineWrap{}
	assert.NotPanics(t, func() { p.checkAndReport(nil, nil, nil, nil) })
}

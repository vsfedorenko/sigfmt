// Package sigfmt reports function signatures that are not formatted the
// way sigfmt formats them, each with a fix.
//
// A signature spread over several lines is collapsed to one line when the
// line fits the limit. One that cannot fit is packed, several parameters
// per line. Package [github.com/vsfedorenko/sigfmt/format] holds the
// formatter itself and describes the rules; the sigfmt command applies it
// to files the way gofmt does. This package wraps it for analysis drivers.
//
// # golangci-lint
//
// sigfmt registers itself as a golangci-lint module plugin. Build a
// custom binary with `golangci-lint custom`, listing the module in
// .custom-gcl.yml:
//
//	plugins:
//	  - module: github.com/vsfedorenko/sigfmt
//
// then enable and configure it in .golangci.yml:
//
//	version: "2"
//	linters:
//	  enable:
//	    - sigfmt
//	  settings:
//	    custom:
//	      sigfmt:
//	        type: "module"
//	        settings:
//	          line-length: 120
//
// The settings, all optional, with their defaults:
//
//	line-length: 120              longest line a signature may sit on
//	tab-width: 8                  columns a tab counts for
//	pack-struct-fields: true      pack func-typed struct fields
//	pack-interface-methods: true  pack interface methods
//	param-groups: []              parameter types kept on one line, such as
//	                              [["context.Context", "*sql.Tx"]]
//	ignore-tests: false           skip _test.go files
//
// The keys are those of the sigfmt command's .sigfmt.yml and flags.
// max-line-len, the name of line-length up to sigfmt 1.6, still works.
// The plugin reads only these settings, no .sigfmt.yml or .editorconfig:
// golangci-lint's configuration and cache stay the single source of
// truth.
//
// # Other drivers
//
// [NewAnalyzer] returns the same analyzer with the settings as flags, for
// singlechecker, multichecker or `go vet -vettool`:
//
//	func main() { singlechecker.Main(sigfmt.NewAnalyzer()) }
package sigfmt

package sigfmt

import (
	"go/ast"
	"go/token"
	"strings"

	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"

	"github.com/vsfedorenko/sigfmt/internal/astinfo"
	"github.com/vsfedorenko/sigfmt/internal/config"
	"github.com/vsfedorenko/sigfmt/internal/domain"
	"github.com/vsfedorenko/sigfmt/internal/format"
	"github.com/vsfedorenko/sigfmt/internal/pkg/source"
	"github.com/vsfedorenko/sigfmt/internal/render"
)

const (
	analyzerName = "sigfmt"
	analyzerDoc  = "Checks if multi-line function signatures can be collapsed to one line or reformatted more compactly"
)

func init() {
	register.Plugin(analyzerName, New)
}

// PluginLineWrap implements the register.LinterPlugin interface.
type PluginLineWrap struct {
	settings config.Settings
}

// New returns a new instance of the sigfmt linter plugin.
func New(settings any) (register.LinterPlugin, error) {
	return &PluginLineWrap{
		settings: config.New(settings),
	}, nil
}

// BuildAnalyzers returns the analysis.Analyzer definition.
func (p *PluginLineWrap) BuildAnalyzers() ([]*analysis.Analyzer, error) {
	return []*analysis.Analyzer{{
		Name: analyzerName,
		Doc:  analyzerDoc,
		Run:  p.run,
	}}, nil
}

// GetLoadMode returns the LoadMode required for the analyzer.
func (p *PluginLineWrap) GetLoadMode() string {
	return register.LoadModeSyntax
}

// run executes the analysis pass.
func (p *PluginLineWrap) run(pass *analysis.Pass) (any, error) {
	renderer := render.New(p.settings.TabWidth)
	extractor := astinfo.New(renderer)
	funcs := format.NewFunc(p.settings, renderer)
	methods := format.NewInterfaceMethod(p.settings, renderer)
	fields := format.NewStructField(p.settings, renderer)
	loader := source.NewLoader(pass.Fset, pass.ReadFile)

	for _, f := range pass.Files {
		// Generated files (*.pb.go, mocks, zz_*) are not hand-maintained:
		// formatting diagnostics on them are noise.
		if ast.IsGenerated(f) {
			continue
		}
		if p.settings.IgnoreTests && strings.HasSuffix(pass.Fset.Position(f.Pos()).Filename, testFileSuffix) {
			continue
		}
		if isBuildIgnored(f) {
			continue
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.FuncDecl:
				p.checkAndReport(pass, extractor.FuncDecl(pass.Fset, x), funcs, loader)
			case *ast.FuncLit:
				p.checkAndReport(pass, extractor.FuncLit(pass.Fset, x), funcs, loader)
			case *ast.TypeSpec:
				// Only named types: anonymous structs and interfaces
				// elsewhere are not checked.
				switch t := x.Type.(type) {
				case *ast.InterfaceType:
					p.handleFields(pass, t.Methods, extractor.Method, methods, loader)
				case *ast.StructType:
					p.handleFields(pass, t.Fields, extractor.StructField, fields, loader)
				}
			}
			return true
		})
	}
	return nil, nil
}

const testFileSuffix = "_test.go"

func (p *PluginLineWrap) handleFields(pass *analysis.Pass, fields *ast.FieldList, extract extractFunc, formatter format.Formatter, loader *source.Loader) {
	if fields == nil {
		return
	}
	for _, field := range fields.List {
		if len(field.Names) == 0 {
			continue
		}
		ft, ok := field.Type.(*ast.FuncType)
		if !ok || ft.Params == nil {
			continue
		}
		if sig := extract(pass.Fset, field.Names, ft); sig != nil {
			// A struct tag sits after the signature on its last line. The
			// rewrite never touches it, but its width must count against
			// the line budget (the space separator included). The
			// formatter replaces this with the line's real text when it
			// can read the file.
			if field.Tag != nil {
				sig.SuffixText = " " + field.Tag.Value
				sig.Tagged = true
			}
			p.checkAndReport(pass, sig, formatter, loader)
		}
	}
}

// extractFunc extracts a *domain.Signature from an AST field. Interface
// methods are always single-name; struct fields may declare several names
// at once, which the extractor renders and rewrites together.
type extractFunc = func(fset *token.FileSet, names []*ast.Ident, ft *ast.FuncType) *domain.Signature

func (p *PluginLineWrap) checkAndReport(pass *analysis.Pass, sig *domain.Signature, formatter format.Formatter, loader *source.Loader) {
	if sig == nil {
		return
	}
	newText := formatter.Check(loader, sig)
	if newText != "" {
		p.report(pass, sig, newText)
	}
}

func (p *PluginLineWrap) report(pass *analysis.Pass, sig *domain.Signature, newText string) {
	pass.Report(analysis.Diagnostic{
		Pos:     sig.DiagPos,
		End:     sig.DiagPos,
		Message: format.DiagnosticMessage,
		SuggestedFixes: []analysis.SuggestedFix{{
			Message: format.FixMessage,
			TextEdits: []analysis.TextEdit{{
				Pos:     sig.Start,
				End:     sig.End,
				NewText: []byte(newText),
			}},
		}},
	})
}

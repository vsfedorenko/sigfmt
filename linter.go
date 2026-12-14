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
		// Struct and interface types are checked wherever they appear:
		// named, in a var declaration, a composite literal, a field of
		// another struct. Named types keep their old rule; an inline one
		// is checked only when it spans several lines (see inlineTypeChecked).
		named := map[ast.Expr]bool{}
		ast.Inspect(f, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.FuncDecl:
				p.checkFunc(pass, f, extractor.FuncDecl(pass.Fset, x), x.Body, funcs, loader)
			case *ast.FuncLit:
				p.checkFunc(pass, f, extractor.FuncLit(pass.Fset, x), x.Body, funcs, loader)
			case *ast.FuncType:
				// A signature is rewritten as a whole, so a struct or
				// interface inside it (a parameter, a result, a type
				// constraint) is not checked on its own: the two edits
				// would overlap. Bodies are siblings of the FuncType and
				// are still visited.
				return false
			case *ast.TypeSpec:
				named[x.Type] = true
				if ft, ok := x.Type.(*ast.FuncType); ok {
					p.checkAndReport(pass, extractor.FuncType(pass.Fset, ft), funcs, loader)
				}
			case *ast.InterfaceType:
				if named[x] || inlineTypeChecked(pass.Fset, x.Interface, x.Methods) {
					p.handleFields(pass, x.Methods, extractor.Method, methods, loader)
				}
			case *ast.StructType:
				if named[x] || inlineTypeChecked(pass.Fset, x.Struct, x.Fields) {
					p.handleFields(pass, x.Fields, extractor.StructField, fields, loader)
				}
			}
			return true
		})
	}
	return nil, nil
}

const testFileSuffix = "_test.go"

// inlineTypeChecked reports whether an unnamed struct or interface type is
// checked: only when its fields sit on their own lines. A one-line
// `struct{ F func(a int) }` is what gofmt keeps for a single short field;
// wrapping a field inside it would make gofmt spread the type over several
// lines, a larger change than the fix shows.
func inlineTypeChecked(fset *token.FileSet, keyword token.Pos, fields *ast.FieldList) bool {
	if fields == nil || !fields.Closing.IsValid() {
		return false
	}
	return fset.Position(keyword).Line != fset.Position(fields.Closing).Line
}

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

// checkFunc checks a function declaration or literal. When the fix spreads
// the signature over several lines, a one-line body after it is spread
// too, as gofmt would: gofmt keeps a body on one line only after a
// one-line signature.
func (p *PluginLineWrap) checkFunc(pass *analysis.Pass, file *ast.File, sig *domain.Signature, body *ast.BlockStmt, formatter format.Formatter, loader *source.Loader) {
	if sig == nil {
		return
	}
	newText := formatter.Check(loader, sig)
	if newText == "" {
		return
	}
	edits := []analysis.TextEdit{{Pos: sig.Start, End: sig.End, NewText: []byte(newText)}}
	if strings.Contains(newText, "\n") {
		if edit, ok := bodyEdit(pass.Fset, file, loader.Load(sig.Start), sig, body); ok {
			edits = append(edits, edit)
		}
	}
	p.reportEdits(pass, sig, edits)
}

func (p *PluginLineWrap) report(pass *analysis.Pass, sig *domain.Signature, newText string) {
	p.reportEdits(pass, sig, []analysis.TextEdit{{Pos: sig.Start, End: sig.End, NewText: []byte(newText)}})
}

func (p *PluginLineWrap) reportEdits(pass *analysis.Pass, sig *domain.Signature, edits []analysis.TextEdit) {
	pass.Report(analysis.Diagnostic{
		Pos:     sig.DiagPos,
		End:     sig.DiagPos,
		Message: format.DiagnosticMessage,
		SuggestedFixes: []analysis.SuggestedFix{{
			Message:   format.FixMessage,
			TextEdits: edits,
		}},
	})
}

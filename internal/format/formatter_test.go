package format

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/vsfedorenko/sigfmt/internal/astinfo"
	"github.com/vsfedorenko/sigfmt/internal/config"
	"github.com/vsfedorenko/sigfmt/internal/domain"
	"github.com/vsfedorenko/sigfmt/internal/pkg/source"
	"github.com/vsfedorenko/sigfmt/internal/render"
)

// kind picks which signature in the fixture to check, and with which
// formatter — mirroring the linter's dispatch.
type kind int

const (
	funcDecl kind = iota
	funcLit
	interfaceMethod
	structField
)

// firstSig parses src and extracts the first signature of the given kind,
// the way the linter does (struct tags become SuffixText).
func firstSig(t *testing.T, fset *token.FileSet, src string, k kind) *domain.Signature {
	t.Helper()
	f, err := parser.ParseFile(fset, "src.go", src, 0)
	require.NoError(t, err)
	ex := astinfo.New(render.New(config.New(nil).TabWidth))

	var sig *domain.Signature
	ast.Inspect(f, func(n ast.Node) bool {
		if sig != nil {
			return false
		}
		switch x := n.(type) {
		case *ast.FuncDecl:
			if k == funcDecl {
				sig = ex.FuncDecl(fset, x)
			}
		case *ast.FuncLit:
			if k == funcLit {
				sig = ex.FuncLit(fset, x)
			}
		case *ast.InterfaceType:
			if k == interfaceMethod {
				m := x.Methods.List[0]
				sig = ex.Method(fset, m.Names, m.Type.(*ast.FuncType))
			}
		case *ast.StructType:
			if k == structField {
				fl := x.Fields.List[0]
				sig = ex.StructField(fset, fl.Names, fl.Type.(*ast.FuncType))
				if fl.Tag != nil {
					sig.SuffixText = " " + fl.Tag.Value
					sig.Tagged = true
				}
			}
		}
		return true
	})
	require.NotNil(t, sig, "fixture has no signature of kind %d", k)
	return sig
}

func formatterFor(k kind, cfg config.Settings) Formatter {
	r := render.New(cfg.TabWidth)
	switch k {
	case interfaceMethod:
		return NewInterfaceMethod(cfg, r)
	case structField:
		return NewStructField(cfg, r)
	default:
		return NewFunc(cfg, r)
	}
}

// check runs the formatter for kind k over src and returns the fix text.
func check(t *testing.T, k kind, cfg config.Settings, src string) string {
	t.Helper()
	fset := token.NewFileSet()
	sig := firstSig(t, fset, src, k)
	loader := source.NewLoader(fset, func(string) ([]byte, error) { return []byte(src), nil })
	return formatterFor(k, cfg).Check(loader, sig)
}

func settings(maxLen int, mutate ...func(*config.Settings)) config.Settings {
	cfg := config.New(nil)
	cfg.MaxLineLen = maxLen
	for _, m := range mutate {
		m(&cfg)
	}
	return cfg
}

func noPacking(c *config.Settings) {
	c.PackInterfaceMethods = false
	c.PackStructFields = false
}

func TestFormatters(t *testing.T) {
	groups := func(g ...[]string) func(*config.Settings) {
		return func(c *config.Settings) { c.ParamGroups = g }
	}

	tests := []struct {
		name string
		kind kind
		cfg  config.Settings
		src  string
		want string // "" means no diagnostic
	}{
		// Functions: collapse, or repack only a mixed layout.
		{
			name: "func/collapses when it fits",
			kind: funcDecl, cfg: settings(120),
			src:  "package p\n\nfunc F(\n\ta int,\n\tb string,\n) error {\n\treturn nil\n}\n",
			want: "func F(a int, b string) error",
		},
		{
			name: "func/one-liner that fits is left alone",
			kind: funcDecl, cfg: settings(120),
			src: "package p\n\nfunc F(a int, b string) error { return nil }\n",
		},
		{
			name: "func/mixed layout is repacked",
			kind: funcDecl, cfg: settings(60),
			src:  "package p\n\nfunc F(alpha int, beta string,\n\tgamma float64, delta []byte, epsilon map[string]int) error {\n\treturn nil\n}\n",
			want: "func F(alpha int, beta string, gamma float64, delta []byte,\n\tepsilon map[string]int) error",
		},
		{
			name: "func/one param per line is left alone",
			kind: funcDecl, cfg: settings(60),
			src: "package p\n\nfunc F(\n\talpha int,\n\tbeta string,\n\tgamma float64,\n\tdelta []byte,\n\tepsilon map[string]int,\n) error {\n\treturn nil\n}\n",
		},
		{
			name: "func/method keeps its receiver",
			kind: funcDecl, cfg: settings(50),
			src:  "package p\n\nfunc (s *Server) Handle(alpha int, beta string, gamma float64,\n\tdelta []byte) (int, error) {\n\treturn 0, nil\n}\n",
			want: "func (s *Server) Handle(alpha int, beta string,\n\tgamma float64,\n\tdelta []byte) (int, error)",
		},
		{
			name: "func/keeps type params",
			kind: funcDecl, cfg: settings(50),
			src:  "package p\n\nfunc Map[T, U any](items []T, fn func(T) U, limit int,\n\toffset int) []U {\n\treturn nil\n}\n",
			want: "func Map[T, U any](items []T, fn func(T) U,\n\tlimit int, offset int) []U",
		},
		{
			name: "func/type params over the limit are wrapped",
			kind: funcDecl, cfg: settings(47),
			src:  "package p\n\nfunc Map[Key comparable, Value any, Result any](m map[Key]Value) Result {\n\tpanic(0)\n}\n",
			want: "func Map[\n\tKey comparable, Value any, Result any,\n](m map[Key]Value) Result",
		},
		{
			name: "func/wrapped type params pack several to a line",
			kind: funcDecl, cfg: settings(30),
			src:  "package p\n\nfunc Map[Key comparable, Value any, Result any](m map[Key]Value) Result {\n\tpanic(0)\n}\n",
			want: "func Map[\n\tKey comparable,\n\tValue any, Result any,\n](m map[Key]Value) Result",
		},
		{
			name: "func/type params with no params count () and the results",
			kind: funcDecl, cfg: settings(40),
			src:  "package p\n\nfunc New[Key comparable, Value any]() (Key, Value) {\n\tpanic(0)\n}\n",
			want: "func New[\n\tKey comparable, Value any,\n]() (Key, Value)",
		},
		{
			name: "func/type params are wrapped even with one param per line",
			kind: funcDecl, cfg: settings(47),
			src:  "package p\n\nfunc Map[Key comparable, Value any, Result any](\n\tm map[Key]Value,\n\tn int,\n) Result {\n\tpanic(0)\n}\n",
			want: "func Map[\n\tKey comparable, Value any, Result any,\n](m map[Key]Value, n int) Result",
		},
		{
			name: "func/type params already wrapped are left alone",
			kind: funcDecl, cfg: settings(47),
			src: "package p\n\nfunc Map[\n\tKey comparable, Value any, Result any,\n](\n\tm map[Key]Value,\n\tn int,\n) Result {\n\tpanic(0)\n}\n",
		},
		{
			name: "func/results over the limit are wrapped",
			kind: funcDecl, cfg: settings(50),
			src:  "package p\n\nfunc Load(path string) (config map[string]string, warnings []string, err error) {\n\tpanic(0)\n}\n",
			want: "func Load(path string) (\n\tconfig map[string]string,\n\twarnings []string, err error,\n)",
		},
		{
			name: "func/results are wrapped even with one param per line",
			kind: funcDecl, cfg: settings(50),
			src:  "package p\n\nfunc Load(\n\tpath string,\n\tmode int,\n) (config map[string]string, warnings []string, err error) {\n\tpanic(0)\n}\n",
			want: "func Load(path string, mode int) (\n\tconfig map[string]string,\n\twarnings []string, err error,\n)",
		},
		{
			name: "func/results already wrapped are left alone",
			kind: funcDecl, cfg: settings(50),
			src: "package p\n\nfunc Load(\n\tpath string,\n\tmode int,\n) (\n\tconfig map[string]string, warnings []string,\n\terr error,\n) {\n\tpanic(0)\n}\n",
		},
		{
			name: "func/results after empty params are wrapped",
			kind: funcDecl, cfg: settings(60),
			src:  "package p\n\nfunc (s *S) determineRootDirs() (map[string]string, []string, error) {\n\tpanic(0)\n}\n",
			want: "func (s *S) determineRootDirs() (\n\tmap[string]string, []string, error,\n)",
		},
		{
			name: "func/a literal with empty params keeps its results",
			kind: funcLit, cfg: settings(40),
			src: "package p\n\nvar x = call(alpha, beta, func() (string, error) { return gamma, nil }, delta)\n",
		},
		{
			name: "func/a one-line body does not keep ) off the last line",
			kind: funcDecl, cfg: settings(70),
			src:  "package p\n\nfunc g(alphaValue string, betaValue int, gammaValue bool) (config map[string]string, err error) { return nil, nil }\n",
			want: "func g(alphaValue string, betaValue int,\n\tgammaValue bool) (config map[string]string, err error)",
		},
		{
			name: "func/a one-line body does not count against the results",
			kind: funcLit, cfg: settings(60),
			src:  "package p\n\nvar f = func(path string) (config map[string]string, err error) { return nil, nil }\n",
			want: "func(\n\tpath string) (config map[string]string, err error)",
		},
		{
			name: "func/one param field on one line past the limit is wrapped",
			kind: funcDecl, cfg: settings(50),
			src:  "package p\n\nfunc (s *S) adhocPackage(pattern, query string) (*S, error) {\n\tpanic(0)\n}\n",
			want: "func (s *S) adhocPackage(\n\tpattern, query string) (*S, error)",
		},
		{
			name: "func/a literal whose ( is past the limit is left alone",
			kind: funcLit, cfg: settings(40),
			src: "package p\n\nvar ok = containsFunctionValue(someList, func(item string) bool { return true })\n",
		},
		{
			name: "func/generic with no params and wrapped results",
			kind: funcDecl, cfg: settings(40),
			src:  "package p\n\nfunc New[Key comparable, Value any]() (keyValue Key, storedValue Value, err error) {\n\tpanic(0)\n}\n",
			want: "func New[Key comparable, Value any]() (\n\tkeyValue Key, storedValue Value,\n\terr error,\n)",
		},
		{
			name: "func/generic with no params and no results",
			kind: funcDecl, cfg: settings(36),
			src:  "package p\n\nfunc Run[Key comparable, Value any]() {\n}\n",
			want: "func Run[\n\tKey comparable, Value any,\n]()",
		},
		{
			name: "interface/results over the limit are wrapped",
			kind: interfaceMethod, cfg: settings(50),
			src:  "package p\n\ntype I interface {\n\tFetch(key string) (value []byte, revision int64, err error)\n}\n",
			want: "Fetch(key string) (\n\t\tvalue []byte, revision int64,\n\t\terr error,\n\t)",
		},
		{
			name: "func/literal is packed as func(",
			kind: funcLit, cfg: settings(60),
			src:  "package p\n\nfunc F() {\n\t_ = func(alpha int, beta string,\n\t\tgamma float64, delta []byte) error {\n\t\treturn nil\n\t}\n}\n",
			want: "func(alpha int, beta string, gamma float64,\n\t\tdelta []byte) error",
		},
		{
			name: "func/param groups stay together",
			kind: funcDecl, cfg: settings(60, groups([]string{"context.Context", "*sql.Tx"})),
			src:  "package p\n\nfunc F(\n\tctx context.Context,\n\ttx *sql.Tx,\n\tquery string,\n\targs []any,\n\tverbose bool,\n) error {\n\treturn nil\n}\n",
			want: "func F(ctx context.Context, tx *sql.Tx,\n\tquery string, args []any, verbose bool) error",
		},

		// Interface methods: packed when pack-interface-methods is on.
		{
			name: "interface/collapses when it fits",
			kind: interfaceMethod, cfg: settings(120),
			src:  "package p\n\ntype I interface {\n\tDo(\n\t\ta int,\n\t) error\n}\n",
			want: "Do(a int) error",
		},
		{
			name: "interface/packed",
			kind: interfaceMethod, cfg: settings(60),
			src:  "package p\n\ntype I interface {\n\tDo(\n\t\talpha int,\n\t\tbeta string,\n\t\tgamma float64,\n\t\tdelta []byte,\n\t) error\n}\n",
			want: "Do(alpha int, beta string, gamma float64,\n\t\tdelta []byte) error",
		},
		{
			name: "interface/unnamed params are packed",
			kind: interfaceMethod, cfg: settings(40),
			src:  "package p\n\ntype I interface {\n\tDo(\n\t\tint,\n\t\tstring,\n\t\tfloat64,\n\t\t[]byte,\n\t\tmap[string]int,\n\t) error\n}\n",
			want: "Do(int, string, float64, []byte,\n\t\tmap[string]int) error",
		},
		{
			name: "interface/not packed when switched off",
			kind: interfaceMethod, cfg: settings(60, noPacking),
			src: "package p\n\ntype I interface {\n\tDo(\n\t\talpha int,\n\t\tbeta string,\n\t\tgamma float64,\n\t\tdelta []byte,\n\t) error\n}\n",
		},

		// Struct fields: packed when pack-struct-fields is on; tags count.
		{
			name: "field/packed",
			kind: structField, cfg: settings(60),
			src:  "package p\n\ntype S struct {\n\tHandler func(\n\t\talpha int,\n\t\tbeta string,\n\t\tgamma float64,\n\t\tdelta []byte,\n\t) error\n}\n",
			want: "Handler func(alpha int, beta string, gamma float64,\n\t\tdelta []byte) error",
		},
		{
			name: "field/not packed when switched off",
			kind: structField, cfg: settings(60, noPacking),
			src: "package p\n\ntype S struct {\n\tHandler func(\n\t\talpha int,\n\t\tbeta string,\n\t\tgamma float64,\n\t\tdelta []byte,\n\t) error\n}\n",
		},
		{
			name: "field/several names are kept",
			kind: structField, cfg: settings(120),
			src:  "package p\n\ntype S struct {\n\tA, B func(\n\t\tx int,\n\t)\n}\n",
			want: "A, B func(x int)",
		},
		{
			name: "field/compact tagged one-liner is left alone",
			kind: structField, cfg: settings(60),
			src: "package p\n\ntype S struct {\n\tH func(a int, b string) error `json:\"h\" validate:\"required,min=1,max=64\"`\n}\n",
		},
		{
			name: "field/tagged multi-line still collapses",
			kind: structField, cfg: settings(120),
			src:  "package p\n\ntype S struct {\n\tH func(\n\t\ta int,\n\t\tb string,\n\t) error `json:\"h\"`\n}\n",
			want: "H func(a int, b string) error",
		},
		{
			name: "field/tag counts against the packing budget",
			kind: structField, cfg: settings(80),
			src:  "package p\n\ntype S struct {\n\tH func(ctx any, request any, response any, options map[string]any, extra []byte, verbose bool) (string, error) `json:\"h\"`\n}\n",
			want: "H func(ctx any, request any, response any,\n\t\toptions map[string]any, extra []byte,\n\t\tverbose bool) (string, error)",
		},

		{
			name: "field/space-indented source keeps spaces",
			kind: structField, cfg: settings(60),
			src:  "package p\n\ntype S struct {\n    Handler func(alpha int, beta string,\n        gamma float64, delta []byte) error\n}\n",
			want: "Handler func(alpha int, beta string, gamma float64,\n        delta []byte) error",
		},
		{
			name: "field/param groups with a tag",
			kind: structField, cfg: settings(70, groups([]string{"context.Context", "*sql.Tx"})),
			src:  "package p\n\ntype S struct {\n\tH func(\n\t\tctx context.Context,\n\t\ttx *sql.Tx,\n\t\tquery string,\n\t\targs []any,\n\t) error `json:\"h\"`\n}\n",
			want: "H func(ctx context.Context, tx *sql.Tx,\n\t\tquery string, args []any) error",
		},
		{
			name: "field/tag too long for the last line moves ) to its own line",
			kind: structField, cfg: settings(60),
			src:  "package p\n\ntype S struct {\n\tH func(alpha int, beta string,\n\t\tgamma float64, deltaWithALongName []byte) (string, error) `json:\"handler,omitempty\"`\n}\n",
			want: "H func(\n\t\talpha int,\n\t\tbeta string,\n\t\tgamma float64,\n\t\tdeltaWithALongName []byte,\n\t) (string, error)",
		},

		// The whole line counts: code before the signature and after it.
		{
			name: "line/literal is not collapsed past the limit by the code before it",
			kind: funcLit, cfg: settings(80),
			src: "package p\n\nfunc F() {\n\tsomeLongVariableNameForTheHandler := func(\n\t\tfirstArgument string,\n\t\tsecondArgument int,\n\t) error {\n\t\treturn nil\n\t}\n\t_ = someLongVariableNameForTheHandler\n}\n",
		},
		{
			name: "line/over-limit literal is packed after the code before it",
			kind: funcLit, cfg: settings(80),
			src:  "package p\n\nfunc F() {\n\tsomeLongVariableNameForTheHandler := func(firstArgument string, secondArgument int) error {\n\t\treturn nil\n\t}\n\t_ = someLongVariableNameForTheHandler\n}\n",
			want: "func(firstArgument string,\n\t\tsecondArgument int) error",
		},
		{
			name: "line/a body's brace counts when collapsing",
			kind: funcDecl, cfg: settings(39),
			src: "package p\n\nfunc Fit(\n\talpha int,\n\tbeta string,\n) error {\n\treturn nil\n}\n",
		},
		{
			name: "line/collapses when the line with its brace fits exactly",
			kind: funcDecl, cfg: settings(40),
			src:  "package p\n\nfunc Fit(\n\talpha int,\n\tbeta string,\n) error {\n\treturn nil\n}\n",
			want: "func Fit(alpha int, beta string) error",
		},
		{
			name: "line/a trailing comment does not count",
			kind: funcDecl, cfg: settings(40),
			src:  "package p\n\nfunc Fit(alpha int, beta string,\n) { // a comment that runs well past the limit\n}\n",
			want: "func Fit(alpha int, beta string)",
		},
		{
			name: "line/a one-liner over the limit only because of its body is left alone",
			kind: funcDecl, cfg: settings(40),
			src: "package p\n\nfunc F(alpha int, beta string) int { return alpha }\n",
		},
		{
			name: "line/a body's brace past the limit is not left alone",
			kind: funcDecl, cfg: settings(35),
			src:  "package p\n\nfunc F(alpha int, beta string) int {\n\treturn alpha\n}\n",
			want: "func F(alpha int,\n\tbeta string) int",
		},
		{
			name: "line/a one-liner fitting up to its brace is left alone",
			kind: funcDecl, cfg: settings(35),
			src: "package p\n\nfunc F(alpha int, beta string) int { return alpha }\n",
		},
		{
			name: "line/a tag holding // is measured whole",
			kind: structField, cfg: settings(60),
			src: "package p\n\ntype S struct {\n\tH func(\n\t\talpha int,\n\t) error `doc:\"http://example.com/some/long/path\"`\n}\n",
		},

		// The line limit covers everything on a packed line.
		{
			name: "limit/last param wraps when ) and results would overflow",
			kind: interfaceMethod, cfg: settings(60),
			src:  "package p\n\ntype I interface {\n\tDoThing(alpha string, beta string, gamma string) error\n}\n",
			want: "DoThing(alpha string, beta string,\n\t\tgamma string) error",
		},
		{
			name: "limit/trailing comma counts on a wrapped line",
			kind: interfaceMethod, cfg: settings(40),
			src:  "package p\n\ntype I interface {\n\tM(q1 int, q2 int, q3 int, pp1 int, pp2 int, p3 int, z int)\n}\n",
			want: "M(q1 int, q2 int, q3 int,\n\t\tpp1 int, pp2 int,\n\t\tp3 int, z int)",
		},
		{
			name: "limit/results too long for a param line get their own line",
			kind: interfaceMethod, cfg: settings(50),
			src:  "package p\n\ntype I interface {\n\tM(alpha string, beta string) (resultOne string, resultTwo error)\n}\n",
			want: "M(alpha string,\n\t\tbeta string,\n\t) (resultOne string, resultTwo error)",
		},

		// Guards shared by every formatter.
		{
			name: "guard/comment inside the signature blocks the fix",
			kind: funcDecl, cfg: settings(120),
			src: "package p\n\nfunc F(\n\ta int, // first\n\tb string,\n) error {\n\treturn nil\n}\n",
		},
		{
			name: "guard/already in target shape is not reported",
			kind: funcDecl, cfg: settings(120),
			src: "package p\n\nfunc F(\n\tfirstParameterWithAVeryLongNameOne, secondParameterWithAVeryLongNameTwo, thirdParameterWithAVeryLongName string,\n\tfourthParameterWithAVeryLongName, fifthParameterWithAVeryLongName int,\n) error {\n\treturn nil\n}\n",
		},
		{
			name: "guard/constraint with two elements is left alone",
			kind: funcDecl, cfg: settings(120),
			src: "package p\n\nfunc All[N interface {\n\t*S\n\tast.Node\n}, S any](in int) N {\n\tpanic(0)\n}\n",
		},
		{
			name: "guard/struct param with two fields is left alone",
			kind: funcDecl, cfg: settings(120),
			src: "package p\n\nfunc F(cfg struct {\n\tA int\n\tB string\n}, x int) {\n}\n",
		},
		{
			name: "guard/struct param with a tag is left alone",
			kind: funcDecl, cfg: settings(120),
			src: "package p\n\nfunc F(cfg struct {\n\tA int `json:\"a\"`\n}, x int) {\n}\n",
		},
		{
			name: "guard/interface method over gofmt's one-line size is left alone",
			kind: funcDecl, cfg: settings(120),
			src: "package p\n\nfunc F(h interface {\n\tM(firstArgument, secondArgument int) error\n}, x int) {\n}\n",
		},
		{
			name: "literal/small struct param collapses the gofmt way",
			kind: funcDecl, cfg: settings(120),
			src:  "package p\n\nfunc F(cfg struct {\n\tA int\n}, x int) {\n}\n",
			want: "func F(cfg struct{ A int }, x int)",
		},
		{
			name: "literal/empty interface param collapses",
			kind: funcDecl, cfg: settings(120),
			src:  "package p\n\nfunc F(v interface {\n}, x int) {\n}\n",
			want: "func F(v interface{}, x int)",
		},
		{
			name: "literal/multi-line func param collapses without a trailing comma",
			kind: funcDecl, cfg: settings(120),
			src:  "package p\n\nfunc H(cb func(\n\ta int,\n\tb string,\n) error, x int) {\n}\n",
			want: "func H(cb func(a int, b string) error, x int)",
		},
		{
			name: "guard/no params with groups configured",
			kind: funcDecl, cfg: settings(10, groups([]string{"context.Context"})),
			src: "package p\n\nfunc NoParamsAtAll() error { return nil }\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, check(t, tt.kind, tt.cfg, tt.src))
		})
	}
}

// When the source cannot be read the guards fail open: the fix is kept.
func TestFormatter_UnreadableSourceKeepsFix(t *testing.T) {
	src := "package p\n\nfunc F(\n\ta int,\n\tb string,\n) error {\n\treturn nil\n}\n"
	fset := token.NewFileSet()
	sig := firstSig(t, fset, src, funcDecl)
	loader := source.NewLoader(fset, func(string) ([]byte, error) { return nil, errors.New("unreadable") })

	assert.Equal(t, "func F(a int, b string) error", formatterFor(funcDecl, settings(120)).Check(loader, sig))
}

func TestFormatter_NilParams(t *testing.T) {
	fset := token.NewFileSet()
	loader := source.NewLoader(fset, func(string) ([]byte, error) { return nil, nil })
	for _, k := range []kind{funcDecl, interfaceMethod, structField} {
		assert.Empty(t, formatterFor(k, settings(120)).Check(loader, &domain.Signature{FuncType: &ast.FuncType{}}))
	}
}

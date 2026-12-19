package format

import (
	"go/format"
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

// rewrite returns the new text of the first signature of src that
// changes, or "" when none does: what the formatter decides for the
// signature alone, before gofmt respaces the code around it.
func rewrite(t *testing.T, opts Options, src string) string {
	t.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "src.go", src, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	f := newFormatter(fset, file, []byte(src), opts)
	for _, sig := range signatures(file, f) {
		if text := f.format(sig); text != "" {
			return text
		}
	}
	return ""
}

func options(maxLineLen int, change ...func(*Options)) Options {
	opts := DefaultOptions()
	opts.MaxLineLen = maxLineLen
	for _, c := range change {
		c(&opts)
	}
	return opts
}

func noPacking(o *Options) {
	o.PackInterfaceMethods = false
	o.PackStructFields = false
}

func groups(g ...[]string) func(*Options) {
	return func(o *Options) { o.ParamGroups = g }
}

func TestLayout(t *testing.T) {
	tests := []struct {
		name string
		opts Options
		src  string
		want string // "" means the signature is left as it is
	}{
		// Functions: collapse, or repack only a mixed layout.
		{
			name: "func/collapses when it fits",
			opts: options(120),
			src:  "package p\n\nfunc F(\n\ta int,\n\tb string,\n) error {\n\treturn nil\n}\n",
			want: "func F(a int, b string) error",
		},
		{
			name: "func/one-liner that fits is left alone",
			opts: options(120),
			src:  "package p\n\nfunc F(a int, b string) error { return nil }\n",
		},
		{
			name: "func/mixed layout is repacked",
			opts: options(60),
			src:  "package p\n\nfunc F(alpha int, beta string,\n\tgamma float64, delta []byte, epsilon map[string]int) error {\n\treturn nil\n}\n",
			want: "func F(alpha int, beta string, gamma float64, delta []byte,\n\tepsilon map[string]int) error",
		},
		{
			name: "func/one param per line is left alone",
			opts: options(60),
			src:  "package p\n\nfunc F(\n\talpha int,\n\tbeta string,\n\tgamma float64,\n\tdelta []byte,\n\tepsilon map[string]int,\n) error {\n\treturn nil\n}\n",
		},
		{
			name: "func/method keeps its receiver",
			opts: options(50),
			src:  "package p\n\nfunc (s *Server) Handle(alpha int, beta string, gamma float64,\n\tdelta []byte) (int, error) {\n\treturn 0, nil\n}\n",
			want: "func (s *Server) Handle(alpha int, beta string,\n\tgamma float64,\n\tdelta []byte) (int, error)",
		},
		{
			name: "func/keeps type params",
			opts: options(50),
			src:  "package p\n\nfunc Map[T, U any](items []T, fn func(T) U, limit int,\n\toffset int) []U {\n\treturn nil\n}\n",
			want: "func Map[T, U any](items []T, fn func(T) U,\n\tlimit int, offset int) []U",
		},
		{
			name: "func/type params over the limit are wrapped",
			opts: options(47),
			src:  "package p\n\nfunc Map[Key comparable, Value any, Result any](m map[Key]Value) Result {\n\tpanic(0)\n}\n",
			want: "func Map[\n\tKey comparable, Value any, Result any,\n](m map[Key]Value) Result",
		},
		{
			name: "func/wrapped type params pack several to a line",
			opts: options(30),
			src:  "package p\n\nfunc Map[Key comparable, Value any, Result any](m map[Key]Value) Result {\n\tpanic(0)\n}\n",
			want: "func Map[\n\tKey comparable,\n\tValue any, Result any,\n](m map[Key]Value) Result",
		},
		{
			name: "func/type params with no params count () and the results",
			opts: options(40),
			src:  "package p\n\nfunc New[Key comparable, Value any]() (Key, Value) {\n\tpanic(0)\n}\n",
			want: "func New[\n\tKey comparable, Value any,\n]() (Key, Value)",
		},
		{
			name: "func/type params are wrapped even with one param per line",
			opts: options(47),
			src:  "package p\n\nfunc Map[Key comparable, Value any, Result any](\n\tm map[Key]Value,\n\tn int,\n) Result {\n\tpanic(0)\n}\n",
			want: "func Map[\n\tKey comparable, Value any, Result any,\n](m map[Key]Value, n int) Result",
		},
		{
			name: "func/type params already wrapped are left alone",
			opts: options(47),
			src:  "package p\n\nfunc Map[\n\tKey comparable, Value any, Result any,\n](\n\tm map[Key]Value,\n\tn int,\n) Result {\n\tpanic(0)\n}\n",
		},
		{
			name: "func/results over the limit are wrapped",
			opts: options(50),
			src:  "package p\n\nfunc Load(path string) (config map[string]string, warnings []string, err error) {\n\tpanic(0)\n}\n",
			want: "func Load(path string) (\n\tconfig map[string]string,\n\twarnings []string, err error,\n)",
		},
		{
			name: "func/results are wrapped even with one param per line",
			opts: options(50),
			src:  "package p\n\nfunc Load(\n\tpath string,\n\tmode int,\n) (config map[string]string, warnings []string, err error) {\n\tpanic(0)\n}\n",
			want: "func Load(path string, mode int) (\n\tconfig map[string]string,\n\twarnings []string, err error,\n)",
		},
		{
			name: "func/results already wrapped are left alone",
			opts: options(50),
			src:  "package p\n\nfunc Load(\n\tpath string,\n\tmode int,\n) (\n\tconfig map[string]string, warnings []string,\n\terr error,\n) {\n\tpanic(0)\n}\n",
		},
		{
			name: "func/a one-line body does not keep ) off the last line",
			opts: options(70),
			src:  "package p\n\nfunc g(alphaValue string, betaValue int, gammaValue bool) (config map[string]string, err error) { return nil, nil }\n",
			want: "func g(alphaValue string, betaValue int,\n\tgammaValue bool) (config map[string]string, err error)",
		},
		{
			name: "func/a one-line body does not count against the results",
			opts: options(60),
			src:  "package p\n\nvar f = func(path string) (config map[string]string, err error) { return nil, nil }\n",
			want: "func(\n\tpath string) (config map[string]string, err error)",
		},
		{
			name: "func/one param field on one line past the limit is wrapped",
			opts: options(50),
			src:  "package p\n\nfunc (s *S) adhocPackage(pattern, query string) (*S, error) {\n\tpanic(0)\n}\n",
			want: "func (s *S) adhocPackage(\n\tpattern, query string) (*S, error)",
		},
		{
			name: "func/a literal whose ( is past the limit is left alone",
			opts: options(40),
			src:  "package p\n\nvar ok = containsFunctionValue(someList, func(item string) bool { return true })\n",
		},
		{
			name: "func/generic with no params and wrapped results",
			opts: options(40),
			src:  "package p\n\nfunc New[Key comparable, Value any]() (keyValue Key, storedValue Value, err error) {\n\tpanic(0)\n}\n",
			want: "func New[Key comparable, Value any]() (\n\tkeyValue Key, storedValue Value,\n\terr error,\n)",
		},
		{
			name: "func/generic with no params and no results",
			opts: options(36),
			src:  "package p\n\nfunc Run[Key comparable, Value any]() {\n}\n",
			want: "func Run[\n\tKey comparable, Value any,\n]()",
		},
		{
			name: "interface/results over the limit are wrapped",
			opts: options(50),
			src:  "package p\n\ntype I interface {\n\tFetch(key string) (value []byte, revision int64, err error)\n}\n",
			want: "Fetch(key string) (\n\t\tvalue []byte, revision int64,\n\t\terr error,\n\t)",
		},
		{
			name: "func/literal is packed as func(",
			opts: options(60),
			src:  "package p\n\nfunc F() {\n\t_ = func(alpha int, beta string,\n\t\tgamma float64, delta []byte) error {\n\t\treturn nil\n\t}\n}\n",
			want: "func(alpha int, beta string, gamma float64,\n\t\tdelta []byte) error",
		},
		{
			name: "func/param groups stay together",
			opts: options(60, groups([]string{"context.Context", "*sql.Tx"})),
			src:  "package p\n\nfunc F(\n\tctx context.Context,\n\ttx *sql.Tx,\n\tquery string,\n\targs []any,\n\tverbose bool,\n) error {\n\treturn nil\n}\n",
			want: "func F(ctx context.Context, tx *sql.Tx,\n\tquery string, args []any, verbose bool) error",
		},

		// Interface methods: packed when pack-interface-methods is on.
		{
			name: "interface/collapses when it fits",
			opts: options(120),
			src:  "package p\n\ntype I interface {\n\tDo(\n\t\ta int,\n\t) error\n}\n",
			want: "Do(a int) error",
		},
		{
			name: "interface/packed",
			opts: options(60),
			src:  "package p\n\ntype I interface {\n\tDo(\n\t\talpha int,\n\t\tbeta string,\n\t\tgamma float64,\n\t\tdelta []byte,\n\t) error\n}\n",
			want: "Do(alpha int, beta string, gamma float64,\n\t\tdelta []byte) error",
		},
		{
			name: "interface/unnamed params are packed",
			opts: options(40),
			src:  "package p\n\ntype I interface {\n\tDo(\n\t\tint,\n\t\tstring,\n\t\tfloat64,\n\t\t[]byte,\n\t\tmap[string]int,\n\t) error\n}\n",
			want: "Do(int, string, float64, []byte,\n\t\tmap[string]int) error",
		},
		{
			name: "interface/not packed when switched off",
			opts: options(60, noPacking),
			src:  "package p\n\ntype I interface {\n\tDo(\n\t\talpha int,\n\t\tbeta string,\n\t\tgamma float64,\n\t\tdelta []byte,\n\t) error\n}\n",
		},

		// Struct fields: packed when pack-struct-fields is on; tags count.
		{
			name: "field/packed",
			opts: options(60),
			src:  "package p\n\ntype S struct {\n\tHandler func(\n\t\talpha int,\n\t\tbeta string,\n\t\tgamma float64,\n\t\tdelta []byte,\n\t) error\n}\n",
			want: "Handler func(alpha int, beta string, gamma float64,\n\t\tdelta []byte) error",
		},
		{
			name: "field/not packed when switched off",
			opts: options(60, noPacking),
			src:  "package p\n\ntype S struct {\n\tHandler func(\n\t\talpha int,\n\t\tbeta string,\n\t\tgamma float64,\n\t\tdelta []byte,\n\t) error\n}\n",
		},
		{
			name: "field/several names are kept",
			opts: options(120),
			src:  "package p\n\ntype S struct {\n\tA, B func(\n\t\tx int,\n\t)\n}\n",
			want: "A, B func(x int)",
		},
		{
			name: "field/compact tagged one-liner is left alone",
			opts: options(60),
			src:  "package p\n\ntype S struct {\n\tH func(a int, b string) error `json:\"h\" validate:\"required,min=1,max=64\"`\n}\n",
		},
		{
			name: "field/tagged multi-line still collapses",
			opts: options(120),
			src:  "package p\n\ntype S struct {\n\tH func(\n\t\ta int,\n\t\tb string,\n\t) error `json:\"h\"`\n}\n",
			want: "H func(a int, b string) error",
		},
		{
			name: "field/tag counts against the packing budget",
			opts: options(80),
			src:  "package p\n\ntype S struct {\n\tH func(ctx any, request any, response any, options map[string]any, extra []byte, verbose bool) (string, error) `json:\"h\"`\n}\n",
			want: "H func(ctx any, request any, response any,\n\t\toptions map[string]any, extra []byte,\n\t\tverbose bool) (string, error)",
		},

		{
			name: "field/space-indented source keeps spaces",
			opts: options(60),
			src:  "package p\n\ntype S struct {\n    Handler func(alpha int, beta string,\n        gamma float64, delta []byte) error\n}\n",
			want: "Handler func(alpha int, beta string, gamma float64,\n        delta []byte) error",
		},
		{
			name: "field/param groups with a tag",
			opts: options(70, groups([]string{"context.Context", "*sql.Tx"})),
			src:  "package p\n\ntype S struct {\n\tH func(\n\t\tctx context.Context,\n\t\ttx *sql.Tx,\n\t\tquery string,\n\t\targs []any,\n\t) error `json:\"h\"`\n}\n",
			want: "H func(ctx context.Context, tx *sql.Tx,\n\t\tquery string, args []any) error",
		},
		{
			name: "field/tag too long for the last line moves ) to its own line",
			opts: options(60),
			src:  "package p\n\ntype S struct {\n\tH func(alpha int, beta string,\n\t\tgamma float64, deltaWithALongName []byte) (string, error) `json:\"handler,omitempty\"`\n}\n",
			want: "H func(\n\t\talpha int,\n\t\tbeta string,\n\t\tgamma float64,\n\t\tdeltaWithALongName []byte,\n\t) (string, error)",
		},

		// The whole line counts: code before the signature and after it.
		{
			name: "line/literal is not collapsed past the limit by the code before it",
			opts: options(80),
			src:  "package p\n\nfunc F() {\n\tsomeLongVariableNameForTheHandler := func(\n\t\tfirstArgument string,\n\t\tsecondArgument int,\n\t) error {\n\t\treturn nil\n\t}\n\t_ = someLongVariableNameForTheHandler\n}\n",
		},
		{
			name: "line/over-limit literal is packed after the code before it",
			opts: options(80),
			src:  "package p\n\nfunc F() {\n\tsomeLongVariableNameForTheHandler := func(firstArgument string, secondArgument int) error {\n\t\treturn nil\n\t}\n\t_ = someLongVariableNameForTheHandler\n}\n",
			want: "func(firstArgument string,\n\t\tsecondArgument int) error",
		},
		{
			name: "line/a body's brace counts when collapsing",
			opts: options(39),
			src:  "package p\n\nfunc Fit(\n\talpha int,\n\tbeta string,\n) error {\n\treturn nil\n}\n",
		},
		{
			name: "line/collapses when the line with its brace fits exactly",
			opts: options(40),
			src:  "package p\n\nfunc Fit(\n\talpha int,\n\tbeta string,\n) error {\n\treturn nil\n}\n",
			want: "func Fit(alpha int, beta string) error",
		},
		{
			name: "line/a trailing comment does not count",
			opts: options(40),
			src:  "package p\n\nfunc Fit(alpha int, beta string,\n) { // a comment that runs well past the limit\n}\n",
			want: "func Fit(alpha int, beta string)",
		},
		{
			name: "line/a one-liner over the limit only because of its body is left alone",
			opts: options(40),
			src:  "package p\n\nfunc F(alpha int, beta string) int { return alpha }\n",
		},
		{
			name: "line/a body's brace past the limit is not left alone",
			opts: options(35),
			src:  "package p\n\nfunc F(alpha int, beta string) int {\n\treturn alpha\n}\n",
			want: "func F(alpha int,\n\tbeta string) int",
		},
		{
			name: "line/a one-liner fitting up to its brace is left alone",
			opts: options(35),
			src:  "package p\n\nfunc F(alpha int, beta string) int { return alpha }\n",
		},
		{
			name: "line/a tag holding // is measured whole",
			opts: options(60),
			src:  "package p\n\ntype S struct {\n\tH func(\n\t\talpha int,\n\t) error `doc:\"http://example.com/some/long/path\"`\n}\n",
		},

		// The line limit covers everything on a packed line.
		{
			name: "limit/last param wraps when ) and results would overflow",
			opts: options(60),
			src:  "package p\n\ntype I interface {\n\tDoThing(alpha string, beta string, gamma string) error\n}\n",
			want: "DoThing(alpha string, beta string,\n\t\tgamma string) error",
		},
		{
			name: "limit/trailing comma counts on a wrapped line",
			opts: options(40),
			src:  "package p\n\ntype I interface {\n\tM(q1 int, q2 int, q3 int, pp1 int, pp2 int, p3 int, z int)\n}\n",
			want: "M(q1 int, q2 int, q3 int,\n\t\tpp1 int, pp2 int,\n\t\tp3 int, z int)",
		},
		{
			name: "limit/results too long for a param line get their own line",
			opts: options(50),
			src:  "package p\n\ntype I interface {\n\tM(alpha string, beta string) (resultOne string, resultTwo error)\n}\n",
			want: "M(alpha string,\n\t\tbeta string,\n\t) (resultOne string, resultTwo error)",
		},

		// Guards shared by every formatter.
		{
			name: "guard/comment inside the signature blocks the fix",
			opts: options(120),
			src:  "package p\n\nfunc F(\n\ta int, // first\n\tb string,\n) error {\n\treturn nil\n}\n",
		},
		{
			name: "guard/already in target shape is not reported",
			opts: options(120),
			src:  "package p\n\nfunc F(\n\tfirstParameterWithAVeryLongNameOne, secondParameterWithAVeryLongNameTwo, thirdParameterWithAVeryLongName string,\n\tfourthParameterWithAVeryLongName, fifthParameterWithAVeryLongName int,\n) error {\n\treturn nil\n}\n",
		},
		{
			name: "guard/constraint with two elements is left alone",
			opts: options(120),
			src:  "package p\n\nfunc All[N interface {\n\t*S\n\tast.Node\n}, S any](in int) N {\n\tpanic(0)\n}\n",
		},
		{
			name: "guard/struct param with two fields is left alone",
			opts: options(120),
			src:  "package p\n\nfunc F(cfg struct {\n\tA int\n\tB string\n}, x int) {\n}\n",
		},
		{
			name: "guard/struct param with a tag is left alone",
			opts: options(120),
			src:  "package p\n\nfunc F(cfg struct {\n\tA int `json:\"a\"`\n}, x int) {\n}\n",
		},
		{
			name: "guard/interface method over gofmt's one-line size is left alone",
			opts: options(120),
			src:  "package p\n\nfunc F(h interface {\n\tM(firstArgument, secondArgument int) error\n}, x int) {\n}\n",
		},
		{
			name: "literal/small struct param collapses the gofmt way",
			opts: options(120),
			src:  "package p\n\nfunc F(cfg struct {\n\tA int\n}, x int) {\n}\n",
			want: "func F(cfg struct{ A int }, x int)",
		},
		{
			name: "literal/empty interface param collapses",
			opts: options(120),
			src:  "package p\n\nfunc F(v interface {\n}, x int) {\n}\n",
			want: "func F(v interface{}, x int)",
		},
		{
			name: "literal/multi-line func param collapses without a trailing comma",
			opts: options(120),
			src:  "package p\n\nfunc H(cb func(\n\ta int,\n\tb string,\n) error, x int) {\n}\n",
			want: "func H(cb func(a int, b string) error, x int)",
		},
		{
			name: "guard/no params with groups configured",
			opts: options(10, groups([]string{"context.Context"})),
			src:  "package p\n\nfunc NoParamsAtAll() error { return nil }\n",
		},

		// Results after empty parameters, and literals deep in a call.
		{
			name: "func/results after empty params are wrapped",
			opts: options(60),
			src:  "package p\n\nfunc (s *S) determineRootDirs() (map[string]string, []string, error) {\n\tpanic(0)\n}\n",
			want: "func (s *S) determineRootDirs() (\n\tmap[string]string, []string, error,\n)",
		},
		{
			name: "func/a literal with empty params keeps its results",
			opts: options(40),
			src:  "package p\n\nvar x = call(alpha, beta, func() (string, error) { return gamma, nil }, delta)\n",
		},
		{
			name: "func/a literal with several params whose ( is past the limit is left alone",
			opts: options(40),
			src:  "package p\n\nvar x = someCall(alpha, beta, gamma, func(w Writer, r Reader) { work(w, r) })\n",
		},
		{
			name: "line/padding after a string key is not counted once wrapped",
			opts: options(32),
			src:  "package p\n\nvar m = map[string]func(f *File){\n\t\"a.go\":        func(f *File) { fix(f); check(f) },\n\t\"longer_name.go\": nil,\n}\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := rewrite(t, tt.opts, tt.src); got != tt.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, tt.want)
			}
		})
	}
}

// gofmt pads the bodies of consecutive one-line functions into a column.
// The padding goes away when a signature is wrapped, so it does not count
// against the last line of the wrapped form.
func TestLayoutAlignedBodies(t *testing.T) {
	src, err := format.Source([]byte("package p\n\n" +
		"func (v *visitor) Visit(index uint32, fd *FuncDesc) { v.count++ }\n" +
		"func (v *visitor) EndOfTheWholePackageAndAllOfItsFunctions(index uint32) {}\n"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(src), "FuncDesc)   ") {
		t.Fatalf("gofmt did not pad the first body:\n%s", src)
	}
	const want = "func (v *visitor) Visit(index uint32,\n\tfd *FuncDesc)"
	if got := rewrite(t, options(40), string(src)); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

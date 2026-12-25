# Examples

What sigfmt does to each kind of signature, with the default settings unless
an example says otherwise. A test runs every example on this page through
sigfmt.

## Basic Function Collapsing

**Simple Functions:**
```diff
- func ShortFunction(
-     a int,
-     b string,
- ) error {
+ func ShortFunction(a int, b string) error {
      return nil
  }

- func Sum(
-     nums ...int,
- ) int {
+ func Sum(nums ...int) int {
      total := 0
      for _, n := range nums {
          total += n
      }
      return total
  }
```

**Multiple Return Values:**
```diff
- func MultipleReturns(
-     x int,
-     y int,
- ) (int, error) {
+ func MultipleReturns(x int, y int) (int, error) {
      return x + y, nil
  }

- func NamedReturns(
-     a int,
-     b int,
- ) (sum int, err error) {
+ func NamedReturns(a int, b int) (sum int, err error) {
      return a + b, nil
  }
```

**Mixed Parameters (shorthand notation):**
```diff
- func MixedParams(
-     a, b int,
-     c string,
- ) error {
+ func MixedParams(a, b int, c string) error {
      return nil
  }
```

## Methods

**Type Methods:**
```diff
  type Calculator struct{}

- func (c *Calculator) Add(
-     a int,
-     b int,
- ) int {
+ func (c *Calculator) Add(a int, b int) int {
      return a + b
  }
```

**Anonymous Functions / Closures:**
```diff
- var myFunc = func(
-     a int,
-     b int,
- ) int {
+ var myFunc = func(a int, b int) int {
      return a + b
  }

  group.Go(
-     func(
-         ctx context.Context,
-     ) error {
+     func(ctx context.Context) error {
          // ...
      },
  )
```

## Interfaces (Aggressive Packing)

**Simple Interface Methods:**
```diff
  type MyInterface interface {
-     Method(
-         ctx context.Context,
-     ) error
+     Method(ctx context.Context) error

-     Get(
-         id string,
-     ) error
+     Get(id string) error

-     GetMultiple(
-         id string,
-     ) (string, error)
+     GetMultiple(id string) (string, error)
  }
```

**Complex Interfaces (Packing Multiple Parameters Per Line):**
```diff
  type ComplexInterface interface {
-     ProcessWithVeryLongNameAndManyParameters(
-         parameterOne string,
-         parameterTwo string,
-         parameterThree string,
-         parameterFour string,
-     ) error
+     ProcessWithVeryLongNameAndManyParameters(parameterOne string, parameterTwo string, parameterThree string,
+         parameterFour string) error

-     ProcessManyParams(
-         parameterOne string,
-         parameterTwo string,
-         parameterThree string,
-         parameterFour string,
-         parameterFive string,
-         parameterSix string,
-         parameterSeven string,
-         parameterEight string,
-     ) error
+     ProcessManyParams(parameterOne string, parameterTwo string, parameterThree string, parameterFour string,
+         parameterFive string, parameterSix string, parameterSeven string, parameterEight string) error
  }
```

**Service Interfaces (Real-World Example):**
```diff
  type UserRepository interface {
-     Create(
-         ctx context.Context,
-         name string,
-         email string,
-     ) (*User, error)
+     Create(ctx context.Context, name string, email string) (*User, error)

-     Update(
-         ctx context.Context,
-         id int,
-         name string,
-         email string,
-     ) error
+     Update(ctx context.Context, id int, name string, email string) error

-     Delete(
-         ctx context.Context,
-         id int,
-     ) error
+     Delete(ctx context.Context, id int) error
  }
```

**Variadic Interface Methods:**
```diff
  type VariadicInterface interface {
-     Process(
-         items ...string,
-     ) error
+     Process(items ...string) error
  }
```

**Handler Interfaces (Functional Parameters):**
```diff
  type HandlerInterface interface {
-     Handle(
-         ctx context.Context,
-         handler func(string) error,
-     ) error
+     Handle(ctx context.Context, handler func(string) error) error

      HandleMultiple(ctx context.Context, handlers ...func(string) error) error
  }
```

## Struct Fields with Function Types

**Simple Handlers:**
```diff
  type Handler struct {
-     Process func(
-         ctx context.Context,
-     ) error
+     Process func(ctx context.Context) error
  }
```

**Multiple Function Fields:**
```diff
  type MultiHandler struct {
-     OnStart func(
-         id string,
-     ) error
+     OnStart func(id string) error

      OnStop func() error

-     OnProcessWithVeryLongNameAndManyParameters func(
-         parameterOne string,
-         parameterTwo string,
-         parameterThree string,
-         parameterFour string,
-     ) error
+     OnProcessWithVeryLongNameAndManyParameters func(parameterOne string, parameterTwo string, parameterThree string,
+         parameterFour string) error

-     GetData func(
-         key string,
-     ) (string, error)
+     GetData func(key string) (string, error)
  }
```

**Variadic and Named Returns:**
```diff
  type VariadicHandler struct {
-     Process func(
-         items ...string,
-     ) error
+     Process func(items ...string) error
  }

  type NamedReturnsHandler struct {
-     Process func(
-         id string,
-     ) (result string, err error)
+     Process func(id string) (result string, err error)
  }
```

**Higher-Order Functions:**
```diff
  type HigherOrderHandler struct {
-     GetHandler func(
-         config string,
-     ) func(string) error
+     GetHandler func(config string) func(string) error
  }

  type CallbackHandler struct {
-     Process func(
-         callback func(string) error,
-     ) error
+     Process func(callback func(string) error) error

      ProcessMultiple func(callback func(string) error, fallback func() error) error
  }
```

**Struct Tags Are Budgeted, Never Rewritten:**
```diff
  type Registry struct {
-     Handler func(
-         w int,
-         r string,
-     ) error `json:"handler"`
+     Handler func(w int, r string) error `json:"handler"`
  }
```

The tag stays on the collapsed line, so its width counts against
`line-length`: a signature collapses only when signature + tag fit. When
the tag is too long for any single line, the field keeps the hand-written
split shape (params one per line, `)` at the parent indent) and the tag is
left exactly where it was — sigfmt never edits tags and never fights
gofmt's tag alignment.

## Generics (Go 1.18+)

**Basic Generics:**
```diff
- func Generic[
-     T any,
- ](
-     val T,
- ) {
+ func Generic[T any](val T) {
      // ...
  }
```

**Multiple Type Parameters:**
```diff
- func Map[
-     T any,
-     R any,
- ](
-     items []T,
-     fn func(T) R,
- ) []R {
+ func Map[T any, R any](items []T, fn func(T) R) []R {
      result := make([]R, len(items))
      for i, item := range items {
          result[i] = fn(item)
      }
      return result
  }
```

**Long Type Parameter Lists:**

When the type parameters alone push the line past `line-length` (with no
parameters: together with `()` and the results), packing the parameters
can't help, so the type parameters are wrapped the way gofmt allows: `[` ends
the first line, they are packed on indented lines, and `]` closes them before
the parameters. This applies even when the parameters are written one per
line. Type parameters that you already wrapped are kept wrapped. With
`line-length: 80`:

<!-- sigfmt -line-length=80 -->
```diff
- func Reduce[KeyTypeParameter comparable, ValueTypeParameter any, AccumulatorTypeParameter Number](keys []KeyTypeParameter, acc AccumulatorTypeParameter) ValueTypeParameter {
+ func Reduce[
+     KeyTypeParameter comparable, ValueTypeParameter any,
+     AccumulatorTypeParameter Number,
+ ](keys []KeyTypeParameter, acc AccumulatorTypeParameter) ValueTypeParameter {
```

**Long Result Lists:**

Results in parentheses that don't fit even after a `)` on a line of its own
are wrapped the same way: `(` ends the line, the results are packed on
indented lines, and `)` closes them on the signature's indent. Only the
body's ` {` counts after them, since gofmt moves a one-line body to its own
lines once the signature spans several. Results you already wrapped are kept
wrapped. With no params, a declaration's results follow `()` on its first
line, so they are wrapped as soon as that line runs past the limit. With
`line-length: 80`:

<!-- sigfmt -line-length=80 -->
```diff
- func Load(path string, mode int) (configurationByName map[string]string, warningsSeenWhileLoading []string, loadedFromPathOnDisk string, err error) {
+ func Load(path string, mode int) (
+     configurationByName map[string]string,
+     warningsSeenWhileLoading []string, loadedFromPathOnDisk string,
+     err error,
+ ) {
```

**Long Func-Typed Results:**

A single func-typed result has no parentheses to break after (gofmt
removes them), so when it does not fit, its own params are wrapped the same
way: `func(` ends the line, the params are packed on indented lines, and `)`
and its results close them. That is done only when the result cannot fit
even after a `)` on a line of its own, and when its own results fit after
the new `)`.
```diff
- func NewHandler(name string) func(ctx context.Context, request *Request, options map[string]string, timeout time.Duration, retries int) (*Response, error) {
+ func NewHandler(name string) func(
+     ctx context.Context, request *Request, options map[string]string, timeout time.Duration, retries int,
+ ) (*Response, error) {
```

**Generic Interfaces:**
```diff
  type GenericInterface[T any] interface {
-     Process(
-         item T,
-     ) error
+     Process(item T) error

      GetAll() []T
  }

  type MultiGenericInterface[K comparable, V any] interface {
-     Get(
-         key K,
-     ) (V, bool)
+     Get(key K) (V, bool)

-     Set(
-         key K,
-         value V,
-     ) error
+     Set(key K, value V) error

      Delete(key K)
  }
```

**Generic Struct Fields:**
```diff
  type GenericHandler[T any] struct {
-     Process func(
-         item T,
-     ) error
+     Process func(item T) error

      Transform func(item T) T
  }
```

## Complex Type Definitions

**Variables, Maps and Slices:**
```diff
- var OnClose func(
-     err error,
- )
+ var OnClose func(err error)

- var handlers = map[string]func(
-     ctx context.Context,
-     args []string,
- ) error{
+ var handlers = map[string]func(ctx context.Context, args []string) error{
      "help": printHelp,
  }

- type Hooks []func(
-     ctx context.Context,
- ) error
+ type Hooks []func(ctx context.Context) error
```

**Channel Types:**
```diff
- func Stream(
-     ctx context.Context,
-     in <-chan Item,
-     out chan<- Result,
- ) error {
+ func Stream(ctx context.Context, in <-chan Item, out chan<- Result) error {
      // ...
  }
```

**API Handlers:**
```diff
- func CreateUser(
-     w http.ResponseWriter,
-     r *http.Request,
- ) {
+ func CreateUser(w http.ResponseWriter, r *http.Request) {
      // ...
  }

- func UpdateUser(w http.ResponseWriter, r *http.Request, id string,
-     name string, email string) {
+ func UpdateUser(w http.ResponseWriter, r *http.Request, id string, name string, email string) {
      // ...
  }
```

**Complex Order Processing:**
```diff
- func ProcessOrder(ctx context.Context, orderID string, items []Item, shippingAddress *Address, paymentMethod PaymentMethod, options ...Option) (*Order, error) {
+ func ProcessOrder(ctx context.Context, orderID string, items []Item, shippingAddress *Address,
+     paymentMethod PaymentMethod, options ...Option) (*Order, error) {
      // ...
  }
```

## Parameter Grouping (Advanced Feature)

When using `param-groups` configuration, related parameters are kept together for better semantic organization. The examples in this section use this configuration:

```yaml
line-length: 80
param-groups:
  - ["context.Context", "*sql.Tx"]
  - ["context.Context"]
```

**Database Operations (context.Context + *sql.Tx grouping):**
<!-- sigfmt -line-length=80 -param-groups=context.Context,*sql.Tx;context.Context -->
```diff
- func LongQueryFunctionWithManyArguments(
-     ctx context.Context,
-     tx *sql.Tx,
-     query string,
-     args ...interface{},
- ) error {
+ func LongQueryFunctionWithManyArguments(ctx context.Context, tx *sql.Tx,
+     query string, args ...interface{}) error {
      return nil
  }
```

**Repository Interface with Grouping:**
<!-- sigfmt -line-length=80 -param-groups=context.Context,*sql.Tx;context.Context -->
```diff
  type Repository interface {
-     Create(
-         ctx context.Context,
-         tx *sql.Tx,
-         userID int,
-         displayName string,
-         emailAddress string,
-     ) error
+     Create(ctx context.Context, tx *sql.Tx,
+         userID int, displayName string, emailAddress string) error

-     Update(
-         ctx context.Context,
-         data []byte,
-     ) error
+     Update(ctx context.Context, data []byte) error
  }
```

**Handler Functions with Grouping:**
<!-- sigfmt -line-length=80 -param-groups=context.Context,*sql.Tx;context.Context -->
```diff
  type Handler struct {
-     OnCreate func(
-         ctx context.Context,
-         tx *sql.Tx,
-         payload []byte,
-         metadata map[string]string,
-     ) error
+     OnCreate func(ctx context.Context, tx *sql.Tx,
+         payload []byte, metadata map[string]string) error

-     OnUpdate func(
-         ctx context.Context,
-         id int,
-     ) error
+     OnUpdate func(ctx context.Context, id int) error
  }
```

A group stays together as long as it fits on its line. When even the first
line is too short for it (a very long function name with a small
`line-length`), the group is wrapped like any other parameters.

## Long Signatures (Reformatting Strategy)

When a function doesn't fit on one line and isn't laid out one parameter per
line, `sigfmt` packs it: as many parameters per line as fit, with the results
on the last line:

```diff
- func ComplexCalculation(inputMatrix [][]float64, weights []float64, bias float64, activationFunc func(float64) float64, learningRate float64, epochs int, dropoutRate float64) error {
+ func ComplexCalculation(inputMatrix [][]float64, weights []float64, bias float64, activationFunc func(float64) float64,
+     learningRate float64, epochs int, dropoutRate float64) error {
      // ...
  }
```

The same function written one parameter per line is left as it is (see
[How It Works](../README.md#-how-it-works)).

## Local Structs in Functions

```diff
  func ComplexCase() {
      type LocalStruct struct {
-         Handler func(
-             ctx context.Context,
-             id string,
-         ) error
+         Handler func(ctx context.Context, id string) error

          Simple func() error

-         VeryLongHandler func(
-             parameterWithVeryLongName string,
-             anotherParameterWithVeryLongName string,
-             yetAnotherParameterWithVeryLongName string,
-         ) error
+         VeryLongHandler func(parameterWithVeryLongName string, anotherParameterWithVeryLongName string,
+             yetAnotherParameterWithVeryLongName string) error
      }
      _ = LocalStruct{}
  }
```

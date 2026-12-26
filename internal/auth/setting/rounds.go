package setting

import (
	"go/ast"
	"go/constant"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/typename"
	"github.com/mpyw/laravel-go-lint/internal/variable"
)

// roundsRefused is what (hash.Hasher).Make returns for a cost that bcrypt doesn't take
// (hash/hash.go:146-153), without the prefix "hash: ". The words are those of bcrypt's
// InvalidCostError, which TestTheWordsAreTheFrameworks holds to its source.
//
//declscope:shared(test) // held to the framework's source
const roundsRefused = "crypto/bcrypt: cost %d is outside allowed inclusive range %d..%d"

//declscope:shared(test) // held to bcrypt's source
const (
	roundsMin = 4
	roundsMax = 31
)

const (
	roundsHasher = "go.laravel.com/hash.Hasher"
)

// roundsCheck reports a call of (hash.Hasher).Make on a Hasher whose Rounds is a number
// that bcrypt doesn't take. Zero stands for the default. Code may compare a constant with a
// name before it uses it, so only a number that is written out counts.
//
//declscope:shared // Run's check of this file's settings
func roundsCheck(pass *analysis.Pass, in inspector.Cursor, call *ast.CallExpr) {
	fn := typeutil.StaticCallee(pass.TypesInfo, call)
	selector, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || fn == nil || fn.FullName() != "("+roundsHasher+").Make" || len(call.Args) != 1 {
		return
	}
	rounds, ok := roundsOf(pass.TypesInfo, in, selector.X)
	if ok && rounds != 0 && (rounds < roundsMin || rounds > roundsMax) {
		pass.ReportRangef(call, roundsRefused, rounds, roundsMin, roundsMax)
	}
}

// roundsOf returns the Rounds of the Hasher that e is certain to hold: a literal, or a
// variable of the function that is set to one where it is declared and only calls methods
// after it. in is a node of the file.
func roundsOf(info *types.Info, in inspector.Cursor, e ast.Expr) (int64, bool) {
	e = ast.Unparen(e)
	if id, ok := e.(*ast.Ident); ok {
		if e, ok = roundsHeld(info, in, id); !ok {
			return 0, false
		}
	}
	literal, ok := ast.Unparen(e).(*ast.CompositeLit)
	if !ok || !typename.Is(info.TypeOf(literal), roundsHasher) {
		return 0, false
	}
	if len(literal.Elts) == 0 {
		return 0, true
	}
	value := literal.Elts[0]
	if pair, ok := value.(*ast.KeyValueExpr); ok {
		value = pair.Value
	}

	if !variable.Literal(value) {
		return 0, false
	}

	return constant.Int64Val(constant.ToInt(info.Types[value].Value))
}

// roundsHeld returns the value that the variable named by id is declared with, when the
// function that declares it does nothing to it but call its methods.
func roundsHeld(info *types.Info, in inspector.Cursor, id *ast.Ident) (value ast.Expr, ok bool) {
	v, ok := info.Uses[id].(*types.Var)
	if !ok || v.Parent() == nil || v.Parent() == v.Pkg().Scope() {
		return nil, false
	}
	// The outermost function around the name declares the variable, or holds the one that
	// does.
	function := in
	for enclosing := range in.Enclosing((*ast.FuncDecl)(nil), (*ast.FuncLit)(nil)) {
		function = enclosing
	}
	for c := range function.Preorder((*ast.Ident)(nil)) {
		other := c.Node().(*ast.Ident)
		switch {
		case info.Defs[other] == v:
			switch parent := c.Parent().Node().(type) {
			case *ast.AssignStmt:
				if len(parent.Lhs) == len(parent.Rhs) {
					_, i := c.ParentEdge()
					value = parent.Rhs[i]
				}
			case *ast.ValueSpec:
				if len(parent.Names) == len(parent.Values) {
					_, i := c.ParentEdge()
					value = parent.Values[i]
				}
			}
		case info.Uses[other] == v:
			selector, ok := c.Parent().Node().(*ast.SelectorExpr)
			if !ok || info.Selections[selector].Kind() != types.MethodVal {
				return nil, false
			}
		}
	}

	return value, value != nil
}

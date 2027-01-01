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
// (hash/hash.go:246-253), without the prefix "hash: ". The words are those of bcrypt's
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
	roundsDriver = "go.laravel.com/hash.Bcrypt"
)

// roundsCheck reports a call of (hash.Hasher).Make on a Hasher of bcrypt whose Rounds is a
// number that bcrypt doesn't take. Make doesn't read those of another driver. Zero stands
// for the default. Code may compare a constant with a name before it uses it, so only a
// number that is written out counts.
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

// roundsOf returns the Rounds of the Hasher that e is certain to hold, when its Driver is
// certain to be bcrypt: a literal, or a variable of the function that is set to one where it
// is declared and only calls methods after it. in is a node of the file.
func roundsOf(info *types.Info, in inspector.Cursor, e ast.Expr) (int64, bool) {
	e = ast.Unparen(e)
	if id, ok := e.(*ast.Ident); ok {
		e, ok = variable.Start(info, in, id, func(s *types.Selection) bool { return s.Kind() == types.MethodVal })
		if !ok || e == nil {
			return 0, false
		}
	}
	literal, ok := ast.Unparen(e).(*ast.CompositeLit)
	if !ok || !typename.Is(info.TypeOf(literal), roundsHasher) {
		return 0, false
	}
	rounds := int64(0)
	for i, value := range literal.Elts {
		field := info.TypeOf(literal).Underlying().(*types.Struct).Field(i).Name()
		if pair, ok := value.(*ast.KeyValueExpr); ok {
			field, value = pair.Key.(*ast.Ident).Name, pair.Value
		}
		switch field {
		case "Driver":
			if !roundsAreRead(info, value) {
				return 0, false
			}
		case "Rounds":
			if !variable.Literal(value) {
				return 0, false
			}
			// The compiler refuses a number that an int can't hold.
			rounds, _ = constant.Int64Val(constant.ToInt(info.Types[value].Value))
		}
	}

	return rounds, true
}

// roundsAreRead reports whether driver, the Driver of a Hasher, is certain to be bcrypt, which
// an empty one stands for (hash/hash.go:188).
func roundsAreRead(info *types.Info, driver ast.Expr) bool {
	if variable.Literal(driver) {
		name := constant.StringVal(info.Types[driver].Value)

		return name == "" || name == "bcrypt"
	}
	selector, ok := ast.Unparen(driver).(*ast.SelectorExpr)
	if !ok {
		return false
	}
	named, ok := info.Uses[selector.Sel].(*types.Const)

	return ok && named.Pkg().Path()+"."+named.Name() == roundsDriver
}

package argument

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

const boundsRules = "go.laravel.com/validation/rule."

// boundsDigits says why no value passes a rule that counts digits, of which
// there is at least one (validation/rule/text.go:302).
const boundsDigits = "it takes at least one digit"

// Bounds returns our words for call, a call of the function of that full name,
// when its constant arguments let no value pass, or "" otherwise.
func Bounds(info *types.Info, function string, call *ast.CallExpr) string {
	values := make([]constant.Value, len(call.Args))
	for i, arg := range call.Args {
		if values[i] = info.Types[arg].Value; values[i] == nil {
			return ""
		}
	}
	below := func(v constant.Value, n int64) bool { return constant.Compare(v, token.LSS, constant.MakeInt64(n)) }
	var name, reason string
	switch function {
	case boundsRules + "Between", boundsRules + "DigitsBetween", boundsRules + "DecimalBetween":
		low, high := values[0], values[1]
		switch {
		case function != boundsRules+"Between" && below(high, 0), function == boundsRules+"DigitsBetween" && below(high, 1):
			if name, reason = "DigitsBetween", boundsDigits; function == boundsRules+"DecimalBetween" {
				name, reason = "DecimalBetween", "no number has fewer than zero decimal places"
			}
		case constant.Compare(low, token.GTR, high):
			// A max of 0 may be meant as none, and swapping the two would then let in
			// what the min keeps out.
			fix := ""
			if constant.Sign(high) > 0 {
				fix = ": swap them"
			}

			return fmt.Sprintf("rule.%s fails for every value, since its min, %s, is more than its max, %s%s", function[len(boundsRules):], low, high, fix)
		}
	case boundsRules + "Digits", boundsRules + "MaxDigits":
		if below(values[0], 1) {
			name, reason = function[len(boundsRules):], boundsDigits
		}
	case boundsRules + "Decimal":
		if below(values[0], 0) {
			name, reason = "Decimal", "no number has fewer than zero decimal places"
		}
	case boundsRules + "MultipleOf":
		if constant.Sign(values[0]) == 0 {
			name, reason = "MultipleOf", "no number is a multiple of 0"
		}
	case boundsRules + "UUIDVersion":
		if below(values[0], 0) || constant.Compare(values[0], token.GTR, constant.MakeInt64(15)) {
			name, reason = "UUIDVersion", "the version of a UUID is from 0 to 15"
		}
	}
	if name == "" {
		return ""
	}

	return fmt.Sprintf("rule.%s fails for every value: %s", name, reason)
}

// PasswordBounds returns our words for e, a chain of method calls that starts at
// rule.Password, when no password is long enough and short enough, or "" when it
// isn't known to be so. Once a method such as Max is called, the rule has a
// minimum of 8 unless Min gives another (validation/rule/password.go:122). The fix is a
// longer maximum, since a shorter minimum would let weaker passwords pass.
func PasswordBounds(info *types.Info, e ast.Expr) string {
	limits := map[string]int64{}
	for {
		call, ok := ast.Unparen(e).(*ast.CallExpr)
		if !ok {
			break
		}
		sel := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if name := sel.Sel.Name; name == "Min" || name == "Max" {
			// The method called last decides, which is the first met here.
			if _, decided := limits[name]; !decided {
				value := info.Types[call.Args[0]].Value
				if value == nil {
					return ""
				}
				limits[name], _ = constant.Int64Val(constant.ToInt(value))
			}
		}
		e = sel.X
	}
	minimum, least := limits["Min"]
	if !least {
		minimum = 8
	}
	maximum := limits["Max"]
	switch {
	case maximum <= 0 || maximum >= minimum:
		return ""
	case least:
		return fmt.Sprintf("rule.Password fails for every value, since it needs at least %d characters and allows at most %d: call Max with %d or more", minimum, maximum, minimum)
	}

	return fmt.Sprintf("rule.Password fails for every value, since it needs at least 8 characters without Min, and Max allows at most %d: call Max with 8 or more", maximum)
}

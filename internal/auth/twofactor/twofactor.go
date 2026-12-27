// Package twofactor checks the user types that set up two-factor authentication: the two
// methods that auth asks a user for, and the column that auth.ModelUsers keeps their
// credentials in. Line numbers are those of go.laravel.com v0.7.0.
package twofactor

import (
	"go/types"
	"reflect"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
	"github.com/mpyw/laravel-go-lint/internal/testfile"
	"github.com/mpyw/laravel-go-lint/internal/typename"
)

// methods are those of auth.TwoFactorAuthenticatable (auth/users.go:318), with their
// signatures as jobtype writes them. users are those of auth.Authenticatable.
var (
	methods = map[string]string{
		"TwoFactorCredentials": "() *go.laravel.com/auth.TwoFactorCredentials",
		"TwoFactorAccount":     "() string",
	}
	users = map[string]string{
		"AuthIdentifier":    "() string",
		"AuthPassword":      "() string",
		"AuthRememberToken": "() string",
	}
)

// has reports whether the method set of t has all of the methods.
func has(t types.Type, all map[string]string) bool {
	for name, signature := range all {
		if jobtype.Signature(t, name) != signature {
			return false
		}
	}

	return true
}

// pointed reports whether t is a user type that has the two methods only with those of its
// pointer. auth asks a value for both (auth/two_factor.go:546, :558), so one of them on the
// pointer is as bad as two.
func pointed(t types.Type) bool {
	return has(t, users) && has(types.NewPointer(t), methods) && !has(t, methods)
}

// Run reports each method for two-factor authentication that a user type of the package has
// only on its pointer, at the method, or at the type when another package declares it.
func Run(pass *analysis.Pass) {
	tests := testfile.Of(pass)
	said := map[types.Object]bool{}
	for _, name := range pass.Pkg.Scope().Names() {
		user, ok := pass.Pkg.Scope().Lookup(name).(*types.TypeName)
		if !ok || user.IsAlias() || tests.Has(user.Pos()) || !pointed(user.Type()) {
			continue
		}
		for _, name := range []string{"TwoFactorCredentials", "TwoFactorAccount"} {
			if jobtype.Signature(user.Type(), name) != "" {
				continue
			}
			method := jobtype.Method(types.NewPointer(user.Type()), name)
			// A type that embeds another user type has the report of that one.
			declarer := jobtype.Declarer(method).(*types.Named)
			if said[method.Origin()] || tests.Has(method.Pos()) || declarer.Obj() != user && pointed(declarer) {
				continue
			}
			said[method.Origin()] = true
			at := method.Pos()
			if method.Pkg() != pass.Pkg {
				at = user.Pos()
			}
			pass.Reportf(at, "%s", jobtype.Because(
				"auth.EnableTwoFactor fails for "+typename.WithArticle(jobtype.Text(user.Type()))+", and its logins never ask for a code, since "+jobtype.PointerReceiver(name, "user"),
				jobtype.Fix(pass, user.Type(), name, jobtype.Source(name, methods[name]), "the method", "give %s a value receiver"),
			))
		}
	}
}

// Column gives the error of (auth.ModelUsers).UpdateTwoFactor for a user type without a field
// for the column two_factor (auth/users.go:182), and what a hint may say, or "". It is known
// only for a type that has the two methods, and whose rows reader can read.
func Column(pass *analysis.Pass, reader *schema.Reader, user types.Type) (words, advice string) {
	m := reader.Read(user)
	if m == nil || !m.Usable() || m.JoinRow || !has(user, methods) || declares(user.Underlying().(*types.Struct)) {
		return "", ""
	}
	if hint.Editable(pass, user) {
		advice = "declare a field TwoFactor *crypt.Encrypted[auth.TwoFactorCredentials] with the tag json:\"-\""
		if m.HasColumn("two_factor") {
			advice = "move the field out of the embedded struct: auth doesn't look into one"
		} else if kept := keeps(user.Underlying().(*types.Struct)); kept != "" {
			advice = "give its field " + kept + " the tag db:\"two_factor\""
		}
	}

	return schema.TypeWords("%s needs a two_factor column", user), advice
}

// declares reports whether t has a field for the column, as hasTwoFactorColumn does, which
// doesn't look into the structs that t embeds (auth/users.go:226-240).
func declares(t *types.Struct) bool {
	for i := range t.NumFields() {
		column, _, _ := strings.Cut(reflect.StructTag(t.Tag(i)).Get("db"), ",")
		if column == "two_factor" || column == "" && t.Field(i).Name() == "TwoFactor" {
			return true
		}
	}

	return false
}

// keeps gives the name of the field of t that holds credentials as the column does, or "".
func keeps(t *types.Struct) string {
	for field := range t.Fields() {
		if field.Exported() && typename.Whole(field.Type()) == "*(go.laravel.com/crypt.Encrypted,(go.laravel.com/auth.TwoFactorCredentials))" {
			return field.Name()
		}
	}

	return ""
}

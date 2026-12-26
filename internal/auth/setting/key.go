package setting

import (
	"encoding/base64"
	"fmt"
	"go/ast"
	"go/constant"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/variable"
)

// The framework's words (crypt/crypt.go:82, :158, :179, :212, and :218), without the prefix
// "crypt: ", which TestTheWordsAreTheFrameworks holds to its source. No report has a key in
// it: of one, the framework says its length alone.
//
//declscope:shared(test) // held to the framework's source
const (
	keyCipher   = "the cipher %q isn't supported; supported ciphers are aes-128-cbc, aes-256-cbc, aes-128-gcm, and aes-256-gcm"
	keyMissing  = "no application encryption key has been specified; run `go run . key:generate` to create one"
	keyPrevious = "key %d of APP_PREVIOUS_KEYS isn't a valid %s key; list previous keys as they were set in APP_KEY, with their base64: prefix"
	keyBase64   = "the application encryption key isn't valid base64"
	keySize     = "the application encryption key is %d bytes, but %s needs %d; run `go run . key:generate --force` to replace it"
)

// The words are those of the application's key, so these follow them.
const (
	keyHint         = "this is the key of the call, not APP_KEY"
	keyPreviousHint = "this is a key of the call, not of APP_PREVIOUS_KEYS"
)

// keyCiphers are the framework's ciphers, by their values (crypt/crypt.go:57-75, :103-109).
//
//declscope:shared(test) // held to the framework's source
var keyCiphers = []struct {
	name string
	size int
}{{"aes-256-cbc", 32}, {"aes-128-cbc", 16}, {"aes-256-gcm", 32}, {"aes-128-gcm", 16}}

// keyCheck reports a call of crypt.ParseCipher or crypt.New with a constant that it
// refuses.
//
//declscope:shared // Run's check of this file's settings
func keyCheck(pass *analysis.Pass, call *ast.CallExpr) {
	fn := typeutil.StaticCallee(pass.TypesInfo, call)
	// A call of several results may give every argument.
	if fn == nil || len(call.Args) == 0 {
		return
	}
	switch fn.FullName() {
	case "go.laravel.com/crypt.ParseCipher":
		name, ok := keyText(pass, call.Args[0])
		if ok && !keyMayBeSecret(name) && !slices.ContainsFunc(keyCiphers, func(c struct {
			name string
			size int
		}) bool {
			return strings.EqualFold(c.name, name)
		}) {
			pass.ReportRangef(call.Args[0], keyCipher, name)
		}
	case "go.laravel.com/crypt.New":
		if len(call.Args) >= 2 {
			keyOfNew(pass, call)
		}
	}
}

// keyOfNew reports the first key of a call of crypt.New that it refuses (crypt/crypt.go:156-181).
func keyOfNew(pass *analysis.Pass, call *ast.CallExpr) {
	key, ok := keyText(pass, call.Args[0])
	if !ok {
		return
	}
	// The name of a cipher and the length of its key, both zero for one that the call
	// doesn't show.
	name, size := "", 0
	if value := pass.TypesInfo.Types[call.Args[1]].Value; value != nil {
		if i, exact := constant.Int64Val(value); exact && i >= 0 && i < int64(len(keyCiphers)) {
			name, size = strings.ToUpper(keyCiphers[i].name), keyCiphers[i].size
		}
	}
	if key == "" {
		pass.ReportRangef(call.Args[0], "%s", hint.Add(keyMissing, keyHint))

		return
	}
	switch length, ok := keyLength(key); {
	case !ok:
		pass.ReportRangef(call.Args[0], "%s", hint.Add(keyBase64, keyHint))

		return
	case size == 0:
		return
	case length != size:
		pass.ReportRangef(call.Args[0], "%s", hint.Add(fmt.Sprintf(keySize, length, name, size), keyHint))

		return
	}
	if call.Ellipsis.IsValid() {
		return
	}
	for i, argument := range call.Args[2:] {
		previous, ok := keyText(pass, argument)
		if !ok {
			// It may be refused first, with another number.
			return
		}
		if length, ok := keyLength(previous); !ok || length != size {
			pass.ReportRangef(argument, "%s", hint.Add(fmt.Sprintf(keyPrevious, i+1, name), keyPreviousHint))

			return
		}
	}
}

// keyText returns the constant string that e is. An empty one counts only when it is written
// out: code compares a named one with "" before it uses it.
func keyText(pass *analysis.Pass, e ast.Expr) (string, bool) {
	value := pass.TypesInfo.Types[e].Value
	if value == nil || value.Kind() != constant.String {
		return "", false
	}

	text := constant.StringVal(value)

	return text, text != "" || variable.Literal(e)
}

// keyLength returns the number of bytes of a key, or false for one that isn't valid base64
// (crypt/crypt.go:206-215).
func keyLength(key string) (int, bool) {
	encoded, ok := strings.CutPrefix(key, "base64:")
	if !ok {
		return len(key), true
	}
	decoded, err := base64.StdEncoding.DecodeString(encoded)

	return len(decoded), err == nil
}

// keyMayBeSecret reports whether a text given as a cipher's name may be a key that was put
// there by mistake, which a report must not show.
func keyMayBeSecret(name string) bool {
	return strings.HasPrefix(name, "base64:") || len(name) == 16 || len(name) >= 24
}

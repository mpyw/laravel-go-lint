package setting

import (
	"go/ast"
	"go/constant"
	"go/types"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// TestTheWordsAreTheFrameworks holds the words, the rounds, and the ciphers to the source of
// the framework's hash and crypt and of bcrypt.
func TestTheWordsAreTheFrameworks(t *testing.T) {
	root := framework.Root(t)
	crypt, hash := root.Imports["go.laravel.com/crypt"], root.Imports["go.laravel.com/hash"]
	bcrypt := hash.Imports["golang.org/x/crypto/bcrypt"]
	texts := settingTexts(crypt)
	for _, words := range []string{keyCipher, keyMissing, keyPrevious, keyBase64, keySize} {
		if !slices.Contains(texts, "crypt: "+words) {
			t.Errorf("crypt doesn't say %q", words)
		}
	}
	if !slices.Contains(settingTexts(bcrypt), roundsRefused) {
		t.Errorf("bcrypt doesn't say %q", roundsRefused)
	}
	for name, want := range map[string]int64{"MinCost": roundsMin, "MaxCost": roundsMax} {
		if got := bcrypt.Types.Scope().Lookup(name).(*types.Const).Val(); got.String() != constant.MakeInt64(want).String() {
			t.Errorf("bcrypt.%s is %s", name, got)
		}
	}
	for i, name := range []string{"AES256CBC", "AES128CBC", "AES256GCM", "AES128GCM"} {
		value, _ := constant.Int64Val(crypt.Types.Scope().Lookup(name).(*types.Const).Val())
		c := keyCiphers[i]
		if value != int64(i) || !strings.EqualFold(strings.ReplaceAll(c.name, "-", ""), name) || !slices.Contains(texts, c.name) || (c.size == 16) != strings.HasPrefix(name, "AES128") {
			t.Errorf("crypt's %s is %d, not %v", name, value, c)
		}
	}
}

// settingTexts are the constant strings that a package's source writes.
func settingTexts(p *packages.Package) (texts []string) {
	for _, file := range p.Syntax {
		ast.Inspect(file, func(n ast.Node) bool {
			if literal, ok := n.(*ast.BasicLit); ok {
				if value := p.TypesInfo.Types[literal].Value; value != nil && value.Kind() == constant.String {
					texts = append(texts, constant.StringVal(value))
				}
			}

			return true
		})
	}

	return texts
}

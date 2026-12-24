package channel

import (
	"go/ast"
	"go/constant"
	"go/types"
	"slices"
	"strings"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/framework"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
)

// TestChannelsAreTheFrameworks holds Mail and Listed to the framework's source: they
// are what it gives each of its calls of notification.NewChannel.
func TestChannelsAreTheFrameworks(t *testing.T) {
	var got []Channel
	for _, pkg := range framework.All(t) {
		for id, instance := range pkg.TypesInfo.Instances {
			if fn, ok := pkg.TypesInfo.Uses[id].(*types.Func); !ok || fn.FullName() != Notification+".NewChannel" {
				continue
			}
			notifiable := instance.TypeArgs.At(0)
			c := Channel{
				Message:    jobtype.Spell(instance.TypeArgs.At(2)),
				Notifiable: schema.TypeString(notifiable),
				Method:     notifiable.Underlying().(*types.Interface).Method(0).Name(),
				Route:      jobtype.Spell(instance.TypeArgs.At(1)),
			}
			for _, f := range pkg.Syntax {
				ast.Inspect(f, func(n ast.Node) bool {
					// The name is the first argument of the call around id.
					if call, ok := n.(*ast.CallExpr); ok && call.Fun.End() == id.End() {
						c.Name = constant.StringVal(pkg.TypesInfo.Types[call.Args[0]].Value)
					}

					return true
				})
			}
			if c.Name == Mail.Name {
				// The notifier makes the message of an email itself, and doesn't
				// look its channel up by it.
				c.Message = ""
			}
			got = append(got, c)
		}
	}
	want := append([]Channel{Mail}, Listed...)
	for _, channels := range [][]Channel{got, want} {
		slices.SortFunc(channels, func(a, b Channel) int { return strings.Compare(a.Name, b.Name) })
	}
	if !slices.Equal(got, want) {
		t.Errorf("the framework makes the channels %+v, but the list is %+v", got, want)
	}
}

// TestListedAreRegistered holds Listed to laravel.New: its literal of channels has
// the Channel of each package there.
func TestListedAreRegistered(t *testing.T) {
	var got []string
	for _, f := range framework.Root(t).Syntax {
		ast.Inspect(f, func(n ast.Node) bool {
			lit, ok := n.(*ast.CompositeLit)
			if !ok || lit.Type == nil || types.ExprString(lit.Type) != "[]notification.Channel" {
				return true
			}
			for _, elt := range lit.Elts {
				name, _, _ := strings.Cut(types.ExprString(elt), ".Channel")
				got = append(got, name)
			}

			return true
		})
	}
	var want []string
	for _, c := range Listed {
		want = append(want, c.Name)
	}
	if !slices.Equal(got, want) {
		t.Errorf("laravel.New registers the channels of %v, but the list is %v", got, want)
	}
}

package framework

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"runtime"
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"
)

// fatal records the message of a Fatal and ends the goroutine, as
// testing.T does.
type fatal struct {
	testing.TB
	msg string
}

func (*fatal) Helper() {}

func (f *fatal) Fatal(args ...any) {
	f.msg = fmt.Sprint(args...)
	runtime.Goexit()
}

func (f *fatal) Fatalf(format string, args ...any) {
	f.msg = fmt.Sprintf(format, args...)
	runtime.Goexit()
}

// fails returns the message use fails with, or "" when it doesn't.
func fails(use func(testing.TB)) string {
	f := &fatal{}
	done := make(chan struct{})
	go func() {
		defer close(done)
		use(f)
	}()
	<-done

	return f.msg
}

func TestModelFailsWhenTheFrameworkDoesntLoad(t *testing.T) {
	if msg := fails(func(t testing.TB) {
		model(t, func() ([]*packages.Package, error) { return nil, errors.New("no go command") })
	}); msg != "no go command" {
		t.Errorf("a failed load gives %q", msg)
	}
	pkgs, err := loadFrom(t.TempDir(), "go.laravel.com/model")
	if err != nil {
		t.Fatal(err)
	}
	if msg := fails(func(t testing.TB) {
		model(t, func() ([]*packages.Package, error) { return pkgs, nil })
	}); !strings.HasPrefix(msg, "loading go.laravel.com/model: ") {
		t.Errorf("loading outside a module that requires the framework gives %q", msg)
	}
}

func TestStringMapFailsOnAnotherShape(t *testing.T) {
	f, err := parser.ParseFile(token.NewFileSet(), "x.go", `package model
func f() {}
var declared map[string]string
var number = 1
var list = []string{"a"}
var keyed = map[string]int{"a": 1}
var ok = map[string]string{"a": "b"}
`, 0)
	if err != nil {
		t.Fatal(err)
	}
	files := []*ast.File{f}
	for name, want := range map[string]string{
		"missing":  "the model package declares no variable missing",
		"declared": "the model package declares no variable declared",
		"number":   "number isn't a map literal",
		"list":     "list has an element without a key",
		"keyed":    "keyed holds a key or a value that isn't a string literal",
	} {
		if msg := fails(func(t testing.TB) { stringMap(t, files, name) }); msg != want {
			t.Errorf("%s gives %q, want %q", name, msg, want)
		}
	}
	if got := stringMap(t, files, "ok"); len(got) != 1 || got["a"] != "b" {
		t.Errorf("ok gives %v", got)
	}
}

// Package rewrite makes many edits of a package at once, and leaves out those that
// it doesn't compile with.
package rewrite

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"go/types"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/tools/go/packages"
)

// A Rewrite is a package on its way to a variant: its source, and the edits of
// one change, in groups. The edits of a group stand or fall together.
type Rewrite struct {
	*packages.Package
	importer types.ImporterFrom
	files    []*source
	groups   []group

	// Site counts the places that a change has rewritten, for a change that
	// gives each place another form.
	Site int
}

// A source is a file of the package.
type source struct {
	syntax  *ast.File
	tokens  *token.File
	name    string
	text    string
	imports map[string]string // the names of the packages that spell added
	unused  []int             // the offsets of the imports that the edits leave unused
	edits   []edit
}

// An edit replaces the text of a file between two offsets.
type edit struct {
	from, to int
	text     string
	closes   bool // it comes after the text before it, as a parenthesis does
	group    int
}

// A group spans the node that it rewrites.
type group struct {
	file     *source
	from, to int
	dropped  bool
}

// New starts to rewrite a package, which importer has the imports of.
func New(pkg *packages.Package, importer Importer) (*Rewrite, error) {
	r := &Rewrite{Package: pkg, importer: importer}
	for _, f := range pkg.Syntax {
		tokens := pkg.Fset.File(f.FileStart)
		text, err := os.ReadFile(tokens.Name())
		if err != nil {
			return nil, err
		}
		r.files = append(r.files, &source{syntax: f, tokens: tokens, name: tokens.Name(), text: string(text)})
	}

	return r, nil
}

// Restart drops the edits, for the next change.
func (r *Rewrite) Restart() {
	r.groups, r.Site = nil, 0
	for _, f := range r.files {
		f.imports, f.unused, f.edits = map[string]string{}, nil, nil
	}
}

// File is the file of a node.
func (r *Rewrite) File(n ast.Node) *ast.File { return r.fileOf(n).syntax }

func (r *Rewrite) fileOf(n ast.Node) *source {
	i := slices.IndexFunc(r.files, func(f *source) bool { return f.syntax.FileStart <= n.Pos() && n.Pos() <= f.syntax.FileEnd })

	return r.files[i]
}

// Begin starts the group of a node.
func (r *Rewrite) Begin(n ast.Node) {
	f := r.fileOf(n)
	r.groups = append(r.groups, group{file: f, from: f.tokens.Offset(n.Pos()), to: f.tokens.Offset(n.End())})
	r.Site++
}

// Kept says whether the last Check kept the group that Begin started as the i-th,
// from 0, since the package compiles with it.
func (r *Rewrite) Kept(i int) bool { return !r.groups[i].dropped }

func (r *Rewrite) add(at ast.Node, from, to token.Pos, text string, closes bool) {
	f := r.fileOf(at)
	f.edits = append(f.edits, edit{f.tokens.Offset(from), f.tokens.Offset(to), text, closes, len(r.groups) - 1})
}

// Dropped are the places of the groups that the last Check left out, since the package
// doesn't compile with them.
func (r *Rewrite) Dropped() []token.Position {
	var places []token.Position
	for _, g := range r.groups {
		if g.dropped {
			places = append(places, g.file.tokens.Position(g.file.tokens.Pos(g.from)))
		}
	}

	return places
}

// Before puts text in front of a node.
func (r *Rewrite) Before(n ast.Node, text string) { r.add(n, n.Pos(), n.Pos(), text, false) }

// After puts text behind a node.
func (r *Rewrite) After(n ast.Node, text string) { r.add(n, n.End(), n.End(), text, true) }

// Replace writes text for a node.
func (r *Rewrite) Replace(n ast.Node, text string) {
	r.add(n, n.Pos(), n.End(), text, false)
}

// Swap writes text for a part of a node.
func (r *Rewrite) Swap(at ast.Node, from, to token.Pos, text string) {
	r.add(at, from, to, text, false)
}

// Declare adds a declaration at the end of the file of a node.
func (r *Rewrite) Declare(at ast.Node, text string) {
	end := r.fileOf(at).syntax.FileEnd
	r.add(at, end, end, "\n"+text+"\n", false)
}

// Text is the source of a node.
func (r *Rewrite) Text(n ast.Node) string {
	f := r.fileOf(n)

	return f.text[f.tokens.Offset(n.Pos()):f.tokens.Offset(n.End())]
}

// Spell writes a type as the file of a node can, with imports of its own.
func (r *Rewrite) Spell(at ast.Node, t types.Type) string {
	f := r.fileOf(at)

	return types.TypeString(types.Default(t), func(p *types.Package) string {
		if p == r.Types {
			return ""
		}
		if f.imports[p.Path()] == "" {
			f.imports[p.Path()] = fmt.Sprintf("odd%s%d", p.Name(), len(f.imports))
		}

		return f.imports[p.Path()]
	})
}

// SpellAll writes types with a comma between them.
func (r *Rewrite) SpellAll(at ast.Node, ts []types.Type) string {
	names := make([]string, len(ts))
	for i, t := range ts {
		names[i] = r.Spell(at, t)
	}

	return strings.Join(names, ", ")
}

// A stretch says where a part of the written text comes from: the offset in
// the old text, or the group whose edit wrote it.
type stretch struct{ at, old, group int }

// write applies the edits of the groups that are left.
func (r *Rewrite) write(f *source) (string, []stretch) {
	edits := slices.Clone(f.edits)
	// Of the edits at one offset, those that close come first, the inner ones
	// Before the outer ones. The outer node comes first in f.edits.
	slices.Reverse(edits)
	closing := slices.DeleteFunc(slices.Clone(edits), func(e edit) bool { return !e.closes })
	opening := slices.DeleteFunc(slices.Clone(f.edits), func(e edit) bool { return e.closes })
	edits = nil
	for _, spec := range f.syntax.Imports {
		if from := f.tokens.Offset(spec.Pos()); slices.Contains(f.unused, from) {
			edits = append(edits, edit{from: from, to: f.tokens.Offset(spec.Path.Pos()), text: "_ ", group: -1})
		}
	}
	edits = slices.Concat(edits, closing, opening)
	slices.SortStableFunc(edits, func(a, b edit) int { return cmp.Compare(a.from, b.from) })

	var b strings.Builder
	var from []stretch
	at := 0
	copyTo := func(to int) {
		from = append(from, stretch{b.Len(), at, -1})
		b.WriteString(f.text[at:to])
		at = to
	}
	copyTo(f.tokens.Offset(f.syntax.Name.End()))
	from = append(from, stretch{b.Len(), at, -1})
	for _, path := range slices.Sorted(maps.Keys(f.imports)) {
		fmt.Fprintf(&b, "; import %s %q", f.imports[path], path)
	}
	for _, e := range edits {
		if e.group >= 0 && r.groups[e.group].dropped || e.from < at {
			continue
		}
		copyTo(e.from)
		from = append(from, stretch{b.Len(), e.from, e.group})
		b.WriteString(e.text)
		at = e.to
	}
	copyTo(len(f.text))

	return b.String(), from
}

// A written file is one of a variant.
type written struct {
	*source
	text string
	from []stretch
}

// Check type-checks the package with the edits, without the groups that don't
// compile. It gives nil when nothing is left of the change.
func (r *Rewrite) Check(name string) *Variant {
	for range 30 {
		left := slices.ContainsFunc(r.groups, func(g group) bool { return !g.dropped })
		if !left {
			return nil
		}
		v, errs := r.compile(name)
		if len(errs) == 0 {
			return v
		}
		dropped := false
		for _, e := range errs {
			dropped = r.drop(e) || dropped
		}
		if !dropped {
			return nil
		}
	}

	return nil
}

// Together type-checks the packages with their edits, each with the variants of those that
// it imports, so that an analyzer learns of a package from its variant. A package that
// compiles with none of its edits has a variant without them. A variant is nil when its
// package doesn't compile even so.
func Together(rewrites []*Rewrite, name string) []*Variant {
	at := map[*packages.Package]int{}
	roots := make([]*packages.Package, len(rewrites))
	for i, r := range rewrites {
		at[r.Package], roots[i] = i, r.Package
	}
	variants := make([]*Variant, len(rewrites))
	made := Importer{}
	packages.Visit(roots, nil, func(p *packages.Package) {
		i, ok := at[p]
		if !ok {
			return
		}
		r := rewrites[i]
		loaded := r.importer
		defer func() { r.importer = loaded }()
		r.importer = over{loaded, made}
		v := r.Check(name)
		if v == nil {
			for i := range r.groups {
				r.groups[i].dropped = true
			}
			v, _ = r.compile(name)
		}
		if v == nil {
			return
		}
		v.Imports = maps.Clone(p.Imports)
		for path, imported := range p.Imports {
			if j, ok := at[imported]; ok && variants[j] != nil {
				v.Imports[path] = variants[j].Package
			}
		}
		variants[i], made[p.PkgPath] = v, v.Types
	})

	return variants
}

// over gives the packages of made, and the others as they were loaded.
type over struct {
	types.ImporterFrom
	made Importer
}

// ImportFrom gives a package, whichever directory asks for it.
func (o over) ImportFrom(path, dir string, mode types.ImportMode) (*types.Package, error) {
	if p := o.made[path]; p != nil {
		return p, nil
	}

	return o.ImporterFrom.ImportFrom(path, dir, mode)
}

// A failure is an error at an offset of a written file.
type failure struct {
	file    *written
	offset  int
	message string
}

func (r *Rewrite) compile(name string) (*Variant, []failure) {
	v := &Variant{Change: name, Files: map[string]string{}}
	pkg := *r.Package
	pkg.Syntax, pkg.CompiledGoFiles = nil, nil
	files := map[string]*written{}
	var errs []failure
	fail := func(at token.Position, message string) {
		if f := files[at.Filename]; f != nil {
			errs = append(errs, failure{f, at.Offset, message})
		}
	}
	for _, f := range r.files {
		text, from := r.write(f)
		files[f.name] = &written{f, text, from}
		v.Files[f.name] = text
		syntax, err := parser.ParseFile(r.Fset, f.name, text, parser.ParseComments|parser.SkipObjectResolution|parser.AllErrors)
		if list, ok := err.(scanner.ErrorList); ok {
			for _, e := range list {
				fail(e.Pos, e.Msg)
			}
		}
		pkg.Syntax = append(pkg.Syntax, syntax)
	}
	if len(errs) > 0 {
		return nil, errs
	}
	added, err := parser.ParseFile(r.Fset, "oddcode.go", "package "+r.Name+"\n"+helpers, parser.SkipObjectResolution)
	if err != nil {
		panic(err)
	}
	pkg.Syntax = append(pkg.Syntax, added)
	pkg.TypesInfo = &types.Info{
		Types:        map[ast.Expr]types.TypeAndValue{},
		Instances:    map[*ast.Ident]types.Instance{},
		Defs:         map[*ast.Ident]types.Object{},
		Uses:         map[*ast.Ident]types.Object{},
		Implicits:    map[ast.Node]types.Object{},
		Selections:   map[*ast.SelectorExpr]*types.Selection{},
		Scopes:       map[ast.Node]*types.Scope{},
		FileVersions: map[*ast.File]string{},
	}
	config := types.Config{
		Importer: r.importer,
		Sizes:    r.TypesSizes,
		Error: func(err error) {
			e := err.(types.Error)
			if e.Soft && strings.Contains(e.Msg, "declared and not used") {
				// The types are all there, so an analyzer reads it as any code.
				v.Unused = true
				return
			}
			fail(r.Fset.Position(e.Pos), e.Msg)
		},
	}
	// The errors are those that Error is given.
	pkg.Types, _ = config.Check(r.PkgPath, r.Fset, pkg.Syntax, pkg.TypesInfo)
	v.Package = &pkg
	if len(errs) > 0 {
		return nil, errs
	}

	return v, nil
}

// drop drops the group that an error is about, or leaves out an import that is
// unused. It says whether it found something to drop.
func (r *Rewrite) drop(e failure) bool {
	i, _ := slices.BinarySearchFunc(e.file.from, e.offset, func(s stretch, offset int) int {
		if s.at <= offset {
			return -1
		}

		return 1
	})
	s := e.file.from[max(i-1, 0)]
	old := s.old + e.offset - s.at
	if s.group >= 0 {
		r.groups[s.group].dropped = true
		return true
	}
	if strings.Contains(e.message, "and not used") {
		for path, name := range e.file.imports {
			if strings.Contains(e.message, "imported as "+name+" and") {
				delete(e.file.imports, path)
				return true
			}
		}
		if slices.Contains(e.file.unused, old) {
			return false
		}
		e.file.unused = append(e.file.unused, old)
		return true
	}
	// The smallest group around the error.
	best := -1
	for i, g := range r.groups {
		if !g.dropped && g.file == e.file.source && g.from <= old && old <= g.to && (best < 0 || g.to-g.from < r.groups[best].to-r.groups[best].from) {
			best = i
		}
	}
	if best >= 0 {
		r.groups[best].dropped = true
		return true
	}
	// The error is about a change somewhere else, of an import or of something
	// that the error, or else its line, names.
	for _, spec := range e.file.syntax.Imports {
		at := slices.Index(e.file.unused, e.file.tokens.Offset(spec.Pos()))
		if at >= 0 && strings.HasPrefix(e.message, "undefined: "+r.TypesInfo.PkgNameOf(spec).Name()) {
			e.file.unused = slices.Delete(e.file.unused, at, at+1)
			return true
		}
	}
	line, _, _ := strings.Cut(e.file.source.text[strings.LastIndex(e.file.source.text[:old], "\n")+1:], "\n")
	for _, text := range []string{e.message, line} {
		words := identifier.FindAllString(text, -1)
		found := false
		for i, g := range r.groups {
			if !g.dropped && slices.ContainsFunc(g.file.owners(g.from), func(name string) bool { return slices.Contains(words, name) }) {
				r.groups[i].dropped, found = true, true
			}
		}
		if found {
			return true
		}
	}

	return false
}

var identifier = regexp.MustCompile(`\w+`)

// owners are the names of the function, its receiver, and the type, that an
// offset is in.
func (f *source) owners(offset int) (names []string) {
	for _, decl := range f.syntax.Decls {
		if offset < f.tokens.Offset(decl.Pos()) || f.tokens.Offset(decl.End()) < offset {
			continue
		}
		switch decl := decl.(type) {
		case *ast.FuncDecl:
			names = append(names, decl.Name.Name)
			if decl.Recv != nil {
				names = append(names, identifier.FindAllString(types.ExprString(decl.Recv.List[0].Type), 1)...)
			}
		case *ast.GenDecl:
			for _, spec := range decl.Specs {
				if spec, ok := spec.(*ast.TypeSpec); ok && f.tokens.Offset(spec.Pos()) <= offset && offset <= f.tokens.Offset(spec.End()) {
					names = append(names, spec.Name.Name)
				}
			}
		}
	}

	return names
}

// A Variant is a package with one change.
type Variant struct {
	*packages.Package
	Change string
	Files  map[string]string // the source, by the name of the file
	Unused bool              // a variable is unused, which only a compiler refuses
}

// helpers are the declarations that each variant has in a file of its own.
const helpers = `
func odd[A any](a A) A { return a }
func oddly[A any](f func() A) A { return f() }
func odd2[A, B any](a A, b B) (A, B) { return a, b }
func odd3[A, B, C any](a A, b B, c C) (A, B, C) { return a, b, c }
func odd4[A, B, C, D any](a A, b B, c C, d D) (A, B, C, D) { return a, b, c, d }
func odd5[A, B, C, D, E any](a A, b B, c C, d D, e E) (A, B, C, D, E) { return a, b, c, d, e }

type (
	oddPointer *oddPointer
	oddFunc    func(oddFunc) oddFunc
	oddSlice   []oddSlice
	oddMap     map[string]oddMap
	oddStruct  struct {
		*oddStruct
		Next *oddStruct
	}
)
`

// An Importer gives the packages that are loaded already, by their paths.
type Importer map[string]*types.Package

// Import gives a package.
func (i Importer) Import(path string) (*types.Package, error) {
	if path == "unsafe" {
		return types.Unsafe, nil
	}
	if i[path] == nil {
		return nil, fmt.Errorf("no package %s", path)
	}

	return i[path], nil
}

// ImportFrom gives a package, whichever directory asks for it.
func (i Importer) ImportFrom(path, _ string, _ types.ImportMode) (*types.Package, error) {
	return i.Import(path)
}

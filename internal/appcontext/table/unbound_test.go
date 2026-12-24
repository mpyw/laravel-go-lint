//declscope:namespace table
package table

import (
	"fmt"
	"go/ast"
	"go/types"
	"maps"
	"slices"
	"strings"
)

// stored are the fields whose value is what the framework's one assignment to
// them gives, wherever they are read. A person read each.
var stored = map[string]string{
	"go.laravel.com/model.schema.baseQuery": "the schema of a model is made once, and each method of a query gives a new query",
}

// unchanging are the types whose values no code outside their package can change.
// A person read each: no field is exported, and each exported method that has
// something to change gives a changed copy.
var unchanging = map[string]string{
	"go.laravel.com/db.Query":      "a method gives a new query",
	"go.laravel.com/model.Builder": "a method gives a new query",
}

// keeps is what is known of a field of a struct that nothing is known of.
func (s *source) keeps(field *types.Var) value {
	return s.kept[field]
}

// keep fills kept. It gives what is wrong with stored.
func (s *source) keep() (wrong []string) {
	left := maps.Clone(stored)
	for fn, fd := range s.decls {
		info := s.infos[fn.Pkg()]
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			assign, ok := n.(*ast.AssignStmt)
			if !ok || len(assign.Lhs) != 1 {
				return true
			}
			sel, ok := assign.Lhs[0].(*ast.SelectorExpr)
			if !ok || info.Selections[sel] == nil {
				return true
			}
			field := info.Selections[sel].Obj().(*types.Var)
			name := originOf(info.TypeOf(sel.X)) + "." + field.Name()
			if _, named := stored[name]; !named {
				return true
			}
			w := &walk{s: s, info: info, vars: map[types.Object]value{}, maybe: map[string]bool{}, spoiled: map[string]bool{}}
			is, _ := w.expr(assign.Rhs[0])
			if _, again := s.kept[field]; again {
				wrong = append(wrong, fmt.Sprintf("stored names %s, which the source assigns twice", name))
			} else if is.kind == built {
				s.kept[field] = is
				delete(left, name)
			}

			return true
		})
	}
	for _, name := range slices.Sorted(maps.Keys(left)) {
		wrong = append(wrong, fmt.Sprintf("stored names %s, which the source doesn't show to be a struct, though %s", name, left[name]))
	}

	return wrong
}

// A state is what is known of the receivers that some constructors and methods
// give: that each method in needs panics on them, by the name in its panic. It
// has the name of the first of the constructors, or of the method that gives it
// and of the state that has the method.
type state struct {
	name  string
	of    *types.TypeName
	value value
	needs map[string]string
	next  map[string]*state
}

// receivers finds the states of the receivers that have no application of their
// own, from the functions that make one and the methods that give another. named
// are those of the functions that need a string that isn't empty.
func (s *source) receivers(needs map[string]string) (starts, named map[string]*state, all []*state) {
	starts, named = map[string]*state{}, map[string]*state{}
	methods := map[*types.TypeName][]*types.Func{}
	fns := slices.SortedFunc(maps.Keys(s.decls), func(a, b *types.Func) int { return strings.Compare(a.FullName(), b.FullName()) })
	var makers []*types.Func
	for _, fn := range fns {
		if !reachable(fn) {
			continue
		}
		if recv := fn.Signature().Recv(); recv != nil {
			methods[nameOf(recv.Type())] = append(methods[nameOf(recv.Type())], fn)
		} else if _, takes := contexts(fn); !takes {
			makers = append(makers, fn)
		}
	}

	var queue []*state
	// place is the state that v is in, which is new when maker names it. It is in
	// none when less is sure of it than of what a constructor gave before, or when
	// it needs nothing and idle doesn't let it.
	idle := false
	place := func(of *types.TypeName, v value, maker string) *state {
		for _, st := range all {
			if st.of != of {
				continue
			}
			both := meet(st.value, v)
			if same(both, st.value) {
				return st
			}
			if both.kind == built && s.holds(st, methods[of], both) {
				st.value = both
				if !slices.Contains(queue, st) {
					queue = append(queue, st)
				}
				return st
			}
		}
		if maker == "" {
			return nil
		}
		st := &state{maker, of, v, map[string]string{}, map[string]*state{}}
		for _, m := range methods[of] {
			if name, ok := s.panics(m, v); ok && needs[m.FullName()] == "" {
				st.needs[m.FullName()] = name
			}
		}
		if slices.ContainsFunc(all, func(other *state) bool { return other.of == of && within(st.needs, other.needs) }) || len(st.needs) == 0 && !idle {
			return nil
		}
		all = append(all, st)
		queue = append(queue, st)
		return st
	}
	// gives is the state of what fn returns, given strings that are of a kind. A
	// method may only make a state of another type than its own.
	gives := func(fn *types.Func, on *state, texts kind) *state {
		results := fn.Signature().Results()
		if results.Len() != 1 || nameOf(results.At(0).Type()) == nil {
			return nil
		}
		args, _ := contexts(fn)
		for i, p := range slices.Collect(fn.Signature().Params().Variables()) {
			if types.TypeString(p.Type().Underlying(), nil) == "string" {
				args[i].kind = texts
			}
		}
		var recv value
		maker := fn.FullName()
		if on != nil {
			recv = on.value
			maker += " of " + on.name
			if nameOf(results.At(0).Type()) == on.of {
				maker = ""
			}
		}
		got := s.call(fn, recv, args, map[string]bool{})
		if got.panics != "" || len(got.returns) != 1 || got.returns[0].kind != built {
			return nil
		}
		return place(nameOf(results.At(0).Type()), got.returns[0], maker)
	}
	for _, fn := range makers {
		if st := gives(fn, nil, unknown); st != nil {
			starts[fn.FullName()] = st
		} else if st := gives(fn, nil, some); st != nil {
			named[fn.FullName()] = st
		}
	}
	// What needs nothing may still give what does, as queue.OnQueue's does.
	idle = true
	for _, fn := range makers {
		if starts[fn.FullName()] == nil && named[fn.FullName()] == nil {
			if st := gives(fn, nil, unknown); st != nil {
				starts[fn.FullName()] = st
			}
		}
	}
	idle = false
	for len(queue) > 0 {
		st := queue[0]
		queue = queue[1:]
		for _, m := range methods[st.of] {
			delete(st.next, m.FullName())
			if _, takes := contexts(m); takes {
				continue
			}
			if to := gives(m, st, unknown); to != nil {
				st.next[m.FullName()] = to
			}
		}
	}

	useful := map[*state]bool{}
	for grew := true; grew; {
		grew = false
		for _, st := range all {
			if !useful[st] && (len(st.needs) > 0 || slices.ContainsFunc(slices.Collect(maps.Values(st.next)), func(to *state) bool { return useful[to] })) {
				useful[st], grew = true, true
			}
		}
	}
	useless := func(_ string, st *state) bool { return !useful[st] }
	maps.DeleteFunc(starts, useless)
	all = slices.DeleteFunc(all, func(st *state) bool { return !useful[st] })
	for _, st := range all {
		maps.DeleteFunc(st.next, useless)
	}

	return starts, named, all
}

// within reports whether b has each entry of a.
func within(a, b map[string]string) bool {
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}

	return true
}

// holds reports whether each method that needs the application on the receivers
// of st does on v.
func (s *source) holds(st *state, methods []*types.Func, v value) bool {
	return !slices.ContainsFunc(methods, func(m *types.Func) bool {
		want, needs := st.needs[m.FullName()]
		if !needs {
			return false
		}
		name, ok := s.panics(m, v)

		return !ok || name != want
	})
}

// panics is the name in the panic of fn on a receiver, when each way through it
// ends with that.
func (s *source) panics(fn *types.Func, recv value) (string, bool) {
	args, takes := contexts(fn)
	if !takes {
		return "", false
	}
	maybe := map[string]bool{}
	got := s.call(fn, recv, args, maybe).panics
	delete(maybe, got)
	name, ok := strings.CutSuffix(got, Words)

	return name, ok && len(maybe) == 0
}

// nameOf is the name of an exported type, or of what a pointer points to.
func nameOf(t types.Type) *types.TypeName {
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem()
	}
	named, ok := t.(*types.Named)
	if !ok || !named.Obj().Exported() {
		return nil
	}

	return named.Obj()
}

// returned are the exported functions that return a function that needs the
// application in its context, by the name in its panic.
func (s *source) returned() map[string]string {
	found := map[string]string{}
	for fn := range s.decls {
		if !reachable(fn) || fn.Signature().Recv() != nil {
			continue
		}
		args, takes := contexts(fn)
		if takes {
			continue
		}
		got := s.call(fn, value{}, args, map[string]bool{})
		if len(got.returns) != 1 || got.returns[0].kind != closure {
			continue
		}
		w, lit := got.returns[0].in, got.returns[0].lit
		w.maybe, w.left = map[string]bool{}, false
		for _, field := range lit.Type.Params.List {
			for _, id := range field.Names {
				if types.TypeString(w.info.TypeOf(field.Type), nil) == "context.Context" {
					w.vars[w.info.Defs[id]] = value{kind: bare}
				}
			}
		}
		r := w.block(lit.Body.List)
		if name, ok := strings.CutSuffix(r.panics, Words); ok && !w.left && len(w.maybe) == 0 {
			found[fn.FullName()] = name
		}
	}

	return found
}

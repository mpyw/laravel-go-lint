//declscope:core // the tests are one harness, which builder_test.go runs
package builder

import (
	"go/token"
	"go/types"
	"maps"
	"slices"
	"strings"

	"golang.org/x/tools/go/ssa"
)

// A memory is what a function may change: memory that was there before its call.
type memory struct {
	// place is the parameter that leads to it, the receiver first. From captured on
	// it is a variable that a function literal captures.
	place int
	// part says which memory it is from there.
	part int
}

// The parts of a memory that are no field's. A field's is what the field of the
// object refers to.
const (
	itself = -1 // what the parameter refers to
	deeper = -2 // anything that is reached from there
)

// captured is the place of the first variable that a function literal captures.
const captured = 1000

// shared is memory that no parameter leads to, such as a global's.
var shared = memory{place: -1, part: deeper}

type memories map[memory]bool

// parts are the memories that an argument leads to.
type parts struct {
	itself, deeper memories
	fields         map[int]memories
	// find gives those of a field that isn't in fields.
	find func(field int) (memories, bool)
}

// of are the memories of one part.
func (p parts) of(part int) memories {
	switch part {
	case itself:
		return p.itself
	case deeper:
		return p.deeper
	}
	if m, ok := p.fields[part]; ok {
		return m
	}
	if p.find != nil {
		if m, ok := p.find(part); ok {
			return m
		}
	}
	out := maps.Clone(p.deeper)
	for m := range p.itself {
		out[within(m, part)] = true
	}

	return out
}

// within is the memory that a field of an object in m refers to.
func within(m memory, field int) memory {
	if m.part == itself {
		return memory{m.place, field}
	}

	return memory{m.place, deeper}
}

// An effect is what a function does besides giving its results.
type effect struct {
	changes memories
	// does are its other effects, in words, such as a call of a function that
	// isn't known to do nothing.
	does map[string]bool
	// calls are the parameters that it calls, with what it gives each.
	calls map[int][]parts
	// signatures are their types.
	signatures map[int]types.Type
	// gives are the memories that its results refer to, and holds those that are
	// reached from there.
	gives, holds memories
	// own are the fields of the object that it returns that hold memory that it made.
	own map[int]bool
}

// effects finds the effect of each function. It starts from none, and reads the
// functions again until nothing is added. What it can't read is an effect.
type effects struct {
	prog *ssa.Program
	of   map[*ssa.Function]*effect
	// queue are the functions to read. Each is read again when the effect of one that
	// it calls grows, so readers are the callers of each.
	queue   []*ssa.Function
	queued  map[*ssa.Function]bool
	readers map[*ssa.Function][]*ssa.Function
	// harmless are the effects that a person found to change nothing that a program
	// can see, by the function that has them. used are those that were met.
	harmless map[string]map[string]string
	used     map[string]bool

	grew bool
	fn   *ssa.Function
	e    *effect
	// found are the memories of each value so far, and settled are the values that this
	// reading of the function has looked at. One that leads to itself is first taken
	// for what was found so far, so the function is read again until none grows.
	found   map[key]memories
	settled map[key]bool
	more    bool
}

type key struct {
	value   ssa.Value
	content bool
}

func newEffects(prog *ssa.Program, harmless map[string]map[string]string) *effects {
	return &effects{prog: prog, of: map[*ssa.Function]*effect{}, queued: map[*ssa.Function]bool{}, readers: map[*ssa.Function][]*ssa.Function{}, harmless: harmless, used: map[string]bool{}}
}

func (s *effects) run(roots []*ssa.Function) {
	for _, fn := range roots {
		s.get(fn)
	}
	for len(s.queue) > 0 {
		fn := s.queue[0]
		s.queue = s.queue[1:]
		delete(s.queued, fn)
		s.fn, s.e, s.grew, s.found = fn, s.of[fn], false, map[key]memories{}
		for s.more = true; s.more && len(s.e.does) == 0; {
			s.more, s.settled = false, map[key]bool{}
			s.read()
		}
		if s.grew {
			for _, reader := range s.readers[fn] {
				s.enqueue(reader)
			}
		}
	}
}

func (s *effects) enqueue(fn *ssa.Function) {
	if !s.queued[fn] {
		s.queued[fn] = true
		s.queue = append(s.queue, fn)
	}
}

func (s *effects) get(fn *ssa.Function) *effect {
	fn = origin(fn)
	if s.of[fn] == nil {
		s.of[fn] = &effect{changes: memories{}, does: map[string]bool{}, calls: map[int][]parts{}, signatures: map[int]types.Type{}, gives: memories{}, holds: memories{}}
		s.enqueue(fn)
	}
	if s.fn != nil && !slices.Contains(s.readers[fn], s.fn) {
		s.readers[fn] = append(s.readers[fn], s.fn)
	}

	return s.of[fn]
}

func origin(fn *ssa.Function) *ssa.Function {
	if o := fn.Origin(); o != nil {
		return o
	}

	return fn
}

// declared is the name of the function that declares fn, a function literal
// included.
func declared(fn *ssa.Function) string {
	for fn.Parent() != nil {
		fn = fn.Parent()
	}
	if obj, ok := fn.Object().(*types.Func); ok {
		return obj.Origin().FullName()
	}

	return fn.String()
}

// add adds memories to a set that is part of an effect.
func (s *effects) add(to, from memories) {
	for m := range from {
		if !to[m] {
			to[m], s.grew = true, true
		}
	}
}

// change adds memories to those that the function changes.
func (s *effects) change(from memories) {
	if len(from) == 0 || s.excused("changes what it is given") {
		return
	}
	for m := range from {
		if m == shared {
			s.do("changes shared memory")
		} else {
			s.add(s.e.changes, memories{m: true})
		}
	}
}

// excused says whether a person found an effect of the function harmless.
func (s *effects) excused(what string) bool {
	name := declared(s.fn)
	if s.harmless[name][what] == "" {
		return false
	}
	s.used[name+" "+what] = true

	return true
}

func (s *effects) do(what string) {
	if s.excused(what) {
		return
	}
	if !s.e.does[what] {
		s.e.does[what], s.grew = true, true
	}
}

// everything is the entry of harmless for a function that isn't read.
const everything = "everything"

func (s *effects) read() {
	if s.excused(everything) {
		s.add(s.e.gives, memories{shared: true})
		s.add(s.e.holds, memories{shared: true})

		return
	}
	if s.fn.Blocks == nil {
		s.do("has no source")
	}
	for _, b := range s.fn.Blocks {
		for _, in := range b.Instrs {
			// A function that does something is out, whatever follows.
			if len(s.e.does) > 0 {
				return
			}
			s.instruction(in)
		}
	}
}

func (s *effects) instruction(in ssa.Instruction) {
	switch in := in.(type) {
	case *ssa.Store:
		s.change(s.object(in.Addr))
	case *ssa.MapUpdate:
		s.change(s.refers(in.Map))
	case *ssa.Send, *ssa.Select:
		s.do("uses a channel")
	case *ssa.Go:
		s.do("starts a goroutine")
	case *ssa.UnOp:
		if in.Op == token.ARROW {
			s.do("uses a channel")
		}
	case *ssa.Call:
		s.call(in, in.Common())
	case *ssa.Defer:
		s.call(in, in.Common())
	case *ssa.Return:
		for _, r := range in.Results {
			s.add(s.e.gives, s.refers(r))
			s.add(s.e.holds, s.content(r))
		}
		if len(in.Results) > 0 {
			s.returned(in.Results[0], in)
		}
	}
}

// returned keeps the fields of the returned object that hold memory that the
// function made, on each way to return.
func (s *effects) returned(v ssa.Value, at ssa.Instruction) {
	own := map[int]bool{}
	for i := range fields(v.Type()) {
		if m, ok := s.field(v, i, at); ok && len(m) == 0 {
			own[i] = true
		}
	}
	if s.e.own == nil {
		s.e.own, s.grew = own, true

		return
	}
	for i := range s.e.own {
		if !own[i] {
			delete(s.e.own, i)
			s.grew = true
		}
	}
}

// fields is the number of fields of the struct that a type points to.
func fields(t types.Type) int {
	if ptr, ok := t.Underlying().(*types.Pointer); ok {
		if st, ok := ptr.Elem().Underlying().(*types.Struct); ok {
			return st.NumFields()
		}
	}

	return 0
}

func (s *effects) call(in ssa.Instruction, c *ssa.CallCommon) {
	switch callee := c.Value.(type) {
	case *ssa.Builtin:
		s.builtin(callee.Name(), c.Args)

		return
	case *ssa.Function:
		if !readable(callee) {
			s.library(callee, c.Args)

			return
		}
	}
	if c.IsInvoke() {
		if name := c.Method.FullName(); !slices.Contains(quietMethods, name) && !strings.HasPrefix(name, "(reflect.Type).") {
			s.do("calls " + name)
		}

		return
	}
	var given []parts
	for _, a := range c.Args {
		given = append(given, s.parts(a, in))
	}
	callee := c.StaticCallee()
	if callee == nil {
		s.value(c.Value, given)

		return
	}
	if s.excused("calls " + declared(callee)) {
		return
	}
	var bindings []ssa.Value
	if mc, ok := c.Value.(*ssa.MakeClosure); ok {
		bindings = mc.Bindings
	}
	s.merge(s.get(callee), given, bindings)
	callsOf := s.get(callee).calls
	for _, i := range slices.Sorted(maps.Keys(callsOf)) {
		calls := callsOf[i]
		if i < captured && i < len(c.Args) {
			var then []parts
			for _, p := range calls {
				then = append(then, translated(p, given))
			}
			s.value(c.Args[i], then)
		}
	}
}

// parts are the memories that an argument leads to when it is given.
func (s *effects) parts(a ssa.Value, at ssa.Instruction) parts {
	return parts{itself: s.refers(a), deeper: s.content(a), find: func(i int) (memories, bool) { return s.field(a, i, at) }}
}

// written finds the fields of an argument now, for a caller.
func written(p parts, t types.Type) parts {
	if p.find == nil {
		return p
	}
	found := map[int]memories{}
	for i := range fields(t) {
		if m, ok := p.find(i); ok {
			found[i] = m
		}
	}

	return parts{itself: p.itself, deeper: p.deeper, fields: found}
}

// translated are the memories of a function's words in those of its caller.
func translated(p parts, given []parts) parts {
	out := parts{itself: translate(p.itself, given), deeper: translate(p.deeper, given), fields: map[int]memories{}}
	for i, m := range p.fields {
		out.fields[i] = translate(m, given)
	}

	return out
}

func translate(from memories, given []parts) memories {
	out := memories{}
	for m := range from {
		if m.place < 0 || m.place >= len(given) {
			out[shared] = true

			continue
		}
		maps.Copy(out, given[m.place].of(m.part))
	}

	return out
}

// value adds the effect of a call of v, which is given these arguments.
func (s *effects) value(v ssa.Value, given []parts) {
	literal := func(fn *ssa.Function, bindings []ssa.Value) {
		s.merge(s.get(fn), given, bindings)
		for _, i := range slices.Sorted(maps.Keys(s.get(fn).calls)) {
			if i < captured {
				s.do("gives a function to a function that a value holds")
			}
		}
	}
	switch v := v.(type) {
	case *ssa.Function:
		if !readable(v) {
			s.library(v, nil)

			return
		}
		literal(v, nil)
	case *ssa.MakeClosure:
		literal(v.Fn.(*ssa.Function), v.Bindings)
	case *ssa.ChangeType:
		s.value(v.X, given)
	case *ssa.Const:
		// A call of nil panics.
	case *ssa.Parameter:
		s.parameter(slices.Index(v.Parent().Params, v), given, v.Type())
	case *ssa.FreeVar:
		s.parameter(captured+slices.Index(v.Parent().FreeVars, v), given, v.Type())
	case *ssa.Call:
		s.made(v, given)
	default:
		s.unknown(v, given)
	}
}

// parameter notes a call of a parameter, which has the effect of what the caller gives.
func (s *effects) parameter(i int, given []parts, t types.Type) {
	sig, ok := t.Underlying().(*types.Signature)
	if !ok {
		// A type parameter.
		s.do("calls a " + types.TypeString(t, nil))

		return
	}
	params := sig.Params()
	for k := range given {
		given[k] = written(given[k], params.At(k).Type())
	}
	old, ok := s.e.calls[i]
	if !ok {
		old = make([]parts, len(given))
		for k := range old {
			old[k] = parts{itself: memories{}, deeper: memories{}}
		}
		s.e.calls[i], s.e.signatures[i], s.grew = old, t, true
	}
	for k := range min(len(old), len(given)) {
		s.add(old[k].itself, given[k].itself)
		s.add(old[k].deeper, given[k].deeper)
		if old[k].fields == nil {
			old[k].fields = map[int]memories{}
			for f, m := range given[k].fields {
				old[k].fields[f] = maps.Clone(m)
			}

			continue
		}
		for f, m := range old[k].fields {
			if other, ok := given[k].fields[f]; ok {
				s.add(m, other)
			} else {
				delete(old[k].fields, f)
				s.grew = true
			}
		}
	}
}

// made is a call of what another call returned: a function literal of the
// framework, or an iterator of a library, which only calls what it is given.
func (s *effects) made(v *ssa.Call, given []parts) {
	callee := v.Common().StaticCallee()
	if callee == nil || !readable(callee) {
		if callee == nil || !slices.Contains([]string{"slices", "maps"}, library(callee)) {
			s.unknown(v, given)
		}

		return
	}
	for _, b := range origin(callee).Blocks {
		ret, ok := b.Instrs[len(b.Instrs)-1].(*ssa.Return)
		if !ok {
			continue
		}
		result := ret.Results[0]
		if as, ok := result.(*ssa.ChangeType); ok {
			result = as.X
		}
		if fn, ok := result.(*ssa.Function); ok {
			s.captures(v, s.get(fn), nil, given)

			continue
		}
		mc, ok := result.(*ssa.MakeClosure)
		if !ok {
			s.unknown(v, given)

			return
		}
		s.captures(v, s.get(mc.Fn.(*ssa.Function)), mc.Bindings, given)
	}
}

// captures adds the effect of a function literal that another function made and
// returned. What it captures is in the words of that function, so a change of it is
// one of shared memory here, but a parameter that it calls is what that one was given.
func (s *effects) captures(made *ssa.Call, e *effect, bindings []ssa.Value, given []parts) {
	plain := *e
	plain.calls = nil
	s.merge(&plain, given, nil)
	for _, i := range slices.Sorted(maps.Keys(e.calls)) {
		calls := e.calls[i]
		var p *ssa.Parameter
		if i >= captured {
			p, _ = only(bindings[i-captured]).(*ssa.Parameter)
		}
		if p == nil {
			s.do("calls a function that a variable holds")

			continue
		}
		var then []parts
		for _, given1 := range calls {
			then = append(then, translated(given1, given))
		}
		s.value(made.Common().Args[slices.Index(p.Parent().Params, p)], then)
	}
}

// unknown is a call of a function that a variable or a field holds.
func (s *effects) unknown(v ssa.Value, given []parts) {
	if load, ok := v.(*ssa.UnOp); ok {
		switch x := load.X.(type) {
		case *ssa.Alloc:
			if held := only(x); held != nil {
				s.value(held, given)

				return
			}
		case *ssa.FreeVar:
			s.parameter(captured+slices.Index(x.Parent().FreeVars, x), given, load.Type())

			return
		case *ssa.Global:
			s.do("calls " + x.String())

			return
		case *ssa.IndexAddr:
			// One of the functions that a variadic parameter holds.
			if p, ok := x.X.(*ssa.Parameter); ok {
				s.parameter(slices.Index(p.Parent().Params, p), given, load.Type())

				return
			}
		}
	}
	s.do("calls a " + types.TypeString(v.Type(), nil))
}

// merge adds the effect of a called function. bindings are the variables that it
// captures, when it is a function literal of the function that is read.
func (s *effects) merge(e *effect, given []parts, bindings []ssa.Value) {
	for _, i := range slices.Sorted(maps.Keys(e.calls)) {
		calls := e.calls[i]
		if i < captured {
			continue
		}
		var then []parts
		for _, p := range calls {
			then = append(then, translated(p, given))
		}
		if i-captured >= len(bindings) {
			s.do("calls a function that a variable holds")
		} else if v, ok := bindings[i-captured].(*ssa.FreeVar); ok {
			s.parameter(captured+slices.Index(v.Parent().FreeVars, v), then, e.signatures[i])
		} else if held := only(bindings[i-captured]); held != nil {
			s.value(held, then)
		} else {
			s.do("calls a function that a variable holds")
		}
	}
	for _, what := range slices.Sorted(maps.Keys(e.does)) {
		s.do(what)
	}
	for m := range e.changes {
		if m.place < captured {
			s.change(translate(memories{m: true}, given))
		} else if i := m.place - captured; i < len(bindings) {
			if m.part == itself {
				s.change(s.object(bindings[i]))
			} else {
				s.change(s.content(bindings[i]))
			}
		} else {
			s.do("changes a variable of a function literal")
		}
	}
}

// only is the one value that a variable is given, or nil.
func only(v ssa.Value) ssa.Value {
	if _, ok := v.(*ssa.Alloc); !ok {
		if load, ok := v.Type().Underlying().(*types.Pointer); ok && load != nil {
			return nil
		}

		return v
	}
	var out ssa.Value
	for _, ref := range *v.Referrers() {
		switch ref := ref.(type) {
		case *ssa.Store:
			if out != nil || ref.Addr != v {
				return nil
			}
			out = ref.Val
		case *ssa.MakeClosure:
			if assigns(ref, v) {
				return nil
			}
		case *ssa.UnOp, *ssa.DebugRef:
		default:
			return nil
		}
	}

	return out
}

func (s *effects) builtin(name string, args []ssa.Value) {
	switch name {
	case "copy", "delete", "clear":
		s.change(s.refers(args[0]))
	case "append":
		// After s[:i] it writes over the elements that s still has. Elsewhere it writes
		// after the last element, where the old slice doesn't reach.
		if sl, ok := args[0].(*ssa.Slice); ok && sl.High != nil && sl.Max == nil {
			s.change(s.refers(sl.X))
		}
	case "close", "print", "println", "recover":
		s.do("calls " + name)
	}
}

// readable says whether a function is the framework's, whose source is read.
func readable(fn *ssa.Function) bool {
	return strings.HasPrefix(library(fn), "go.laravel.com")
}

// library is the path of the package of a function.
func library(fn *ssa.Function) string {
	for fn.Parent() != nil {
		fn = fn.Parent()
	}
	fn = origin(fn)
	if fn.Pkg != nil {
		return fn.Pkg.Pkg.Path()
	}
	if obj := fn.Object(); obj != nil && obj.Pkg() != nil {
		return obj.Pkg().Path()
	}

	return ""
}

// quietMethods are the methods of interfaces that change nothing.
var quietMethods = []string{
	"(context.Context).Deadline", "(context.Context).Done", "(context.Context).Err", "(context.Context).Value",
	"(database/sql/driver.Valuer).Value", "(encoding.TextMarshaler).MarshalText", "(error).Error",
	"(interface).StatusCode", "(interface).Unwrap",
}

// quietPackages are the packages of the standard library whose functions only give a
// result, but for those in loud, and whose methods change nothing but a receiver
// that is a pointer.
var quietPackages = strings.Fields(`
	bytes cmp context encoding/base64 encoding/hex encoding/json/jsontext errors fmt html iter maps
	math math/big math/bits mime net/netip net/url path path/filepath reflect regexp slices strconv strings
	time unicode unicode/utf8`)

// loud are the first words of the functions of quietPackages that do more.
var loud = map[string][]string{
	"context":                {"AfterFunc", "WithCancel", "WithDeadline", "WithTimeout"},
	"encoding/json/jsontext": {"Append", "New"},
	"fmt":                    {"Append", "Fprint", "Fscan", "Print", "Scan", "Sscan"},
	"maps":                   {"Copy", "DeleteFunc", "Insert"},
	"mime":                   {"AddExtensionType"},
	"path/filepath":          {"Abs", "EvalSymlinks", "Glob", "Walk"},
	"reflect":                {"Copy", "Select", "Swapper"},
	"slices":                 {"Compact", "Delete", "Insert", "Replace", "Reverse", "Sort"},
	"time":                   {"After", "NewTicker", "NewTimer", "Sleep", "Tick"},
}

// copying are the functions whose first word is loud and which change nothing, or
// whose receiver is a pointer that they don't change.
var copying = []string{
	"(*encoding/base64.Encoding).EncodeToString",
	"(*math/big.Int).CmpAbs", "(*math/big.Int).Sign",
	"(*net/http.Request).Context", "(*net/http.Request).WithContext", "(net/http.Header).Clone",
	"(*regexp.Regexp).FindStringSubmatch", "(*regexp.Regexp).MatchString", "(*regexp.Regexp).NumSubexp",
	"(*regexp.Regexp).ReplaceAllString", "(*regexp.Regexp).String", "(*regexp.Regexp).SubexpNames",
	"(*strings.Replacer).Replace",
	"encoding/json/v2.Marshal", "(log/slog.Value).Group", "log/slog.Group", "slices.Sorted", "slices.SortedFunc", "slices.SortedStableFunc",
}

// reflected are the first words of the methods of reflect.Value that do something.
var reflected = []string{"Call", "Clear", "Close", "Grow", "Recv", "Send", "Set", "TryRecv", "TrySend"}

// library adds the effect of a call of a function that isn't the framework's.
func (s *effects) library(fn *ssa.Function, args []ssa.Value) {
	name, pkg := declared(fn), library(fn)
	starts := func(words []string) bool {
		return slices.ContainsFunc(words, func(word string) bool { return strings.HasPrefix(fn.Name(), word) })
	}
	recv := fn.Signature.Recv()
	switch {
	case slices.Contains(copying, name):
	case name == "runtime.Callers" && len(args) > 1:
		s.change(s.refers(args[1]))
	case !slices.Contains(quietPackages, pkg) && (recv == nil || types.TypeString(recv.Type(), nil) != "net/http.Header"):
		s.do("calls " + name)
	case len(args) == 0 && (recv != nil || starts(loud[pkg])):
		s.do("calls " + name)
	case recv != nil && slices.Contains([]string{"Add", "Del", "Set"}, fn.Name()) && maplike(recv.Type()):
		s.change(s.refers(args[0]))
	case recv != nil:
		if _, ok := recv.Type().Underlying().(*types.Pointer); ok {
			s.change(s.refers(args[0]))
		} else if pkg == "reflect" && starts(reflected) {
			s.do("calls " + name)
		}
	case starts(loud[pkg]):
		if pkg != "slices" && pkg != "maps" && !strings.HasPrefix(name, "fmt.Fprint") {
			s.do("calls " + name)

			break
		}
		s.change(s.refers(args[0]))
	}
	for _, a := range args {
		if _, ok := a.Type().Underlying().(*types.Signature); ok {
			// It may call what it is given with anything that it is given.
			all := parts{itself: memories{}, deeper: memories{}}
			for _, b := range args {
				maps.Copy(all.itself, s.refers(b))
				maps.Copy(all.deeper, s.content(b))
			}
			maps.Copy(all.itself, all.deeper)
			maps.Copy(all.deeper, all.itself)
			given := make([]parts, a.Type().Underlying().(*types.Signature).Params().Len())
			for i := range given {
				given[i] = all
			}
			s.value(a, given)
		}
	}
}

func maplike(t types.Type) bool {
	_, ok := t.Underlying().(*types.Map)

	return ok
}

// object are the memories at an address.
func (s *effects) object(a ssa.Value) memories {
	switch a := a.(type) {
	case *ssa.FieldAddr:
		return s.object(a.X)
	case *ssa.IndexAddr:
		return s.refers(a.X)
	}

	return s.refers(a)
}

// refers are the memories that a value refers to directly. It is empty for one that
// the function made.
func (s *effects) refers(v ssa.Value) memories { return s.once(key{v, false}, s.refersTo) }

// content are the memories that are reached from there.
func (s *effects) content(v ssa.Value) memories {
	for {
		switch x := v.(type) {
		case *ssa.FieldAddr:
			v = x.X
		case *ssa.IndexAddr:
			v = x.X
		case *ssa.Slice:
			v = x.X
		default:
			return s.once(key{v, true}, s.contentOf)
		}
	}
}

func (s *effects) once(k key, find func(ssa.Value) memories) memories {
	if s.settled[k] {
		return s.found[k]
	}
	s.settled[k] = true
	if s.found[k] == nil {
		s.found[k] = memories{}
	}
	for m := range find(k.value) {
		if !s.found[k][m] {
			s.found[k][m], s.more = true, true
		}
	}

	return s.found[k]
}

func (s *effects) refersTo(v ssa.Value) memories {
	if !pointing(v.Type()) {
		return nil
	}
	switch v := v.(type) {
	case *ssa.Alloc, *ssa.MakeMap, *ssa.MakeSlice, *ssa.MakeChan, *ssa.MakeClosure, *ssa.Const, *ssa.Function:
		return nil
	case *ssa.Parameter:
		return memories{{slices.Index(v.Parent().Params, v), itself}: true}
	case *ssa.FreeVar:
		return memories{{captured + slices.Index(v.Parent().FreeVars, v), itself}: true}
	case *ssa.Phi:
		out := memories{}
		for _, x := range v.Edges {
			maps.Copy(out, s.refers(x))
		}

		return out
	case *ssa.FieldAddr, *ssa.IndexAddr:
		return s.object(v)
	case *ssa.Next:
		return s.content(v.Iter)
	case *ssa.Lookup:
		return s.content(v.X)
	case *ssa.Index:
		return s.content(v.X)
	case *ssa.Field:
		return s.part(v.X, v.Field)
	case *ssa.UnOp:
		fa, ok := v.X.(*ssa.FieldAddr)
		if !ok {
			return s.content(v.X)
		}
		if m, ok := s.field(fa.X, fa.Field, v); ok {
			return m
		}

		return s.part(fa.X, fa.Field)
	case *ssa.Call:
		return s.result(v, false)
	}
	if x := operand(v); x != nil {
		return s.refers(x)
	}

	return memories{shared: true}
}

// part are the memories that a field of what v refers to, or of v, refers to.
func (s *effects) part(v ssa.Value, field int) memories {
	return parts{itself: s.refers(v), deeper: s.held(v)}.of(field)
}

// held is the content of an object that the function made, and nothing for another,
// whose fields the memory of the object leads to.
func (s *effects) held(v ssa.Value) memories {
	out := maps.Clone(s.content(v))
	for m := range s.refers(v) {
		if m.part == itself {
			delete(out, memory{m.place, deeper})
		}
	}
	if out == nil {
		out = memories{}
	}

	return out
}

// operand is what a value that is another in another type was.
func operand(v ssa.Value) ssa.Value {
	switch v := v.(type) {
	case *ssa.ChangeType:
		return v.X
	case *ssa.Convert:
		return v.X
	case *ssa.MultiConvert:
		return v.X
	case *ssa.ChangeInterface:
		return v.X
	case *ssa.MakeInterface:
		return v.X
	case *ssa.TypeAssert:
		return v.X
	case *ssa.SliceToArrayPointer:
		return v.X
	case *ssa.Slice:
		return v.X
	case *ssa.Extract:
		return v.Tuple
	case *ssa.Range:
		return v.X
	}

	return nil
}

func (s *effects) contentOf(v ssa.Value) memories {
	out := memories{}
	switch v := v.(type) {
	case *ssa.Alloc, *ssa.MakeMap, *ssa.MakeSlice:
	case *ssa.Call:
		maps.Copy(out, s.result(v, true))
	case *ssa.Phi:
		for _, x := range v.Edges {
			maps.Copy(out, s.content(x))
		}
	case *ssa.MakeClosure:
		for _, b := range v.Bindings {
			maps.Copy(out, s.refers(b))
			maps.Copy(out, s.content(b))
		}
	default:
		if x := operand(v); x != nil {
			return s.content(x)
		}
		for m := range s.refers(v) {
			out[memory{m.place, deeper}] = true
		}
	}
	s.stored(out, v, map[ssa.Value]bool{})

	return out
}

// stored adds what the function stores in an object to its content.
func (s *effects) stored(out memories, v ssa.Value, seen map[ssa.Value]bool) {
	if seen[v] || v.Referrers() == nil {
		return
	}
	seen[v] = true
	keep := func(x ssa.Value) {
		maps.Copy(out, s.refers(x))
		maps.Copy(out, s.content(x))
	}
	for _, ref := range *v.Referrers() {
		switch ref := ref.(type) {
		case *ssa.Store:
			if ref.Addr == v {
				keep(ref.Val)
			}
		case *ssa.MapUpdate:
			if ref.Map == v {
				keep(ref.Key)
				keep(ref.Value)
			}
		case *ssa.FieldAddr, *ssa.IndexAddr, *ssa.Slice:
			s.stored(out, ref.(ssa.Value), seen)
		case *ssa.MakeClosure:
			if assigns(ref, v) {
				out[shared] = true
			}
		case ssa.CallInstruction:
			// A function that is given the object may store its other arguments in it.
			for _, a := range ref.Common().Args {
				if a != v {
					keep(a)
				}
			}
		}
	}
}

// assigns says whether a function literal stores memory in a variable that it captures.
func assigns(mc *ssa.MakeClosure, v ssa.Value) bool {
	for i, b := range mc.Bindings {
		if b != v {
			continue
		}
		free := mc.Fn.(*ssa.Function).FreeVars[i]
		for _, ref := range *free.Referrers() {
			switch ref := ref.(type) {
			case *ssa.UnOp:
			case *ssa.Store:
				if pointing(ref.Val.Type()) {
					return true
				}
			case *ssa.MakeClosure:
				if assigns(ref, free) {
					return true
				}
			default:
				return true
			}
		}
	}

	return false
}

// result are the memories that a call's results refer to, or their content.
func (s *effects) result(v *ssa.Call, content bool) memories {
	c := v.Common()
	out := memories{}
	if b, ok := c.Value.(*ssa.Builtin); ok {
		if b.Name() != "append" {
			return out
		}
		if !content {
			return s.refers(c.Args[0])
		}
		for _, a := range c.Args {
			maps.Copy(out, s.content(a))
		}

		return out
	}
	callee := c.StaticCallee()
	if callee == nil || !readable(callee) {
		return s.libraryResult(callee, c, content)
	}
	var given []parts
	for _, a := range c.Args {
		given = append(given, s.parts(a, v))
	}
	e := s.get(callee)
	from := e.gives
	if content {
		from = e.holds
	}
	for m := range from {
		mc, literal := c.Value.(*ssa.MakeClosure)
		if m.place >= captured && literal {
			maps.Copy(out, s.content(mc.Bindings[m.place-captured]))
		} else {
			maps.Copy(out, translate(memories{m: true}, given))
		}
	}

	return out
}

// libraryResult is that of a function whose source isn't read, which may give any of
// its arguments. One that copies gives memory of its own.
func (s *effects) libraryResult(callee *ssa.Function, c *ssa.CallCommon, content bool) memories {
	out := memories{}
	if callee != nil && !content {
		name := declared(callee)
		if name == "(net/http.Header).Clone" {
			return out
		}
		for _, prefix := range []string{"slices.Clone", "slices.Collect", "slices.Concat", "slices.Sorted", "maps.Clone", "maps.Collect"} {
			if strings.HasPrefix(name, prefix) {
				return out
			}
		}
		if strings.HasPrefix(name, "(*math/big.Int).") {
			return s.refers(c.Args[0])
		}
	}
	for _, a := range c.Args {
		maps.Copy(out, s.refers(a))
		maps.Copy(out, s.content(a))
	}
	if callee == nil {
		out[shared] = true
	}

	return out
}

// field are the memories that a field of an object that the function made refers to
// at an instruction, when that is certain.
func (s *effects) field(obj ssa.Value, i int, at ssa.Instruction) (memories, bool) {
	call, given := obj.(*ssa.Call)
	if _, made := obj.(*ssa.Alloc); !made && !given || len(s.refers(obj)) > 0 {
		return nil, false
	}
	var stores []*ssa.Store
	for _, ref := range *obj.Referrers() {
		switch ref := ref.(type) {
		case *ssa.FieldAddr:
			if ref.Field == i {
				for _, r := range *ref.Referrers() {
					if st, ok := r.(*ssa.Store); ok && st.Addr == ref {
						stores = append(stores, st)
					}
				}
			}
		case *ssa.Store:
			if ref.Addr == obj {
				stores = append(stores, ref)
			}
		case ssa.CallInstruction:
			if ref != at && !after(ref, at) && s.sets(ref.Common(), obj) {
				return nil, false
			}
		case *ssa.MakeClosure:
			// The literal may change the variable at any time.
			return nil, false
		}
	}
	var last *ssa.Store
	for _, st := range stores {
		if before(st, at) && (last == nil || before(last, st)) {
			last = st
		}
	}
	for _, st := range stores {
		if st != last && (last == nil || !before(st, last)) && !after(st, at) && (st.Addr == obj || len(s.refers(st.Val)) > 0) {
			return nil, false
		}
	}
	switch {
	case last != nil && last.Addr == obj:
		// The whole object is a copy of another.
		if load, ok := last.Val.(*ssa.UnOp); ok && load.Op == token.MUL {
			return s.part(load.X, i), true
		}

		return s.part(last.Val, i), true
	case last != nil:
		return s.refers(last.Val), true
	case given:
		callee := call.Common().StaticCallee()

		if callee == nil || !readable(callee) {
			return nil, false
		}
		own := s.get(callee).own

		// It has none before it is first read, and then only loses some.
		return nil, own == nil || own[i]
	}

	// The zero value of a new object.
	return nil, true
}

// sets says whether a call may change an object that it is given.
func (s *effects) sets(c *ssa.CallCommon, obj ssa.Value) bool {
	callee := c.StaticCallee()
	if callee == nil || !readable(callee) {
		return true
	}
	for i, a := range c.Args {
		if a == obj && s.get(callee).changes[memory{i, itself}] {
			return true
		}
	}

	return len(s.get(callee).calls) > 0
}

// before says whether a has always run when b runs.
func before(a, b ssa.Instruction) bool {
	if a.Block() != b.Block() {
		return a.Block().Dominates(b.Block())
	}

	return slices.Index(a.Block().Instrs, a) < slices.Index(b.Block().Instrs, b)
}

// after says whether a can't run before b.
func after(a, b ssa.Instruction) bool {
	if a.Block() == b.Block() && before(a, b) {
		return false
	}
	seen := map[*ssa.BasicBlock]bool{}
	var reaches func(from *ssa.BasicBlock) bool
	reaches = func(from *ssa.BasicBlock) bool {
		for _, next := range from.Succs {
			if next == b.Block() {
				return true
			}
			if !seen[next] {
				seen[next] = true
				if reaches(next) {
					return true
				}
			}
		}

		return false
	}

	return !reaches(a.Block())
}

// pointing says whether a value of a type can refer to memory that can change.
func pointing(t types.Type) bool {
	switch t := t.Underlying().(type) {
	case *types.Basic:
		return t.Kind() == types.UnsafePointer
	case *types.Struct:
		for f := range t.Fields() {
			if pointing(f.Type()) {
				return true
			}
		}

		return false
	case *types.Array:
		return pointing(t.Elem())
	}

	return true
}

// panics finds the functions that may refuse what they are given with a panic: each
// that panics itself, but where a value is nil, and each that calls one.
type panics struct {
	seen map[*ssa.Function]bool
}

func (p *panics) may(fn *ssa.Function) bool {
	p.seen = map[*ssa.Function]bool{}

	return p.reach(fn)
}

func (p *panics) reach(fn *ssa.Function) bool {
	fn = origin(fn)
	if p.seen[fn] || !readable(fn) {
		return false
	}
	p.seen[fn] = true
	for _, b := range fn.Blocks {
		for _, in := range b.Instrs {
			switch in := in.(type) {
			case *ssa.Panic:
				if !forNil(b) {
					return true
				}
			case ssa.CallInstruction:
				for _, v := range append([]ssa.Value{in.Common().Value}, in.Common().Args...) {
					if mc, ok := v.(*ssa.MakeClosure); ok {
						v = mc.Fn
					}
					if callee, ok := v.(*ssa.Function); ok && p.reach(callee) {
						return true
					}
				}
			}
		}
	}

	return false
}

// forNil says whether a block runs only when a value is nil.
func forNil(b *ssa.BasicBlock) bool {
	if len(b.Preds) != 1 {
		return false
	}
	pred := b.Preds[0]
	branch, ok := pred.Instrs[len(pred.Instrs)-1].(*ssa.If)
	if !ok || pred.Succs[0] != b {
		return false
	}
	cond, ok := branch.Cond.(*ssa.BinOp)
	if !ok || cond.Op != token.EQL {
		return false
	}
	c, ok := cond.Y.(*ssa.Const)

	return ok && c.IsNil()
}

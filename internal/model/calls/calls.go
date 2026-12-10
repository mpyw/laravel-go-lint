// Package calls finds the calls into go.laravel.com/model that take
// relationship and column names as strings, and says what the framework
// does with each one. It finds the methods of go.laravel.com/factory's
// Factory that pass a relationship name to model functions too.
package calls

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/model/schema"
)

// modelPath is the import path of the framework's model package.
const modelPath = "go.laravel.com/model"

// factoryPath is the import path of the framework's factory package.
const factoryPath = "go.laravel.com/factory"

// A Role is how the framework checks a string argument.
type Role int

const (
	// RelationName is one of T's relationships.
	RelationName Role = iota + 1
	// RelationPath is a path of relationships joined by dots, as in
	// comments.user, starting from T.
	RelationPath
	// Column is a column that schema.column checks: one of T's, a JSON path
	// into one, or a column of another table, which it leaves alone.
	Column
	// WhereColumn is a Column or a column that names an embedded struct's
	// columns.
	WhereColumn
	// Field is exactly one of T's columns.
	Field
	// WriteColumn is a column that an update writes: an embedded struct's
	// column, or one of T's with any JSON path after it.
	WriteColumn
	// CreateColumn is a column that FirstOrCreate writes: an embedded
	// struct's column, or exactly one of T's.
	CreateColumn
	// RelatedColumn is a WhereColumn of the model at the end of the
	// call's relationship path.
	RelatedColumn
	// AggregateColumn is a Column of the related model of the call's
	// relationship.
	AggregateColumn
	// CountOperator is an operator that compares a number of related
	// models: =, <>, !=, <, <=, >, or >=.
	CountOperator
)

// Shape is how a parameter holds its strings.
type Shape int

const (
	// One is a string parameter.
	One Shape = iota
	// Variadic is a ...string parameter, whose arguments are each checked.
	Variadic
	// List is a []string parameter, whose literal's elements are checked.
	List
	// Keys is a db.Values parameter, whose literal's keys are checked.
	Keys
	// FullText is a db.FullText parameter, whose literal's Columns list
	// has its literal's elements checked.
	FullText
)

// An Arg is a parameter whose strings the framework checks.
type Arg struct {
	Index int
	Role  Role
	Shape Shape
}

// Want is the kind of relationship a function needs.
type Want int

const (
	// AnyKind is every kind.
	AnyKind Want = iota
	// NotMorphTo is every kind but morph_to.
	NotMorphTo
	// JoinTable is belongs_to_many, morph_to_many, or morphed_by_many.
	JoinTable
	// Parent is belongs_to or morph_to: a relationship through T's own
	// columns.
	Parent
	// Child is a kind whose related rows refer to T: not belongs_to or
	// morph_to.
	Child
)

// A Spec is what one function checks.
type Spec struct {
	Args []Arg
	Want Want
	// Related says how the function checks R against the relationship: R
	// is its model, or one that holds a join row of a join table.
	Related RelatedCheck
	// Aggregate is the aggregate function whose field the relationship
	// needs, as in count, or "".
	Aggregate string
	// Parent is the index of a parent argument that WhereBelongsTo or
	// Associate checks against the relationship, or 0 for none.
	Parent int
	// Operator is the index of the operator that a WhereColumn or a
	// RelatedColumn naming an embedded struct is compared with, which must
	// be =, or 0 for none.
	Operator int
	// Compares is the operator that a method of the WhereEq family passes
	// in place of an Operator argument, or "".
	Compares string
	// Value is the index of the value that the comparison gives an
	// embedded struct, which must be of its type, or 0 for none.
	Value int
	// Adds reports that the function writes column + by, a db.Expr, to
	// its WriteColumn, as Increment and Decrement do.
	Adds bool
	// NilValue is the index of a value that, when nil, makes the framework
	// check the WhereColumn as one of T's columns even when it names an
	// embedded struct, or 0 for none.
	NilValue int
}

// RelatedCheck is how a function checks R.
type RelatedCheck int

const (
	// NoRelated checks nothing.
	NoRelated RelatedCheck = iota
	// SameModel is checkRelated's check: R reads the relationship's model,
	// and holds a join row only for a join table. Through a morph_to
	// relationship, *R implements its interface.
	SameModel
	// ExactModel is Relate's and CreateRelated's check: R is the
	// relationship's model itself.
	ExactModel
)

func path(i int) Arg      { return Arg{i, RelationPath, One} }
func paths(i int) Arg     { return Arg{i, RelationPath, Variadic} }
func name(i int) Arg      { return Arg{i, RelationName, One} }
func names(i int) Arg     { return Arg{i, RelationName, Variadic} }
func column(i int) Arg    { return Arg{i, Column, One} }
func columns(i int) Arg   { return Arg{i, Column, Variadic} }
func where(i int) Arg     { return Arg{i, WhereColumn, One} }
func field(i int) Arg     { return Arg{i, Field, One} }
func write(i int) Arg     { return Arg{i, WriteColumn, One} }
func writes(i int) Arg    { return Arg{i, WriteColumn, Keys} }
func related(i int) Arg   { return Arg{i, RelatedColumn, One} }
func aggregate(i int) Arg { return Arg{i, AggregateColumn, One} }

// builder are the methods of *Builder[T], by name.
var builder = map[string]Spec{
	"With":                        {Args: []Arg{paths(0)}},
	"WithQuery":                   {Args: []Arg{path(0)}, Related: SameModel},
	"Has":                         {Args: []Arg{path(0)}},
	"OrHas":                       {Args: []Arg{path(0)}},
	"DoesntHave":                  {Args: []Arg{path(0)}},
	"OrDoesntHave":                {Args: []Arg{path(0)}},
	"HasCount":                    {Args: []Arg{path(0), {1, CountOperator, One}}},
	"WhereHas":                    {Args: []Arg{path(0)}, Related: SameModel},
	"OrWhereHas":                  {Args: []Arg{path(0)}, Related: SameModel},
	"WhereDoesntHave":             {Args: []Arg{path(0)}, Related: SameModel},
	"OrWhereDoesntHave":           {Args: []Arg{path(0)}, Related: SameModel},
	"WhereHasCount":               {Args: []Arg{path(0), {1, CountOperator, One}}, Related: SameModel},
	"WhereRelation":               {Args: []Arg{path(0), related(1)}, Operator: 2, Value: 3},
	"OrWhereRelation":             {Args: []Arg{path(0), related(1)}, Operator: 2, Value: 3},
	"WhereDoesntHaveRelation":     {Args: []Arg{path(0), related(1)}, Operator: 2, Value: 3},
	"OrWhereDoesntHaveRelation":   {Args: []Arg{path(0), related(1)}, Operator: 2, Value: 3},
	"WhereRelationEq":             {Args: []Arg{path(0), related(1)}, Compares: "=", Value: 2},
	"OrWhereRelationEq":           {Args: []Arg{path(0), related(1)}, Compares: "=", Value: 2},
	"WhereDoesntHaveRelationEq":   {Args: []Arg{path(0), related(1)}, Compares: "=", Value: 2},
	"OrWhereDoesntHaveRelationEq": {Args: []Arg{path(0), related(1)}, Compares: "=", Value: 2},
	"WithCount":                   {Args: []Arg{names(0)}, Want: NotMorphTo, Aggregate: "count"},
	"WithCountQuery":              {Args: []Arg{name(0)}, Want: NotMorphTo, Aggregate: "count", Related: SameModel},
	"WithSum":                     {Args: []Arg{name(0), aggregate(1)}, Want: NotMorphTo, Aggregate: "sum"},
	"WithAvg":                     {Args: []Arg{name(0), aggregate(1)}, Want: NotMorphTo, Aggregate: "avg"},
	"WithMin":                     {Args: []Arg{name(0), aggregate(1)}, Want: NotMorphTo, Aggregate: "min"},
	"WithMax":                     {Args: []Arg{name(0), aggregate(1)}, Want: NotMorphTo, Aggregate: "max"},
	"WithExists":                  {Args: []Arg{names(0)}, Want: NotMorphTo, Aggregate: "exists"},
	"OrderByCount":                {Args: []Arg{name(0)}, Want: NotMorphTo},
	"OrderByCountDesc":            {Args: []Arg{name(0)}, Want: NotMorphTo},
	"WhereBelongsTo":              {Args: []Arg{name(0)}, Want: Parent, Parent: 1},
	"OrWhereBelongsTo":            {Args: []Arg{name(0)}, Want: Parent, Parent: 1},

	"Where":   {Args: []Arg{where(0)}, Operator: 1, Value: 2},
	"OrWhere": {Args: []Arg{where(0)}, Operator: 1, Value: 2},
	// The WhereEq family calls Where with an operator of its own.
	"WhereEq":                   {Args: []Arg{where(0)}, Compares: "=", Value: 1},
	"WhereNe":                   {Args: []Arg{where(0)}, Compares: "!=", Value: 1},
	"WhereGt":                   {Args: []Arg{where(0)}, Compares: ">", Value: 1},
	"WhereGe":                   {Args: []Arg{where(0)}, Compares: ">=", Value: 1},
	"WhereLt":                   {Args: []Arg{where(0)}, Compares: "<", Value: 1},
	"WhereLe":                   {Args: []Arg{where(0)}, Compares: "<=", Value: 1},
	"OrWhereEq":                 {Args: []Arg{where(0)}, Compares: "=", Value: 1},
	"OrWhereNe":                 {Args: []Arg{where(0)}, Compares: "!=", Value: 1},
	"OrWhereGt":                 {Args: []Arg{where(0)}, Compares: ">", Value: 1},
	"OrWhereGe":                 {Args: []Arg{where(0)}, Compares: ">=", Value: 1},
	"OrWhereLt":                 {Args: []Arg{where(0)}, Compares: "<", Value: 1},
	"OrWhereLe":                 {Args: []Arg{where(0)}, Compares: "<=", Value: 1},
	"FromRouteBy":               {Args: []Arg{field(2)}},
	"WhereColumn":               {Args: []Arg{column(0), column(2)}},
	"Join":                      {Args: []Arg{column(1), column(3)}},
	"LeftJoin":                  {Args: []Arg{column(1), column(3)}},
	"RightJoin":                 {Args: []Arg{column(1), column(3)}},
	"GroupBy":                   {Args: []Arg{columns(0)}},
	"Select":                    {Args: []Arg{columns(0)}},
	"Avg":                       {Args: []Arg{column(1)}},
	"CountDistinct":             {Args: []Arg{column(1)}},
	"Max":                       {Args: []Arg{column(1)}},
	"Min":                       {Args: []Arg{column(1)}},
	"Sum":                       {Args: []Arg{column(1)}},
	"Value":                     {Args: []Arg{column(1)}},
	"Pluck":                     {Args: []Arg{column(1)}},
	"Increment":                 {Args: []Arg{write(1)}, Adds: true},
	"Decrement":                 {Args: []Arg{write(1)}, Adds: true},
	"Update":                    {Args: []Arg{writes(1)}},
	"WhereBetween":              {Args: []Arg{column(0)}},
	"WhereDate":                 {Args: []Arg{column(0)}},
	"WhereDay":                  {Args: []Arg{column(0)}},
	"WhereMonth":                {Args: []Arg{column(0)}},
	"WhereYear":                 {Args: []Arg{column(0)}},
	"WhereTime":                 {Args: []Arg{column(0)}},
	"WhereIn":                   {Args: []Arg{column(0)}},
	"WhereNotIn":                {Args: []Arg{column(0)}},
	"WhereNull":                 {Args: []Arg{column(0)}},
	"WhereNotNull":              {Args: []Arg{column(0)}},
	"WhereJSONContains":         {Args: []Arg{column(0)}},
	"WhereJSONDoesntContain":    {Args: []Arg{column(0)}},
	"WhereJSONContainsKey":      {Args: []Arg{column(0)}},
	"WhereJSONDoesntContainKey": {Args: []Arg{column(0)}},
	"WhereJSONLength":           {Args: []Arg{column(0)}},
	"WhereVectorSimilarTo":      {Args: []Arg{column(0)}},
	"WhereFullText":             {Args: []Arg{{0, Column, FullText}}},
	"OrderByRelevance":          {Args: []Arg{{0, Column, FullText}}},
	"WhereLike":                 {Args: []Arg{column(0)}},
	"OrWhereLike":               {Args: []Arg{column(0)}},
	"WhereNotLike":              {Args: []Arg{column(0)}},
	"OrWhereNotLike":            {Args: []Arg{column(0)}},
	"WhereDistinctFrom":         {Args: []Arg{column(0)}},
	"WhereNotDistinctFrom":      {Args: []Arg{column(0)}},
	"WhereAfterToday":           {Args: []Arg{column(0)}},
	"WhereBeforeToday":          {Args: []Arg{column(0)}},
	"WhereFuture":               {Args: []Arg{column(0)}},
	"WherePast":                 {Args: []Arg{column(0)}},
	"WhereNowOrFuture":          {Args: []Arg{column(0)}},
	"WhereNowOrPast":            {Args: []Arg{column(0)}},
	"WhereToday":                {Args: []Arg{column(0)}},
	"WhereTodayOrAfter":         {Args: []Arg{column(0)}},
	"WhereTodayOrBefore":        {Args: []Arg{column(0)}},
	"LimitPer":                  {Args: []Arg{column(0)}},
	"OrderBy":                   {Args: []Arg{column(0)}},
	"OrderByDesc":               {Args: []Arg{column(0)}},
	"OrderByDirection":          {Args: []Arg{column(0)}},
	"OrderByVectorDistance":     {Args: []Arg{column(0)}},
	"InOrderOf":                 {Args: []Arg{column(0)}},
	"Latest":                    {Args: []Arg{column(0)}},
	"Oldest":                    {Args: []Arg{column(0)}},
}

// rule are the methods of UniqueRule[T] and ExistsRule[T], by name.
var rule = map[string]Spec{
	// A nil value makes Where check its column as one of T's, even one
	// that names an embedded struct.
	"Where": {Args: []Arg{where(0)}, NilValue: 1},
	// UniqueRule's Ignore takes a T, a *T, or an ID, and checks no strings.
	"Ignore": {},
}

// functions are the package's functions, by name.
var functions = map[string]Spec{
	"Load":              {Args: []Arg{paths(2)}},
	"LoadMany":          {Args: []Arg{paths(2)}},
	"LoadMissing":       {Args: []Arg{paths(2)}},
	"LoadManyMissing":   {Args: []Arg{paths(2)}},
	"LoadQuery":         {Args: []Arg{path(2)}, Related: SameModel},
	"LoadManyQuery":     {Args: []Arg{path(2)}, Related: SameModel},
	"LoadCount":         {Args: []Arg{names(2)}, Want: NotMorphTo, Aggregate: "count"},
	"LoadExists":        {Args: []Arg{names(2)}, Want: NotMorphTo, Aggregate: "exists"},
	"LoadSum":           {Args: []Arg{name(2), aggregate(3)}, Want: NotMorphTo, Aggregate: "sum"},
	"LoadAvg":           {Args: []Arg{name(2), aggregate(3)}, Want: NotMorphTo, Aggregate: "avg"},
	"LoadMin":           {Args: []Arg{name(2), aggregate(3)}, Want: NotMorphTo, Aggregate: "min"},
	"LoadMax":           {Args: []Arg{name(2), aggregate(3)}, Want: NotMorphTo, Aggregate: "max"},
	"Related":           {Args: []Arg{name(1)}, Want: NotMorphTo, Related: SameModel},
	"Associate":         {Args: []Arg{name(1)}, Want: Parent, Parent: 2},
	"Associated":        {Args: []Arg{name(1)}, Want: Parent},
	"Relate":            {Args: []Arg{name(1)}, Want: Child, Related: ExactModel},
	"CreateRelated":     {Args: []Arg{name(2)}, Want: Child, Related: ExactModel},
	"CreateManyRelated": {Args: []Arg{name(2)}, Want: Child, Related: ExactModel},
	"Attach":            {Args: []Arg{name(2)}, Want: JoinTable},
	"AttachWith":        {Args: []Arg{name(2)}, Want: JoinTable},
	"UpdateJoinRow":     {Args: []Arg{name(2)}, Want: JoinTable},
	"Detach":            {Args: []Arg{name(2)}, Want: JoinTable},
	"Sync":              {Args: []Arg{name(2)}, Want: JoinTable},
	"SyncWith":          {Args: []Arg{name(2)}, Want: JoinTable},
	"Toggle":            {Args: []Arg{name(2)}, Want: JoinTable},

	"Update":         {Args: []Arg{writes(2)}},
	"Increment":      {Args: []Arg{write(2)}, Adds: true},
	"Decrement":      {Args: []Arg{write(2)}, Adds: true},
	"FirstOrCreate":  {Args: []Arg{{1, WhereColumn, Keys}, {2, CreateColumn, Keys}}},
	"UpdateOrCreate": {Args: []Arg{{1, WhereColumn, Keys}, {2, CreateColumn, Keys}}},
	"Upsert":         {Args: []Arg{{2, Field, List}, {3, Field, Variadic}}},
	"FromRouteBy":    {Args: []Arg{field(2)}},
	"Unique":         {Args: []Arg{{0, Field, Variadic}}},
	"Exists":         {Args: []Arg{{0, Field, Variadic}}},
}

// A factoryMethod is a method of *factory.Factory[M] that checks a
// relationship name.
type factoryMethod struct {
	// calls are the model functions the method calls on a new(M), in
	// order, with its first argument as the relationship. Each checks what
	// its row in functions says.
	calls []string
	// atCreate reports that the method calls them only when Create runs,
	// once model.Create[M] has inserted the model.
	atCreate bool
}

// factory are the methods of *factory.Factory[M] that pass a relationship
// name to model functions, by name (factory/factory.go of go.laravel.com
// v0.3.0).
var factory = map[string]factoryMethod{
	"For": {calls: []string{"Associated"}},
	"Has": {calls: []string{"Relate"}},
	// HasOne calls Has.
	"HasOne":     {calls: []string{"Relate"}},
	"HasWith":    {calls: []string{"Relate", "AttachWith"}},
	"Attach":     {calls: []string{"Attach"}, atCreate: true},
	"AttachWith": {calls: []string{"AttachWith"}, atCreate: true},
}

// viaFactory returns the spec of the model function fn as a factory
// method calls it: with the relationship as the method's first argument.
func viaFactory(fn string) *Spec {
	spec := functions[fn]
	spec.Args = []Arg{name(0)}

	return &spec
}

// A Call is a call into the model package.
type Call struct {
	Expr *ast.CallExpr
	// Name is the function's name, or the method's.
	Name string
	// Method reports whether the call is to a method.
	Method bool
	// Spec is what the function checks, or nil for one that checks no
	// strings.
	Spec *Spec
	// Model is the type argument T, or nil.
	Model types.Type
	// Related is the type argument R, or nil.
	Related types.Type
	// Interface is the type argument I, which FindMorph takes as a
	// morph_to relationship's interface, or nil.
	Interface types.Type
	// AtCreate reports that a factory method makes the call only when
	// Create runs, after model.Create[T] has inserted the model.
	AtCreate bool
}

// Of returns the calls into the model package that call makes, in the
// order it makes them: one for a call into the model package, those of
// its row in factory for a factory method, and none for another call.
func Of(info *types.Info, call *ast.CallExpr) []Call {
	fn, ok := typeutil.Callee(info, call).(*types.Func)
	if !ok || fn.Pkg() == nil {
		return nil
	}
	fn = fn.Origin()
	c := Call{Expr: call, Name: fn.Name()}
	if sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok {
		// A method expression takes its receiver first, so the arguments
		// the table counts start after it.
		if s, ok := info.Selections[sel]; ok && s.Kind() == types.MethodExpr && len(call.Args) > 0 {
			shifted := *call
			shifted.Args = call.Args[1:]
			c.Expr = &shifted
		}
	}
	args := typeArgs(info, call, fn)
	c.Model, c.Related, c.Interface = args["T"], args["R"], args["I"]

	switch fn.Pkg().Path() {
	case modelPath:
		c.Method = fn.Signature().Recv() != nil
		c.Spec = specOf(fn)

		return []Call{c}
	case factoryPath:
		// Only Factory's methods have these names in the package.
		method, ok := factory[fn.Name()]
		if !ok {
			return nil
		}
		// Factory's type parameter is M, and Has's R is its children's.
		c.Model, c.AtCreate = args["M"], method.atCreate
		var out []Call
		for _, name := range method.calls {
			c.Name, c.Spec = name, viaFactory(name)
			out = append(out, c)
		}

		return out
	}

	return nil
}

// specOf returns what fn, a function or method of the model package, checks,
// or nil.
func specOf(fn *types.Func) *Spec {
	var table map[string]Spec
	if recv := fn.Signature().Recv(); recv != nil {
		// The method of an interface literal has an unnamed receiver, and
		// checks no strings.
		if n, ok := types.Unalias(deref(recv.Type())).(*types.Named); ok {
			switch n.Obj().Name() {
			case "Builder":
				table = builder
			case "UniqueRule", "ExistsRule":
				table = rule
			}
		}
	} else {
		table = functions
	}
	if spec, ok := table[fn.Name()]; ok {
		return &spec
	}

	return nil
}

// typeArgs maps the names of fn's type parameters, and of its receiver's,
// to the types the call instantiates them with.
func typeArgs(info *types.Info, call *ast.CallExpr, fn *types.Func) map[string]types.Type {
	args := map[string]types.Type{}
	fun := ast.Unparen(call.Fun)
	switch f := fun.(type) {
	case *ast.IndexExpr:
		fun = f.X
	case *ast.IndexListExpr:
		fun = f.X
	}
	var id *ast.Ident
	switch f := ast.Unparen(fun).(type) {
	case *ast.Ident:
		id = f
	case *ast.SelectorExpr:
		id = f.Sel
		if sel, ok := info.Selections[f]; ok {
			if named, ok := deref(sel.Recv()).(*types.Named); ok {
				params := named.Origin().TypeParams()
				for i := range params.Len() {
					args[params.At(i).Obj().Name()] = named.TypeArgs().At(i)
				}
			}
		}
	}
	if inst, ok := info.Instances[id]; ok {
		params := fn.Signature().TypeParams()
		for i := range min(params.Len(), inst.TypeArgs.Len()) {
			args[params.At(i).Obj().Name()] = inst.TypeArgs.At(i)
		}
	}

	return args
}

func deref(t types.Type) types.Type {
	if p, ok := types.Unalias(t).(*types.Pointer); ok {
		return p.Elem()
	}

	return t
}

// Usable reports whether t is a type whose schema the analysis can read
// as the framework would.
func Usable(t types.Type) bool {
	return t != nil && !schema.HasTypeParam(t)
}

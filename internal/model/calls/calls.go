// Package calls finds the calls into go.laravel.com/model that take
// relationship and column names as strings, and says what the framework
// does with each one. It finds the methods of go.laravel.com/factory's
// Factory that pass a relationship name to model functions too, and the
// auth.ModelUsers values that log a user in by a column.
package calls

import (
	"cmp"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/model/schema"
)

// modelPath is the import path of the framework's model package.
const modelPath = "go.laravel.com/model"

// factoryPath is the import path of the framework's factory package.
const factoryPath = "go.laravel.com/factory"

// authPath is the import path of the framework's auth package.
const authPath = "go.laravel.com/auth"

// rootPath is the import path of the framework's root package, laravel.
const rootPath = "go.laravel.com"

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
	// Last is a ...string parameter that takes at most one string. With
	// none, the framework picks the relationship that fits the call's
	// types, or the Spec's Default column. With more than one, it panics.
	Last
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
	// Parent reports that the argument just before the relationship name
	// is a parent model, which WhereBelongsTo and Associate check against
	// the relationship.
	Parent bool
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
	// Gives is the type of the value that the function itself compares an
	// embedded struct with, in place of a Value argument, or "".
	Gives string
	// Adds reports that the function writes column + by, a db.Expr, to
	// its WriteColumn, as Increment and Decrement do.
	Adds bool
	// NilValue is the index of a value that, when nil, makes the framework
	// check the WhereColumn as one of T's columns even when it names an
	// embedded struct, or 0 for none.
	NilValue int
	// Caller is the name that the framework's messages give the call when
	// they count a Last argument, as in model.Relate, or "".
	Caller string
	// Default is the column that a Column given as Last with no string
	// names, or "".
	Default string
	// Infers is the name that the framework's message gives the call when
	// it is passed no relationship name and the related values aren't
	// models, so it can't infer a join-table relationship, as in
	// model.AttachTo. "" for a call that doesn't infer one.
	Infers string
	// Struct reports that the call's Parent must be a struct or a pointer
	// to one, as Associate checks before anything else.
	Struct bool
}

// ParentIndex returns the index of the call's parent argument, which comes
// just before the relationship name, or -1 for a spec without one.
func (s *Spec) ParentIndex() int {
	i := slices.IndexFunc(s.Args, func(a Arg) bool { return a.Role == RelationName })
	if !s.Parent || i < 0 {
		return -1
	}

	return s.Args[i].Index - 1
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
	// ParentModel is factory.For's check: a belongs_to relationship's type
	// is R itself, and for a morph_to relationship *R implements its
	// interface.
	ParentModel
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
func last(i int) Arg      { return Arg{i, RelationName, Last} }

// builder are the methods of *Builder[T], by name.
var builder = map[string]Spec{
	"With":                        {Args: []Arg{paths(0)}},
	"WithWhere":                   {Args: []Arg{path(0)}, Related: SameModel},
	"Has":                         {Args: []Arg{path(0)}},
	"OrHas":                       {Args: []Arg{path(0)}},
	"DoesntHave":                  {Args: []Arg{path(0)}},
	"OrDoesntHave":                {Args: []Arg{path(0)}},
	"HasCount":                    {Args: []Arg{path(0), {1, CountOperator, One}}},
	"HasWhere":                    {Args: []Arg{path(0)}, Related: SameModel},
	"OrHasWhere":                  {Args: []Arg{path(0)}, Related: SameModel},
	"DoesntHaveWhere":             {Args: []Arg{path(0)}, Related: SameModel},
	"OrDoesntHaveWhere":           {Args: []Arg{path(0)}, Related: SameModel},
	"HasCountWhere":               {Args: []Arg{path(0), {1, CountOperator, One}}, Related: SameModel},
	"WhereRelation":               {Args: []Arg{path(0), related(1)}, Operator: 2, Value: 3},
	"OrWhereRelation":             {Args: []Arg{path(0), related(1)}, Operator: 2, Value: 3},
	"WhereDoesntHaveRelation":     {Args: []Arg{path(0), related(1)}, Operator: 2, Value: 3},
	"OrWhereDoesntHaveRelation":   {Args: []Arg{path(0), related(1)}, Operator: 2, Value: 3},
	"WhereRelationEq":             {Args: []Arg{path(0), related(1)}, Compares: "=", Value: 2},
	"OrWhereRelationEq":           {Args: []Arg{path(0), related(1)}, Compares: "=", Value: 2},
	"WhereDoesntHaveRelationEq":   {Args: []Arg{path(0), related(1)}, Compares: "=", Value: 2},
	"OrWhereDoesntHaveRelationEq": {Args: []Arg{path(0), related(1)}, Compares: "=", Value: 2},
	"WithCount":                   {Args: []Arg{names(0)}, Want: NotMorphTo, Aggregate: "count"},
	"WithCountWhere":              {Args: []Arg{name(0)}, Want: NotMorphTo, Aggregate: "count", Related: SameModel},
	"WithSum":                     {Args: []Arg{name(0), aggregate(1)}, Want: NotMorphTo, Aggregate: "sum"},
	"WithAvg":                     {Args: []Arg{name(0), aggregate(1)}, Want: NotMorphTo, Aggregate: "avg"},
	"WithMin":                     {Args: []Arg{name(0), aggregate(1)}, Want: NotMorphTo, Aggregate: "min"},
	"WithMax":                     {Args: []Arg{name(0), aggregate(1)}, Want: NotMorphTo, Aggregate: "max"},
	"WithExists":                  {Args: []Arg{names(0)}, Want: NotMorphTo, Aggregate: "exists"},
	"OrderByCount":                {Args: []Arg{name(0)}, Want: NotMorphTo},
	"OrderByCountDesc":            {Args: []Arg{name(0)}, Want: NotMorphTo},
	"WhereBelongsTo":              {Args: []Arg{last(1)}, Want: Parent, Parent: true, Caller: "WhereBelongsTo"},
	"OrWhereBelongsTo":            {Args: []Arg{last(1)}, Want: Parent, Parent: true, Caller: "OrWhereBelongsTo"},
	// WithRequired calls Has, then With.
	"WithRequired": {Args: []Arg{path(0)}},
	// WithRequiredWhere calls HasWhere, then WithWhere.
	"WithRequiredWhere": {Args: []Arg{path(0)}, Related: SameModel},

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
	"Latest":                    {Args: []Arg{{0, Column, Last}}, Caller: "model.Latest", Default: "created_at"},
	"Oldest":                    {Args: []Arg{{0, Column, Last}}, Caller: "model.Oldest", Default: "created_at"},
	"WhereContains":             {Args: []Arg{column(0)}},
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
	"LoadWhere":         {Args: []Arg{path(2)}, Related: SameModel},
	"LoadManyWhere":     {Args: []Arg{path(2)}, Related: SameModel},
	"LoadCount":         {Args: []Arg{names(2)}, Want: NotMorphTo, Aggregate: "count"},
	"LoadExists":        {Args: []Arg{names(2)}, Want: NotMorphTo, Aggregate: "exists"},
	"LoadSum":           {Args: []Arg{name(2), aggregate(3)}, Want: NotMorphTo, Aggregate: "sum"},
	"LoadAvg":           {Args: []Arg{name(2), aggregate(3)}, Want: NotMorphTo, Aggregate: "avg"},
	"LoadMin":           {Args: []Arg{name(2), aggregate(3)}, Want: NotMorphTo, Aggregate: "min"},
	"LoadMax":           {Args: []Arg{name(2), aggregate(3)}, Want: NotMorphTo, Aggregate: "max"},
	"Related":           {Args: []Arg{last(1)}, Want: NotMorphTo, Related: SameModel, Caller: "model.Related"},
	"Associate":         {Args: []Arg{last(2)}, Want: Parent, Parent: true, Struct: true, Caller: "model.Associate"},
	"Associated":        {Args: []Arg{name(1)}, Want: Parent},
	"Relate":            {Args: []Arg{last(2)}, Want: Child, Related: ExactModel, Caller: "model.Relate"},
	"CreateRelated":     {Args: []Arg{last(3)}, Want: Child, Related: ExactModel, Caller: "model.CreateRelated"},
	"CreateManyRelated": {Args: []Arg{last(3)}, Want: Child, Related: ExactModel, Caller: "model.CreateManyRelated"},
	// Attach, Detach, and AttachMissing take no name, and infer the
	// relationship from the models they are given.
	"Attach":            {Want: JoinTable, Infers: "model.AttachTo"},
	"Detach":            {Want: JoinTable, Infers: "model.DetachFrom"},
	"AttachMissing":     {Want: JoinTable, Infers: "model.AttachMissingTo"},
	"AttachTo":          {Args: []Arg{name(2)}, Want: JoinTable},
	"DetachFrom":        {Args: []Arg{name(2)}, Want: JoinTable},
	"AttachMissingTo":   {Args: []Arg{name(2)}, Want: JoinTable},
	"AttachWith":        {Args: []Arg{last(3)}, Want: JoinTable, Caller: "model.AttachWith", Infers: "model.AttachWith"},
	"AttachMissingWith": {Args: []Arg{last(3)}, Want: JoinTable, Caller: "model.AttachMissingWith", Infers: "model.AttachMissingWith"},
	"UpdateJoinRow":     {Args: []Arg{last(4)}, Want: JoinTable, Caller: "model.UpdateJoinRow", Infers: "model.UpdateJoinRow"},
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
	// name is the method's relationship name, or the zero Arg for Attach,
	// which takes none.
	name Arg
	// calls are what the method calls when it is called, in order: a row
	// of relationOf for the framework's hooks.FactoryRelation, which
	// finds the relationship, then model functions on a new(M) with the
	// relationship it found. Each checks what its row says.
	calls []string
	// atCreate are the model functions the method calls when Create
	// runs, once model.Create[M] has inserted the model.
	atCreate []string
}

// factory are the methods of *factory.Factory[M] that pass a relationship
// name to model functions, by name (factory/factory.go of go.laravel.com
// v0.4.0).
var factory = map[string]factoryMethod{
	"For": {name: last(1), calls: []string{"factory.For", "Associated"}},
	// Has, HasOne, and HasWith call has.
	"Has":     {name: last(2), calls: []string{"factory.Has", "Relate"}},
	"HasOne":  {name: last(1), calls: []string{"factory.HasOne", "Relate"}},
	"HasWith": {name: last(3), calls: []string{"factory.HasWith", "Relate", "AttachWith"}},
	// Attach finds the relationship as AttachTo, then calls AttachTo.
	"Attach":     {calls: []string{"factory.AttachTo"}, atCreate: []string{"AttachTo"}},
	"AttachTo":   {name: name(0), atCreate: []string{"AttachTo"}},
	"AttachWith": {name: last(1), calls: []string{"factory.AttachWith"}, atCreate: []string{"AttachWith"}},
}

// relationOf is what the framework's hooks.FactoryRelation
// (model/reflected.go of go.laravel.com v0.4.0) checks for each factory
// method, by the name its messages give the method. Given a name, it
// finds the relationship by it, and for For checks its kind and that it
// accepts the parent. Given none, it picks the one relationship that fits
// the types, which the analyzer doesn't mirror.
var relationOf = map[string]Spec{
	"factory.For":        {Want: Parent, Related: ParentModel, Caller: "factory.For"},
	"factory.Has":        {Caller: "factory.Has"},
	"factory.HasOne":     {Caller: "factory.HasOne"},
	"factory.HasWith":    {Caller: "factory.HasWith"},
	"factory.AttachTo":   {Caller: "factory.AttachTo", Infers: "factory.AttachTo"},
	"factory.AttachWith": {Caller: "factory.AttachWith", Infers: "factory.AttachWith"},
}

// viaFactory returns the spec of fn, a row of relationOf or a model
// function, as a factory method calls it: with the method's name.
func viaFactory(fn string, name Arg) *Spec {
	spec, ok := relationOf[fn]
	if !ok {
		spec = functions[fn]
	}
	spec.Args = nil
	if name.Role != 0 {
		spec.Args = []Arg{name}
	}

	return &spec
}

// login is what ModelUsers.FindForLogin (auth/users.go:81-85 of
// go.laravel.com v0.4.0) checks: it calls Where on a Query[U] with
// Username, =, and the login, a string.
var login = Spec{Args: []Arg{where(0)}, Compares: "=", Gives: "string"}

// A Call is a call into the model package.
type Call struct {
	// Expr is the call. The one argument of FindForLogin's is the value
	// of Username, wherever the call's source gives it.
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
	// Key is the type of the related values that a call which infers a
	// join-table relationship is given: its type argument K, or else R.
	Key types.Type
	// AtCreate reports that a factory method makes the call only when
	// Create runs, after model.Create[T] has inserted the model.
	AtCreate bool
}

// Of returns the calls into the model package that call makes, in the
// order it makes them: one for a call into the model package, those of
// its row in factory for a factory method, FindForLogin's for a call that
// loginColumn reads, and none for another call.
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
	c.Key = cmp.Or(args["K"], args["R"])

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
		c.Model = args["M"]
		if fn.Name() == "For" {
			// For takes a model or a factory, and panics on anything else
			// before it finds the relationship.
			c.Related = parentModel(info, c.Expr)
			if c.Related == nil {
				return nil
			}
		}
		var out []Call
		for _, name := range method.calls {
			c.Name, c.Spec = name, viaFactory(name, method.name)
			out = append(out, c)
		}
		c.AtCreate = true
		for _, name := range method.atCreate {
			c.Name, c.Spec = name, viaFactory(name, method.name)
			out = append(out, c)
		}

		return out
	case authPath, rootPath:
		column, user := loginColumn(info, call, fn)
		if column == nil {
			return nil
		}
		given := *call
		given.Args = []ast.Expr{column}

		return []Call{{Expr: &given, Name: "FindForLogin", Method: true, Spec: &login, Model: user}}
	}

	return nil
}

// loginColumn returns the constant that Username holds in the
// auth.ModelUsers whose FindForLogin runs for call, a call of fn, and the
// user type it queries. It returns nil unless call gives the framework
// that value as it is written: it calls FindForLogin on it, or passes it
// to laravel.Users, whose value the framework finds each login with. An
// empty Username, which means email, gives nil too.
//
// The value is a literal of auth.ModelUsers, or of a struct that embeds
// one, or a pointer to either. A struct whose FindForLogin is another
// method, such as its own, doesn't read Username for a login.
func loginColumn(info *types.Info, call *ast.CallExpr, fn *types.Func) (ast.Expr, types.Type) {
	var users ast.Expr
	switch {
	case fn.FullName() == rootPath+".Users":
		users = call.Args[0]
	case findsForLogin(fn):
		// A method expression's X is a type, which holds no Username.
		users = ast.Unparen(call.Fun).(*ast.SelectorExpr).X
	default:
		return nil, nil
	}
	t := info.TypeOf(users)
	method, index, _ := types.LookupFieldOrMethod(t, true, nil, "FindForLogin")
	if !findsForLogin(method) {
		return nil, nil
	}
	// path is the fields from t to the ModelUsers that the method is
	// promoted from, then Username.
	var path []*types.Var
	for _, i := range index[:len(index)-1] {
		field := structOf(t).Field(i)
		path, t = append(path, field.Origin()), field.Type()
	}
	path = append(path, structOf(t).Field(0).Origin())
	column := users
	for len(path) > 0 {
		column, path = follow(info, column, path)
	}
	if value := info.Types[column].Value; value == nil || value.ExactString() == `""` {
		return nil, nil
	}

	return column, types.Unalias(deref(t)).(*types.Named).TypeArgs().At(0)
}

// findsForLogin reports whether obj is the FindForLogin of auth.ModelUsers.
func findsForLogin(obj types.Object) bool {
	fn, ok := obj.(*types.Func)
	if !ok || fn.Name() != "FindForLogin" || fn.Pkg().Path() != authPath {
		return false
	}
	// The package's Users is an interface with a method of this name.
	n, ok := types.Unalias(deref(fn.Signature().Recv().Type())).(*types.Named)

	return ok && n.Obj().Name() == "ModelUsers"
}

// follow returns the value that e, a struct literal or a pointer to one,
// gives to a field of path, and the path after that field. A key can name
// a field that the struct promotes, further along path. It returns nil and
// no path when e isn't a literal, or gives none of path's fields a value.
func follow(info *types.Info, e ast.Expr, path []*types.Var) (ast.Expr, []*types.Var) {
	lit := structLiteral(e)
	if lit == nil {
		return nil, nil
	}
	for i, elt := range lit.Elts {
		var field *types.Var
		value := elt
		if kv, ok := elt.(*ast.KeyValueExpr); ok {
			// A key of a struct literal is a field's name.
			field, value = info.Uses[kv.Key.(*ast.Ident)].(*types.Var), kv.Value
		} else {
			field = structOf(info.TypeOf(lit)).Field(i)
		}
		if at := slices.Index(path, field.Origin()); at >= 0 {
			return value, path[at+1:]
		}
	}

	return nil, nil
}

// structLiteral returns the composite literal that e is, or that it takes
// the address of, or nil.
func structLiteral(e ast.Expr) *ast.CompositeLit {
	e = ast.Unparen(e)
	if u, ok := e.(*ast.UnaryExpr); ok && u.Op == token.AND {
		e = ast.Unparen(u.X)
	}
	lit, _ := e.(*ast.CompositeLit)

	return lit
}

// structOf returns the struct that t, a struct type or a pointer to one,
// has or points to.
func structOf(t types.Type) *types.Struct {
	return deref(t).Underlying().(*types.Struct)
}

// parentModel returns the parent model that the first argument of call,
// a call of Factory's For, gives: M for a *factory.Factory[M], or the
// struct of a struct or a pointer to one. It returns nil for any other
// argument, on which For panics or may. For's modelValue
// (factory/factory.go) panics on a model whose ID is zero before it finds
// the relationship. A model is taken to have one, as a pointer in a
// variable is taken to be non-nil, since For's checks after it need it.
func parentModel(info *types.Info, call *ast.CallExpr) types.Type {
	// For's first parameter isn't variadic, so the argument is there.
	t := info.TypeOf(call.Args[0])
	if types.IsInterface(t) {
		return nil
	}
	if p, ok := types.Unalias(t).(*types.Pointer); ok {
		t = p.Elem()
		n, ok := types.Unalias(t).(*types.Named)
		if ok && n.Obj().Pkg() != nil && n.Obj().Pkg().Path() == factoryPath && n.Obj().Name() == "Factory" && n.TypeArgs().Len() == 1 {
			return n.TypeArgs().At(0)
		}
	}
	if _, ok := t.Underlying().(*types.Struct); !ok || mayHaveZeroID(info, call.Args[0], t) {
		return nil
	}

	return t
}

// mayHaveZeroID reports whether arg, a struct of type t or a pointer to
// one, is a composite literal whose ID modelValue may find zero: one that
// leaves out an ID of t's own or sets it to a constant zero, or any literal
// of a t that gets its ID from an embedded struct. The ID of any other
// argument is taken to be set.
func mayHaveZeroID(info *types.Info, arg ast.Expr, t types.Type) bool {
	lit := structLiteral(arg)
	if lit == nil {
		return false
	}
	obj, index, _ := types.LookupFieldOrMethod(t, false, nil, "ID")
	if _, field := obj.(*types.Var); !field {
		return false
	}
	if len(index) > 1 {
		return true
	}
	for i, elt := range lit.Elts {
		value := elt
		if kv, ok := elt.(*ast.KeyValueExpr); ok {
			if key, ok := kv.Key.(*ast.Ident); !ok || key.Name != "ID" {
				continue
			}
			value = kv.Value
		} else if i != index[0] {
			continue
		}
		v := info.Types[value].Value
		if v != nil && v.Kind() == constant.String {
			return constant.StringVal(v) == ""
		}
		// ToComplex makes any other constant Unknown, whose sign is 1.
		return v != nil && constant.Sign(constant.ToComplex(v)) == 0
	}

	return true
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

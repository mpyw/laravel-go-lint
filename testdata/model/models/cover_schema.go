package models

// HookAndEmbed's Creating method takes an int, so it isn't the framework's
// hook. The framework panics on it before it reads Extra's tag.
type HookAndEmbed struct {
	ID    int64
	Extra int `db:",embed"`
}

func (*HookAndEmbed) Creating(int) error { return nil }

// Strs is a slice, which a db:",embed" field can't be.
type Strs[T any] []T

// LiteralEmbed's Extra names a struct literal in its type argument, which
// reflect writes in the framework's message in a way the analysis doesn't
// follow.
type LiteralEmbed struct {
	ID    int64
	Extra Strs[struct{ X int }] `db:",embed"`
}

// BadJoin holds a join row, but has a third field.
type BadJoin struct {
	Role
	Level string
	Join  Membership `model:"join"`
}

// LoopMember embeds a pointer to itself, so db.Fields recurses until the
// stack overflows reading LoopJoin's join row.
type LoopMember struct {
	Level string
	*LoopMember
}

type LoopJoin struct {
	Role
	Join LoopMember `model:"join"`
}

var routeKey = "name"

// VarRouted's RouteKeyName returns a variable, whose value the analysis
// doesn't know.
type VarRouted struct {
	ID   int64
	Name string
}

func (VarRouted) RouteKeyName() string { return routeKey }

// KeyBase is the struct that PtrKeyed reaches its key through, by a
// pointer.
type KeyBase struct {
	ID int64
}

type PtrKeyed struct {
	*KeyBase
	Name string
}

type ShallowBase struct {
	ID int64
}

// ShadowedKey's own ID is shallower than ShallowBase's, so it's both the
// id column and the key.
type ShadowedKey struct {
	ShallowBase
	ID int64
}

type VisitBase struct {
	Name string
}

type VisitKey struct {
	ID int64
}

type VisitWrap struct {
	VisitBase
	VisitKey
}

// Revisit reaches VisitBase again through VisitWrap, one depth deeper,
// where reflect's FieldByName skips it and finds the key in VisitKey.
type Revisit struct {
	VisitBase
	VisitWrap
}

// Score is a column that Scored embeds, which isn't a struct.
type Score int

type Scored struct {
	Score
	ID int64
}

// TwiceKey is reached twice at the depth of its ID, through TwiceMid,
// which TwiceTop reaches twice, so reflect finds no ID in TwiceTop.
type TwiceKey struct {
	ID int64
}

type TwiceMid struct{ TwiceKey }

type TwiceLeft struct{ TwiceMid }

type TwiceRight struct{ TwiceMid }

type TwiceTop struct {
	TwiceLeft
	TwiceRight
}

// InnerCycle embeds a pointer to itself, so the framework's embedsOf
// recurses on OuterCycle until the stack overflows.
type InnerCycle struct {
	Name string
	*InnerCycle
}

type OuterCycle struct {
	ID int64
	InnerCycle
}

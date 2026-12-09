package models

// Coin is a struct whose first column isn't Money's.
type Coin struct {
	Cents int64
	Unit  string
}

// TwoTotals has two embeds called total. The framework's embedsOf lists
// both, and a condition on total takes the first, Money.
type TwoTotals struct {
	ID    int64
	Total Money `db:",embed"`
	Sum   Coin  `db:"total,embed"`
}

// coverHidden is reached through an unexported pointer, which db.Fields
// doesn't follow, but the framework's embedsOf does.
type coverHidden struct {
	Cost Money `db:",embed"`
}

// CoverWrap is an embedded struct that holds an embed.
type CoverWrap struct {
	Price Money `db:",embed"`
}

// DeepEmbeds has embeds that db.Fields gives no columns, but the
// framework's embedsOf finds: in an unexported pointer, in an embedded
// struct, tagged db:"-", and on a relationship.
type DeepEmbeds struct {
	ID        int64
	CountryID int64
	*coverHidden
	CoverWrap
	Skip    Money    `db:"-,embed"`
	Country *Country `model:"belongs_to" db:",embed"`
}

// PtrJoin holds a join row, but embeds a pointer to its model.
type PtrJoin struct {
	*Role
	Join Membership `model:"join"`
}

// PtrRowJoin holds a join row, but its join row is a pointer.
type PtrRowJoin struct {
	Role
	Join *Membership `model:"join"`
}

// TwoHooks has two wrong hooks, which the framework checks in a map's
// order, so it panics on either.
type TwoHooks struct {
	ID   int64
	Name string
}

func (*TwoHooks) Creating() {}

func (*TwoHooks) Deleting() {}

var routeSlug = "slug"

// VarMisrouted's RouteKeyName returns a variable, whose value the analysis
// doesn't know. The framework panics on it, since slug isn't a column.
type VarMisrouted struct {
	ID   int64
	Name string
}

func (VarMisrouted) RouteKeyName() string { return routeSlug }

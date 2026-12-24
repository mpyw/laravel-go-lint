package tag

import (
	"context"

	"go.laravel.com/model"
)

type PromotedBase struct {
	ID    int64
	Owner *Owner `model:"belongs_to"` // want `the owner relationship reads PromotedBase's owner_id column, but PromotedBase has no field for it(?<hint> \(add the field OwnerID to PromotedBase, or name its column with foreign_key\))$`
}

// PromotedRow's relationships are PromotedBase's, which the framework
// promotes to the join row. Related(&PromotedRow{}, "owner") panics with
// the message above, word for word, since the framework names a join row
// by the model it embeds. That is PromotedBase's to report, so PromotedRow has no want,
// and its trigger doesn't run it.
type PromotedRow struct {
	PromotedBase
	Join Membership `model:"join"`
}

func init() {
	Triggers["PromotedBase"] = func(context.Context) { model.Related[Owner](&PromotedBase{ID: 1}, "owner") }
	Triggers["PromotedRow"] = func(context.Context) {}
}

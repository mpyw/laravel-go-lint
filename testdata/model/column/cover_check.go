package column

import (
	"context"
	"unsafe"

	"go.laravel.com/db"
	"go.laravel.com/model"

	. "example.com/app/model/models"
)

type chkNone struct{}

type chkWrap struct{ chkNone }

type ChkHolder struct {
	Address Address `db:",embed"`
}

// chkDeep reaches chkNone twice, and its address through a pointer to an
// embedded struct.
type chkDeep struct {
	ID int64
	chkNone
	chkWrap
	*ChkHolder
}

var (
	chkColumns = []string{"email"}
	chkDeepRow = chkDeep{ID: 1, ChkHolder: &ChkHolder{}}
	chkPointer unsafe.Pointer
)

// chkUpdateArgs returns the arguments of a model.Update, which a call
// passes as one.
func chkUpdateArgs() (context.Context, *User, db.Values) {
	row := User{ID: 1}
	return ctx, &row, db.Values{"name": "x"}
}

// Cases for the paths through the call checks that the other cases miss:
// a rule's columns spread from a slice, an embed's column to create, the
// arguments of a call passed as one, and an embed in an embedded struct.
func init() {
	Rules = append(Rules,
		func() { _ = model.Unique[User](chkColumns...) },
	)
	Writes = append(Writes,
		func() {
			_, _, _ = model.FirstOrCreate[User](ctx, db.Values{"email": "x"}, db.Values{"address": a})
		},
		func() { _ = model.Update(chkUpdateArgs()) },
		func() { _ = model.Update(ctx, &u, db.Values{"address": &money}) },     // want `User's address is a models.Address, which spans the columns address_\*, but it was given a \*models.Money`
		func() { _ = model.Update(ctx, &chkDeepRow, db.Values{"address": 5}) }, // want `chkDeep's address is a models.Address, which spans the columns address_\*, but it was given a int`
	)
}

// ChkUnsure holds calls on which the framework panics with a message that
// another analyzer reports, or that names a type modelcolumn doesn't know
// how reflect spells, so modelcolumn reports none of them. The oracle
// doesn't run it.
func ChkUnsure() {
	model.Query[User]().WithAvg("posts", "votes")
	_ = model.Update(ctx, &u, db.Values{"address": []int{1}})
	_ = model.Update(ctx, &u, db.Values{"address": Box[int]{}})
	_ = model.Update(ctx, &u, db.Values{"address": chkPointer})
}

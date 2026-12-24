package column

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	. "example.com/app/model/models"
)

// hintMade has a column of a time whose name is close to created_at.
type hintMade struct {
	ID      int64
	Created *time.Time
}

// hintChanged has the time of its last change only.
type hintChanged struct {
	ID        int64
	UpdatedAt time.Time
}

// hintText has a key that isn't a number, so its order says nothing of age.
type hintText struct {
	ID string
}

// hintHooked has an Updating method that isn't the framework's hook, and hintUpdating the
// hook.
type hintHooked struct {
	ID int64
}

func (*hintHooked) Updating(context.Context) error { return nil }

type hintUpdating struct {
	ID int64
}

func (*hintUpdating) Updating(ctx context.Context, values db.Values) error { return nil }

// Cases for the hints after the framework's words, with each fix that they name. A want
// that ends in $ has none.
func init() {
	Columns = append(Columns,
		func() { model.Query[User]().Latest("id") },
		func() { model.Query[hintMade]().Oldest("created") },
		func() { model.Query[hintMade]().Oldest() },    // want `hintMade has no column "created_at": its columns are id, created(?<hint> \(Oldest\(\) orders by created_at: name another column, such as "created"\))$`
		func() { model.Query[hintChanged]().Latest() }, // want `hintChanged has no column "created_at": its columns are id, updated_at(?<hint> \(Latest\(\) orders by created_at: name another column, such as "id"\))$`
		func() { model.Query[Memo]().Latest() },        // want `Memo has no column "created_at": its columns are created_by, id, body(?<hint> \(Latest\(\) orders by created_at: name another column, such as "id"\))$`
		func() { model.Query[hintText]().Latest() },    // want `hintText has no column "created_at": its columns are id(?<hint> \(Latest\(\) orders by created_at: name another column\))$`
	)
	Rules = append(Rules,
		func() { _ = model.Unique[Role]("name") },
	)
	Models = append(Models,
		func() { model.Query[hintHooked]() }, // want `column\.hintHooked's Updating method is func\(\*column\.hintHooked, context\.Context\) error, but a hook is func\(context\.Context, db\.Values\) error, so it would never run(?<hint> \(declare it as Updating\(ctx context\.Context, values db\.Values\) error\))$`
		func() { model.Query[hintUpdating]() },
	)
}

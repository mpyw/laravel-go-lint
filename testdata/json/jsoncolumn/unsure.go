package jsoncolumn

import (
	"context"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
)

// A Row has fields that are no columns, or whose types aren't known.
type Row[T any] struct {
	Value   db.JSON[T]
	Skipped db.JSON[time.Duration] `db:"-"`
	Listed  []db.JSON[time.Duration]
	Wait    time.Duration
	Texts   db.JSON[[2]Text]
	Mixed   db.JSON[Mixed] // want `every write of a db\.JSON column of jsoncolumn\.Mixed fails, since`
	private crypt.Encrypted[time.Duration]
	column
	*renamed[time.Duration]
}

// A column and a renamed are other names, which make an embedded field that isn't exported.
type (
	column         = db.JSON[time.Duration]
	renamed[T any] = db.JSON[T]
)

// A Column embeds the type itself, so it is written as one.
type Column struct {
	*db.JSON[Prefs] // want `every write of a db\.JSON column of jsoncolumn\.Prefs fails, since`
}

// A Mixed has a field that decodes itself, and one that nothing decodes.
type Mixed struct {
	Label  *time.Duration
	Length Text
	Wait   time.Duration `json:"wait,omitzero"`
	Done   chan int
}

// A Hooked changes what is written.
type Hooked struct {
	ID   int64
	Meta string
}

// Updating writes a number of seconds.
func (*Hooked) Updating(_ context.Context, values db.Values) error {
	values["meta->wait"] = 60

	return nil
}

func seconds(values db.Values) db.Values { return values }

// Unsure are writes that may be encoded, or whose mistake isn't read.
func Unsure(ctx context.Context, value any, column string, wait validation.Sometimes[time.Duration]) {
	_ = db.NewJSON(Text{})
	_ = db.Values{"meta->wait": time.Second}
	_ = seconds(db.Values{"meta->wait": time.Second})
	_, _ = db.Table("named").Update(ctx, seconds(db.Values{"meta->wait": time.Second}))
	_, _ = db.Table("named").Update(ctx, db.Values{"meta->wait": wait})
	_, _, _ = model.FirstOrCreate[Named](ctx, db.Values{"meta->wait": time.Second}, nil)
	_, _, _ = model.UpdateOrCreate[Named](ctx, db.Values{"meta->wait": time.Second}, nil)
	_ = model.Update(ctx, &Hooked{ID: 1}, db.Values{"meta->wait": time.Second})
	_ = db.NewJSON(value)
	_, _ = db.Table("named").Update(ctx, db.Values{column: time.Second, "wait": time.Second, "meta->raw": db.Expr{SQL: "?", Args: []any{time.Second}}})
	_ = map[string]any{"meta->wait": time.Second}
}

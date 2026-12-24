package tag

import (
	"context"

	"go.laravel.com/model"
	"go.laravel.com/sms"
)

// Picture has a relationship that isn't morph_to, and one that is.
type Picture struct {
	ID            int64
	OwnerID       int64
	ImageableType string
	ImageableID   int64
	Owner         *Owner    `model:"belongs_to"`
	Imageable     Imageable `model:"morph_to"`
}

// PairedPicture has two morph_to relationships that an Imageable fits.
type PairedPicture struct {
	ID        int64
	OwnerID   int64
	FrontType string
	FrontID   int64
	BackType  string
	BackID    int64
	Owner     *Owner    `model:"belongs_to"`
	Front     Imageable `model:"morph_to"`
	Back      Imageable `model:"morph_to"`
}

type HintInverse struct {
	ID       int64
	Pictures []Picture `model:"morph_many,name=owner"` // want `HintInverse's pictures names Picture's owner, which is a belongs_to relationship, not morph_to(?<hint> \(write name=imageable\))$`
}

type HintInverseFixed struct {
	ID       int64
	Pictures []Picture `model:"morph_many,name=imageable"`
}

type HintTwoInverses struct {
	ID       int64
	Pictures []PairedPicture `model:"morph_many,name=owner"` // want `HintTwoInverses's pictures names PairedPicture's owner, which is a belongs_to relationship, not morph_to$`
}

// HintUnfit is no Imageable.
type HintUnfit struct {
	ID       int64
	Pictures []Picture `model:"morph_many,name=owner"` // want `HintUnfit's pictures names Picture's owner, which is a belongs_to relationship, not morph_to$`
}

// HintSelf is what one relationship of a Portrait refers to, and what another can.
type HintSelf struct {
	ID        int64
	Portraits []Portrait `model:"morph_many,name=self"` // want `HintSelf's portraits names Portrait's self, which is a belongs_to relationship, not morph_to(?<hint> \(write name=imageable\))$`
}

type Portrait struct {
	ID            int64
	SelfID        int64
	ImageableType string
	ImageableID   int64
	Self          *HintSelf `model:"belongs_to"`
	Imageable     Imageable `model:"morph_to"`
}

func (*HintSelf) isImageable()         {}
func (*HintInverse) isImageable()      {}
func (*HintInverseFixed) isImageable() {}
func (*HintTwoInverses) isImageable()  {}

// HintNamedKey has the field that the hint would name, for another column.
type HintNamedKey struct {
	ID      int64
	OwnerID int64  `db:"owned_by"`
	Owner   *Owner `model:"belongs_to"` // want `the owner relationship reads HintNamedKey's owner_id column, but HintNamedKey has no field for it$`
}

type HintNamedKeyFixed struct {
	ID      int64
	OwnerID int64  `db:"owned_by"`
	Owner   *Owner `model:"belongs_to,foreign_key=owned_by"`
}

// HintDoubledID's relationship has the name that its column should have.
type HintDoubledID struct {
	ID      int64
	OwnerID *Owner `model:"belongs_to"` // want `the owner_id relationship reads HintDoubledID's owner_id_id column, but HintDoubledID has no field for it$`
}

type HintKeyFixed struct {
	ID      int64
	OwnerID int64
	Owner   *Owner `model:"belongs_to"`
}

// HintAccount's avatar has the key, so has_one is meant.
type HintAccount struct {
	ID     int64
	Avatar *HintAvatar `model:"belongs_to"` // want `the avatar relationship reads HintAccount's avatar_id column, but HintAccount has no field for it$`
}

type HintAccountFixed struct {
	ID     int64
	Avatar *HintAvatar `model:"has_one,foreign_key=hint_account_id"`
}

type HintAvatar struct {
	ID            int64
	HintAccountID int64
}

// HintOtherModule's messages are of a type that the application can't give a method.
type HintOtherModule struct {
	ID       int64
	Messages []sms.Message `model:"has_many,scope=Sent"` // want `HintOtherModule\.Messages's tag has the option scope=Sent, so Message has the method func \(Message\) Sent\(q \*model\.Builder\[Message\]\) \*model\.Builder\[Message\](?<hint> \(Message has no method with this signature\))$`
}

func init() {
	Triggers["Picture"] = func(context.Context) { model.Query[Picture]().With("owner", "imageable") }
	Triggers["PairedPicture"] = func(context.Context) { model.Query[PairedPicture]().With("owner", "front", "back") }
	Triggers["HintInverse"] = func(context.Context) { model.Related[Picture](&HintInverse{ID: 1}, "pictures") }
	Triggers["HintInverseFixed"] = func(context.Context) { model.Related[Picture](&HintInverseFixed{ID: 1}, "pictures") }
	Triggers["HintTwoInverses"] = func(context.Context) { model.Related[PairedPicture](&HintTwoInverses{ID: 1}, "pictures") }
	Triggers["HintUnfit"] = func(context.Context) { model.Related[Picture](&HintUnfit{ID: 1}, "pictures") }
	Triggers["HintSelf"] = func(context.Context) { model.Related[Portrait](&HintSelf{ID: 1}, "portraits") }
	Triggers["Portrait"] = func(context.Context) { model.Query[Portrait]().With("self", "imageable") }
	Triggers["HintNamedKey"] = func(context.Context) { model.Related[Owner](&HintNamedKey{ID: 1}, "owner") }
	Triggers["HintNamedKeyFixed"] = func(context.Context) { model.Related[Owner](&HintNamedKeyFixed{ID: 1}, "owner") }
	Triggers["HintDoubledID"] = func(context.Context) { model.Related[Owner](&HintDoubledID{ID: 1}, "owner_id") }
	Triggers["HintKeyFixed"] = func(context.Context) { model.Related[Owner](&HintKeyFixed{ID: 1}, "owner") }
	Triggers["HintAccount"] = func(context.Context) { model.Related[HintAvatar](&HintAccount{ID: 1}, "avatar") }
	Triggers["HintAccountFixed"] = func(context.Context) { model.Related[HintAvatar](&HintAccountFixed{ID: 1}, "avatar") }
	Triggers["HintAvatar"] = func(context.Context) { model.Query[HintAvatar]() }
	Triggers["HintOtherModule"] = func(context.Context) { model.Query[HintOtherModule]().Has("messages") }
}

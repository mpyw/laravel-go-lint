package tag

import (
	"context"

	"go.laravel.com/model"
)

type CoverForeignKey struct {
	ID    int64
	Posts []Post `model:"has_many,foreign_key=writer_id"` // want `the posts relationship reads Post's writer_id column, but Post has no field for it`
}

type CoverOneForeignKey struct {
	ID   int64
	Post *Post `model:"has_one,foreign_key=writer_id"` // want `the post relationship reads Post's writer_id column, but Post has no field for it`
}

type CoverOwnForeignKey struct {
	ID    int64
	Posts []Post `model:"has_many,foreign_key=owner_id"`
}

// CoverDefaultForeignKey's posts read Post's cover_default_foreign_key_id
// column, which Post has no field for. Only a write through the
// relationship reads that field, so the tag is left alone.
type CoverDefaultForeignKey struct {
	ID    int64
	Posts []Post `model:"has_many"`
}

type CoverMorphNoType struct {
	ID          int64
	ImageableID int64
	Imageable   Imageable `model:"morph_to"` // want `the imageable relationship reads CoverMorphNoType's imageable_type column, but CoverMorphNoType has no field for it(?<hint> \(add the field ImageableType to CoverMorphNoType\))$`
}

type CoverMorphNoID struct {
	ID            int64
	ImageableType string
	Imageable     Imageable `model:"morph_to"` // want `the imageable relationship reads CoverMorphNoID's imageable_id column, but CoverMorphNoID has no field for it(?<hint> \(add the field ImageableID to CoverMorphNoID\))$`
}

type CoverMorphKeys struct {
	ID            int64
	ImageableType string
	ImageableID   int64
	Imageable     Imageable `model:"morph_to"`
}

// CoverMorphLocalKey's inverse holds it, so the framework goes on to read
// its local key.
type CoverMorphLocalKey struct {
	ID    int64
	Image *Image `model:"morph_one,name=imageable,local_key=uuid"` // want `the image relationship reads CoverMorphLocalKey's uuid column, but CoverMorphLocalKey has no field for it`
}

func (*CoverMorphLocalKey) isImageable() {}

// CoverMorphBadInverse's inverse can't hold it, which the framework
// panics on first. Its local key is still missing once that's fixed.
type CoverMorphBadInverse struct {
	ID    int64
	Image *Image `model:"morph_one,name=imageable,local_key=uuid"` // want `CoverMorphBadInverse's image reads Image's imageable, which holds a tag\.Imageable, but \*tag\.CoverMorphBadInverse doesn't implement tag\.Imageable` `the image relationship reads CoverMorphBadInverse's uuid column, but CoverMorphBadInverse has no field for it`
}

type CoverMorphOwnLocalKey struct {
	ID    int64
	UUID  string `db:"uuid"`
	Image *Image `model:"morph_one,name=imageable,local_key=uuid"`
}

func (*CoverMorphOwnLocalKey) isImageable() {}

func init() {
	Triggers["CoverForeignKey"] = func(context.Context) { _ = model.Relate(&CoverForeignKey{ID: 1}, &Post{}, "posts") }
	Triggers["CoverOneForeignKey"] = func(context.Context) { _ = model.Relate(&CoverOneForeignKey{ID: 1}, &Post{}, "post") }
	Triggers["CoverOwnForeignKey"] = func(context.Context) { _ = model.Relate(&CoverOwnForeignKey{ID: 1}, &Post{}, "posts") }
	Triggers["CoverDefaultForeignKey"] = func(context.Context) { model.Related[Post](&CoverDefaultForeignKey{ID: 1}, "posts") }
	Triggers["CoverMorphNoType"] = func(context.Context) { model.Associated(&CoverMorphNoType{}, "imageable") }
	Triggers["CoverMorphNoID"] = func(context.Context) { model.Associated(&CoverMorphNoID{}, "imageable") }
	Triggers["CoverMorphKeys"] = func(context.Context) { model.Associated(&CoverMorphKeys{}, "imageable") }
	Triggers["CoverMorphLocalKey"] = func(context.Context) { model.Related[Image](&CoverMorphLocalKey{ID: 1}, "image") }
	Triggers["CoverMorphBadInverse"] = func(context.Context) { model.Related[Image](&CoverMorphBadInverse{ID: 1}, "image") }
	Triggers["CoverMorphOwnLocalKey"] = func(context.Context) { model.Related[Image](&CoverMorphOwnLocalKey{ID: 1}, "image") }
}

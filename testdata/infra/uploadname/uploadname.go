// Package uploadname holds uploads that are stored under the name that the visitor
// sends. The oracle stores two uploads of one name with each case of Cases, and
// reads what the disk holds.
package uploadname

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"path"

	"go.laravel.com/db"
	"go.laravel.com/storage"
	"go.laravel.com/web"
)

// A Case stores an upload, and gives the path.
type Case = func(ctx context.Context, photo *web.Upload) (string, error)

var public = storage.Use("public")

// Cases are the cases that the oracle runs.
var Cases = []Case{
	func(ctx context.Context, photo *web.Upload) (string, error) {
		return photo.StoreAs(ctx, storage.Use("public"), "avatars", photo.Name) // want `another upload with the same name overwrites this file, since the visitor chooses the name: call Upload\.Store, which makes a random name`
	},
	func(ctx context.Context, photo *web.Upload) (string, error) {
		return photo.StoreAs(ctx, storage.From(ctx).Disk("public"), "", "photo-"+photo.Name+".bak") // want `another upload with the same name overwrites this file, since the visitor chooses the name: call Upload\.Store, which makes a random name`
	},
	func(ctx context.Context, photo *web.Upload) (string, error) {
		disk := storage.From(ctx)
		name := photo.Name
		return photo.StoreAs(ctx, disk, "avatars", name) // want `another upload with the same name overwrites this file, since the visitor chooses the name: call Upload\.Store, which makes a random name`
	},
	func(ctx context.Context, photo *web.Upload) (string, error) {
		return photo.StoreAs(ctx, public, "avatars", fmt.Sprintf("%s", photo.Name)) // want `another upload with the same name overwrites this file, since the visitor chooses the name: call Upload\.Store, which makes a random name`
	},
	func(ctx context.Context, photo *web.Upload) (string, error) {
		at := path.Join("avatars", photo.Name)
		return at, storage.Put(ctx, at, []byte(photo.Path())) // want `another upload with the same name overwrites this file, since the visitor chooses the name: call Upload\.Store, which makes a random name`
	},
	func(ctx context.Context, photo *web.Upload) (string, error) {
		return "avatars/" + photo.Name, storage.WriteStream(ctx, "avatars/"+photo.Name, bytes.NewReader([]byte(photo.Path()))) // want `another upload with the same name overwrites this file, since the visitor chooses the name: call Upload\.Store, which makes a random name`
	},
	func(ctx context.Context, photo *web.Upload) (string, error) {
		return photo.Name, storage.Use("public").Put(ctx, photo.Name, []byte(photo.Path())) // want `another upload with the same name overwrites this file, since the visitor chooses the name: call Upload\.Store, which makes a random name`
	},
	func(ctx context.Context, photo *web.Upload) (string, error) {
		return photo.Name, public.WriteStream(ctx, photo.Name, bytes.NewReader([]byte(photo.Path()))) // want `another upload with the same name overwrites this file, since the visitor chooses the name: call Upload\.Store, which makes a random name`
	},
	func(ctx context.Context, photo *web.Upload) (string, error) {
		// What can't rename the upload is given a copy, or nothing of it.
		copied(*photo)
		walk(&loop{})
		if at, err := photo.StoreAs(ctx, public, "avatars", photo.Name); err == nil { // want `another upload with the same name overwrites this file, since the visitor chooses the name: call Upload\.Store, which makes a random name`
			return at, nil
		}
		return "", nil
	},
	func(ctx context.Context, photo *web.Upload) (string, error) {
		// What is kept of the name leads to no condition.
		kept(&document{Name: photo.Name}, db.Values{"name": (photo.Name)})
		fmt.Println(fmt.Sprintf("%s", photo.Name))
		keptAt := "avatars/" + photo.Name
		var also = "avatars/" + photo.Name
		slog.Info("upload", "at", keptAt, "also", also, "of", document{Name: photo.Name})
		fmt.Println(photo.Name)
		return photo.StoreAs(ctx, public, "avatars", photo.Name) // want `another upload with the same name overwrites this file, since the visitor chooses the name: call Upload\.Store, which makes a random name`
	},
}

type document struct{ Name string }

func kept(...any) {}

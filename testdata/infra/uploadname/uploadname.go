// Package uploadname holds uploads that are stored under the name that the visitor
// sends. The oracle stores two uploads of one name with each case of Cases, and
// reads what the disk holds.
package uploadname

import (
	"context"
	"fmt"
	"log/slog"
	"path"

	"go.laravel.com/log"
	"go.laravel.com/storage"
	"go.laravel.com/web"
)

// A Case stores an upload, and gives the path.
type Case = func(r *web.Request) (string, error)

var public = storage.Use("public")

// avatar is what a request sends to a case.
type avatar struct {
	Photo *web.Upload `json:"avatar"`
}

// Cases are the cases that the oracle runs.
var Cases = []Case{
	func(r *web.Request) (string, error) {
		form, err := r.Bind[avatar]()
		if err != nil {
			return "", err
		}
		photo := form.Photo
		return photo.StoreAs(r, storage.Use("public"), "avatars", photo.Name) // want `another upload with the same name overwrites this file, since the visitor chooses the name: call Upload\.Store, which makes a random name, and keep the path that it returns`
	},
	func(r *web.Request) (string, error) {
		form, err := r.Bind[avatar]()
		if err != nil {
			return "", err
		}
		photo := form.Photo
		return photo.StoreAs(r, storage.From(r).Disk("public"), "", "photo-"+photo.Name+".bak") // want `another upload with the same name overwrites this file, since the visitor chooses the name: call Upload\.Store, which makes a random name, and keep the path that it returns`
	},
	func(r *web.Request) (string, error) {
		form, err := r.Bind[avatar]()
		if err != nil {
			return "", err
		}
		photo := form.Photo
		disk := storage.From(r)
		name := photo.Name
		return photo.StoreAs(r, disk, "avatars", name) // want `another upload with the same name overwrites this file, since the visitor chooses the name: call Upload\.Store, which makes a random name, and keep the path that it returns`
	},
	func(r *web.Request) (string, error) {
		form, err := r.Bind[avatar]()
		if err != nil {
			return "", err
		}
		photo := form.Photo
		return photo.StoreAs(r, public, "avatars", fmt.Sprintf("%s", photo.Name)) // want `another upload with the same name overwrites this file, since the visitor chooses the name: call Upload\.Store, which makes a random name, and keep the path that it returns`
	},
	func(r *web.Request) (string, error) {
		form, err := r.Bind[avatar]()
		if err != nil {
			return "", err
		}
		photo := form.Photo
		return photo.StoreAs(r, public, "", path.Join("avatars", photo.Name)) // want `another upload with the same name overwrites this file, since the visitor chooses the name: call Upload\.Store, which makes a random name, and keep the path that it returns`
	},
	func(r *web.Request) (string, error) {
		form, err := r.Bind[avatar]()
		if err != nil {
			return "", err
		}
		photo := form.Photo
		// What can't rename the upload is given a copy, or nothing of it.
		copied(*photo)
		walk(&loop{})
		if at, err := photo.StoreAs(r, public, "avatars", photo.Name); err == nil { // want `another upload with the same name overwrites this file, since the visitor chooses the name: call Upload\.Store, which makes a random name, and keep the path that it returns`
			return at, nil
		}
		if err := r.Err(); err != nil {
			fmt.Println(err.Error())
		}
		return "", nil
	},
	func(r *web.Request) (string, error) {
		form, err := r.Bind[avatar]()
		if err != nil {
			return "", err
		}
		photo := form.Photo
		// What is written of the name leads to no condition, and what is asked
		// on a disk isn't about the name.
		log.With(r, "upload", photo.Name)
		if err := storage.MakeDirectory(r, "avatars"); err != nil {
			return "", err
		}
		fmt.Println(fmt.Sprintf("%s", photo.Name))
		keptAt := "avatars/" + photo.Name
		var also = "avatars/" + photo.Name
		slog.Info("upload", "at", keptAt, "also", also, "of", photo.Name)
		fmt.Println((photo.Name))
		return photo.StoreAs(r, public, "avatars", photo.Name) // want `another upload with the same name overwrites this file, since the visitor chooses the name: call Upload\.Store, which makes a random name, and keep the path that it returns`
	},
}

// Attach stores a photo through helpers that only this package calls, none of
// which asks about the name.
func Attach(r *web.Request) error {
	var form form
	if err := r.BindInto(&form); err != nil {
		return err
	}
	if err := attach(r, form.Photo); err != nil {
		return err
	}
	keep := func(photo *web.Upload) error {
		// A literal that is kept may be called anywhere below, after a check.
		_, err := photo.StoreAs(r, public, "avatars", photo.Name)

		return err
	}

	return keep(form.Photo)
}

func attach(ctx context.Context, photo *web.Upload) error { return inner(ctx, photo) }

func inner(ctx context.Context, photo *web.Upload) error {
	_, err := photo.StoreAs(ctx, public, "avatars", photo.Name) // want `another upload with the same name overwrites this file`

	return err
}

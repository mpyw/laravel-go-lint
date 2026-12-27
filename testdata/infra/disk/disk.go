// Package disk holds the cases of the paths that a disk is given.
package disk

import (
	"context"
	"fmt"
	"iter"
	"strings"
	"time"

	"go.laravel.com/storage"
	"go.laravel.com/web"
)

const avatars = "/avatars"

var (
	name  = "1.png"
	team  = ""
	id    = 1
	data  = []byte("x")
	local = storage.Use("local")
)

// listed is the first error of a list.
func listed(files iter.Seq2[string, error]) error {
	for _, err := range files {
		if err != nil {
			return err
		}
	}

	return nil
}

func file(ctx context.Context) (context.Context, string, []byte) {
	return ctx, "avatars/1.png", data
}

func place(ctx context.Context) (context.Context, *storage.Disk, string, string) {
	return ctx, local, "avatars", name
}

// Paths are the calls of package storage and of a disk.
var Paths = []func(r *web.Request) error{
	// Each reason, in the framework's order.
	func(r *web.Request) error {
		return storage.Put(r, "/avatars/1.png", data) // want `invalid argument: storage paths are relative, with no backslashes or control characters$`
	},
	func(r *web.Request) error {
		return storage.Put(r, `avatars\1.png`, data) // want `invalid argument: storage paths are relative, with no backslashes or control characters$`
	},
	func(r *web.Request) error {
		return storage.Put(r, "avatars/1.png\n", data) // want `invalid argument: storage paths are relative, with no backslashes or control characters$`
	},
	func(r *web.Request) error {
		return storage.Put(r, "../secret.txt", data) // want `invalid argument: storage paths can't climb with \.\.$`
	},
	func(r *web.Request) error {
		return storage.Put(r, "a/../b", data) // want `invalid argument: storage paths can't climb with \.\.$`
	},
	func(r *web.Request) error {
		return storage.Put(r, "a/.laravel-storage-1", data) // want `invalid argument: the \.laravel-storage- prefix is kept for files that are still being written$`
	},
	func(r *web.Request) error {
		return storage.Put(r, "", data) // want `invalid argument: the path names no file$`
	},
	func(r *web.Request) error {
		return storage.Put(r, "./", data) // want `invalid argument: the path names no file$`
	},
	func(r *web.Request) error {
		return storage.Put(r, "../a\\b", data) // want `invalid argument: storage paths are relative, with no backslashes or control characters$`
	},

	// Each function.
	func(r *web.Request) error {
		_, err := storage.Get(r, "/a") // want `invalid argument: storage paths are relative, with no backslashes or control characters$`
		return err
	},
	func(r *web.Request) error {
		_, err := storage.GetWithLimit(r, "/a", 1) // want `invalid argument: storage paths are relative, with no backslashes or control characters$`
		return err
	},
	func(r *web.Request) error {
		_, err := storage.JSON[[]string](r, "/a") // want `invalid argument: storage paths are relative, with no backslashes or control characters$`
		return err
	},
	func(r *web.Request) error {
		_, err := storage.ReadStream(r, "/a") // want `invalid argument: storage paths are relative, with no backslashes or control characters$`
		return err
	},
	func(r *web.Request) error {
		return storage.WriteStream(r, "/a", strings.NewReader("x")) // want `invalid argument: storage paths are relative, with no backslashes or control characters$`
	},
	func(r *web.Request) error {
		_, err := storage.Exists(r, "/a") // want `invalid argument: storage paths are relative, with no backslashes or control characters$`
		return err
	},
	func(r *web.Request) error {
		_, err := storage.Missing(r, "/a") // want `invalid argument: storage paths are relative, with no backslashes or control characters$`
		return err
	},
	func(r *web.Request) error {
		return storage.Delete(r, "/a") // want `invalid argument: storage paths are relative, with no backslashes or control characters$`
	},
	func(r *web.Request) error {
		return storage.DeleteMany(r, []string{"a", name, "/a/" + name, "../a"}) // want `invalid argument: storage paths are relative, with no backslashes or control characters$`
	},
	func(r *web.Request) error {
		return local.DeleteMany(r, ([]string{"a", ""})) // want `invalid argument: the path names no file$`
	},
	func(r *web.Request) error {
		_, err := storage.Size(r, "/a") // want `invalid argument: storage paths are relative, with no backslashes or control characters$`
		return err
	},
	func(r *web.Request) error {
		_, err := storage.LastModified(r, "/a") // want `invalid argument: storage paths are relative, with no backslashes or control characters$`
		return err
	},
	func(r *web.Request) error {
		_, err := storage.MimeType(r, "/a") // want `invalid argument: storage paths are relative, with no backslashes or control characters$`
		return err
	},
	func(r *web.Request) error {
		_, err := storage.Stat(r, "/a") // want `invalid argument: storage paths are relative, with no backslashes or control characters$`
		return err
	},
	func(r *web.Request) error {
		return listed(storage.Files(r, "/")) // want `invalid argument: storage paths are relative, with no backslashes or control characters(?<hint> \(write "" for the root of the disk\))$`
	},
	func(r *web.Request) error {
		return listed(storage.AllFiles(r, "/a")) // want `invalid argument: storage paths are relative, with no backslashes or control characters$`
	},
	func(r *web.Request) error {
		return listed(storage.Directories(r, "/a")) // want `invalid argument: storage paths are relative, with no backslashes or control characters$`
	},
	func(r *web.Request) error {
		return listed(storage.AllDirectories(r, "/a")) // want `invalid argument: storage paths are relative, with no backslashes or control characters$`
	},
	func(r *web.Request) error {
		return storage.MakeDirectory(r, "") // want `invalid argument: the path names no file(?<hint> \(name a directory below the root of the disk\))$`
	},
	func(r *web.Request) error {
		_, err := storage.DirectoryExists(r, "") // want `invalid argument: the path names no file(?<hint> \(name a directory below the root of the disk\))$`
		return err
	},
	func(r *web.Request) error {
		return storage.DeleteDirectory(r, "") // want `invalid argument: the path names no file(?<hint> \(name a directory below the root of the disk\))$`
	},
	func(r *web.Request) error {
		return local.DeleteDirectory(r, "/avatars") // want `invalid argument: storage paths are relative, with no backslashes or control characters$`
	},
	func(r *web.Request) error {
		return local.DeleteDirectory(r, "/") // want `invalid argument: storage paths are relative, with no backslashes or control characters(?<hint> \(name a directory below the root of the disk\))$`
	},
	func(r *web.Request) error {
		_, err := storage.URL(r, "/a") // want `invalid argument: storage paths are relative, with no backslashes or control characters$`
		return err
	},
	func(r *web.Request) error {
		_, err := storage.TemporaryURL(r, "/a", time.Minute) // want `invalid argument: storage paths are relative, with no backslashes or control characters$`
		return err
	},
	func(r *web.Request) error {
		_, err := storage.TemporaryUploadURL(r, "/a", time.Minute) // want `invalid argument: storage paths are relative, with no backslashes or control characters$`
		return err
	},
	func(r *web.Request) error {
		_, err := storage.TemporaryUploadURLWithType(r, "/a", time.Minute, "image/png") // want `invalid argument: storage paths are relative, with no backslashes or control characters$`
		return err
	},
	func(r *web.Request) error {
		_, err := storage.Path(r, "/a") // want `invalid argument: storage paths are relative, with no backslashes or control characters$`
		return err
	},

	// The functions with two paths.
	func(r *web.Request) error {
		return storage.Copy(r, "/a", "b") // want `invalid argument: storage paths are relative, with no backslashes or control characters$`
	},
	func(r *web.Request) error {
		return storage.Copy(r, "a", "") // want `invalid argument: the path names no file$`
	},
	func(r *web.Request) error {
		return storage.Move(r, "", "/b") // want `invalid argument: the path names no file$`
	},
	func(r *web.Request) error {
		return storage.Move(r, "a", "/b") // want `invalid argument: storage paths are relative, with no backslashes or control characters$`
	},
	func(r *web.Request) error {
		return storage.CopyToDisk(r, "/a", storage.Use("public"), "") // want `invalid argument: storage paths are relative, with no backslashes or control characters$`
	},
	func(r *web.Request) error {
		return storage.CopyToDisk(r, "a", storage.Use("public"), "/b") // want `invalid argument: storage paths are relative, with no backslashes or control characters$`
	},
	func(r *web.Request) error {
		return storage.MoveToDisk(r, "a", storage.Use("public"), "../b") // want `invalid argument: storage paths can't climb with \.\.$`
	},
	func(r *web.Request) error {
		return storage.CopyToDisk(r, "a", storage.Use("public"), ".") // want `invalid argument: the path names no file$`
	},
	func(r *web.Request) error {
		return storage.MoveToDisk(r, "a", storage.Use("public"), "./") // want `invalid argument: the path names no file$`
	},

	// The methods of a disk.
	func(r *web.Request) error {
		return local.Put(r, "/a", data) // want `invalid argument: storage paths are relative, with no backslashes or control characters$`
	},
	func(r *web.Request) error {
		_, err := storage.From(r).Disk("public").URL(r, "../secret.txt") // want `invalid argument: storage paths can't climb with \.\.$`
		return err
	},
	func(r *web.Request) error {
		_, err := local.JSON[[]string](r, "/a") // want `invalid argument: storage paths are relative, with no backslashes or control characters$`
		return err
	},

	// A path with a part that isn't known.
	func(r *web.Request) error {
		return storage.Put(r, avatars+"/"+name, data) // want `invalid argument: storage paths are relative, with no backslashes or control characters$`
	},
	func(r *web.Request) error {
		return storage.Put(r, ("/" + team), data) // want `invalid argument: storage paths are relative, with no backslashes or control characters$`
	},
	func(r *web.Request) error {
		return storage.Put(r, "../"+name, data) // want `invalid argument: storage paths can't climb with \.\.$`
	},
	func(r *web.Request) error {
		return storage.Put(r, name+"/..", data) // want `invalid argument: storage paths can't climb with \.\.$`
	},
	func(r *web.Request) error {
		return storage.Put(r, ".laravel-storage-"+name, data) // want `invalid argument: the \.laravel-storage- prefix is kept for files that are still being written$`
	},
	func(r *web.Request) error {
		return storage.Put(r, fmt.Sprintf("/avatars/%d.png", id), data) // want `invalid argument: storage paths are relative, with no backslashes or control characters$`
	},
	func(r *web.Request) error {
		return storage.Put(r, fmt.Sprintf("%03d/../%s", id, name), data) // want `invalid argument: storage paths can't climb with \.\.$`
	},

	// The framework takes these.
	func(r *web.Request) error { return storage.Put(r, "avatars/1.png", data) },
	func(r *web.Request) error { return storage.Put(r, "./avatars//1.png/", data) },
	func(r *web.Request) error { return storage.Put(r, "avatars/..1.png", data) },
	func(r *web.Request) error { return storage.Put(r, "avatars/.laravel-storage", data) },
	func(r *web.Request) error { return storage.Put(r, "avatars/"+name, data) },
	func(r *web.Request) error { return storage.Put(r, ".."+name, data) },
	func(r *web.Request) error { return storage.Put(r, team+"a.png", data) },
	func(r *web.Request) error { return storage.Put(r, ""+name, data) },
	func(r *web.Request) error { return storage.Put(r, name+".laravel-storage-", data) },
	func(r *web.Request) error { return storage.Put(r, fmt.Sprintf("avatars/%d.png", id), data) },
	func(r *web.Request) error { return storage.Put(r, fmt.Sprintf("..%d", id), data) },
	func(r *web.Request) error { return storage.Put(r, fmt.Sprintf("avatars/100%%..%s", name), data) },
	func(r *web.Request) error { return storage.Put(r, strings.TrimPrefix("/avatars/1.png", "/"), data) },
	func(r *web.Request) error { return storage.Put(file(r)) },
	func(r *web.Request) error { return storage.MakeDirectory(r, "thumbnails") },
	func(r *web.Request) error {
		_, err := storage.DirectoryExists(r, "thumbnails")
		return err
	},
	func(r *web.Request) error { return storage.DeleteDirectory(r, "thumbnails") },
	func(r *web.Request) error { return storage.DeleteMany(r, []string{"a.png", "b/" + name}) },
	func(r *web.Request) error { return storage.DeleteMany(r, []string{0: "a.png"}) },
	func(r *web.Request) error { return storage.DeleteMany(r, nil) },
	func(r *web.Request) error { return listed(storage.Files(r, "")) },
	func(r *web.Request) error { return listed(storage.AllFiles(r, "")) },
	func(r *web.Request) error { return listed(storage.Directories(r, "")) },
	func(r *web.Request) error { return listed(storage.AllDirectories(r, ".")) },
	func(r *web.Request) error {
		_, err := storage.Path(r, "")
		return err
	},
	func(r *web.Request) error {
		return storage.CopyToDisk(r, "avatars/1.png", storage.Use("public"), "")
	},
}

// Uploads are the calls that store an upload.
var Uploads = []func(r *web.Request, upload *web.Upload) error{
	func(r *web.Request, upload *web.Upload) error {
		_, err := upload.Store(r, local, "/avatars") // want `invalid argument: storage paths are relative, with no backslashes or control characters$`
		return err
	},
	func(r *web.Request, upload *web.Upload) error {
		_, err := upload.Store(r, local, avatars+"/"+team) // want `invalid argument: storage paths are relative, with no backslashes or control characters$`
		return err
	},
	func(r *web.Request, upload *web.Upload) error {
		_, err := upload.Store(r, local, "..") // want `invalid argument: storage paths can't climb with \.\.$`
		return err
	},
	func(r *web.Request, upload *web.Upload) error {
		_, err := upload.StoreAs(r, local, "//", "1.png") // want `invalid argument: storage paths are relative, with no backslashes or control characters$`
		return err
	},
	func(r *web.Request, upload *web.Upload) error {
		_, err := upload.StoreAs(r, local, "", "/1.png") // want `invalid argument: storage paths are relative, with no backslashes or control characters$`
		return err
	},
	func(r *web.Request, upload *web.Upload) error {
		_, err := upload.StoreAs(r, local, "avatars/", "../"+name) // want `invalid argument: storage paths can't climb with \.\.$`
		return err
	},
	func(r *web.Request, upload *web.Upload) error {
		_, err := upload.StoreAs(r, local, "/", "") // want `invalid argument: the path names no file$`
		return err
	},
	// The report is at the argument that gives the reason.
	func(r *web.Request, upload *web.Upload) error {
		_, err := upload.StoreAs(r, local,
			"/avatars", // want `invalid argument: storage paths are relative, with no backslashes or control characters$`
			"1.png")
		return err
	},
	func(r *web.Request, upload *web.Upload) error {
		_, err := upload.StoreAs(r, local,
			"..",
			`a\b`) // want `invalid argument: storage paths are relative, with no backslashes or control characters$`
		return err
	},

	// The framework takes these: it drops a slash at the end of the directory,
	// and a slash after another counts for nothing.
	func(r *web.Request, upload *web.Upload) error {
		_, err := upload.Store(r, local, "")
		return err
	},
	func(r *web.Request, upload *web.Upload) error {
		_, err := upload.Store(r, local, "/")
		return err
	},
	func(r *web.Request, upload *web.Upload) error {
		_, err := upload.Store(r, local, "/"+team)
		return err
	},
	func(r *web.Request, upload *web.Upload) error {
		_, err := upload.Store(r, local, fmt.Sprintf("/%s", team))
		return err
	},
	func(r *web.Request, upload *web.Upload) error {
		_, err := upload.StoreAs(r, local, "avatars", "/1.png")
		return err
	},
	func(r *web.Request, upload *web.Upload) error {
		_, err := upload.StoreAs(r, local, "avatars/", name)
		return err
	},
	func(r *web.Request, upload *web.Upload) error {
		_, err := upload.StoreAs(place(r))
		return err
	},
}

// Responses are the handlers that answer with a file.
var Responses = []web.Handler{
	func(*web.Request) *web.Response {
		return web.DiskFile(local, "/avatars/1.png") // want `invalid argument: storage paths are relative, with no backslashes or control characters$`
	},
	func(*web.Request) *web.Response {
		return web.DiskDownload(local, "../"+name, "1.png") // want `invalid argument: storage paths can't climb with \.\.$`
	},
	func(*web.Request) *web.Response { return web.DiskFile(local, "avatars/1.png") },
	func(*web.Request) *web.Response { return web.DiskDownload(local, "avatars/1.png", "/1.png") },
}

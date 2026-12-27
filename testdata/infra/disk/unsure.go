package disk

import (
	"fmt"
	"path"

	"go.laravel.com/ai"
	"go.laravel.com/mail"
	"go.laravel.com/storage"
	"go.laravel.com/web"
)

// unsure has mistakes that aren't seen, so the oracle doesn't run them.
func unsure(r *web.Request, upload *web.Upload, image ai.GeneratedImage, join func(string, string) string) {
	// The path comes from a variable, or from a function other than Sprintf.
	icon := "/icon.png"
	_ = storage.Put(r, icon, data)
	_ = storage.Put(r, path.Join("/avatars", name), data)
	_ = storage.Put(r, join("/avatars", name), data)
	put := storage.Put
	_ = put(r, "/icon.png", data)
	_ = (*storage.Disk).Put(local, r, "/icon.png", data)
	icons := []string{icon, "/logo.png"}
	_ = storage.DeleteMany(r, icons)
	_ = storage.DeleteMany(r, []string{1: "/icon.png", 0: "../icon.png"})

	// Of Sprintf, only the format is read, which other text may follow.
	_ = storage.Put(r, fmt.Sprintf(icon, name), data)
	_ = storage.Put(r, fmt.Sprintf("avatars/.."), data)
	_ = storage.Put(r, fmt.Sprintf("%s/%s", "/avatars", name), data)

	// The slash of the name follows that of a directory, but this one is empty.
	_, _ = upload.StoreAs(r, local, team, "/1.png")

	// The words of these are others.
	_, _ = local.Open("/icon.png")
	_ = mail.AttachDisk("local", "/icon.png")
	_ = ai.FromStorage("/icon.png")
	_, _ = image.StoreAs(r, "avatars", "../1.png")
}

var _ = unsure

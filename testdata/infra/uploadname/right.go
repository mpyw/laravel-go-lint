package uploadname

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"go.laravel.com/cache"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/str"
	"go.laravel.com/web"
)

type form struct {
	Photo *web.Upload
	Other web.Upload
	Name  string
}

type record struct{ Name string }

var (
	allowed  = []string{"logo.png"}
	chosen   = map[string]bool{}
	replaced = storage.Use("public")
)

func rename(*web.Upload)          {}
func check(string) error          { return nil }
func save(*form)                  {}
func keep(*record)                {}
func use(...any)                  {}
func two() (context.Context, int) { return nil, 0 }

func swap(other *storage.Disk) { replaced = other }

// Right stores uploads under names that are the application's, or where a second
// upload of a name meets only what it may.
func Right(ctx context.Context, f *form, photo *web.Upload, id string) {
	public := storage.Use("public")
	photo.Store(ctx, public, "avatars")
	photo.StoreAs(ctx, public, "avatars", id+"-"+photo.Name)
	photo.StoreAs(ctx, public, "avatars/"+id, photo.Name)
	photo.StoreAs(ctx, public, "avatars", str.Random(8)+"-"+photo.Name)
	photo.StoreAs(ctx, public, "avatars", fmt.Sprintf("%s/%s", id, photo.Name))
	photo.StoreAs(ctx, public, "avatars", "logo"+".png")
	photo.StoreAs(ctx, public, "avatars", f.Name)
	// The names aren't the visitor's only: nothing but what is written here.
	public.Put(ctx, "avatars/"+f.Name, nil)
	slog.Info("upload", "name", photo.Name)
}

// Disks stores on disks that may be the visitor's own.
func Disks(ctx context.Context, photo *web.Upload, id string, disk *storage.Disk, cfg config.Disk) {
	public := storage.Use("public")
	photo.StoreAs(ctx, disk, "avatars", photo.Name)
	photo.StoreAs(ctx, storage.Use(id), "avatars", photo.Name)
	photo.StoreAs(ctx, public.Disk(id), "avatars", photo.Name)
	built, _ := public.Build(cfg)
	photo.StoreAs(ctx, built, "avatars", photo.Name)
	photo.StoreAs(ctx, replaced, "avatars", photo.Name)
}

// Changing stores under a variable that is set again.
func Changing(ctx context.Context, photo *web.Upload, id string) {
	name := photo.Name
	name = id + name
	photo.StoreAs(ctx, storage.Use("public"), "avatars", name)
	first, second := "a", "b"
	use(first, second)
}

// Made gives the name to a function, whose result it stores under.
func Made(ctx context.Context, photo *web.Upload, id string) {
	public := storage.Use("public")
	photo.StoreAs(ctx, public, "avatars", path.Join(id, photo.Name))
	photo.StoreAs(ctx, public, "avatars", strings.ToLower(photo.Name))
}

// Extended keeps only the extension of the name.
func Extended(ctx context.Context, photo *web.Upload) {
	photo.StoreAs(ctx, storage.Use("public"), "avatars", filepath.Ext(photo.Name))
}

// Listed stores only the names that it lists.
func Listed(ctx context.Context, photo *web.Upload) {
	if !slices.Contains(allowed, photo.Name) {
		return
	}
	photo.StoreAs(ctx, storage.Use("public"), "logos", photo.Name)
}

// Compared, Returned, Switched, Looped, Indexed, Looked, and Checked ask something of the
// name.
func Compared(ctx context.Context, photo *web.Upload) {
	keeps := photo.Name == "logo.png"
	use(keeps)
	photo.StoreAs(ctx, storage.Use("public"), "logos", photo.Name)
}

func Returned(ctx context.Context, photo *web.Upload) {
	if func() string { return photo.Name }() == "logo.png" {
		photo.StoreAs(ctx, storage.Use("public"), "logos", photo.Name)
	}
}

func Switched(ctx context.Context, photo *web.Upload) {
	switch name := photo.Name; name {
	case "logo.png":
		photo.StoreAs(ctx, storage.Use("public"), "logos", photo.Name)
	}
	switch {
	case strings.HasSuffix(photo.Name, ".png"):
		photo.StoreAs(ctx, storage.Use("public"), "logos", photo.Name)
	}
}

func Looped(ctx context.Context, photo *web.Upload) {
	for len(photo.Name) > 1 {
		photo.StoreAs(ctx, storage.Use("public"), "logos", photo.Name)
	}
}

func Indexed(ctx context.Context, photo *web.Upload) {
	use(chosen[photo.Name])
	photo.StoreAs(ctx, storage.Use("public"), "logos", photo.Name)
}

func Looked(ctx context.Context, photo *web.Upload) {
	public := storage.Use("public")
	exists, _ := public.Exists(ctx, "logos/"+photo.Name)
	use(exists)
	photo.StoreAs(ctx, public, "logos", photo.Name)
}

func Missed(ctx context.Context, photo *web.Upload) {
	missing, _ := storage.Missing(ctx, "logos/"+photo.Name)
	use(missing)
	photo.StoreAs(ctx, storage.Use("public"), "logos", photo.Name)
}

func Checked(ctx context.Context, photo *web.Upload) {
	err := check(photo.Name)
	use(err)
	photo.StoreAs(ctx, storage.Use("public"), "logos", photo.Name)
}

// Renamed, Sanitized, Normalized, and Passed may store another name than the
// visitor's.
func Renamed(ctx context.Context, f *form) {
	f.Photo.Name = str.Random(40)
	f.Photo.StoreAs(ctx, storage.Use("public"), "avatars", f.Photo.Name)
}

func Sanitized(ctx context.Context, f *form) {
	rename(f.Photo)
	f.Photo.StoreAs(ctx, storage.Use("public"), "avatars", f.Photo.Name)
}

func Normalized(ctx context.Context, f *form) {
	save(f)
	f.Photo.StoreAs(ctx, storage.Use("public"), "avatars", f.Photo.Name)
}

func Passed(ctx context.Context, f form) {
	rename(&f.Other)
	f.Other.StoreAs(ctx, storage.Use("public"), "avatars", f.Other.Name)
}

// Spread gives the arguments in one call, and Bytes writes what isn't a path.
func Spread(ctx context.Context, photo *web.Upload, parts []any) {
	photo.StoreAs(ctx, storage.Use("public"), "avatars", fmt.Sprintf("%s", parts...))
	storage.Put(ctx, "a", []byte(photo.Name))
	storage.Use("public").WriteStream(ctx, "a", bytes.NewReader([]byte(photo.Name)))
	slog.Info(photo.Name)
	keep(&record{Name: "x"})
}

func InADirectory(ctx context.Context, photo *web.Upload) {
	photo.StoreAs(ctx, storage.Use("public"), id(), photo.Name)
}

func id() string { return "" }

// Deep follows a name through too many variables to tell.
func Deep(ctx context.Context, photo *web.Upload) {
	a := photo.Name
	b := a
	c := b
	d := c
	e := d
	f := e
	g := f
	h := g
	i := h
	j := i
	k := j
	l := k
	photo.StoreAs(ctx, storage.Use("public"), "avatars", l)
}

type holding struct{ disk *storage.Disk }

var unset *storage.Disk

// Held stores on disks that nothing here shows.
func Held(ctx context.Context, h holding, photo *web.Upload, count int) {
	photo.StoreAs(ctx, h.disk, "avatars", photo.Name)
	photo.StoreAs(ctx, unset, "avatars", photo.Name)
	photo.StoreAs(ctx, func() *storage.Disk { return nil }(), "avatars", photo.Name)
	use(&count)
}

type nested struct {
	Files  []*web.Upload
	Keyed  map[string]*web.Upload
	Pair   [2]*web.Upload
	Inside *form
}

type loop struct{ Next *loop }

func (*form) Normalize() {}
func take(nested)        {}
func copied(web.Upload)  {}
func walk(*loop)         {}

// Valued, Nested, and Method give the upload to code that may rename it.
func Valued(ctx context.Context, f form) {
	save2(f)
	f.Photo.StoreAs(ctx, storage.Use("public"), "avatars", f.Photo.Name)
}

func save2(form) {}

func Nested(ctx context.Context, n nested) {
	take(n)
	n.Files[0].StoreAs(ctx, storage.Use("public"), "avatars", n.Files[0].Name)
}

func Method(ctx context.Context, f *form) {
	f.Normalize()
	f.Photo.StoreAs(ctx, storage.Use("public"), "avatars", f.Photo.Name)
}

func Valuedly(ctx context.Context, f form) {
	normalize := f.Normalize
	normalize()
	f.Other.StoreAs(ctx, storage.Use("public"), "avatars", f.Other.Name)
}

// Arrayed gives an array of uploads to other code.
func Arrayed(ctx context.Context, files [2]*web.Upload) {
	use(files)
	files[0].StoreAs(ctx, storage.Use("public"), "avatars", files[0].Name)
}

// Read takes the name apart in ways that may lead to a condition, so that the
// code below them is left alone.
func Read(ctx context.Context, photo *web.Upload, ch chan string, names map[string]bool) {
	names[photo.Name] = true
	photo.StoreAs(ctx, storage.Use("public"), "avatars", photo.Name)
}

func Sent(ctx context.Context, photo *web.Upload, ch chan string) {
	ch <- photo.Name
	photo.StoreAs(ctx, storage.Use("public"), "avatars", photo.Name)
}

func Mapped(ctx context.Context, photo *web.Upload) {
	kept := map[int]string{0: photo.Name}
	use(kept)
	photo.StoreAs(ctx, storage.Use("public"), "avatars", photo.Name)
}

func Keyed(ctx context.Context, photo *web.Upload) {
	use(map[string]int{photo.Name: 0})
	photo.StoreAs(ctx, storage.Use("public"), "avatars", photo.Name)
}

func Listing(ctx context.Context, photo *web.Upload) {
	use([]string{photo.Name})
	use2 := []string{photo.Name}
	use(use2)
	photo.StoreAs(ctx, storage.Use("public"), "avatars", photo.Name)
}

// Put writes what the code made of an upload, which Upload.Store can't.
func Put(ctx context.Context, photo *web.Upload, small []byte) {
	at := path.Join("avatars", photo.Name)
	storage.Put(ctx, at, small)
	storage.WriteStream(ctx, at, bytes.NewReader(small))
	storage.Use("public").Put(ctx, at, small)
	replaced.WriteStream(ctx, at, bytes.NewReader(small))
}

// Tabled, Modeled, Created, Inserted, Kept, Statted, Moved, Deleted, and Locked
// give the name to the framework first, which may find what has it already.
func Tabled(ctx context.Context, photo *web.Upload) error {
	taken, err := db.Table("docs").Where("name", "=", photo.Name).Exists(ctx)
	if err != nil || taken {
		return err
	}
	_, err = photo.StoreAs(ctx, storage.Use("public"), "docs", photo.Name)

	return err
}

func Modeled(ctx context.Context, photo *web.Upload) error {
	taken, err := model.Query[Doc]().WhereEq("name", photo.Name).Exists(ctx)
	if err != nil || taken {
		return err
	}
	_, err = photo.StoreAs(ctx, storage.Use("public"), "docs", photo.Name)

	return err
}

func Created(ctx context.Context, photo *web.Upload) error {
	// The table has a unique index on the name.
	if err := model.Create(ctx, &Doc{Name: photo.Name}); err != nil {
		return err
	}
	_, err := photo.StoreAs(ctx, storage.Use("public"), "docs", photo.Name)

	return err
}

func Inserted(ctx context.Context, photo *web.Upload) error {
	if err := db.Table("docs").Insert(ctx, db.Values{"name": photo.Name}); err != nil {
		return err
	}
	_, err := photo.StoreAs(ctx, storage.Use("public"), "docs", photo.Name)

	return err
}

func Kept(ctx context.Context, photo *web.Upload) error {
	doc := &Doc{Name: photo.Name}
	if err := model.Create(ctx, doc); err != nil {
		return err
	}
	_, err := photo.StoreAs(ctx, storage.Use("public"), "docs", photo.Name)

	return err
}

func Statted(ctx context.Context, photo *web.Upload) error {
	public := storage.Use("public")
	if _, err := public.Stat(ctx, "docs/"+photo.Name); err == nil {
		return nil
	}
	_, err := photo.StoreAs(ctx, public, "docs", photo.Name)

	return err
}

func Moved(ctx context.Context, photo *web.Upload, id string) {
	public := storage.Use("public")
	public.Move(ctx, "docs/"+photo.Name, "old/"+id)
	photo.StoreAs(ctx, public, "docs", photo.Name)
}

func Deleted(ctx context.Context, photo *web.Upload) {
	storage.Delete(ctx, "docs/"+photo.Name)
	photo.StoreAs(ctx, storage.Use("public"), "docs", photo.Name)
}

func Locked(ctx context.Context, photo *web.Upload) {
	added, _ := cache.Add(ctx, "docs/"+photo.Name, true, 0)
	use(added)
	photo.StoreAs(ctx, storage.Use("public"), "docs", photo.Name)
}

// Doc is a row of a stored file.
type Doc struct {
	ID   int64
	Name string
}

func Selected(ctx context.Context, photo *web.Upload) {
	got := (record{photo.Name}).Name
	use(got)
	photo.StoreAs(ctx, storage.Use("public"), "avatars", photo.Name)
}

func Assigned(ctx context.Context, photo *web.Upload, into *record) {
	into.Name = photo.Name
	photo.StoreAs(ctx, storage.Use("public"), "avatars", photo.Name)
}

func Declared(ctx context.Context, photo *web.Upload) {
	var later = photo.Name
	later = "a"
	use(later)
	photo.StoreAs(ctx, storage.Use("public"), "avatars", photo.Name)
}

func Added(ctx context.Context, photo *web.Upload) {
	use("avatars/"+photo.Name == "avatars/logo.png")
	photo.StoreAs(ctx, storage.Use("public"), "avatars", photo.Name)
}

func Lowered(ctx context.Context, photo *web.Upload) {
	lower := str.ASCII(photo.Name)
	use(lower)
	photo.StoreAs(ctx, storage.Use("public"), "avatars", photo.Name)
}

func Printed(ctx context.Context, photo *web.Upload, id string) {
	label := fmt.Sprintf("%s-%s", id, photo.Name)
	use(label)
	photo.StoreAs(ctx, storage.Use("public"), "avatars", photo.Name)
}

// Wrapped is given the upload, however the call wraps it.
func Wrapped(ctx context.Context, photo *web.Upload) {
	photo.StoreAs(ctx, storage.Use("public"), "avatars", func(upload *web.Upload) *web.Upload { return upload }(photo).Name)
	photo.StoreAs(ctx, storage.Use("public"), "avatars", []*web.Upload{photo}[0].Name)
	photo.StoreAs(ctx, storage.Use("public"), "avatars", func() *web.Upload { return photo }().Name)
}

// Aliased is given the upload, and keeps it in another variable.
func Aliased(ctx context.Context, photo *web.Upload) {
	kept := photo
	kept.StoreAs(ctx, storage.Use("public"), "avatars", kept.Name)
}

// Exported may be called by another package that has checked the name.
func Exported(ctx context.Context, photo *web.Upload) {
	photo.StoreAs(ctx, storage.Use("public"), "avatars", photo.Name)
}

type keeper struct{}

// A method may be called through an interface.
func (keeper) store(ctx context.Context, photo *web.Upload) {
	photo.StoreAs(ctx, storage.Use("public"), "avatars", photo.Name)
}

// Checking asks about the name before it calls the helpers.
func Checking(ctx context.Context, f *form) {
	if check(f.Name+f.Photo.Name) != nil {
		return
	}
	checked(ctx, f.Photo)
	each(ctx, []*web.Upload{f.Photo})
}

// Through calls a helper of a helper after it checked.
func Through(ctx context.Context, f *form) {
	if check(f.Photo.Name) == nil {
		through(ctx, f)
	}
}

// Requested reads the upload itself, so only its check keeps the helper silent.
func Requested(r *web.Request) {
	f, err := r.Bind[form]()
	if err != nil || check(f.Photo.Name) != nil {
		return
	}
	requested(r, f.Photo)
}

func requested(ctx context.Context, photo *web.Upload) {
	photo.StoreAs(ctx, storage.Use("public"), "avatars", photo.Name)
}

func checked(ctx context.Context, photo *web.Upload) {
	photo.StoreAs(ctx, storage.Use("public"), "avatars", photo.Name)
}

func each(ctx context.Context, photos []*web.Upload) {
	for _, photo := range photos {
		photo.StoreAs(ctx, storage.Use("public"), "avatars", photo.Name)
	}
}

func through(ctx context.Context, f *form) { last(ctx, f.Photo) }

func last(ctx context.Context, photo *web.Upload) {
	name := photo.Name
	photo.StoreAs(ctx, storage.Use("public"), "avatars", "kept-"+name)
}

func asValue(ctx context.Context, photo *web.Upload) {
	photo.StoreAs(ctx, storage.Use("public"), "avatars", photo.Name)
}

// Given keeps a helper, and checks before it calls a literal of its own.
var Given = asValue

func Later(ctx context.Context, f *form) {
	keep := func(photo *web.Upload) {
		photo.StoreAs(ctx, storage.Use("public"), "avatars", photo.Name)
	}
	if check(f.Photo.Name) == nil {
		keep(f.Photo)
	}
}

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

// right stores uploads under names that are the application's, or where a second
// upload of a name meets only what it may.
func right(ctx context.Context, f *form, photo *web.Upload, id string) {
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

// disks stores on disks that may be the visitor's own.
func disks(ctx context.Context, photo *web.Upload, id string, disk *storage.Disk, cfg config.Disk) {
	public := storage.Use("public")
	photo.StoreAs(ctx, disk, "avatars", photo.Name)
	photo.StoreAs(ctx, storage.Use(id), "avatars", photo.Name)
	photo.StoreAs(ctx, public.Disk(id), "avatars", photo.Name)
	built, _ := public.Build(cfg)
	photo.StoreAs(ctx, built, "avatars", photo.Name)
	photo.StoreAs(ctx, replaced, "avatars", photo.Name)
}

// changing stores under a variable that is set again.
func changing(ctx context.Context, photo *web.Upload, id string) {
	name := photo.Name
	name = id + name
	photo.StoreAs(ctx, storage.Use("public"), "avatars", name)
	first, second := "a", "b"
	use(first, second)
}

// made gives the name to a function, whose result it stores under.
func made(ctx context.Context, photo *web.Upload, id string) {
	public := storage.Use("public")
	photo.StoreAs(ctx, public, "avatars", path.Join(id, photo.Name))
	photo.StoreAs(ctx, public, "avatars", strings.ToLower(photo.Name))
}

// extended keeps only the extension of the name.
func extended(ctx context.Context, photo *web.Upload) {
	photo.StoreAs(ctx, storage.Use("public"), "avatars", filepath.Ext(photo.Name))
}

// listed stores only the names that it lists.
func listed(ctx context.Context, photo *web.Upload) {
	if !slices.Contains(allowed, photo.Name) {
		return
	}
	photo.StoreAs(ctx, storage.Use("public"), "logos", photo.Name)
}

// compared, Returned, Switched, Looped, Indexed, Looked, and Checked ask something of the
// name.
func compared(ctx context.Context, photo *web.Upload) {
	keeps := photo.Name == "logo.png"
	use(keeps)
	photo.StoreAs(ctx, storage.Use("public"), "logos", photo.Name)
}

func returned(ctx context.Context, photo *web.Upload) {
	if func() string { return photo.Name }() == "logo.png" {
		photo.StoreAs(ctx, storage.Use("public"), "logos", photo.Name)
	}
}

func switched(ctx context.Context, photo *web.Upload) {
	switch name := photo.Name; name {
	case "logo.png":
		photo.StoreAs(ctx, storage.Use("public"), "logos", photo.Name)
	}
	switch {
	case strings.HasSuffix(photo.Name, ".png"):
		photo.StoreAs(ctx, storage.Use("public"), "logos", photo.Name)
	}
}

func looped(ctx context.Context, photo *web.Upload) {
	for len(photo.Name) > 1 {
		photo.StoreAs(ctx, storage.Use("public"), "logos", photo.Name)
	}
}

func indexed(ctx context.Context, photo *web.Upload) {
	use(chosen[photo.Name])
	photo.StoreAs(ctx, storage.Use("public"), "logos", photo.Name)
}

func looked(ctx context.Context, photo *web.Upload) {
	public := storage.Use("public")
	exists, _ := public.Exists(ctx, "logos/"+photo.Name)
	use(exists)
	photo.StoreAs(ctx, public, "logos", photo.Name)
}

func missed(ctx context.Context, photo *web.Upload) {
	missing, _ := storage.Missing(ctx, "logos/"+photo.Name)
	use(missing)
	photo.StoreAs(ctx, storage.Use("public"), "logos", photo.Name)
}

func checkedUpload(ctx context.Context, photo *web.Upload) {
	err := check(photo.Name)
	use(err)
	photo.StoreAs(ctx, storage.Use("public"), "logos", photo.Name)
}

// renamed, Sanitized, Normalized, and Passed may store another name than the
// visitor's.
func renamed(ctx context.Context, f *form) {
	f.Photo.Name = str.Random(40)
	f.Photo.StoreAs(ctx, storage.Use("public"), "avatars", f.Photo.Name)
}

func sanitized(ctx context.Context, f *form) {
	rename(f.Photo)
	f.Photo.StoreAs(ctx, storage.Use("public"), "avatars", f.Photo.Name)
}

func normalized(ctx context.Context, f *form) {
	save(f)
	f.Photo.StoreAs(ctx, storage.Use("public"), "avatars", f.Photo.Name)
}

func passed(ctx context.Context, f form) {
	rename(&f.Other)
	f.Other.StoreAs(ctx, storage.Use("public"), "avatars", f.Other.Name)
}

// spread gives the arguments in one call, and Bytes writes what isn't a path.
func spread(ctx context.Context, photo *web.Upload, parts []any) {
	photo.StoreAs(ctx, storage.Use("public"), "avatars", fmt.Sprintf("%s", parts...))
	storage.Put(ctx, "a", []byte(photo.Name))
	storage.Use("public").WriteStream(ctx, "a", bytes.NewReader([]byte(photo.Name)))
	slog.Info(photo.Name)
	keep(&record{Name: "x"})
}

func inADirectory(ctx context.Context, photo *web.Upload) {
	photo.StoreAs(ctx, storage.Use("public"), id(), photo.Name)
}

func id() string { return "" }

// deep follows a name through too many variables to tell.
func deep(ctx context.Context, photo *web.Upload) {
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

// held stores on disks that nothing here shows.
func held(ctx context.Context, h holding, photo *web.Upload, count int) {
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

// valued, Nested, and Method give the upload to code that may rename it.
func valued(ctx context.Context, f form) {
	save2(f)
	f.Photo.StoreAs(ctx, storage.Use("public"), "avatars", f.Photo.Name)
}

func save2(form) {}

func nestedUpload(ctx context.Context, n nested) {
	take(n)
	n.Files[0].StoreAs(ctx, storage.Use("public"), "avatars", n.Files[0].Name)
}

func method(ctx context.Context, f *form) {
	f.Normalize()
	f.Photo.StoreAs(ctx, storage.Use("public"), "avatars", f.Photo.Name)
}

func valuedly(ctx context.Context, f form) {
	normalize := f.Normalize
	normalize()
	f.Other.StoreAs(ctx, storage.Use("public"), "avatars", f.Other.Name)
}

// arrayed gives an array of uploads to other code.
func arrayed(ctx context.Context, files [2]*web.Upload) {
	use(files)
	files[0].StoreAs(ctx, storage.Use("public"), "avatars", files[0].Name)
}

// readUpload takes the name apart in ways that may lead to a condition, so that the
// code below them is left alone.
func readUpload(ctx context.Context, photo *web.Upload, ch chan string, names map[string]bool) {
	names[photo.Name] = true
	photo.StoreAs(ctx, storage.Use("public"), "avatars", photo.Name)
}

func sent(ctx context.Context, photo *web.Upload, ch chan string) {
	ch <- photo.Name
	photo.StoreAs(ctx, storage.Use("public"), "avatars", photo.Name)
}

func mapped(ctx context.Context, photo *web.Upload) {
	kept := map[int]string{0: photo.Name}
	use(kept)
	photo.StoreAs(ctx, storage.Use("public"), "avatars", photo.Name)
}

func keyed(ctx context.Context, photo *web.Upload) {
	use(map[string]int{photo.Name: 0})
	photo.StoreAs(ctx, storage.Use("public"), "avatars", photo.Name)
}

func listing(ctx context.Context, photo *web.Upload) {
	use([]string{photo.Name})
	use2 := []string{photo.Name}
	use(use2)
	photo.StoreAs(ctx, storage.Use("public"), "avatars", photo.Name)
}

// put writes what the code made of an upload, which Upload.Store can't.
func put(ctx context.Context, photo *web.Upload, small []byte) {
	at := path.Join("avatars", photo.Name)
	storage.Put(ctx, at, small)
	storage.WriteStream(ctx, at, bytes.NewReader(small))
	storage.Use("public").Put(ctx, at, small)
	replaced.WriteStream(ctx, at, bytes.NewReader(small))
}

// tabled, modeled, created, inserted, kept, statted, moved, deleted, and locked
// give the name to the framework first, which may find what has it already.
func tabled(ctx context.Context, photo *web.Upload) error {
	taken, err := db.Table("docs").Where("name", "=", photo.Name).Exists(ctx)
	if err != nil || taken {
		return err
	}
	_, err = photo.StoreAs(ctx, storage.Use("public"), "docs", photo.Name)

	return err
}

func modeled(ctx context.Context, photo *web.Upload) error {
	taken, err := model.Query[Doc]().WhereEq("name", photo.Name).Exists(ctx)
	if err != nil || taken {
		return err
	}
	_, err = photo.StoreAs(ctx, storage.Use("public"), "docs", photo.Name)

	return err
}

func created(ctx context.Context, photo *web.Upload) error {
	// The table has a unique index on the name.
	if err := model.Create(ctx, &Doc{Name: photo.Name}); err != nil {
		return err
	}
	_, err := photo.StoreAs(ctx, storage.Use("public"), "docs", photo.Name)

	return err
}

func inserted(ctx context.Context, photo *web.Upload) error {
	if err := db.Table("docs").Insert(ctx, db.Values{"name": photo.Name}); err != nil {
		return err
	}
	_, err := photo.StoreAs(ctx, storage.Use("public"), "docs", photo.Name)

	return err
}

func kept(ctx context.Context, photo *web.Upload) error {
	doc := &Doc{Name: photo.Name}
	if err := model.Create(ctx, doc); err != nil {
		return err
	}
	_, err := photo.StoreAs(ctx, storage.Use("public"), "docs", photo.Name)

	return err
}

func statted(ctx context.Context, photo *web.Upload) error {
	public := storage.Use("public")
	if _, err := public.Stat(ctx, "docs/"+photo.Name); err == nil {
		return nil
	}
	_, err := photo.StoreAs(ctx, public, "docs", photo.Name)

	return err
}

func moved(ctx context.Context, photo *web.Upload, id string) {
	public := storage.Use("public")
	public.Move(ctx, "docs/"+photo.Name, "old/"+id)
	photo.StoreAs(ctx, public, "docs", photo.Name)
}

// The oracle calls these, each with a request whose upload nothing has asked about.
func Tabled(r *web.Request) error   { return tabled(r, avatarOf(r)) }
func Modeled(r *web.Request) error  { return modeled(r, avatarOf(r)) }
func Created(r *web.Request) error  { return created(r, avatarOf(r)) }
func Inserted(r *web.Request) error { return inserted(r, avatarOf(r)) }
func Kept(r *web.Request) error     { return kept(r, avatarOf(r)) }
func Statted(r *web.Request) error  { return statted(r, avatarOf(r)) }
func Moved(r *web.Request) error {
	moved(r, avatarOf(r), "1")

	return nil
}

func avatarOf(r *web.Request) *web.Upload {
	form, err := r.Bind[struct {
		Avatar *web.Upload `json:"avatar"`
	}]()
	if err != nil {
		panic(err)
	}

	return form.Avatar
}

func deleted(ctx context.Context, photo *web.Upload) {
	storage.Delete(ctx, "docs/"+photo.Name)
	photo.StoreAs(ctx, storage.Use("public"), "docs", photo.Name)
}

func locked(ctx context.Context, photo *web.Upload) {
	added, _ := cache.Add(ctx, "docs/"+photo.Name, true, 0)
	use(added)
	photo.StoreAs(ctx, storage.Use("public"), "docs", photo.Name)
}

// Doc is a row of a stored file.
type Doc struct {
	ID   int64
	Name string
}

func selected(ctx context.Context, photo *web.Upload) {
	got := (record{photo.Name}).Name
	use(got)
	photo.StoreAs(ctx, storage.Use("public"), "avatars", photo.Name)
}

func assigned(ctx context.Context, photo *web.Upload, into *record) {
	into.Name = photo.Name
	photo.StoreAs(ctx, storage.Use("public"), "avatars", photo.Name)
}

func declared(ctx context.Context, photo *web.Upload) {
	var later = photo.Name
	later = "a"
	use(later)
	photo.StoreAs(ctx, storage.Use("public"), "avatars", photo.Name)
}

func added(ctx context.Context, photo *web.Upload) {
	use("avatars/"+photo.Name == "avatars/logo.png")
	photo.StoreAs(ctx, storage.Use("public"), "avatars", photo.Name)
}

func lowered(ctx context.Context, photo *web.Upload) {
	lower := str.ASCII(photo.Name)
	use(lower)
	photo.StoreAs(ctx, storage.Use("public"), "avatars", photo.Name)
}

func printed(ctx context.Context, photo *web.Upload, id string) {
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

// RequestedLater reads the upload itself too, and its helper has it in a variable that is set
// after it is declared.
func RequestedLater(r *web.Request) {
	f, err := r.Bind[form]()
	if err != nil || check(f.Photo.Name) != nil {
		return
	}
	requestedLater(r, f.Photo)
}

func requestedLater(ctx context.Context, photo *web.Upload) {
	var kept *web.Upload
	kept = photo
	photo.StoreAs(ctx, storage.Use("public"), "avatars", kept.Name)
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

// literal is called by Checked after a check of the name, as the other literals there are.
var literal = func(ctx context.Context, photo *web.Upload) {
	photo.StoreAs(ctx, storage.Use("public"), "avatars", photo.Name)
}

var literals = []func(context.Context, *web.Upload){func(ctx context.Context, photo *web.Upload) {
	photo.StoreAs(ctx, storage.Use("public"), "avatars", photo.Name)
}}

func Checked(r *web.Request) error {
	f, err := r.Bind[avatar]()
	if err != nil {
		return err
	}
	h := struct {
		do func(context.Context, *web.Upload)
	}{func(ctx context.Context, photo *web.Upload) {
		photo.StoreAs(ctx, storage.Use("public"), "avatars", photo.Name)
	}}
	if check(f.Photo.Name) == nil {
		literal(r, f.Photo)
		literals[0](r, f.Photo)
		h.do(r, f.Photo)
	}

	return nil
}

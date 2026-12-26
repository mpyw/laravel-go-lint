package uploadname

import (
	"bytes"
	"context"
	"fmt"
	"iter"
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

	"example.com/app/infra/profileform"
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
func right(r *web.Request, id string) {
	f, _ := r.Bind[form]()
	photo := f.Photo
	public := storage.Use("public")
	photo.Store(r, public, "avatars")
	photo.StoreAs(r, public, "avatars", id+"-"+photo.Name)
	photo.StoreAs(r, public, "avatars/"+id, photo.Name)
	photo.StoreAs(r, public, "avatars", str.Random(8)+"-"+photo.Name)
	photo.StoreAs(r, public, "avatars", fmt.Sprintf("%s/%s", id, photo.Name))
	photo.StoreAs(r, public, "avatars", "logo"+".png")
	photo.StoreAs(r, public, "avatars", f.Name)
	// The names aren't the visitor's only: nothing but what is written here.
	public.Put(r, "avatars/"+f.Name, nil)
	slog.Info("upload", "name", photo.Name)
}

// disks stores on disks that may be the visitor's own.
func disks(r *web.Request, id string) {
	sent, _ := r.Bind[avatar]()
	photo := sent.Photo
	public := storage.Use("public")
	photo.StoreAs(r, diskOf(id), "avatars", photo.Name)
	photo.StoreAs(r, storage.Use(id), "avatars", photo.Name)
	photo.StoreAs(r, public.Disk(id), "avatars", photo.Name)
	built, _ := public.Build(config.LocalDisk{Root: id})
	photo.StoreAs(r, built, "avatars", photo.Name)
	photo.StoreAs(r, replaced, "avatars", photo.Name)
}

func diskOf(id string) *storage.Disk { return storage.Use(id) }

// changing stores under a variable that is set again.
func changing(r *web.Request, id string) {
	sent, _ := r.Bind[avatar]()
	photo := sent.Photo
	name := photo.Name
	name = id + name
	photo.StoreAs(r, storage.Use("public"), "avatars", name)
	first, second := "a", "b"
	use(first, second)
}

// made gives the name to a function, whose result it stores under.
func made(r *web.Request, id string) {
	sent, _ := r.Bind[avatar]()
	photo := sent.Photo
	public := storage.Use("public")
	photo.StoreAs(r, public, "avatars", path.Join(id, photo.Name))
	photo.StoreAs(r, public, "avatars", strings.ToLower(photo.Name))
}

// extended keeps only the extension of the name.
func extended(r *web.Request) {
	sent, _ := r.Bind[avatar]()
	photo := sent.Photo
	photo.StoreAs(r, storage.Use("public"), "avatars", filepath.Ext(photo.Name))
}

// listed stores only the names that it lists.
func listed(r *web.Request) {
	sent, _ := r.Bind[avatar]()
	photo := sent.Photo
	if !slices.Contains(allowed, photo.Name) {
		return
	}
	photo.StoreAs(r, storage.Use("public"), "logos", photo.Name)
}

// compared, Returned, Switched, Looped, Indexed, Looked, and Checked ask something of the
// name.
func compared(r *web.Request) {
	sent, _ := r.Bind[avatar]()
	photo := sent.Photo
	keeps := photo.Name == "logo.png"
	use(keeps)
	photo.StoreAs(r, storage.Use("public"), "logos", photo.Name)
}

func returned(r *web.Request) {
	sent, _ := r.Bind[avatar]()
	photo := sent.Photo
	if func() string { return photo.Name }() == "logo.png" {
		photo.StoreAs(r, storage.Use("public"), "logos", photo.Name)
	}
}

func switched(r *web.Request) {
	sent, _ := r.Bind[avatar]()
	photo := sent.Photo
	switch name := photo.Name; name {
	case "logo.png":
		photo.StoreAs(r, storage.Use("public"), "logos", photo.Name)
	}
	switch {
	case strings.HasSuffix(photo.Name, ".png"):
		photo.StoreAs(r, storage.Use("public"), "logos", photo.Name)
	}
}

func looped(r *web.Request) {
	sent, _ := r.Bind[avatar]()
	photo := sent.Photo
	for len(photo.Name) > 1 {
		photo.StoreAs(r, storage.Use("public"), "logos", photo.Name)
	}
}

func indexed(r *web.Request) {
	sent, _ := r.Bind[avatar]()
	photo := sent.Photo
	use(chosen[photo.Name])
	photo.StoreAs(r, storage.Use("public"), "logos", photo.Name)
}

func looked(r *web.Request) {
	sent, _ := r.Bind[avatar]()
	photo := sent.Photo
	public := storage.Use("public")
	exists, _ := public.Exists(r, "logos/"+photo.Name)
	use(exists)
	photo.StoreAs(r, public, "logos", photo.Name)
}

func missed(r *web.Request) {
	sent, _ := r.Bind[avatar]()
	photo := sent.Photo
	missing, _ := storage.Missing(r, "logos/"+photo.Name)
	use(missing)
	photo.StoreAs(r, storage.Use("public"), "logos", photo.Name)
}

func checkedUpload(r *web.Request) {
	sent, _ := r.Bind[avatar]()
	photo := sent.Photo
	err := check(photo.Name)
	use(err)
	photo.StoreAs(r, storage.Use("public"), "logos", photo.Name)
}

// renamed, Sanitized, Normalized, and Passed may store another name than the
// visitor's.
func renamed(r *web.Request) {
	f, _ := r.Bind[form]()
	f.Photo.Name = str.Random(40)
	f.Photo.StoreAs(r, storage.Use("public"), "avatars", f.Photo.Name)
}

func sanitized(r *web.Request) {
	f, _ := r.Bind[form]()
	rename(f.Photo)
	f.Photo.StoreAs(r, storage.Use("public"), "avatars", f.Photo.Name)
}

func normalized(r *web.Request) {
	f, _ := r.Bind[form]()
	save(&f)
	f.Photo.StoreAs(r, storage.Use("public"), "avatars", f.Photo.Name)
}

func passed(r *web.Request) {
	f, _ := r.Bind[form]()
	rename(&f.Other)
	f.Other.StoreAs(r, storage.Use("public"), "avatars", f.Other.Name)
}

// spread gives the arguments in one call, and Bytes writes what isn't a path.
func spread(r *web.Request) {
	sent, _ := r.Bind[avatar]()
	photo := sent.Photo
	parts := []any{photo.Name}
	photo.StoreAs(r, storage.Use("public"), "avatars", fmt.Sprintf("%s", parts...))
	storage.Put(r, "a", []byte(photo.Name))
	storage.Use("public").WriteStream(r, "a", bytes.NewReader([]byte(photo.Name)))
	slog.Info(photo.Name)
	keep(&record{Name: "x"})
}

func inADirectory(r *web.Request) {
	sent, _ := r.Bind[avatar]()
	photo := sent.Photo
	photo.StoreAs(r, storage.Use("public"), id(), photo.Name)
}

func id() string { return "" }

// deep follows a name through too many variables to tell.
func deep(r *web.Request) {
	sent, _ := r.Bind[avatar]()
	photo := sent.Photo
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
	photo.StoreAs(r, storage.Use("public"), "avatars", l)
}

type holding struct{ disk *storage.Disk }

func hold() holding { return holding{} }

var unset *storage.Disk

// held stores on disks that nothing here shows.
func held(r *web.Request, count int) {
	h := hold()
	sent, _ := r.Bind[avatar]()
	photo := sent.Photo
	photo.StoreAs(r, h.disk, "avatars", photo.Name)
	photo.StoreAs(r, unset, "avatars", photo.Name)
	photo.StoreAs(r, func() *storage.Disk { return nil }(), "avatars", photo.Name)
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
func walk(*loop)         {}

// valued, Nested, and Method give the upload to code that may rename it.
func valued(r *web.Request) {
	f, _ := r.Bind[form]()
	save2(f)
	f.Photo.StoreAs(r, storage.Use("public"), "avatars", f.Photo.Name)
}

func save2(form) {}

func nestedUpload(r *web.Request) {
	n, _ := r.Bind[nested]()
	take(n)
	n.Files[0].StoreAs(r, storage.Use("public"), "avatars", n.Files[0].Name)
}

func method(r *web.Request) {
	f, _ := r.Bind[form]()
	f.Normalize()
	f.Photo.StoreAs(r, storage.Use("public"), "avatars", f.Photo.Name)
}

func valuedly(r *web.Request) {
	f, _ := r.Bind[form]()
	normalize := f.Normalize
	normalize()
	f.Other.StoreAs(r, storage.Use("public"), "avatars", f.Other.Name)
}

// arrayed gives an array of uploads to other code.
func arrayed(r *web.Request) {
	got, _ := r.Bind[nested]()
	files := got.Pair
	use(files)
	files[0].StoreAs(r, storage.Use("public"), "avatars", files[0].Name)
}

// readUpload takes the name apart in ways that may lead to a condition, so that the
// code below them is left alone.
func readUpload(r *web.Request, names map[string]bool) {
	sent, _ := r.Bind[avatar]()
	photo := sent.Photo
	names[photo.Name] = true
	photo.StoreAs(r, storage.Use("public"), "avatars", photo.Name)
}

func sent(r *web.Request, ch chan string) {
	sent, _ := r.Bind[avatar]()
	photo := sent.Photo
	ch <- photo.Name
	photo.StoreAs(r, storage.Use("public"), "avatars", photo.Name)
}

func mapped(r *web.Request) {
	sent, _ := r.Bind[avatar]()
	photo := sent.Photo
	kept := map[int]string{0: photo.Name}
	use(kept)
	photo.StoreAs(r, storage.Use("public"), "avatars", photo.Name)
}

func keyed(r *web.Request) {
	sent, _ := r.Bind[avatar]()
	photo := sent.Photo
	use(map[string]int{photo.Name: 0})
	photo.StoreAs(r, storage.Use("public"), "avatars", photo.Name)
}

func listing(r *web.Request) {
	sent, _ := r.Bind[avatar]()
	photo := sent.Photo
	use([]string{photo.Name})
	use2 := []string{photo.Name}
	use(use2)
	photo.StoreAs(r, storage.Use("public"), "avatars", photo.Name)
}

// put writes what the code made of an upload, which Upload.Store can't.
func put(r *web.Request, small []byte) {
	sent, _ := r.Bind[avatar]()
	photo := sent.Photo
	at := path.Join("avatars", photo.Name)
	storage.Put(r, at, small)
	storage.WriteStream(r, at, bytes.NewReader(small))
	storage.Use("public").Put(r, at, small)
	replaced.WriteStream(r, at, bytes.NewReader(small))
}

// tabled, modeled, created, inserted, kept, statted, moved, deleted, and locked
// give the name to the framework first, which may find what has it already.
func tabled(r *web.Request) error {
	sent, _ := r.Bind[avatar]()
	photo := sent.Photo
	taken, err := db.Table("docs").Where("name", "=", photo.Name).Exists(r)
	if err != nil || taken {
		return err
	}
	_, err = photo.StoreAs(r, storage.Use("public"), "docs", photo.Name)

	return err
}

func modeled(r *web.Request) error {
	sent, _ := r.Bind[avatar]()
	photo := sent.Photo
	taken, err := model.Query[Doc]().WhereEq("name", photo.Name).Exists(r)
	if err != nil || taken {
		return err
	}
	_, err = photo.StoreAs(r, storage.Use("public"), "docs", photo.Name)

	return err
}

func created(r *web.Request) error {
	sent, _ := r.Bind[avatar]()
	photo := sent.Photo
	// The table has a unique index on the name.
	if err := model.Create(r, &Doc{Name: photo.Name}); err != nil {
		return err
	}
	_, err := photo.StoreAs(r, storage.Use("public"), "docs", photo.Name)

	return err
}

func inserted(r *web.Request) error {
	sent, _ := r.Bind[avatar]()
	photo := sent.Photo
	if err := db.Table("docs").Insert(r, db.Values{"name": photo.Name}); err != nil {
		return err
	}
	_, err := photo.StoreAs(r, storage.Use("public"), "docs", photo.Name)

	return err
}

func kept(r *web.Request) error {
	sent, _ := r.Bind[avatar]()
	photo := sent.Photo
	doc := &Doc{Name: photo.Name}
	if err := model.Create(r, doc); err != nil {
		return err
	}
	_, err := photo.StoreAs(r, storage.Use("public"), "docs", photo.Name)

	return err
}

func statted(r *web.Request) error {
	sent, _ := r.Bind[avatar]()
	photo := sent.Photo
	public := storage.Use("public")
	if _, err := public.Stat(r, "docs/"+photo.Name); err == nil {
		return nil
	}
	_, err := photo.StoreAs(r, public, "docs", photo.Name)

	return err
}

func moved(r *web.Request, id string) {
	sent, _ := r.Bind[avatar]()
	photo := sent.Photo
	public := storage.Use("public")
	public.Move(r, "docs/"+photo.Name, "old/"+id)
	photo.StoreAs(r, public, "docs", photo.Name)
}

// The oracle calls these, each with a request whose upload nothing has asked about.
func Tabled(r *web.Request) error   { return tabled(r) }
func Modeled(r *web.Request) error  { return modeled(r) }
func Created(r *web.Request) error  { return created(r) }
func Inserted(r *web.Request) error { return inserted(r) }
func Kept(r *web.Request) error     { return kept(r) }
func Statted(r *web.Request) error  { return statted(r) }
func Moved(r *web.Request) error {
	moved(r, "1")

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

func deleted(r *web.Request) {
	sent, _ := r.Bind[avatar]()
	photo := sent.Photo
	storage.Delete(r, "docs/"+photo.Name)
	photo.StoreAs(r, storage.Use("public"), "docs", photo.Name)
}

func locked(r *web.Request) {
	sent, _ := r.Bind[avatar]()
	photo := sent.Photo
	added, _ := cache.Add(r, "docs/"+photo.Name, true, 0)
	use(added)
	photo.StoreAs(r, storage.Use("public"), "docs", photo.Name)
}

// Doc is a row of a stored file.
type Doc struct {
	ID   int64
	Name string
}

func selected(r *web.Request) {
	sent, _ := r.Bind[avatar]()
	photo := sent.Photo
	got := (record{photo.Name}).Name
	use(got)
	photo.StoreAs(r, storage.Use("public"), "avatars", photo.Name)
}

func assigned(r *web.Request) {
	sent, _ := r.Bind[avatar]()
	photo := sent.Photo
	var into record
	into.Name = photo.Name
	photo.StoreAs(r, storage.Use("public"), "avatars", photo.Name)
}

func declared(r *web.Request) {
	sent, _ := r.Bind[avatar]()
	photo := sent.Photo
	var later = photo.Name
	later = "a"
	use(later)
	photo.StoreAs(r, storage.Use("public"), "avatars", photo.Name)
}

func added(r *web.Request) {
	sent, _ := r.Bind[avatar]()
	photo := sent.Photo
	use("avatars/"+photo.Name == "avatars/logo.png")
	photo.StoreAs(r, storage.Use("public"), "avatars", photo.Name)
}

func lowered(r *web.Request) {
	sent, _ := r.Bind[avatar]()
	photo := sent.Photo
	lower := str.ASCII(photo.Name)
	use(lower)
	photo.StoreAs(r, storage.Use("public"), "avatars", photo.Name)
}

func printed(r *web.Request, id string) {
	sent, _ := r.Bind[avatar]()
	photo := sent.Photo
	label := fmt.Sprintf("%s-%s", id, photo.Name)
	use(label)
	photo.StoreAs(r, storage.Use("public"), "avatars", photo.Name)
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

// Each of these is given the upload in another way. Its caller may have checked the name.
func received(ctx context.Context, c chan *web.Upload) {
	p := <-c
	p.StoreAs(ctx, public, "avatars", p.Name)
}

func gotten(ctx context.Context, g func() *web.Upload) {
	p := g()
	p.StoreAs(ctx, public, "avatars", p.Name)
}

func iterated(ctx context.Context, all iter.Seq[*web.Upload]) {
	for p := range all {
		p.StoreAs(ctx, public, "avatars", p.Name)
	}
}

func asserted(ctx context.Context, photo any) {
	p, _ := photo.(*web.Upload)
	p.StoreAs(ctx, public, "avatars", p.Name)
}

func filled(ctx context.Context, photo *web.Upload) {
	var f form
	f.Photo = photo
	f.Photo.StoreAs(ctx, public, "avatars", f.Photo.Name)
}

var setLiteral = func(ctx context.Context, photo *web.Upload) {
	var p *web.Upload
	p = photo
	p.StoreAs(ctx, public, "avatars", p.Name)
}

var filledLiteral = func(ctx context.Context, photo *web.Upload) {
	var f form
	f.Photo = photo
	f.Photo.StoreAs(ctx, public, "avatars", f.Photo.Name)
}

var receivedLiteral = func(ctx context.Context, c chan *web.Upload) {
	p := <-c
	p.StoreAs(ctx, public, "avatars", p.Name)
}

var gottenLiteral = func(ctx context.Context, g func() *web.Upload) {
	p := g()
	p.StoreAs(ctx, public, "avatars", p.Name)
}

// Each of these reads the form again, whose upload its caller has, and may have
// checked.
func again(r *web.Request, _ *web.Upload) {
	f, _ := r.Bind[form]()
	f.Photo.StoreAs(r, public, "avatars", f.Photo.Name)
	func() { f.Photo.StoreAs(r, public, "avatars", f.Photo.Name) }()
}

func againAs[T any](r *web.Request, _ T) {
	f, _ := r.Bind[form]()
	f.Photo.StoreAs(r, public, "avatars", f.Photo.Name)
}

func (f *form) again(r *web.Request) {
	g, _ := r.Bind[form]()
	g.Photo.StoreAs(r, public, "avatars", g.Photo.Name)
}

var againLiteral = func(r *web.Request, _ [1]chan<- []form) {
	f, _ := r.Bind[form]()
	f.Photo.StoreAs(r, public, "avatars", f.Photo.Name)
}

var againKeyed = func(r *web.Request, _ map[*web.Upload]bool) {
	f, _ := r.Bind[form]()
	f.Photo.StoreAs(r, public, "avatars", f.Photo.Name)
}

var againMapped = func(r *web.Request, _ map[string]*web.Upload) {
	f, _ := r.Bind[form]()
	f.Photo.StoreAs(r, public, "avatars", f.Photo.Name)
}

var againIterated = func(r *web.Request, _ iter.Seq[*web.Upload]) {
	f, _ := r.Bind[form]()
	f.Photo.StoreAs(r, public, "avatars", f.Photo.Name)
}

var againGotten = func(r *web.Request, _ func() *web.Upload) {
	f, _ := r.Bind[form]()
	f.Photo.StoreAs(r, public, "avatars", f.Photo.Name)
}

// Helped gets the upload from a function, a variable, a context, and a literal, where the
// name may have been checked.
func Helped(r *web.Request) {
	photo := latest()
	photo.StoreAs(r, public, "avatars", photo.Name)
	current.StoreAs(r, public, "avatars", current.Name)
	kept, _ := r.Value("photo").(*web.Upload)
	kept.StoreAs(r, public, "avatars", kept.Name)
	(&form{Photo: photo}).Photo.StoreAs(r, public, "avatars", (&form{Photo: photo}).Photo.Name)
	name := photo.Name
	photo.StoreAs(r, public, "avatars", name)
	profileform.Current.Avatar.StoreAs(r, public, "avatars", profileform.Current.Avatar.Name)
}

var current *web.Upload

func latest() *web.Upload { return current }

// Replaced and Ranged put another upload in the form that they read.
func Replaced(r *web.Request) {
	f, _ := r.Bind[form]()
	f.Photo = latest()
	f.Photo.StoreAs(r, public, "avatars", f.Photo.Name)
}

func Ranged(r *web.Request) {
	f, _ := r.Bind[form]()
	for _, f.Photo = range []*web.Upload{latest()} {
		f.Photo.StoreAs(r, public, "avatars", f.Photo.Name)
	}
}

// Both stores under the names of two uploads, one of which it is given by a function.
func Both(r *web.Request) {
	f, _ := r.Bind[form]()
	f.Photo.StoreAs(r, public, "avatars", f.Photo.Name+latest().Name)
}

// Renamed stores under names of its own.
func Renamed(r *web.Request) {
	f, _ := r.Bind[form]()
	name := f.Photo.Name
	for _, name = range allowed {
		f.Photo.StoreAs(r, public, "avatars", name)
	}
}

// Deferred checks the name before it calls the literal that stores.
func Deferred(r *web.Request) {
	f, _ := r.Bind[form]()
	store := func() { f.Photo.StoreAs(r, public, "avatars", f.Photo.Name) }
	if check(f.Photo.Name) == nil {
		store()
	}
}

// Filled checks the name after a literal that stores, which has the form before it is read.
func Filled(r *web.Request) {
	var f form
	store := func() { f.Photo.StoreAs(r, public, "avatars", f.Photo.Name) }
	if r.BindInto(&f) == nil && check(f.Photo.Name) == nil {
		store()
	}
}

// Defaulted keeps an upload of its own when the request has none.
func Defaulted(r *web.Request) {
	f := form{Photo: latest()}
	r.BindInto(&f)
	f.Photo.StoreAs(r, public, "avatars", f.Photo.Name)
}

// Picked and Tried store on a disk that is set after it is declared.
func Picked(r *web.Request) {
	f, _ := r.Bind[form]()
	disk := storage.Use("public")
	pick(&disk)
	f.Photo.StoreAs(r, disk, "avatars", f.Photo.Name)
}

func pick(disk **storage.Disk) { *disk = diskOf("mine") }

func Tried(r *web.Request) {
	f, _ := r.Bind[form]()
	disk := storage.Use("public")
	for _, disk = range []*storage.Disk{diskOf("mine")} {
		f.Photo.StoreAs(r, disk, "avatars", f.Photo.Name)
	}
}

// Asked, Copied, and Holding call a function that may ask about the name: one that reads
// the upload from the request, and two that have a copy of it.
func Asked(r *web.Request) error {
	if err := checkRequest(r); err != nil {
		return err
	}
	f, _ := r.Bind[form]()
	_, err := f.Photo.StoreAs(r, public, "avatars", f.Photo.Name)

	return err
}

func checkRequest(r *web.Request) error {
	f, err := r.Bind[form]()
	if err != nil {
		return err
	}

	return check(f.Photo.Name)
}

func Copied(r *web.Request) {
	f, _ := r.Bind[form]()
	if free(*f.Photo) {
		f.Photo.StoreAs(r, public, "avatars", f.Photo.Name)
	}
}

func free(photo web.Upload) bool { return check(photo.Name) == nil }

type copyOf struct{ photo web.Upload }

func (c copyOf) free() bool { return free(c.photo) }

func Holding(r *web.Request) {
	f, _ := r.Bind[form]()
	if (copyOf{*f.Photo}).free() {
		f.Photo.StoreAs(r, public, "avatars", f.Photo.Name)
	}
}

// Locked and Unlocked look for another file first.
func Locked(r *web.Request) {
	f, _ := r.Bind[form]()
	if there, _ := public.Exists(r, "avatars/lock"); !there {
		f.Photo.StoreAs(r, public, "avatars", f.Photo.Name)
	}
}

func Unlocked(r *web.Request) {
	f, _ := r.Bind[form]()
	if gone, _ := public.Missing(r, "avatars/lock"); gone {
		f.Photo.StoreAs(r, public, "avatars", f.Photo.Name)
	}
}

// Package binding holds the cases of the fields that input can't bind to, and of
// their transform tags.
package binding

import (
	"io"
	"mime/multipart"
	"time"
	"unsafe"

	"go.laravel.com/validation"
	"go.laravel.com/web"

	"example.com/app/web/shared"
)

type callback = func(*web.Request) error

type key string

type label string

// Types are the forms with a field whose type input can't bind to, and some
// that it can.
var Types = []func(r *web.Request){
	func(r *web.Request) {
		type form struct {
			Then func() `json:"then"` // want `field then on binding\.form has unbindable type func\(\); tag it json:"-", unexport it, or use a supported type`
		}
		_, _ = r.Bind[form]()
	},
	func(r *web.Request) {
		var form struct {
			Done chan<- int // want `field Done on struct \{ Done chan<- int \} has unbindable type chan<- int; tag it json:"-", unexport it, or use a supported type`
		}
		_ = r.BindInto(&form)
	},
	func(r *web.Request) {
		type form struct {
			Points []complex64 // want `field Points on binding\.form has unbindable type complex64; tag it json:"-", unexport it, or use a supported type`
		}
		_, _ = r.Validate[form]()
	},
	func(r *web.Request) {
		type form struct {
			Points [2]complex128 // want `field Points on binding\.form has unbindable type complex128; tag it json:"-", unexport it, or use a supported type`
		}
		_ = r.ValidateInto(&form{})
	},
	func(r *web.Request) {
		type form struct {
			Handles map[key]uintptr // want `field Handles on binding\.form has unbindable type uintptr; tag it json:"-", unexport it, or use a supported type`
		}
		_, _ = r.Query[form]()
	},
	func(r *web.Request) {
		type form struct {
			Memory **unsafe.Pointer // want `field Memory on binding\.form has unbindable type unsafe\.Pointer; tag it json:"-", unexport it, or use a supported type`
		}
		_, _ = r.ValidateIn[form]("bag")
	},
	func(r *web.Request) {
		type form struct {
			Then validation.Sometimes[*func()] // want `field Then on binding\.form has unbindable type func\(\); tag it json:"-", unexport it, or use a supported type`
		}
		_, _ = r.Bind[form]()
	},
	func(r *web.Request) {
		type form struct {
			Then shared.Hook // want `field Then on binding\.form has unbindable type shared\.Hook; tag it json:"-", unexport it, or use a supported type`
		}
		_, _ = r.Bind[form]()
	},
	func(r *web.Request) {
		type form struct {
			Then callback // want `field Then on binding\.form has unbindable type func\(\*web\.Request\) error; tag it json:"-", unexport it, or use a supported type`
		}
		_, _ = r.Bind[form]()
	},

	// An interface with a method.
	func(r *web.Request) {
		type form struct {
			Body io.Reader `json:"body"` // want `field body on binding\.form has unbindable non-empty interface type io\.Reader; tag it json:"-", unexport it, or use a concrete type`
		}
		_ = r.QueryInto(&form{})
	},
	func(r *web.Request) {
		type form struct {
			Bodies []interface{ Read() } // want `field Bodies on binding\.form has unbindable non-empty interface type interface \{ Read\(\) \}; tag it json:"-", unexport it, or use a concrete type`
		}
		_, _ = r.Bind[form]()
	},
	func(r *web.Request) {
		type form struct {
			io.Closer `json:"closer"` // want `field closer on binding\.form has unbindable non-empty interface type io\.Closer; tag it json:"-", unexport it, or use a concrete type`
		}
		_, _ = r.Bind[form]()
	},
	// The types of an upload that the framework knows are *web.Upload and
	// []*web.Upload.
	func(r *web.Request) {
		type form struct {
			Photo validation.File // want `field Photo on binding\.form has unbindable non-empty interface type validation\.File; tag it json:"-", unexport it, or use a concrete type(?<hint> \(for an upload, use \*web\.Upload\))$`
		}
		_, _ = r.Bind[form]()
	},
	func(r *web.Request) {
		type form struct {
			Photos []validation.File `json:"photos"` // want `field photos on binding\.form has unbindable non-empty interface type validation\.File; tag it json:"-", unexport it, or use a concrete type(?<hint> \(for uploads, use \[\]\*web\.Upload\))$`
		}
		_, _ = r.Validate[form]()
	},
	func(r *web.Request) {
		type form struct {
			Photos map[string]validation.File // want `field Photos on binding\.form has unbindable non-empty interface type validation\.File; tag it json:"-", unexport it, or use a concrete type$`
		}
		_, _ = r.Bind[form]()
	},
	func(r *web.Request) {
		type form struct {
			Bodies []io.Reader // want `field Bodies on binding\.form has unbindable non-empty interface type io\.Reader; tag it json:"-", unexport it, or use a concrete type$`
		}
		_, _ = r.Bind[form]()
	},
	func(r *web.Request) {
		type form struct {
			Photo multipart.File // want `field Photo on binding\.form has unbindable non-empty interface type multipart\.File; tag it json:"-", unexport it, or use a concrete type(?<hint> \(for an upload, use \*web\.Upload\))$`
		}
		_, _ = r.Bind[form]()
	},

	// The framework names the struct whose field input names.
	func(r *web.Request) {
		type row struct {
			Then func() // want `field Then on binding\.row has unbindable type func\(\); tag it json:"-", unexport it, or use a supported type`
		}
		type form struct {
			Rows []*row
		}
		_, _ = r.Validate[form]()
	},
	func(r *web.Request) {
		type Row struct {
			Then func() // want `field Then on binding\.form has unbindable type func\(\); tag it json:"-", unexport it, or use a supported type`
		}
		type form struct {
			*Row
		}
		_, _ = r.Validate[form]()
	},
	func(r *web.Request) {
		type form struct {
			shared.Hooked // want `field Then on binding\.form has unbindable type shared\.Hook; tag it json:"-", unexport it, or use a supported type`
		}
		_, _ = r.Validate[form]()
	},
	func(r *web.Request) {
		type form struct {
			shared.Hooked `json:"hooked"` // want `field Then on shared\.Hooked has unbindable type shared\.Hook; tag it json:"-", unexport it, or use a supported type`
		}
		_, _ = r.Validate[form]()
	},
	func(r *web.Request) {
		type form struct {
			shared.Hook // want `field Hook on binding\.form has unbindable type shared\.Hook; tag it json:"-", unexport it, or use a supported type`
		}
		_, _ = r.Validate[form]()
	},
	func(r *web.Request) {
		type form struct {
			Page shared.Page[shared.Hook] // want `field Items on shared\.Page\[example\.com/app/web/shared\.Hook\] has unbindable type shared\.Hook; tag it json:"-", unexport it, or use a supported type`
		}
		_, _ = r.Validate[form]()
	},

	// It panics on the first such field, and those of an embedded struct come
	// after the form's own.
	func(r *web.Request) {
		type form struct {
			shared.Hooked
			Name string
			Done chan int // want `field Done on binding\.form has unbindable type chan int; tag it json:"-", unexport it, or use a supported type`
			Last chan int
		}
		_, _ = r.Validate[form]()
	},

	// The type that the call gives may be anything.
	func(r *web.Request) {
		_, _ = r.Bind[func()]() // want `cannot bind request input into type func\(\); use a supported type`
	},
	func(r *web.Request) {
		_, _ = r.Bind[[]*chan int]() // want `cannot bind request input into type chan int; use a supported type`
	},
	func(r *web.Request) {
		var body io.Reader
		_ = r.BindInto(&body) // want `cannot bind request input into non-empty interface type io\.Reader; use a concrete type`
	},
	func(r *web.Request) {
		_, _ = r.Bind[map[string]shared.Hooked]() // want `field Then on shared\.Hooked has unbindable type shared\.Hook; tag it json:"-", unexport it, or use a supported type`
	},

	// Input binds to these, or leaves them alone.
	func(r *web.Request) { _, _ = r.Bind[map[string]any]() },
	func(r *web.Request) { _, _ = r.Bind[shared.Tree]() },
	func(r *web.Request) { _, _ = r.Bind[shared.Thread]() },
	func(r *web.Request) {
		type form struct {
			Any    any
			Empty  interface{}
			Hooks  map[int]func()
			Then   func() `json:"-"`
			later  func()
			Parser shared.Parser
			Stamp  []shared.Stamped
			At     *time.Time
		}
		_, _ = r.Bind[form]()
	},
	func(r *web.Request) {
		type hidden struct{ Then func() }
		type form struct {
			hidden
			io.Reader
			shared.Hooked `json:"-"`
		}
		_, _ = r.Bind[form]()
	},
	func(r *web.Request) {
		type form struct {
			Photo   *web.Upload
			Photos  []*web.Upload
			Values  []web.Upload
			Pointer **web.Upload
			Later   validation.Sometimes[[]*web.Upload]
			Headers []*multipart.FileHeader
		}
		_, _ = r.Bind[form]()
	},
	// The form reads text, since time.Time does.
	func(r *web.Request) {
		type form struct {
			time.Time
			Then func()
		}
		_, _ = r.Bind[form]()
	},
	// Neither field has a value, and the call says nothing.
	func(r *web.Request) {
		type form struct {
			Then func()
			Next func() `json:"Then"`
		}
		_, _ = r.Bind[form]()
	},

	// A misplaced Sometimes comes first.
	func(r *web.Request) {
		type form struct {
			Then func()
			Tags []validation.Sometimes[string]
		}
		_, _ = r.Bind[form]()
	},
	// It isn't a request that gets this one.
	func(*web.Request) {
		type form struct{ Then func() }
		_ = validation.For(&form{})
	},
}

// Transforms are the forms with a transform tag that the framework refuses, and
// some that it takes.
var Transforms = []func(r *web.Request){
	func(r *web.Request) {
		type form struct {
			Email string `json:"email" transform:"trim"` // want `field email on binding\.form has unknown transform "trim"; use "lowercase" or "uppercase"`
		}
		_, _ = r.Bind[form]()
	},
	func(r *web.Request) {
		type form struct {
			Email string `transform:"Lowercase"` // want `field Email on binding\.form has unknown transform "Lowercase"; use "lowercase" or "uppercase"`
		}
		_, _ = r.Validate[form]()
	},
	func(r *web.Request) {
		type form struct {
			Age int `json:"age" transform:"lowercase"` // want `field age on binding\.form has transform "lowercase", which only supports string fields \(or pointers, Sometimes, slices, arrays, or maps of strings\), not int`
		}
		_, _ = r.Query[form]()
	},
	func(r *web.Request) {
		type form struct {
			At time.Time `transform:"uppercase"` // want `field At on binding\.form has transform "uppercase", which only supports string fields \(or pointers, Sometimes, slices, arrays, or maps of strings\), not time\.Time`
		}
		_, _ = r.Bind[form]()
	},
	func(r *web.Request) {
		type form struct {
			Codes []*shared.Code `transform:"uppercase"` // want `field Codes on binding\.form has transform "uppercase", which only supports string fields \(or pointers, Sometimes, slices, arrays, or maps of strings\), not \[\]\*shared\.Code`
		}
		_, _ = r.Bind[form]()
	},
	func(r *web.Request) {
		type form struct {
			Photo *web.Upload `transform:"lowercase"` // want `field Photo on binding\.form has transform "lowercase", which only supports string fields \(or pointers, Sometimes, slices, arrays, or maps of strings\), not \*web\.Upload`
		}
		_, _ = r.Bind[form]()
	},
	func(r *web.Request) {
		type form struct {
			Body []byte `transform:"lowercase"` // want `field Body on binding\.form has transform "lowercase", which only supports string fields \(or pointers, Sometimes, slices, arrays, or maps of strings\), not \[\]uint8`
		}
		_, _ = r.Bind[form]()
	},
	func(r *web.Request) {
		type form struct {
			Any any `transform:"lowercase"` // want `field Any on binding\.form has transform "lowercase", which only supports string fields \(or pointers, Sometimes, slices, arrays, or maps of strings\), not interface \{\}`
		}
		_, _ = r.Bind[form]()
	},
	func(r *web.Request) {
		type form struct {
			Names map[int]string `transform:"lowercase"` // want `field Names on binding\.form has transform "lowercase", which only supports string fields \(or pointers, Sometimes, slices, arrays, or maps of strings\), not map\[int\]string`
		}
		_, _ = r.Bind[form]()
	},
	func(r *web.Request) {
		type form struct {
			Count validation.Sometimes[*int] `transform:"lowercase"` // want `field Count on binding\.form has transform "lowercase", which only supports string fields \(or pointers, Sometimes, slices, arrays, or maps of strings\), not validation\.Sometimes\[\*int\]`
		}
		_, _ = r.Bind[form]()
	},
	func(r *web.Request) {
		type form struct {
			Tree shared.Tree `transform:"lowercase"` // want `field Tree on binding\.form has transform "lowercase", which only supports string fields \(or pointers, Sometimes, slices, arrays, or maps of strings\), not shared\.Tree`
		}
		_, _ = r.Bind[form]()
	},

	// The tag comes before the type, and its value before what it is on.
	func(r *web.Request) {
		type form struct {
			Then func() `transform:"lowercase"` // want `field Then on binding\.form has transform "lowercase", which only supports string fields \(or pointers, Sometimes, slices, arrays, or maps of strings\), not func\(\)`
		}
		_, _ = r.Bind[form]()
	},
	func(r *web.Request) {
		type form struct {
			Then func() `transform:"trim"` // want `field Then on binding\.form has unknown transform "trim"; use "lowercase" or "uppercase"`
		}
		_, _ = r.Bind[form]()
	},
	func(r *web.Request) {
		type form struct {
			Then func() // want `field Then on binding\.form has unbindable type func\(\); tag it json:"-", unexport it, or use a supported type`
			Name string `transform:"trim"`
		}
		_, _ = r.Bind[form]()
	},

	func(r *web.Request) {
		type form struct {
			shared.Renamed // want `field name on binding\.form has unknown transform "trim"; use "lowercase" or "uppercase"`
		}
		_, _ = r.Bind[form]()
	},
	func(r *web.Request) {
		_, _ = r.Bind[[]shared.Renamed]() // want `field name on shared\.Renamed has unknown transform "trim"; use "lowercase" or "uppercase"`
	},
	func(r *web.Request) {
		_, _ = r.Bind[shared.Shouted[int]]() // want `field Value on shared\.Shouted\[int\] has transform "uppercase", which only supports string fields \(or pointers, Sometimes, slices, arrays, or maps of strings\), not int`
	},

	// The framework takes these.
	func(r *web.Request) { _, _ = r.Bind[shared.Shouted[string]]() },
	func(r *web.Request) {
		type form struct {
			Email  string                         `transform:"lowercase"`
			Label  label                          `transform:"uppercase"`
			Handle **string                       `transform:"lowercase"`
			Tags   []string                       `transform:"lowercase"`
			Pair   [2]label                       `transform:"lowercase"`
			Names  map[key][]*string              `transform:"lowercase"`
			Codes  validation.Sometimes[[]string] `transform:"uppercase"`
			Empty  int                            `transform:""`
			Hidden int                            `json:"-" transform:"trim"`
			secret int                            `transform:"trim"`
		}
		_, _ = r.Bind[form]()
	},
}

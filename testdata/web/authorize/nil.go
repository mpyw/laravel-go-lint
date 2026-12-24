package authorize

import (
	"go.laravel.com/web"

	"example.com/app/web/shared"
)

// Nil are the forms that embed a pointer or an interface with an Authorize method,
// which the framework runs before it binds any input.
var Nil = []func(r *web.Request){
	func(r *web.Request) {
		type form struct {
			*shared.Desk // want `embedded pointer struct \*shared\.Desk on authorize\.form defines Authorize, which cannot run on a nil pointer; embed shared\.Desk by value or initialize it before ValidateInto`
			Title        string
		}
		_, _ = r.Validate[form]()
	},
	func(r *web.Request) {
		type form struct {
			shared.Policy // want `embedded interface shared\.Policy on authorize\.form defines Authorize, which cannot run on a nil interface; initialize it before ValidateInto(?<hint> \(the call makes a form whose Policy is nil: fill one yourself, and give it to ValidateIntoBag\))$`
		}
		_, _ = r.ValidateIn[form]("post")
	},

	func(r *web.Request) {
		type form struct {
			shared.Policy // want `embedded interface shared\.Policy on authorize\.form defines Authorize, which cannot run on a nil interface; initialize it before ValidateInto(?<hint> \(the call makes a form whose Policy is nil: fill one yourself, and give it to ValidateInto\))$`
		}
		_, _ = r.Validate[form]()
	},
	func(r *web.Request) {
		type form struct {
			shared.Policy // want `embedded interface shared\.Policy on authorize\.form defines Authorize, which cannot run on a nil interface; initialize it before ValidateInto(?<hint> \(the call makes a form whose Policy is nil: fill one yourself, and give it to QueryInto\))$`
		}
		_, _ = r.Query[form]()
	},

	// The framework needs a pointer for a method of a value receiver too.
	func(r *web.Request) {
		type form struct {
			*shared.Guard // want `embedded pointer struct \*shared\.Guard on authorize\.form defines Authorize, which cannot run on a nil pointer; embed shared\.Guard by value or initialize it before ValidateInto`
		}
		_, _ = r.Query[form]()
	},

	// The call shows that the form is a new one.
	func(r *web.Request) {
		type form struct {
			*shared.Desk // want `embedded pointer struct \*shared\.Desk on authorize\.form defines Authorize, which cannot run on a nil pointer; embed shared\.Desk by value or initialize it before ValidateInto`
		}
		_ = r.ValidateInto(&form{})
	},
	func(r *web.Request) {
		type form struct {
			*shared.Desk // want `embedded pointer struct \*shared\.Desk on authorize\.form defines Authorize, which cannot run on a nil pointer; embed shared\.Desk by value or initialize it before ValidateInto`
		}
		_ = r.ValidateIntoBag("post", (new(form)))
	},
	func(r *web.Request) {
		type form struct {
			shared.Policy // want `embedded interface shared\.Policy on authorize\.form defines Authorize, which cannot run on a nil interface; initialize it before ValidateInto$`
		}
		_ = (*web.Request).QueryInto(r, (&form{}))
	},

	// The embedded struct has the method from another, or embeds two that have one.
	func(r *web.Request) {
		type form struct {
			*shared.Address // want `embedded pointer struct \*shared\.Address on authorize\.form defines Authorize, which cannot run on a nil pointer; embed shared\.Address by value or initialize it before ValidateInto`
		}
		_, _ = r.Validate[form]()
	},
	func(r *web.Request) {
		type form struct {
			*shared.Rivals // want `embedded pointer struct \*shared\.Rivals on authorize\.form defines Authorize, which cannot run on a nil pointer; embed shared\.Rivals by value or initialize it before ValidateInto`
		}
		_, _ = r.Validate[form]()
	},

	// The struct that embeds the pointer is itself embedded. Each form of this package
	// that does so has the mistake.
	func(r *web.Request) {
		type form struct {
			shared.Office // want `embedded pointer struct \*shared\.Desk on shared\.Office defines Authorize, which cannot run on a nil pointer; embed shared\.Desk by value or initialize it before ValidateInto`
		}
		_, _ = r.Validate[form]()
	},
	func(r *web.Request) {
		type form struct {
			shared.Office // want `embedded pointer struct \*shared\.Desk on shared\.Office defines Authorize, which cannot run on a nil pointer; embed shared\.Desk by value or initialize it before ValidateInto`
			Title         string
		}
		_, _ = r.Validate[form]()
	},
	func(r *web.Request) {
		type form struct {
			shared.Floor // want `embedded pointer struct \*shared\.Desk on shared\.Office defines Authorize, which cannot run on a nil pointer; embed shared\.Desk by value or initialize it before ValidateInto`
		}
		_, _ = r.Validate[form]()
	},

	// The tag hides the struct from input alone.
	func(r *web.Request) {
		type form struct {
			*shared.Desk `json:"-"` // want `embedded pointer struct \*shared\.Desk on authorize\.form defines Authorize, which cannot run on a nil pointer; embed shared\.Desk by value or initialize it before ValidateInto`
		}
		_, _ = r.Validate[form]()
	},

	// The first with a method has the mistake.
	func(r *web.Request) {
		type form struct {
			Title string
			*shared.Page[int]
			*shared.Guard // want `embedded pointer struct \*shared\.Guard on authorize\.form defines Authorize, which cannot run on a nil pointer; embed shared\.Guard by value or initialize it before ValidateInto`
			*shared.Desk
		}
		_, _ = r.Validate[form]()
	},

	// Another problem of the form comes first.
	func(r *web.Request) {
		type form struct {
			*shared.Desk
			Then func() // want `field Then on authorize\.form has unbindable type func\(\); tag it json:"-", unexport it, or use a supported type`
		}
		_, _ = r.Validate[form]()
	},
	func(r *web.Request) {
		type form struct {
			*shared.Desk
			Guard shared.Guard // want `nested struct shared\.Guard defines Authorize, which only runs on the top-level form; call it from the root form's Authorize method or extract a struct without Authorize(?<hint> \(calling it isn't enough: also give the field Guard a type without an Authorize method\))$`
		}
		_, _ = r.Validate[form]()
	},

	// This one comes before a name that validation can't use.
	func(r *web.Request) {
		type form struct {
			*shared.Desk        // want `embedded pointer struct \*shared\.Desk on authorize\.form defines Authorize, which cannot run on a nil pointer; embed shared\.Desk by value or initialize it before ValidateInto`
			City         string `json:"address.city"`
		}
		_, _ = r.Validate[form]()
	},

	// Generic types have the names of their instances.
	func(r *web.Request) {
		type form struct {
			*shared.Keyring[int] // want `embedded pointer struct \*shared\.Keyring\[int\] on authorize\.form defines Authorize, which cannot run on a nil pointer; embed shared\.Keyring\[int\] by value or initialize it before ValidateInto`
		}
		_, _ = r.Validate[form]()
	},
	func(r *web.Request) {
		_, _ = r.Validate[shared.Cart[int]]() // want `embedded pointer struct \*shared\.Desk on shared\.Cart\[int\] defines Authorize, which cannot run on a nil pointer; embed shared\.Desk by value or initialize it before ValidateInto`
	},

	// A method that runs before has a copy of the form, or a struct beside the pointer,
	// so it can't set the pointer.
	func(r *web.Request) {
		_, _ = r.Validate[shared.Vouched]() // want `embedded pointer struct \*shared\.Desk on shared\.Vouched defines Authorize, which cannot run on a nil pointer; embed shared\.Desk by value or initialize it before ValidateInto`
	},
	func(r *web.Request) {
		type form struct {
			shared.Desk
			*shared.Guard // want `embedded pointer struct \*shared\.Guard on authorize\.form defines Authorize, which cannot run on a nil pointer; embed shared\.Guard by value or initialize it before ValidateInto`
		}
		_, _ = r.Validate[form]()
	},

	// The form's own method, or that of the struct around the pointer, sets it.
	func(r *web.Request) { _, _ = r.Validate[shared.Filling]() },
	func(r *web.Request) {
		type form struct {
			shared.Filling
		}
		_, _ = r.Validate[form]()
	},
	func(r *web.Request) { _, _ = r.Validate[shared.Overseen]() },

	// The call is given a form whose pointers are set.
	func(r *web.Request) {
		type form struct {
			*shared.Desk
			shared.Policy
		}
		_ = r.ValidateInto(&form{&shared.Desk{}, shared.Guard{}})
	},
	func(r *web.Request) {
		type form struct {
			shared.Policy
		}
		filled := form{shared.Guard{}}
		_ = r.ValidateInto(&filled)
	},
	func(r *web.Request) {
		type form struct {
			*shared.Desk
		}
		_ = r.ValidateInto(new(form{&shared.Desk{}}))
	},
	func(r *web.Request) {
		type form struct {
			*shared.Desk
		}
		var filters form
		filters.Desk = &shared.Desk{}
		_ = r.QueryInto(&filters)
	},

	// No type in these has the method.
	func(r *web.Request) {
		type form struct {
			*shared.Page[int]
			*shared.Folder
		}
		_, _ = r.Validate[form]()
	},
	func(r *web.Request) {
		type form struct {
			Title string
			desk  *shared.Desk
			rule  shared.Policy
		}
		_, _ = r.Validate[form]()
	},

	// A call that only binds the form runs no method.
	func(r *web.Request) {
		type form struct {
			*shared.Desk
			shared.Policy
		}
		_, _ = r.Bind[form]()
	},
	func(r *web.Request) {
		type form struct {
			*shared.Desk
		}
		_ = r.BindInto(&form{})
	},
}

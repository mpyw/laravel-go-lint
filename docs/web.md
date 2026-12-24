# Web requests and responses

The forms that a `*web.Request` of `go.laravel.com/web` binds and validates are checked today, by one analyzer. A mistake in one compiles, and then every request to the handler panics.

| Analyzer | Reports |
| --- | --- |
| [`webform`](#webform) | An [`Authorize` method](#an-authorize-method-that-laravel-would-ignore) that Laravel would ignore, one of a [struct inside the form](#an-authorize-method-inside-the-form), or one of an [embedded type](#an-embedded-type-with-an-authorize-method) that it can't run, and a [destination](#a-destination-that-isnt-a-pointer-to-a-form) that isn't a pointer to a form |

[`validationform`](validation.md#validationform) reports other mistakes in the same forms, such as a `Rules` method that can't be called, and [`builderresult`](routes.md#builderresult) the dropped results of `web` and `view`.

## What it reports

In the examples, `r` is a `*web.Request`.

### webform

#### An `Authorize` method that Laravel would ignore

A call that validates a form first calls the form's `Authorize(*web.Request) error`. The framework looks for a method of that name with another signature, and panics on it, so that no authorization check is skipped.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
type StorePost struct {
	Title string
}

func (f *StorePost) Authorize(r *web.Request) bool { return true }

r.Validate[StorePost]()
```

</td>
<td><code>the Authorize method of requests.StorePost has signature func(*requests.StorePost, *web.Request) bool, so Laravel would ignore it: declare it as func (*requests.StorePost) Authorize(*web.Request) error</code></td>
</tr>
<tr>
<td>

```go
type ProductFilters struct {
	Page int
}

func (ProductFilters) Authorize() error { return nil }

var filters ProductFilters
r.QueryInto(&filters)
```

</td>
<td><code>the Authorize method of requests.ProductFilters has signature func(*requests.ProductFilters) error, so Laravel would ignore it: declare it as func (*requests.ProductFilters) Authorize(*web.Request) error</code></td>
</tr>
</tbody>
</table>

The report is the framework's panic message, without its `web: ` prefix.

| Question | Answer |
| --- | --- |
| Which calls are read | `Validate`, `ValidateInto`, `ValidateIn`, `ValidateIntoBag`, `Query`, and `QueryInto` of `web.Request`. `Bind`, `BindInto`, and `validation.Validate` don't look at the method |
| Which receivers are read | A value and a pointer. The message writes a pointer for both |
| Where the report is | At the method's name, when the package that makes the call declares it. Otherwise at the field that embeds or holds the type with the method, or else at the first call |
| How many reports a mistake gets | One for each place in a package, however many calls give the form. A wrong method of another package's type is reported at each field that brings it into a form |
| Which mistake is reported when a form has several | The one that the framework panics on, which is the first it meets. The next is reported once that one is fixed. [`validationform`](validation.md#validationform) reports one of its own in the same way, so a form never gets a report from both for one call |

#### An `Authorize` method inside the form

Only the form itself authorizes the request. The framework panics on a struct in one of its fields that has an `Authorize` method too, since nothing would call that.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
type Address struct{ City string }

func (Address) Authorize(r *web.Request) error { return nil }

type StoreOrder struct {
	Shipping Address `json:"shipping"`
}

r.Validate[StoreOrder]()
```

</td>
<td><code>nested struct requests.Address defines Authorize, which only runs on the top-level form; call it from the root form's Authorize method or extract a struct without Authorize</code></td>
</tr>
<tr>
<td>

```go
type Team struct{ ID int64 }

func (*Team) Authorize(r *web.Request) error { return nil }

type InviteUser struct {
	Teams []*Team `json:"teams"`
}

r.Validate[InviteUser]()
```

</td>
<td><code>nested struct requests.Team defines Authorize, which only runs on the top-level form; call it from the root form's Authorize method or extract a struct without Authorize</code></td>
</tr>
</tbody>
</table>

The report is at the field that puts the struct inside the form, since the struct may be right as a form of its own. The framework looks behind pointers, in lists, arrays, maps with string keys, and a `validation.Sometimes`, and in the structs that these structs embed.

#### An embedded type with an `Authorize` method

The framework runs the `Authorize` method of an exported struct or interface that the form embeds. It can't reach that of an unexported one, or of a type that isn't a struct, and panics on it, also when the form has a method of its own.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
type policyMixin struct{}

func (policyMixin) Authorize(r *web.Request) error { return nil }

type StoreNote struct {
	policyMixin
	Body string
}

r.Validate[StoreNote]()
```

</td>
<td><code>unexported embedded struct requests.policyMixin on requests.StoreNote defines Authorize, which Laravel cannot invoke; export requests.policyMixin or call it from requests.StoreNote's own Authorize method</code></td>
</tr>
<tr>
<td>

```go
type Scopes []string

func (Scopes) Authorize(r *web.Request) error { return nil }

type StoreToken struct {
	Scopes
}

r.Validate[StoreToken]()
```

</td>
<td><code>embedded non-struct type requests.Scopes on requests.StoreToken defines Authorize, which Laravel cannot invoke; embed a struct or call it from requests.StoreToken's own Authorize method</code></td>
</tr>
<tr>
<td>

```go
type Policy interface{ Authorize() error }

type StoreToken struct {
	Policy
}

r.ValidateInto(&StoreToken{})
```

</td>
<td><code>the Authorize method of requests.Policy has signature func() error, so Laravel would ignore it: declare it as Authorize(*web.Request) error</code></td>
</tr>
</tbody>
</table>

The report is at the embedded field, or, for a wrong signature, at the method when the package that makes the call declares it.

#### A destination that isn't a pointer to a form

`BindInto` and the like fill what they are given, so they need a pointer. The parameter's type is `any`, so a missing `&` compiles, and the call panics.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
type StorePost struct{ Title string }

var form StorePost
r.BindInto(form)
```

</td>
<td><code>Bind and Validate need a non-nil pointer, not requests.StorePost</code></td>
</tr>
<tr>
<td>

```go
type StorePost struct{ Title string }

var form StorePost
r.ValidateInto(form, rule.Field(&form.Title, rule.Required))
```

</td>
<td><code>Validate needs a non-nil pointer to a struct, not requests.StorePost</code></td>
</tr>
<tr>
<td>

```go
var ids []int64
r.QueryInto(&ids)
```

</td>
<td><code>Query needs a non-nil pointer to a struct, not *[]int64</code></td>
</tr>
<tr>
<td>

```go
type StorePost struct{ Title string }

r.Validate[*StorePost]()
```

</td>
<td><code>Validate needs a non-nil pointer to a struct, not **requests.StorePost</code></td>
</tr>
<tr>
<td>

```go
r.BindInto(nil)
```

</td>
<td><code>Bind and Validate need a non-nil pointer, not &lt;nil&gt;</code></td>
</tr>
</tbody>
</table>

| Question | Answer |
| --- | --- |
| What each call needs | `BindInto` a pointer to anything, and `ValidateInto`, `ValidateIntoBag`, and `QueryInto` a pointer to a struct. `Validate`, `ValidateIn`, and `Query` make the pointer to their type argument, which has to be a struct. `Bind` takes any type |
| Which nil is reported | A `nil` in the call, and a conversion of one, such as `(*StorePost)(nil)` |
| Where the report is | At the argument, or at the type argument |

## When it stays silent

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
type Guard struct{}

func (Guard) Authorize(r *web.Request) error { return nil }

type StorePost struct {
	Guard
	Title string
}

r.Validate[StorePost]()
```

</td>
<td>The framework calls the method of an exported struct that the form embeds.</td>
</tr>
<tr>
<td>

```go
type StorePost struct {
	Title string
}

func (StorePost) Authorize() error { return nil }

r.Bind[StorePost]()
```

</td>
<td>A call that only binds the form authorizes nothing, whatever the method is.</td>
</tr>
<tr>
<td>

```go
type Guard struct{}

func (*Guard) Authorize(r *web.Request) error { return nil }

type StorePost struct {
	*Guard
	Title string
}

r.Validate[StorePost]()
```

</td>
<td>The framework panics here in other words, since it runs the method on a pointer that is nil. A check of this is planned.</td>
</tr>
<tr>
<td>

```go
type StoreHook struct {
	Then func() `json:"then"`
}

func (StoreHook) Authorize() error { return nil }

r.Validate[StoreHook]()
```

</td>
<td>The framework first panics on the field, which input can't bind to. A check of that is planned. The method is reported once the field is right.</td>
</tr>
<tr>
<td>

```go
type StorePost struct {
	Title string
}

var form any = StorePost{}
r.BindInto(form)
```

</td>
<td>The call doesn't show what the interface holds.</td>
</tr>
<tr>
<td>

```go
type StorePost struct {
	Title string
}

var form *StorePost
r.ValidateInto(form)
```

</td>
<td>The pointer is nil here, but the analyzer doesn't follow a variable.</td>
</tr>
<tr>
<td>

```go
func validate[T any](r *web.Request) (T, error) {
	return r.Validate[T]()
}
```

</td>
<td>The form is a type parameter, which may be a struct or not. Nor is there a report on a form that holds one, or in words that would name one.</td>
</tr>
<tr>
<td>

```go
type Address struct{ City string }

func (Address) Authorize() bool { return true }

(Address{}).Authorize()
```

</td>
<td>No call gives the struct to a request, so the method may be anything.</td>
</tr>
</tbody>
</table>

The cases are in [`authorize.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/web/authorize/authorize.go), [`own.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/web/authorize/own.go), and [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/web/authorize/unsure.go) for `Authorize` methods, and in [`target.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/web/target/target.go) and [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/web/target/unsure.go) for destinations.

## How it is checked

| Check | What it shows |
| --- | --- |
| [Fixtures](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/web) | The oracle gives each case of [`authorize.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/web/authorize/authorize.go) and [`target.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/web/target/target.go) to the framework. Each report must be its panic, word for word, and a case without a report must not panic in such words. |
| [Random forms](https://github.com/mpyw/laravel-go-lint/blob/main/internal/validation/form/oracle_test.go) | Forms made at random are given to `ValidateInto`, which must panic on the `Authorize` method that the analyzer finds, and on none when it finds none. |
| [Lean proofs](https://github.com/mpyw/laravel-go-lint/blob/main/proof/LaravelGoLint/Validation/Authorize.lean) | A report on an `Authorize` method is the framework's panic. The analyzer finds every such panic, unless it stops at a type that it doesn't know. |
| [Controls](https://github.com/mpyw/laravel-go-lint/blob/main/scripts/controls.sh) | Each check above fails when a known bug is put in. |

The invariants are in [`INVARIANTS.md`](https://github.com/mpyw/laravel-go-lint/blob/main/proof/INVARIANTS.md), family W.

## What is still planned

- A `transform` tag that is unknown or in the wrong place
- A field type that a bound form can't hold
- An `Authorize` method of an embedded pointer or interface that is nil
- Inertia props, page heads, live props, and view names that fail when a page is rendered

The plan is in [mpyw/laravel-go-lint#8](https://github.com/mpyw/laravel-go-lint/issues/8), which lists every planned check, in order of value.

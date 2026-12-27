# Web requests and responses

What a handler does is checked today. `webform` reads what a request gives it: the forms that a `*web.Request` of `go.laravel.com/web` binds and validates. `inertiapage` reads the Inertia pages that it answers with: the page, its props, and its head. A mistake in either compiles, and then every request to the handler fails. `sessionvalue` reads the types that the values of the session are taken for. A mistake there says nothing. `webresponse` reads the responses that a handler makes, and the status of an error. `rawinput` follows the text of a request into raw SQL, a shell line, HTML, Slack markup, or the path of a file.

| Analyzer | Reports |
| --- | --- |
| [`webform`](#webform) | A form's [field](#a-field-that-input-cant-bind-to) that input can't bind to, or whose [`transform` tag](#a-transform-tag-that-laravel-refuses) is wrong, an [`Authorize` method](#an-authorize-method-that-laravel-would-ignore) that Laravel would ignore, one of a [struct inside the form](#an-authorize-method-inside-the-form), one of an [embedded type](#an-embedded-type-with-an-authorize-method) that it can't run, one that it runs [on nil](#an-authorize-method-that-runs-on-nil), or one that it [never runs](#an-authorize-method-that-never-runs), a [`Rules` method that never runs](#a-rules-method-that-never-runs), a [struct tag that nothing reads](#a-struct-tag-that-nothing-reads), and a [destination](#a-destination-that-isnt-a-pointer-to-a-form) that isn't a pointer to a form |
| [`inertiapage`](#inertiapage) | Inertia pages that fail each time they render, for a [prop function](#a-prop-function-that-laravel-doesnt-call) that Laravel doesn't call, for a [prop called `head`](#a-prop-called-head), for a [title template](#a-title-template-without-s) without exactly one `%s`, for a [scroll prop](#a-scroll-prop-that-isnt-a-page-of-items) or a [page](#a-page-that-isnt-a-struct) of the wrong type, or for a [schema](#a-schema-that-laravel-refuses) with an empty value |
| [`sessionvalue`](#sessionvalue) | A session value that is [read as a type](#a-type-that-a-session-never-gives-back) that the session never gives back, such as an `int64` |
| [`webresponse`](#webresponse) | [`web.Fail` of a nil error](#webfail-of-a-nil-error) and a [status outside 400 to 599](#a-status-that-answers-with-a-500), which answer with a 500, a [failed response that rolls no transaction back](#a-failed-response-that-rolls-no-transaction-back), and a [new token whose text is never shown](#a-new-token-whose-text-is-never-shown) |
| [`rawinput`](#rawinput) | The text of a request that becomes a part of [raw SQL](#a-requests-text-in-raw-sql), of a [shell line](#a-requests-text-in-a-shell-line), of [HTML](#a-requests-text-in-html), of [Slack markup](#a-requests-text-in-slack-markup), or of the [path of a file](#a-requests-text-in-the-path-of-a-file), so that a visitor can write a query, a command, a script, or a mention of their own |

[`validationform`](validation.md#validationform) reports other mistakes in the same forms, such as a `Rules` method that can't be called, and [`droppedresult`](dropped-results.md#droppedresult) the dropped results of `web` and `view`.

## What it reports

| Label | What happens |
| --- | --- |
| ❌ | The code fails when it runs: a panic, an error, an error response, or a boot that stops |
| ⚠️ | Nothing fails, but the result is wrong |

In the examples, `r` is a `*web.Request`.

Each example of a report is a diff. The code with the `-` lines has the report, and the code with the `+` lines has none. What follows the framework's words in parentheses is a hint of the analyzer's own.

### webform

#### A field that input can't bind to

A call that is given a form first looks through its type for a field that no input fits, such as a func, and panics on it. It does so before it reads the request, also when no input names the field.

Tag a field that isn't input `json:"-"`. An upload binds to a `*web.Upload`, and several to a `[]*web.Upload`.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type StoreHook struct {
 	URL  string
-	Then func() `json:"then"`
+	Then func() `json:"-"`
 }

 r.Validate[StoreHook]()
```

</td>
<td>❌ <code>field then on requests.StoreHook has unbindable type func(); tag it json:"-", unexport it, or use a supported type</code></td>
</tr>
<tr>
<td>

```diff
 type StoreImport struct {
-	Source io.Reader
+	Source *web.Upload
 }

 r.Bind[StoreImport]()
```

</td>
<td>❌ <code>field Source on requests.StoreImport has unbindable non-empty interface type io.Reader; tag it json:"-", unexport it, or use a concrete type</code></td>
</tr>
<tr>
<td>

```diff
 type StorePhoto struct {
-	Photo validation.File `json:"photo"`
+	Photo *web.Upload `json:"photo"`
 }

 r.Validate[StorePhoto]()
```

</td>
<td>❌ <code>field photo on requests.StorePhoto has unbindable non-empty interface type validation.File; tag it json:"-", unexport it, or use a concrete type (for an upload, use *web.Upload)</code></td>
</tr>
<tr>
<td>

```diff
-type Point struct{ Value complex128 }
+type Point struct{ X, Y float64 }

 type StoreCurve struct {
 	Points []Point
 }

 r.Bind[StoreCurve]()
```

</td>
<td>❌ <code>field Value on requests.Point has unbindable type complex128; tag it json:"-", unexport it, or use a supported type</code></td>
</tr>
<tr>
<td>

```diff
-r.Bind[chan int]()
+r.Bind[map[string]int]()
```

</td>
<td>❌ <code>cannot bind request input into type chan int; use a supported type</code></td>
</tr>
</tbody>
</table>

| Question | Answer |
| --- | --- |
| Which types are refused | A func, a chan, a complex number, a `uintptr`, an `unsafe.Pointer`, and an interface with methods, also behind pointers, in lists, arrays, maps with string keys, and a `validation.Sometimes`, and in the structs that these hold |
| Which types bind | Every other, `any` included, and any type that reads text, whatever it is. The framework doesn't look inside a map whose keys aren't strings, and a value sent for one fails validation |
| Which fields are looked at | Those that input names: none that is unexported or tagged `json:"-"` |
| Which calls are read | `Bind`, `BindInto`, and all that validate a form |
| What the report calls the field | The name that input has for it, from its `json` tag, and the struct whose field input names. For a field of an embedded struct, that is the struct around it |
| Where the report is | At the field, when the package that makes the call declares it. Otherwise at the field that brings its struct, or the type argument, into the form, or else at the first call |

#### A `transform` tag that Laravel refuses

The tag `transform:"lowercase"` or `transform:"uppercase"` changes the casing of a text field. The same look through the form panics on any other value, and on a field that holds no text.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type StoreUser struct {
-	Email string `json:"email" transform:"lower"`
+	Email string `json:"email" transform:"lowercase"`
 }

 r.Validate[StoreUser]()
```

</td>
<td>❌ <code>field email on requests.StoreUser has unknown transform "lower"; use "lowercase" or "uppercase"</code></td>
</tr>
<tr>
<td>

```diff
 type StoreUser struct {
-	Age int `json:"age" transform:"lowercase"`
+	Age int `json:"age"`
 }

 r.Validate[StoreUser]()
```

</td>
<td>❌ <code>field age on requests.StoreUser has transform "lowercase", which only supports string fields (or pointers, Sometimes, slices, arrays, or maps of strings), not int</code></td>
</tr>
<tr>
<td>

```diff
 type Search struct {
-	Address netip.Addr `transform:"lowercase"`
+	Address netip.Addr
 }

 r.Query[Search]()
```

</td>
<td>❌ <code>field Address on requests.Search has transform "lowercase", which only supports string fields (or pointers, Sometimes, slices, arrays, or maps of strings), not netip.Addr</code></td>
</tr>
</tbody>
</table>

A type that reads text itself, such as `netip.Addr` or `time.Time`, holds none for the tag. The report is where that of a field that input can't bind to is.

#### An `Authorize` method that Laravel would ignore

A call that validates a form first calls the form's `Authorize(*web.Request) error`. The framework looks for a method of that name with another signature, and panics on it, so that no authorization check is skipped.

An error refuses the request, and `nil` lets it through. `auth.Allow` turns a `bool` into such an error, a 403.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type StorePost struct {
 	Title string
 }

-func (f *StorePost) Authorize(r *web.Request) bool {
+func (f *StorePost) Authorize(r *web.Request) error {
-	return r.Header.Get("X-Team") != ""
+	return auth.Allow(r.Header.Get("X-Team") != "")
 }

 r.Validate[StorePost]()
```

</td>
<td>❌ <code>the Authorize method of requests.StorePost has signature func(*requests.StorePost, *web.Request) bool, so Laravel would ignore it: declare it as func (*requests.StorePost) Authorize(*web.Request) error</code></td>
</tr>
<tr>
<td>

```diff
 type ProductFilters struct {
 	Page int
 }

-func (ProductFilters) Authorize() error {
+func (ProductFilters) Authorize(*web.Request) error {
 	return nil
 }

 var filters ProductFilters
 r.QueryInto(&filters)
```

</td>
<td>❌ <code>the Authorize method of requests.ProductFilters has signature func(*requests.ProductFilters) error, so Laravel would ignore it: declare it as func (*requests.ProductFilters) Authorize(*web.Request) error</code></td>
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

Only the form itself authorizes the request. The framework panics on a struct in one of its fields that has an `Authorize` method too, since nothing would call that. It does so also when the form's own method calls it, so the field needs a type without the method.

When the struct is a form of its own too, keep it as it is, or everyone could send that form. Give the field another type, with the fields and the `Rules` method that it needs. When no call gives the struct as a form, another name for its method is enough, as in the examples.

A call authorizes the request before it binds any input, so in the form's `Authorize` each field is still empty. A check that reads what was sent, as in the second example, comes after the call.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type Address struct{ City string }

-func (Address) Authorize(r *web.Request) error {
+func (Address) authorize(r *web.Request) error {
 	return auth.Allow(r.Header.Get("X-Team") != "")
 }

 type StoreOrder struct {
 	Shipping Address `json:"shipping"`
 }

+func (f *StoreOrder) Authorize(r *web.Request) error {
+	return f.Shipping.authorize(r)
+}
+
 r.Validate[StoreOrder]()
```

</td>
<td>❌ <code>nested struct requests.Address defines Authorize, which only runs on the top-level form; call it from the root form's Authorize method or extract a struct without Authorize (calling it isn't enough: also give the field Shipping a type without an Authorize method)</code></td>
</tr>
<tr>
<td>

```diff
 type Team struct{ ID int64 }

-func (t *Team) Authorize(r *web.Request) error {
+func (t *Team) authorize(r *web.Request) error {
 	return auth.Allow(t.ID != 1)
 }

 type InviteUser struct {
 	Teams []Team `json:"teams"`
 }

 func invite(r *web.Request) error {
-	_, err := r.Validate[InviteUser]()
+	form, err := r.Validate[InviteUser]()
+	if err != nil {
+		return err
+	}
+	for _, team := range form.Teams {
+		if err := team.authorize(r); err != nil {
+			return err
+		}
+	}

-	return err
+	return nil
 }
```

</td>
<td>❌ <code>nested struct requests.Team defines Authorize, which only runs on the top-level form; call it from the root form's Authorize method or extract a struct without Authorize (calling it isn't enough: also give the field Teams a type without an Authorize method)</code></td>
</tr>
</tbody>
</table>

The report is at the field that puts the struct inside the form, since the struct may be right as a form of its own. The framework looks behind pointers, in lists, arrays, maps with string keys, and a `validation.Sometimes`, and in the structs that these structs embed.

#### An embedded type with an `Authorize` method

The framework runs the `Authorize` method of an exported struct or interface that the form embeds. It can't reach that of an unexported one, or of a type that isn't a struct, and panics on it, also when the form has a method of its own.

Export a struct, and the framework calls its method, binds its fields, and runs its rules. In a field with a name that isn't exported, it would do none of these.

A type that isn't a struct has to be a field with a name. Then only the form's own `Authorize` runs its method, so write that call first. Without it, the form has no check, and nothing says so.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
-type policyMixin struct{}
+type PolicyMixin struct{}

-func (policyMixin) Authorize(r *web.Request) error {
+func (PolicyMixin) Authorize(r *web.Request) error {
 	return nil
 }

 type StoreNote struct {
-	policyMixin
+	PolicyMixin
 	Body string
 }

 r.Validate[StoreNote]()
```

</td>
<td>❌ <code>unexported embedded struct requests.policyMixin on requests.StoreNote defines Authorize, which Laravel cannot invoke; export requests.policyMixin or call it from requests.StoreNote's own Authorize method</code></td>
</tr>
<tr>
<td>

```diff
 type Scopes []string

 func (Scopes) Authorize(r *web.Request) error {
 	return nil
 }

 type StoreToken struct {
-	Scopes
+	Scopes Scopes
 }

+func (f *StoreToken) Authorize(r *web.Request) error {
+	return f.Scopes.Authorize(r)
+}
+
 r.Validate[StoreToken]()
```

</td>
<td>❌ <code>embedded non-struct type requests.Scopes on requests.StoreToken defines Authorize, which Laravel cannot invoke; embed a struct or call it from requests.StoreToken's own Authorize method (make that call, since nothing else runs it, and write the field as Scopes Scopes)</code></td>
</tr>
<tr>
<td>

```diff
-type Policy interface{ Authorize() error }
+type Policy interface{ Authorize(*web.Request) error }

 type StoreToken struct {
 	Policy
 }

 func store(r *web.Request, policy Policy) error {
 	return r.ValidateInto(&StoreToken{Policy: policy})
 }
```

</td>
<td>❌ <code>the Authorize method of requests.Policy has signature func() error, so Laravel would ignore it: declare it as Authorize(*web.Request) error</code></td>
</tr>
</tbody>
</table>

The report is at the embedded field, or, for a wrong signature, at the method when the package that makes the call declares it.

#### An `Authorize` method that runs on nil

`Validate`, `ValidateIn`, and `Query` make the form, so a pointer or an interface that it embeds is nil. The framework authorizes the request before it binds any input, and panics when it comes to one that has an `Authorize` method. It does so on every request that the form's other methods let through.

Embed a struct by value. An interface needs a value, so make the form yourself, and give it to `ValidateInto`, `ValidateIntoBag`, or `QueryInto`.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type Policy struct{}

 func (*Policy) Authorize(r *web.Request) error {
 	return nil
 }

 type StorePost struct {
-	*Policy
+	Policy
 	Title string
 }

 r.Validate[StorePost]()
```

</td>
<td>❌ <code>embedded pointer struct *requests.Policy on requests.StorePost defines Authorize, which cannot run on a nil pointer; embed requests.Policy by value or initialize it before ValidateInto</code></td>
</tr>
<tr>
<td>

```diff
 type Policy interface{ Authorize(*web.Request) error }

 type StorePost struct {
 	Policy
 	Title string
 }

 func store(r *web.Request, policy Policy) error {
-	_, err := r.Validate[StorePost]()
+	form := StorePost{Policy: policy}

-	return err
+	return r.ValidateInto(&form)
 }
```

</td>
<td>❌ <code>embedded interface requests.Policy on requests.StorePost defines Authorize, which cannot run on a nil interface; initialize it before ValidateInto (the call makes a form whose Policy is nil: fill one yourself, and give it to ValidateInto)</code></td>
</tr>
</tbody>
</table>

| Question | Answer |
| --- | --- |
| Which calls are read | `Validate`, `ValidateIn`, and `Query`. Also `ValidateInto`, `ValidateIntoBag`, and `QueryInto` when they are given `&StorePost{}` or `new(StorePost)`, whose pointers are nil too |
| Which pointers are reported | One to a struct that has an `Authorize` method, with either receiver, or that embeds a type with one. The form may embed the pointer itself, or a struct that does |
| Where the report is | At the embedded pointer or interface, when the package that makes the call declares it. Otherwise at the field that embeds its struct, or else at the first call |

#### An `Authorize` method that never runs

Only a call that validates a form authorizes it. `Bind`, `BindInto`, `JSON`, and `JSONInto` read the same form, and run neither its `Authorize` method nor its `Rules`. So everyone may send the form, and nothing says so. The report is in the analyzer's own words.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type RenameTeam struct {
 	Name string `json:"name"`
 }

 func (RenameTeam) Authorize(r *web.Request) error {
 	return auth.Deny("Only the owner can rename it.")
 }

-form, err := r.Bind[RenameTeam]()
+form, err := r.Validate[RenameTeam]()
 _, _ = form, err
```

</td>
<td>⚠️ <code>the Authorize method of requests.RenameTeam refuses nobody here, since Request.Bind never runs it: call Request.Validate</code></td>
</tr>
<tr>
<td>

```diff
 type DeleteTeam struct {
 	Reason string `json:"reason"`
 }

 func (*DeleteTeam) Authorize(r *web.Request) error {
 	return auth.Deny("Only the owner can delete it.")
 }

 var form DeleteTeam
-err := r.JSONInto(&form)
+err := r.ValidateInto(&form)
 _ = err
```

</td>
<td>⚠️ <code>the Authorize method of requests.DeleteTeam refuses nobody here, since Request.JSONInto never runs it: call Request.ValidateInto</code></td>
</tr>
</tbody>
</table>

> [!IMPORTANT]
> The call that validates runs `Authorize` before it reads the input, so each field is still empty there. A method that compares a field, as in `f.TeamID == user.TeamID`, has to read the route instead, with `model.FromRoute` or `r.PathValue`.
>
> It also reads JSON in another way than `r.JSON` does: only an object in a request whose `Content-Type` is JSON, field by field, without the `UnmarshalJSON` method of a field. So send such a request once after the change.

#### A `Rules` method that never runs

Only a call that validates a form runs its `Rules`. `Bind`, `BindInto`, `JSON`, and `JSONInto` check no rule, so the form takes any value that fits its types, and nothing says so. The report is in the analyzer's own words. A form that has an `Authorize` method too gets the report above alone, whose fix runs both.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type createTeam struct {
 	Name string `json:"name"`
 }

 func (f *createTeam) Rules() validation.Rules {
 	return validation.For(f, rule.Field(
 		&f.Name, rule.Required, rule.Max(50),
 	))
 }

-form, err := r.Bind[createTeam]()
+form, err := r.Validate[createTeam]()
 _, _ = form.Name, err
```

</td>
<td>⚠️ <code>the Rules method of requests.createTeam checks nothing, since Request.Bind never runs it: call Request.Validate</code></td>
</tr>
</tbody>
</table>

A draft that may break the rules is right code. It stays silent when any package of the program validates the same form, as the handler that publishes it does.

Another package can validate a form whose type is exported, or that an exported function or method gives, so only the program shows that none does. The report on such a form is at the `main` function of a program that makes an application, and names the place of the call, as in `the Rules method of requests.StoreNote checks nothing, since Request.Bind at example.com/app/drafts/drafts.go:19 never runs it`. When only another program validates the form, the report is wrong.

#### A struct tag that nothing reads

Of the tags of a form, Laravel reads `json` and `transform`. A `validate` or `binding` tag, as of `go-playground/validator` and gin, checks nothing, so `Validate` of a form without a `Rules` method checks its types alone. A `form` or `query` tag names no input either: a field is filled by the name of its `json` tag, or else by its own, with the same case. Nothing says so. The reports are in the analyzer's own words.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type Subscribe struct {
-	Email string `json:"email" validate:"required,email"`
+	Email string `json:"email"`
+}
+
+func (f *Subscribe) Rules() validation.Rules {
+	return validation.For(f, rule.Field(
+		&f.Email, rule.Required, rule.Email,
+	))
 }

 form, err := r.Validate[Subscribe]()
 _, _ = form.Email, err
```

</td>
<td>⚠️ <code>the validate tag of Email does nothing, since Request.Validate doesn't read it: give requests.Subscribe a Rules method with a rule for Email</code></td>
</tr>
<tr>
<td>

```diff
 type Search struct {
-	PerPage int `form:"per_page"`
+	PerPage int `json:"per_page"`
 }

 form, err := r.Query[Search]()
 _, _ = form.PerPage, err
```

</td>
<td>⚠️ <code>"per_page" never fills PerPage, since Request.Query doesn't read the form tag: tag it json:"per_page"</code></td>
</tr>
</tbody>
</table>

A type that is declared in a function can't have methods. For `ValidateInto` and the like, the report then says to give the call a rule, and for `Validate` to declare the type outside the function first.

A tag is left alone when something may read it, or when it asks for nothing, as `validate:"omitempty"` does. So is the rule of a form that has a `Rules` method, since the tags may be there for a documentation generator.

#### A destination that isn't a pointer to a form

`BindInto` and the like fill what they are given, so they need a pointer. The parameter's type is `any`, so a missing `&` compiles, and the call panics.

A query is names and values, so it needs a struct. The one in the third example reads `?ids[]=1&ids[]=2`.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type StorePost struct{ Title string }

 var form StorePost
-r.BindInto(form)
+r.BindInto(&form)
```

</td>
<td>❌ <code>Bind and Validate need a non-nil pointer, not requests.StorePost</code></td>
</tr>
<tr>
<td>

```diff
 type StorePost struct{ Title string }

 var form StorePost
-r.ValidateInto(form,
+r.ValidateInto(&form,
 	rule.Field(&form.Title, rule.Required))
```

</td>
<td>❌ <code>Validate needs a non-nil pointer to a struct, not requests.StorePost</code></td>
</tr>
<tr>
<td>

```diff
-var ids []int64
-r.QueryInto(&ids)
+var form struct {
+	IDs []int64 `json:"ids"`
+}
+r.QueryInto(&form)
```

</td>
<td>❌ <code>Query needs a non-nil pointer to a struct, not *[]int64 (declare a struct with a field for each name in the query)</code></td>
</tr>
<tr>
<td>

```diff
 type StorePost struct{ Title string }

-r.Validate[*StorePost]()
+r.Validate[StorePost]()
```

</td>
<td>❌ <code>Validate needs a non-nil pointer to a struct, not **requests.StorePost (write Validate[requests.StorePost], which makes the pointer itself)</code></td>
</tr>
<tr>
<td>

```diff
+type StorePost struct{ Title string }
+
+var form StorePost
-r.BindInto(nil)
+r.BindInto(&form)
```

</td>
<td>❌ <code>Bind and Validate need a non-nil pointer, not &lt;nil&gt;</code></td>
</tr>
</tbody>
</table>

| Question | Answer |
| --- | --- |
| What each call needs | `BindInto` a pointer to anything, and `ValidateInto`, `ValidateIntoBag`, and `QueryInto` a pointer to a struct. `Validate`, `ValidateIn`, and `Query` make the pointer to their type argument, which has to be a struct. `Bind` takes any type |
| Which nil is reported | A `nil` in the call, and a conversion of one, such as `(*StorePost)(nil)` |
| Where the report is | At the argument, or at the type argument |

### inertiapage

An Inertia page renders after its handler returns. What it can't render turns the response into a 500.

#### A prop function that Laravel doesn't call

A prop may be a function, which Laravel calls when the page needs the prop. It calls only a `func(context.Context) (T, error)`. A function of any other type stays a value, and JSON can't hold a function.

A `*web.Request` is a `context.Context`, so the calls of a function that takes the context instead stay as they are. For a value that is ready, call the function, as in the second example.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
-func countUsers(r *web.Request) (int, error) {
+func countUsers(ctx context.Context) (int, error) {
 	return 0, nil
 }

 func show(r *web.Request) *web.Response {
 	return inertia.Render("Dashboard", inertia.Props{
 		"users": countUsers,
 	})
 }
```

</td>
<td>❌ <code>a page with this prop fails to render, since Laravel can't call a func(*web.Request) (int, error): make it a func(context.Context) (int, error)</code></td>
</tr>
<tr>
<td>

```diff
 type Cart struct{}

 func (Cart) Total() int { return 0 }

 func show(r *web.Request) *web.Response {
 	return inertia.Render("Cart", inertia.Props{
-		"total": Cart{}.Total,
+		"total": Cart{}.Total(),
 	})
 }
```

</td>
<td>❌ <code>a page with this prop fails to render, since Laravel can't call a func() int: make it a func(context.Context) (int, error)</code></td>
</tr>
<tr>
<td>

```diff
-func plans(ctx context.Context) []string {
+func plans(ctx context.Context) ([]string, error) {
-	return nil
+	return nil, nil
 }

 func show(r *web.Request) *web.Response {
 	return inertia.Render("Billing", inertia.Props{
 		"plans": inertia.Once(plans).As("plans"),
 	})
 }
```

</td>
<td>❌ <code>a page with this prop fails to render, since Laravel can't call a func(context.Context) []string: make it a func(context.Context) ([]string, error)</code></td>
</tr>
<tr>
<td>

```diff
 type Dashboard struct {
-	Users func() (int, error) `json:"users"`
+	Users func(context.Context) (int, error) `json:"users"`
 }

 func (Dashboard) Component() string { return "Dashboard" }

 func show(r *web.Request) *web.Response {
 	return inertia.RenderPage(Dashboard{})
 }
```

</td>
<td>❌ <code>a page with this requests.Dashboard fails to render, since Laravel can't call its field Users, a func() (int, error): declare Users as func(context.Context) (int, error)</code></td>
</tr>
</tbody>
</table>

| Question | Answer |
| --- | --- |
| Which props are read | A literal given to `inertia.Render`, also one inside another, or returned by the `Share` of an `inertia.Middleware`. The value given to `inertia.Share`, `Always`, `Merge`, `DeepMerge`, `Once`, `Scroll`, or `Live`. The fields of the struct given to `inertia.RenderPage` |
| Which `Share` is read | A function literal, or a function or a method of the same package. The error it returns with the props must be `nil` |
| What about `Lazy`, `Optional`, and `Defer` | The compiler checks the function that they take |
| Whose words these are | Ours. The framework's error is `encoding the props of Dashboard: json: cannot marshal from Go func() int`, and it varies from run to run |

#### A prop called `head`

Laravel sends the page's head as the prop `head`, so it refuses a prop of that name, or one that starts with `head.`. `inertia.Share` panics, and a page fails to render.

To set the page's title or another part of its head, call `head.Merge`. For a prop of your own, take another name.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 func show(r *web.Request) *web.Response {
-	return inertia.Render("Posts/Show", inertia.Props{
-		"head": map[string]string{"title": "Hello"},
-	})
+	head.Merge(r, head.Head{Title: "Hello"})
+
+	return inertia.Render("Posts/Show")
 }
```

</td>
<td>❌ <code>the page prop "head" would replace the page's head, which Laravel sends as the prop "head": rename it</code></td>
</tr>
<tr>
<td>

```diff
 type ShowPost struct {
-	Head string `json:"head"`
+	Heading string `json:"heading"`
 }

 func (ShowPost) Component() string { return "Posts/Show" }

 func show(r *web.Request) *web.Response {
 	return inertia.RenderPage(ShowPost{})
 }
```

</td>
<td>❌ <code>the page prop "head" would replace the page's head, which Laravel sends as the prop "head": rename it</code></td>
</tr>
<tr>
<td>

```diff
-inertia.Share(r, "head.title", "Hello")
+head.Merge(r, head.Head{Title: "Hello"})
```

</td>
<td>❌ <code>inertia.Share: the shared prop "head.title" would replace the page's head, which Laravel sends as the prop "head": rename it</code></td>
</tr>
<tr>
<td>

```diff
 func share(r *web.Request) (inertia.Props, error) {
-	return inertia.Props{"head": "Hello"}, nil
+	return inertia.Props{"heading": "Hello"}, nil
 }

 _ = inertia.Middleware{Share: share}
```

</td>
<td>❌ <code>the shared prop "head" would replace the page's head, which Laravel sends as the prop "head": rename it</code></td>
</tr>
</tbody>
</table>

The analyzer reads the same props as above.

#### A title template without `%s`

A `TitleTemplate` needs `%s` once, for the page's title. With none, or with two, the page fails to render. To render a title as written, use the template `"%s"`.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 func show(r *web.Request) *web.Response {
 	head.Merge(r, head.Head{
 		Title:         "Welcome",
-		TitleTemplate: "Welcome to My App",
+		TitleTemplate: "%s to My App",
 	})

 	return inertia.Render("Welcome")
 }
```

</td>
<td>❌ <code>the title template "Welcome to My App" must hold %s once</code></td>
</tr>
</tbody>
</table>

| Question | Answer |
| --- | --- |
| Which templates are read | A constant in the literal that `head.Merge` is given, when the same block then returns `inertia.Render` or `inertia.RenderPage` |
| What may come between | Anything but a call that may merge another template: one that is given the request or a context, or one of a function in a variable |

#### A scroll prop that isn't a page of items

`inertia.Scroll` takes a page of items, such as what a query's `CursorPaginate` returns, or a function that loads one. Laravel reads the page's numbers from it, so a slice, or any other value without them, fails the page.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type Post struct{ Title string }

 func show(r *web.Request) *web.Response {
 	return inertia.Render("Feed", inertia.Props{
-		"posts": inertia.Scroll([]Post{}),
+		"posts": inertia.Scroll(func(ctx context.Context) (
+			*pagination.CursorPaginator[Post], error,
+		) {
+			return db.Table("posts").CursorPaginate[Post](ctx, r.Page(15))
+		}),
 	})
 }
```

</td>
<td>❌ <code>a page with this scroll prop fails to render, since a []requests.Post isn't a paginator: give inertia.Scroll what a query's CursorPaginate returns</code></td>
</tr>
</tbody>
</table>

#### A page that isn't a struct

The fields of the value given to `inertia.RenderPage` are the page's props, so it has to be a struct. Laravel panics on any other type.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type Post struct{ Title string }

-type Posts []Post
+type Posts struct{ Items []Post }

 func (Posts) Component() string { return "Posts/Index" }

 func show(r *web.Request) *web.Response {
 	return inertia.RenderPage(Posts{})
 }
```

</td>
<td>❌ <code>RenderPage needs a struct Page, not requests.Posts</code></td>
</tr>
</tbody>
</table>

#### A schema that Laravel refuses

The head refuses a JSON-LD schema with a value that is `""`, `null`, `[]`, or `{}`, at any depth, and one without a type. It adds its schemas to those of the config and the route, so nothing takes one away. Tag a field `omitzero` to leave it out while it has no value.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type Job struct {
 	Title       string `json:"title"`
-	Description string `json:"description"`
+	Description string `json:"description,omitzero"`
 }

 func (Job) SchemaType() string { return "JobPosting" }

 func show(r *web.Request) *web.Response {
 	head.Merge(r, head.Head{
 		Schemas: []head.Schema{Job{Title: "Go developer"}},
 	})

 	return inertia.Render("Jobs/Show")
 }
```

</td>
<td>❌ <code>the page fails to render, since this requests.Job leaves Description empty: set it, or tag it json:"description,omitzero"</code></td>
</tr>
<tr>
<td>

```diff
 type Job struct {
 	Title string `json:"title"`
 }

-func (Job) SchemaType() string { return "" }
+func (Job) SchemaType() string { return "JobPosting" }

 func show(r *web.Request) *web.Response {
 	head.Merge(r, head.Head{
 		Schemas: []head.Schema{Job{Title: "Go developer"}},
 	})

 	return inertia.Render("Jobs/Show")
 }
```

</td>
<td>❌ <code>a requests.Job schema has an empty @type</code></td>
</tr>
</tbody>
</table>

The schemas are read where the title templates are: in a `head.Merge` right before the block returns the page, and only a literal written in its `Schemas`.

### sessionvalue

#### A type that a session never gives back

`Session().Get` gives an `any`. In PHP, it is what was put there. In Laravel Go, a session keeps each value as JSON, also in the request that puts it. So an `int64` comes back as a `float64`, a string of your own type as a `string`, a list as an `[]any`, and a struct as a `map[string]any`. An assertion to any other type never holds. With `, _`, it gives a zero value, and without, it panics.

`Session().Value[T]` decodes the value into the type that you ask for. It also says whether there is one.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
-id, _ := r.Session().Get("cart_id").(int64)
+id, _ := r.Session().Value[int64]("cart_id")
 fmt.Println(id)
```

</td>
<td>⚠️ <code>this assertion always fails, since a session gives back a float64, not an int64: read it with r.Session().Value[int64]&#40;"cart_id")</code></td>
</tr>
<tr>
<td>

```diff
-if r.Session().Get("step") == 2 {
+step, _ := r.Session().Value[int]("step")
+if step == 2 {
 	fmt.Println("payment")
 }
```

</td>
<td>⚠️ <code>this comparison is always false, since a session gives back a float64, not an int: read it with r.Session().Value[int]&#40;"step")</code></td>
</tr>
<tr>
<td>

```diff
 type Plan string

 func plan(r *web.Request) Plan {
-	value := r.Session().Get("plan")
-	if plan, ok := value.(Plan); ok {
+	plan, ok := r.Session().Value[Plan]("plan")
+	if ok {
 		return plan
 	}

 	return "free"
 }
```

</td>
<td>⚠️ <code>this assertion always fails, since a session gives back a string, not a Plan: read it with r.Session().Value[Plan]&#40;"plan")</code></td>
</tr>
<tr>
<td>

```diff
 type Cart struct{ Items []int64 }

 func cart(r *web.Request) Cart {
-	cart, _ := r.Session().Get("cart").(Cart)
+	cart, _ := r.Session().Value[Cart]("cart")

 	return cart
 }
```

</td>
<td>⚠️ <code>this assertion always fails, since a session gives back a map[string]any, not a Cart: read it with r.Session().Value[Cart]&#40;"cart")</code></td>
</tr>
</tbody>
</table>

| Question | Answer |
| --- | --- |
| Which types are right | `string`, `float64`, `bool`, `[]any`, `map[string]any`, and an interface without methods |
| What else is read | `OldInput`. What a visitor typed in a form is a string, so convert it, as with `strconv.Atoi` |
| When does the report name no `Value` | When JSON loses a part of the type, such as an unexported field. When JSON has no form for it, such as for a `time.Duration` or a func, the report says that `Put` panics on it. Put another type in the session in both cases |
| What does `Value` give for a key that isn't there | The zero value, and `false`. So a comparison with `0` or `""` then holds, as `null == 0` does in PHP, where the old code never did. Read the `bool` when that matters |
| Is `Value[int64]` always right | Not for a number above 2^53, as some generated IDs are. The session loses its last digits. Put it in as a string |

### webresponse

#### `web.Fail` of a nil error

`web.Fail` of nil answers with a 500, whose error says only that it was given nil. The usual cause is a second condition that returns the error of an earlier step, after the code has dealt with it. Return the response that the condition is for.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 func update(r *web.Request) *web.Response {
 	err := save(r)
 	if err != nil {
 		return web.Fail(err)
 	}
 	if r.Method != "PUT" {
-		return web.Fail(err)
+		return web.Abort(405)
 	}

 	return web.Text("saved")
 }
```

</td>
<td>❌ <code>Fail needs an error, but it was given nil (err is nil here)</code></td>
</tr>
</tbody>
</table>

#### A status that answers with a 500

Laravel keeps the status of an error only from 400 to 599. `web.Abort(http.StatusFound)`, `web.Errorf(200, ...)`, and an error whose `StatusCode` method returns 302 answer with a 500. To send the visitor elsewhere, return `web.Redirect`. The report is in our words. It gives no fix for `web.Errorf` and `StatusCode` with a status of 2xx or 3xx, since an error can't have one: return a response instead of the error.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 func finish(r *web.Request) *web.Response {
 	if err := save(r); err != nil {
 		return web.Fail(err)
 	}

-	return web.Abort(http.StatusFound)
+	return web.Redirect("/")
 }
```

</td>
<td>❌ <code>web.Abort answers with a 500, not a 302, since an error can only have a status from 400 to 599: use web.Redirect</code></td>
</tr>
<tr>
<td>

```diff
 type Expired struct{}

 func (Expired) Error() string { return "expired" }

 func (Expired) StatusCode() int {
-	return 200
+	return http.StatusGone
 }
```

</td>
<td>❌ <code>this error answers with a 500, not a 200, since an error can only have a status from 400 to 599</code></td>
</tr>
</tbody>
</table>

> [!NOTE]
> Laravel gives each error to the `Errors.Render` function of an application before it reads the status, and that function may answer with a redirect of its own. The analyzer doesn't see it. So a report can be wrong in an application whose `Errors.Render` handles that error.

#### A failed response that rolls no transaction back

A transaction rolls back only when its function returns an error or panics. When the function answers a failed write with `web.Fail` and returns a nil error, Laravel commits. What happens then depends on the database:

| Database | What happens |
| --- | --- |
| SQLite, MySQL, MariaDB | What the function wrote before stays. The visitor sees the failure, and a half of the work is done |
| PostgreSQL, by default | The failed statement has ended the transaction, so nothing stays. The commit fails with `commit unexpectedly resulted in rollback`, and the call returns that error in place of the response. A handler that gives it to `web.Fail` answers with a 500 |

With `db.Config.StatementSavepoints`, a failed statement leaves a PostgreSQL transaction usable. So what the function wrote before stays there too.

The report is in our words. To keep a record of the failure, write it with `db.Outside(ctx)`, or on SQLite, which has one writer at a time, after the transaction.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type Order struct {
 	ID    int64
 	Total int
 }

 type Line struct {
 	ID      int64
 	OrderID int64
 }

 func store(r *web.Request, order *Order, line *Line) *web.Response {
 	res, err := db.TransactionValue(r,
 		func(ctx context.Context) (*web.Response, error) {
 			if err := model.Create(ctx, order); err != nil {
 				return nil, err
 			}
 			if err := model.Create(ctx, line); err != nil {
-				return web.Fail(err), nil
+				return nil, err
 			}

 			return web.Redirect("/orders"), nil
 		})
 	if err != nil {
 		return web.Fail(err)
 	}

 	return res
 }
```

</td>
<td>⚠️ <code>the transaction isn't rolled back here, since its function returns a nil error: return err, and call web.Fail outside the transaction</code></td>
</tr>
</tbody>
</table>

#### A new token whose text is never shown

`auth.CreateToken` returns the record of a token and its text. The database has only a hash of the text, so this response is the one chance to show it. The JSON of an `*auth.NewAccessToken` holds the record alone: the user gets an ID and a name, and no token. In the example, `user` is the logged-in user.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 func store(r *web.Request, user *Operator) *web.Response {
 	token, err := auth.CreateToken(r, user, "phone")
 	if err != nil {
 		return web.Fail(err)
 	}

-	return web.JSON(token)
+	return web.JSON(token.PlainText())
 }
```

</td>
<td>⚠️ <code>web.JSON never shows the text of the new token, since the JSON of auth.NewAccessToken leaves it out: send its PlainText()</code></td>
</tr>
</tbody>
</table>

To send the record too, give both: `map[string]any{"token": token.PlainText(), "record": token.Token}`.

### rawinput

A few functions of Laravel take a text as it is, since it is meant to hold code: `WhereRaw`, `process.Shell`, `web.HTML`, `slack.Markdown`. When a text of the request is a part of it, whoever sends the request writes a part of the code. The analyzer reports a text that comes from `r.FormValue`, `r.PostFormValue`, `r.URL.Query().Get`, a header that the visitor's own program sets, such as `User-Agent`, or a `string` field of a form, there or through a variable of the function. The reports are in our words.

#### A request's text in raw SQL

A visitor who sends `' or 1 = 1 --` as the name gets every row, and other texts read other tables. Give a value as an argument, with a `?` where it goes. The quotes around it go too, since a `?` in quotes is a question mark.

Convert a number first, such as with `strconv.Atoi`. SQLite orders each text after each number when neither side is a column, so `having count(*) > ?` finds no row for the text `"5"`, and says nothing. A list needs a slice of its values: `WhereRaw("id in (?)", db.In(ids))`. `db.In` refuses an empty slice, and the query returns that error, so check `len(ids)` before you run it.

A `?` can't stand for a column or an order. Choose one with a `switch`, or with `OrderBy`, which quotes the name.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 func find(r *web.Request) *web.Response {
 	users, err := db.Table("users").
-		WhereRaw("lower(name) = '" + r.FormValue("name") + "'").
+		WhereRaw("lower(name) = ?", r.FormValue("name")).
 		Get[User](r)
 	if err != nil {
 		return web.Fail(err)
 	}

 	return web.JSON(users)
 }
```

</td>
<td>⚠️ <code>this query allows SQL injection, since r.FormValue("name") comes from the request and WhereRaw runs it as SQL: write ? for the whole text and its quotes, and pass the text as an argument</code></td>
</tr>
<tr>
<td>

```diff
 func busy(r *web.Request) *web.Response {
+	least, err := strconv.Atoi(r.FormValue("least"))
+	if err != nil {
+		return web.Abort(400)
+	}
 	teams, err := db.Table("users").
 		Select("team_id").
 		GroupBy("team_id").
-		HavingRaw("count(*) > " + r.FormValue("least")).
+		HavingRaw("count(*) > ?", least).
 		Get[TeamSize](r)
 	if err != nil {
 		return web.Fail(err)
 	}

 	return web.JSON(teams)
 }
```

</td>
<td>⚠️ <code>this query allows SQL injection, since r.FormValue("least") comes from the request and HavingRaw runs it as SQL: write ? for it, and pass it as an argument, converted with strconv if it is a number</code></td>
</tr>
<tr>
<td>

```diff
 func list(r *web.Request) *web.Response {
 	sort := r.FormValue("sort")
+	switch sort {
+	case "name", "created_at":
+	default:
+		sort = "id"
+	}
 	users, err := db.Table("users").
 		OrderByRaw(sort + " desc nulls last").
 		Get[User](r)
 	if err != nil {
 		return web.Fail(err)
 	}

 	return web.JSON(users)
 }
```

</td>
<td>⚠️ <code>this query allows SQL injection, since sort comes from the request and OrderByRaw runs it as SQL: choose the column or the order in a switch over the ones that you allow</code></td>
</tr>
</tbody>
</table>

#### A request's text in a shell line

`process.Shell` gives its line to `sh`, which runs what follows a `;` as a command of its own. `process.Run` starts one program, and gives it each argument as it is. A program may still take an argument that starts with `-` for an option, so refuse such a text, or put `--` before it when the program knows it.

For a line that needs the shell, such as one with a `|` or with `LANG=C` before the program, the report gives no fix. Give the text with `process.Env("NAME", text)`, and write `"$NAME"` in the line, in double quotes. There is no fix either for a program or an option that takes code, such as `node --eval`, `perl -e`, `zip -TT`, or `sed`. An argument is code there too, so choose among texts of your own. Nor is there one for a program that runs or installs what an argument names, such as `npx`, `docker run`, or `uv run`, since an argument of its own still chooses what runs. So only a program that is known to take its arguments for data, such as `git log`, `grep`, or `curl`, has the fix.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 func history(r *web.Request) *web.Response {
 	branch := r.FormValue("branch")
+	if strings.HasPrefix(branch, "-") {
+		return web.Abort(400)
+	}
-	res, err := process.Shell(r, "git log "+branch)
+	res, err := process.Run(r, "git", "log", branch)
 	if err != nil {
 		return web.Fail(err)
 	}

 	return web.Text(res.Output)
 }
```

</td>
<td>⚠️ <code>this command allows shell injection, since branch comes from the request and process.Shell runs it: start the program itself with process.Run, with branch as an argument of its own, and refuse one that starts with -</code></td>
</tr>
</tbody>
</table>

#### A request's text in HTML

`web.HTML` sends its text as a page, so a link to it with a `<script>` in the query string runs that script as your site, for whoever follows it. A view escapes what it shows. So does an email's `View`, while its `HTML` is sent as it is.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 func welcome(r *web.Request) *web.Response {
-	return web.HTML("<h1>Hello, " + r.FormValue("name") + "</h1>")
+	return web.View("welcome", map[string]any{"Name": r.FormValue("name")})
 }
```

</td>
<td>⚠️ <code>this page allows cross-site scripting (XSS), since r.FormValue("name") comes from the request and web.HTML doesn't escape it: render a view with web.View</code></td>
</tr>
<tr>
<td>

```diff
 func ask(r *web.Request) *web.Response {
 	err := mail.Send(r, mail.Message{
 		To:      []mail.Address{support},
 		Subject: "A question",
-		HTML:    "<p>" + r.FormValue("question") + "</p>",
+		View:    "mail.question",
+		Data:    map[string]any{"Question": r.FormValue("question")},
 	})
 	if err != nil {
 		return web.Fail(err)
 	}

 	return web.NoContent()
 }
```

</td>
<td>⚠️ <code>this email allows HTML injection, since r.FormValue("question") comes from the request and HTML is sent unescaped: set View and Data in place of HTML</code></td>
</tr>
</tbody>
</table>

#### A request's text in Slack markup

`slack.Markdown` is sent as it is. A visitor who gives `<!channel>` as a name notifies everyone in the channel, and `<https://evil.test|Sign in>` adds a link in the name of your bot. Go refuses a `string` where markup goes, and the conversion is the first thing that compiles. `slack.Markdownf` escapes each argument that isn't `slack.Markdown` already.

A conversion is reported when it joins the text to another one, and its result goes straight into a value of the `slack` package, such as a `slack.Message` or a `slack.Section`, there or through a variable. In the example, `alert` is a notification that sends its message, and `sales` is an office with a Slack channel.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 func contact(r *web.Request) *web.Response {
 	err := notification.Send(r, alert{slack.Message{
-		Text: slack.Markdown("Call back " + r.FormValue("name")),
+		Text: slack.Markdownf("Call back %s", r.FormValue("name")),
 	}}, sales)
 	if err != nil {
 		return web.Fail(err)
 	}

 	return web.NoContent()
 }
```

</td>
<td>⚠️ <code>a visitor can write links and &lt;!channel&gt; into this message, since r.FormValue("name") comes from the request and slack.Markdown doesn't escape it: use slack.Markdownf</code></td>
</tr>
</tbody>
</table>

#### A request's text in the path of a file

`web.File` and `web.Download` open any path, so `../../../.env` leads out of the folder. A storage disk refuses such a path. The files have to be in the disk's folder then.

Only the body of a request is checked here. A query string may be one that the application has signed.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 func export(r *web.Request) *web.Response {
-	return web.File("storage/app/exports/" + r.PostFormValue("name"))
+	return web.DiskFile(storage.From(r), "exports/"+r.PostFormValue("name"))
 }
```

</td>
<td>⚠️ <code>this path allows path traversal, since r.PostFormValue("name") comes from the request and web.File follows each .. in it: serve the file from a storage disk with web.DiskFile</code></td>
</tr>
</tbody>
</table>

> [!NOTE]
> The analyzer doesn't see what runs before the handler. So a report can be wrong when a middleware of yours, or a function that wraps the handler, refuses every text but some. That holds for a wrapper in the same package too, such as `adminOnly(list)`. No report doesn't mean that a text is safe either: the [silent cases](#silent-cases-of-rawinput) below have no report, and some of them are holes.

## When it stays silent

### Silent cases of `webform`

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
<td>A call that only binds the form calls no method, so this one doesn't make it panic. With the right signature, it would be <a href="#an-authorize-method-that-never-runs">reported as one that never runs</a>.</td>
</tr>
<tr>
<td>

```go
type RenameTeam struct{ Name string }

func (RenameTeam) Authorize(r *web.Request) error {
	return nil
}

func rename(r *web.Request) error {
	form, err := r.Bind[RenameTeam]()
	if err != nil {
		return err
	}

	return form.Authorize(r)
}
```

</td>
<td>The package calls the method itself. The same goes for another method of the form that is given the request. It goes too for a call that validates a form of any type, such as <code>r.ValidateInto(form)</code> in a function with a parameter <code>form any</code>, or for <code>validate := r.ValidateInto</code>, a method that is called later. A form that the package validates anywhere isn't reported either, and none is in a package that names an interface with an <code>Authorize</code> method, since the form may be in it. Nor is one that a middleware reads, since the handler may validate it.</td>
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

func (f *StorePost) Authorize(r *web.Request) error {
	f.Guard = &Guard{}
	return nil
}

r.Validate[StorePost]()
```

</td>
<td>The form's own method runs first, and may set the pointer, as this one does. The analyzer doesn't read what the method does. One with a value receiver can't set it.</td>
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

form := StorePost{Guard: &Guard{}}
r.ValidateInto(&form)
```

</td>
<td>The call is given a form whose pointer is set. The analyzer doesn't follow a variable, so there is no report either on one that leaves the pointer nil.</td>
</tr>
<tr>
<td>

```go
type StoreHook struct {
	Name  string
	Then  func() `json:"-"`
	later func()
	Hooks map[int]func()
}

r.Validate[StoreHook]()
```

</td>
<td>Input doesn't name a field that is tagged <code>json:"-"</code> or isn't exported. The framework doesn't look inside a map whose keys aren't strings. A value sent for one fails validation.</td>
</tr>
<tr>
<td>

```go
type StoreUser struct {
	Emails []string                      `transform:"lowercase"`
	Name   validation.Sometimes[*string] `transform:"uppercase"`
	Photo  *web.Upload
	Extra  any
}

r.Validate[StoreUser]()
```

</td>
<td>The tag may be on whatever holds strings, and input binds to every one of these.</td>
</tr>
<tr>
<td>

```go
type StoreHook struct {
	Then func()
	Next func() `json:"Then"`
}

r.Bind[StoreHook]()
```

</td>
<td>Two fields of one JSON name hide each other, so a call that only binds the form gives neither a value, and says nothing.</td>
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
<tr>
<td>

```go
type Draft struct {
	Title string `json:"title"`
}

func (f *Draft) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Title, rule.Required))
}

func publish(ctx context.Context, f *Draft) {}

func store(r *web.Request) {
	var form Draft
	_ = r.BindInto(&form)
	publish(r, &form)
}
```

</td>
<td>A form that goes anywhere but to its fields may be validated there: given to a function, returned, stored, or a method of it called. So is one that isn't in a variable of the function</td>
</tr>
<tr>
<td>

```go
type Comment struct {
	Body string `json:"body"`
}

func (f *Comment) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Body, rule.Required))
}

func draft(r *web.Request) {
	form, _ := r.Bind[Comment]()
	_ = form.Body
}

func store(r *web.Request) {
	_, _ = r.Validate[Comment]()
}
```

</td>
<td>A package of the program validates the same form, one in it, or one that it is in, or calls <code>validation.Validate</code> on one, so the call without rules is meant. One that may validate any form, as <code>r.ValidateInto(form)</code> does for an <code>any</code>, makes the whole program silent</td>
</tr>
<tr>
<td>

```go
type Register struct {
	Email string `json:"email" validate:"required,email"`
}

func check(f *Register) error { return nil }

func store(r *web.Request) {
	form, _ := r.Validate[Register]()
	_ = check(&form)
}
```

</td>
<td>A form that goes anywhere but to its fields may have its tags read there. So may one in a package, or of a package, that imports <code>reflect</code> or a library that validates or binds by tags, such as gin</td>
</tr>
</tbody>
</table>

The cases are in [`binding.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/web/binding/binding.go), [`own.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/web/binding/own.go), and [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/web/binding/unsure.go) for fields, in [`authorize.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/web/authorize/authorize.go), [`nil.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/web/authorize/nil.go), [`own.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/web/authorize/own.go), and [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/web/authorize/unsure.go) for `Authorize` methods, in [`target.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/web/target/target.go) and [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/web/target/unsure.go) for destinations, and in [`unrun.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/web/unrun/unrun.go) and [`byhand`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/web/unrun/byhand) for `Rules` methods, with [`publisher`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/web/unrun/publisher) for a whole program, and in [`untagged.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/web/untagged/untagged.go) for struct tags.

### Silent cases of `inertiapage`

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
func countUsers(ctx context.Context) (int, error) { return 0, nil }

func show(r *web.Request) *web.Response {
	return inertia.Render("Dashboard", inertia.Props{
		"users": countUsers,
		"later": inertia.Defer(countUsers),
	})
}
```

</td>
<td>Laravel calls these functions.</td>
</tr>
<tr>
<td>

```go
func countUsers() int { return 0 }

func show(r *web.Request) *web.Response {
	props := inertia.Props{"users": countUsers}

	return inertia.Render("Dashboard", props)
}
```

</td>
<td>The page fails, but the analyzer doesn't follow a variable. Nor does it read a literal that is given to a function of your own, which may change it.</td>
</tr>
<tr>
<td>

```go
type Dashboard struct {
	Users func() int `json:"users,omitzero"`
}

func (Dashboard) Component() string { return "Dashboard" }

func show(r *web.Request) *web.Response {
	return inertia.RenderPage(Dashboard{})
}
```

</td>
<td>Laravel leaves the prop out while the field is nil. The analyzer doesn't look at what the literal sets.</td>
</tr>
<tr>
<td>

```go
type ShowPost struct {
	Head string
}

func (ShowPost) Component() string { return "Posts/Show" }

func show(r *web.Request) *web.Response {
	return inertia.RenderPage(ShowPost{})
}
```

</td>
<td>Without a tag, the prop has the field's name, <code>Head</code>, which is another name.</td>
</tr>
<tr>
<td>

```go
func show(r *web.Request) *web.Response {
	return inertia.Render("Posts/Show", inertia.Props{
		"post": inertia.Props{"head": "Hello"},
	})
}
```

</td>
<td>The name is Laravel's only at the top level.</td>
</tr>
<tr>
<td>

```go
_ = head.Config{
	Defaults: head.Head{TitleTemplate: "My App"},
}
```

</td>
<td>A page that merges a template of its own never reads this one. Each other page fails. The template of a route's <code>WithHead</code> isn't checked for the same reason.</td>
</tr>
<tr>
<td>

```go
func show(r *web.Request) *web.Response {
	head.Merge(r, head.Head{TitleTemplate: "My App"})

	return web.View("welcome", nil)
}
```

</td>
<td>A view fails only when its template, or its layout, calls <code>{{head}}</code>. The analyzer doesn't read templates.</td>
</tr>
<tr>
<td>

```go
func feed(items any) *web.Response {
	return inertia.Render("Feed", inertia.Props{
		"posts": inertia.Scroll(items),
	})
}
```

</td>
<td>An <code>any</code> may hold a paginator. The same holds for a function, which Laravel calls first.</td>
</tr>
<tr>
<td>

```go
type Posts []string

func (*Posts) Component() string { return "Posts/Index" }

func show(r *web.Request, posts *Posts) *web.Response {
	return inertia.RenderPage(posts)
}
```

</td>
<td>A nil pointer gives a page without props. Only <code>&amp;Posts{}</code> is certain not to be nil.</td>
</tr>
<tr>
<td>

```go
type Job struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

func (Job) SchemaType() string { return "JobPosting" }

func show(r *web.Request) *web.Response {
	job := Job{Title: "Go developer"}
	job.Description = "Remote"
	head.Merge(r, head.Head{Schemas: []head.Schema{job}})

	return inertia.Render("Jobs/Show")
}
```

</td>
<td>Only a literal written in <code>Schemas</code> is read.</td>
</tr>
</tbody>
</table>

The cases are in [`propfunc.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/web/propfunc/propfunc.go) and [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/web/propfunc/unsure.go) for functions, in [`headprop.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/web/headprop/headprop.go) for names, in [`title.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/web/title/title.go) for title templates, and in [`shape.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/web/shape/shape.go) and [`unfilled.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/web/unfilled/unfilled.go) for pages, scroll props, and schemas.

### Silent cases of `sessionvalue`

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
switch id := r.Session().Get("cart_id").(type) {
case int64:
	fmt.Println(id)
case float64:
	fmt.Println(int64(id))
}
```

</td>
<td>A type switch names each type that the value may have, and this one has the right one. The <code>int64</code> is never there. The same holds for several assertions on one variable.</td>
</tr>
<tr>
<td>

```go
count, _ := r.Session().All()["count"].(int)
fmt.Println(count)
```

</td>
<td>This never holds either, but only <code>Get</code> and <code>OldInput</code> are read.</td>
</tr>
<tr>
<td>

```go
func step(value any) int {
	step, _ := value.(int)

	return step
}

func show(r *web.Request) int {
	return step(r.Session().Get("step"))
}
```

</td>
<td>This never holds. The analyzer doesn't follow a session value into another function, a field, or a variable that is assigned later.</td>
</tr>
</tbody>
</table>

The cases are in [`remembered.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/web/remembered/remembered.go).

### Silent cases of `webresponse`

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
func update(r *web.Request) *web.Response {
	err := save(r)
	if err == nil || r.Method != "PUT" {
		return web.Fail(err)
	}

	return web.Text("saved")
}
```

</td>
<td>The error isn't nil on every way to the call.</td>
</tr>
<tr>
<td>

```go
func update(r *web.Request) *web.Response {
	var err error
	retry := func() { err = save(r) }
	retry()

	return web.Fail(err)
}
```

</td>
<td>A function literal shares the variable, so its value isn't known.</td>
</tr>
<tr>
<td>

```go
func store(r *web.Request, user *Operator) *web.Response {
	token, err := auth.CreateToken(r, user, "phone")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(token).WithHeader("X-Token", token.PlainText())
}
```

</td>
<td>The text is shown beside the JSON. Nor is a token reported that the function gives to another function, or puts in a struct, since the text may be shown from there</td>
</tr>
</tbody>
</table>

The analyzer is silent too on a call in a test, and on a call that `go` or `defer` makes. The cases are in [`failnil`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/web/failnil).

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
func abort(status int) *web.Response { return web.Abort(status) }
```

</td>
<td>The status isn't a constant.</td>
</tr>
<tr>
<td>

```go
type Unstated struct{}

func (Unstated) Error() string { return "unstated" }

func (Unstated) StatusCode() int { return 0 }
```

</td>
<td>A method may return 0 to say that it has no status.</td>
</tr>
<tr>
<td>

```go
type Member struct {
	ID    int64
	Tries int
}

func check(pin string) error { return nil }

func unlock(r *web.Request, member *Member) {
	_, _ = db.TransactionValue(r,
		func(ctx context.Context) (*web.Response, error) {
			err := model.Increment(ctx, member, "tries", 1)
			if err != nil {
				return nil, err
			}
			if err := check(r.PathValue("pin")); err != nil {
				return web.Fail(err), nil
			}

			return web.NoContent(), nil
		})
}
```

</td>
<td>The failure isn't that of a write, so the transaction may record it, as the count of a wrong PIN. A report needs a write before, and a later write with the transaction's context, whose <code>if err != nil</code> does nothing but answer. The transaction has to start with the request, since any other context may be that of a transaction around it</td>
</tr>
</tbody>
</table>

A `StatusCode` method is read only when it does nothing but return a constant, in a package that imports `go.laravel.com/web`, of a type that is an error and has no `Respond` method. A call in a test isn't reported. The cases are in [`status`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/web/status), [`committed.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/web/committed/committed.go), and [`unshown.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/web/unshown/unshown.go).

### Silent cases of `rawinput`

The analyzer is silent once anything in the function may have checked or changed the text, whether or not the check is right.

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
func list(r *web.Request) *web.Response {
	sort := r.FormValue("sort")
	if sort != "id" && sort != "name" {
		return web.Abort(400)
	}
	users, err := db.Table("users").OrderByRaw(sort + " desc").Get[User](r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(users)
}
```

</td>
<td>The code compares the text. The same holds for a `switch`, a map, `strconv`, and any function that is given the text. Only a comparison with `""` says nothing.</td>
</tr>
<tr>
<td>

```go
func list(r *web.Request) *web.Response {
	form, err := r.Validate[ListUsers]()
	if err != nil {
		return web.Fail(err)
	}
	users, err := db.Table("users").OrderByRaw(form.Sort).Get[User](r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(users)
}
```

</td>
<td>`ListUsers` has the rule `rule.In("id", "name")` for `Sort`. Only rules such as `rule.Required` and `rule.Max` leave any character in the text.</td>
</tr>
<tr>
<td>

```go
func search(r *web.Request) *db.Query {
	return db.Table("users").OrderByRaw(r.FormValue("sort"))
}
```

</td>
<td>It isn't a handler, so the function that calls it has the request too, and may have checked it.</td>
</tr>
<tr>
<td>

```go
func console(r *web.Request) *web.Response {
	if _, err := db.Exec(r, r.FormValue("sql")); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
```

</td>
<td>The whole query is the visitor's, as in a console for administrators. A text called `command` in a shell line, or `html` in a page, is taken to be meant as well.</td>
</tr>
<tr>
<td>

```go
func members(r *web.Request) *web.Response {
	users, err := db.Table("users").
		WhereRaw("team_id = " + r.PathValue("team")).
		Get[User](r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(users)
}
```

</td>
<td>The route may have a constraint, such as `Where("team", routing.Number)`.</td>
</tr>
</tbody>
</table>

For Slack markup, there is no report in these cases either:

- The text is alone in the conversion, as in `slack.Markdown(form.Announcement)`, or only with a value that isn't written out there, or its input has a name such as `message`, `text`, or `markdown`. It may be markup on purpose.
- The markup goes to a function or a type of your own, or is compared. That code may take the mentions out.
- The text is a field of a model, as in `slack.Markdown("New order from " + order.CustomerName)`, or the code is in the `Messages` method of a notification, which has no request. The code doesn't show who wrote the text, or whether it was escaped before it was stored. `slack.Markdownf` is right there too, unless it was.

A text of a header that a proxy may set, such as `X-Tenant`, isn't reported, nor is a cookie, which Laravel encrypts. `web.Redirect` and `inertia.Location` go to any address that they are given, also to one of another site. There is no report of it, since a signed link or a checked field looks the same in the handler. A call in a test isn't reported. The cases are in [`raw`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/web/raw).

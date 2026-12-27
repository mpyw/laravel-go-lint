# Validation

The `go.laravel.com/validation` package and its rules are checked today. Most of the mistakes panic on every request to the route, and the analyzers report that panic before the program runs. The rest don't panic. A [database rule](#a-database-rule-on-a-list-a-map-or-a-struct), an [upload rule](#an-upload-rule-on-a-list), a [date rule](#a-date-rule-on-another-kind-of-date), or a [size rule](#a-size-rule-on-a-field-without-a-size) on a wrong field fails every value it is given, with a message that doesn't tell why, and a [`rule.Distinct`](#ruledistinct-outside-ruleeach) outside `rule.Each` never fails. A [text rule](#a-text-rule-on-a-field-that-isnt-text) or a [list rule](#a-list-rule-on-a-field-without-a-list) on the wrong field, a [comparison of a field with itself](#a-field-compared-with-itself), and [arguments that no value passes](#arguments-that-no-value-passes) do the same, or never fail. A [rule's own method](#a-rules-method-that-validation-never-calls) may go uncalled. A [pattern](#patterns-that-no-text-matches) or a [date layout](#date-layouts) written as PHP writes it matches no text, or only itself.

| Analyzer | Reports |
| --- | --- |
| [`validationform`](#validationform) | Mistakes in how a form's struct is built: a [`validation.Sometimes`](#misplaced-sometimes) that isn't the type of a struct's named field, a [`Rules` method](#a-rules-method-that-cant-be-called) that validation can't call, or [can't reach](#a-rules-method-that-validation-cant-reach), a [JSON name](#two-fields-of-one-json-name) that two fields have, and one [with a dot](#a-json-name-with-a-dot) |
| [`validationrule`](#validationrule) | Mistakes in how a form's rules are written: [patterns](#patterns) that don't compile, or that [no text matches](#patterns-that-no-text-matches), a [value](#dates-to-compare-with) that `rule.After` and the like refuse, a [layout](#date-layouts) of `rule.DateFormat` without a date or a time, [field pointers](#field-pointers) that `validation.For` refuses, a [`rule.Each`](#ruleeach-on-a-field-without-items) on a field without items, a [database rule](#a-database-rule-on-a-list-a-map-or-a-struct), such as `rule.Exists`, on a field that it can't compare with a column, a [`rule.Distinct`](#ruledistinct-outside-ruleeach) outside `rule.Each`, an [upload rule](#an-upload-rule-on-a-list), such as `rule.Image`, on a list, a [date rule](#a-date-rule-on-another-kind-of-date), such as `rule.Date`, on a field without a date that it can read or compare, and a [size rule](#a-size-rule-on-a-field-without-a-size), such as `rule.Max` or `rule.GT`, on a field without a size, or on two that it can't compare, a [text rule](#a-text-rule-on-a-field-that-isnt-text) or a [list rule](#a-list-rule-on-a-field-without-a-list) on a field that holds neither, a [field compared with itself](#a-field-compared-with-itself), [arguments that no value passes](#arguments-that-no-value-passes), and a rule's [method that validation never calls](#a-rules-method-that-validation-never-calls) |

## What it reports

| Label | What happens |
| --- | --- |
| ❌ | The code fails when it runs: a panic, an error, an error response, or a boot that stops |
| ⚠️ | Nothing fails, but the result is wrong |

### validationform

#### Misplaced `Sometimes`

`validation.Sometimes[T]` tells an omitted field from an empty one. It works only as the type of a struct's named field. The framework looks at the type of a form before it reads any input, and panics when a `Sometimes` is anywhere else: in a pointer, a slice, an array, or a map, inside another `Sometimes`, or embedded without a `json` tag. So every request to the route panics.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type UpdateProfile struct {
-	Tags []validation.Sometimes[string] `json:"tags"`
+	Tags validation.Sometimes[[]string] `json:"tags"`
 }

 r.Validate[UpdateProfile]()
```

</td>
<td>❌ <code>validation.Sometimes[string] can only be used as a direct struct field (declare Tags as validation.Sometimes[[]string])</code></td>
</tr>
<tr>
<td>

```diff
 type UpdateProfile struct {
-	Bio *validation.Sometimes[string] `json:"bio"`
+	Bio validation.Sometimes[*string] `json:"bio"`
 }

 r.Bind[UpdateProfile]()
```

</td>
<td>❌ <code>validation.Sometimes[string] can only be used as a direct struct field (declare Bio as validation.Sometimes[*string])</code></td>
</tr>
<tr>
<td>

```diff
 type UpdateProfile struct {
-	Age validation.Sometimes[
-		validation.Sometimes[int],
-	]
+	Age validation.Sometimes[int]
 }

 var form UpdateProfile
 r.QueryInto(&form)
```

</td>
<td>❌ <code>validation.Sometimes[int] can only be used as a direct struct field (declare Age as validation.Sometimes[int])</code></td>
</tr>
<tr>
<td>

```diff
 type UpdateProfile struct {
-	validation.Sometimes[string]
+	Name validation.Sometimes[string]
 }

 var form UpdateProfile
 validation.Validate(ctx, &form)
```

</td>
<td>❌ <code>validation.Sometimes[string] can only be used as a direct struct field (give the field a name, as in Name validation.Sometimes[string])</code></td>
</tr>
</tbody>
</table>

The report is the framework's panic message, without its `validation: ` prefix. In these examples, `r` is a `*web.Request`.

The hint after it, in parentheses, is the linter's own. It shows the type with one `Sometimes` around all of it. A report has no hint when a type of its own, such as `type Tags []validation.Sometimes[string]`, is around the `Sometimes`, or when the field is another module's. In `validation.Sometimes[*string]`, `Present` tells whether the request has the field, and a nil `Value` that it is null. For a text that can't be null, write `validation.Sometimes[string]`.

| Question | Answer |
| --- | --- |
| Which calls are read | `Bind`, `BindInto`, `Validate`, `ValidateInto`, `ValidateIn`, `ValidateIntoBag`, `Query`, and `QueryInto` of `web.Request`, and `validation.Validate` |
| Where the report is | At the field, when the package that makes the call declares it. Otherwise at the first call |
| How many reports a mistake gets | One for each place in a package, however many calls bind the form. A mistake in another package's type is reported at each field that holds it |
| Which mistake is reported when a form has several | The one that the framework panics on, which is the first it meets. The next is reported once that one is fixed |

> [!NOTE]
> Two other panics can come first. Each call that takes a pointer to the form refuses a nil one, in other words. And `validation.Validate` first resolves the field pointers of the rules it is given, and panics on a [wrong one](#field-pointers).

> [!NOTE]
> The report names a type inside another's brackets by its import path, and a type of `package main` there by `main`, as in `validation.Sometimes[main.Address]`. That is what the built command prints. `go test` compiles the package under its import path, so the same panic in its tests has that path in place of `main`.

#### A `Rules` method that can't be called

Validation calls a form's `Rules() validation.Rules`. A call of `web.Request` also calls `Rules(*web.Request) (validation.Rules, error)`. The framework looks at the method of the form and of each struct in it before it runs a rule, and panics on any other signature.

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

-func (f *StorePost) Rules() []validation.Rule {
-	return []validation.Rule{rule.Required}
+func (f *StorePost) Rules() validation.Rules {
+	return validation.For(f,
+		rule.Field(&f.Title, rule.Required),
+	)
 }

 r.Validate[StorePost]()
```

</td>
<td>❌ <code>the Rules method of requests.StorePost returns []validation.Rule, so Laravel would ignore it: declare it as func (*requests.StorePost) Rules() validation.Rules</code></td>
</tr>
<tr>
<td>

```diff
 type StorePost struct {
 	Title string
 }

-func (f *StorePost) Rules() (validation.Rules, error) {
-	return validation.For(f), nil
+func (f *StorePost) Rules() validation.Rules {
+	return validation.For(f)
 }

 r.Validate[StorePost]()
```

</td>
<td>❌ <code>the Rules method of requests.StorePost has signature func(*requests.StorePost) (validation.Rules, error), which cannot be called here: declare it as func (*requests.StorePost) Rules() validation.Rules or validate through web.Request when using Rules(*web.Request) (validation.Rules, error)</code></td>
</tr>
<tr>
<td>

```diff
 type StorePost struct {
 	Title string
 }

 func (f *StorePost) Rules(
 	r *web.Request,
 ) (validation.Rules, error) {
 	return validation.For(f), nil
 }

-validation.Validate(ctx, &StorePost{})
+r.ValidateInto(&StorePost{})
```

</td>
<td>❌ <code>the Rules method of requests.StorePost has signature func(*requests.StorePost, *web.Request) (validation.Rules, error), which cannot be called here: declare it as func (*requests.StorePost) Rules() validation.Rules or validate through web.Request when using Rules(*web.Request) (validation.Rules, error)</code></td>
</tr>
</tbody>
</table>

The report is the framework's panic message, without its `validation: ` prefix.

| Question | Answer |
| --- | --- |
| Which calls are read | `Validate`, `ValidateInto`, `ValidateIn`, `ValidateIntoBag`, `Query`, and `QueryInto` of `web.Request`, and `validation.Validate`. `Bind` and `BindInto` read no rules |
| Which structs are looked at | The form, and the structs in its fields, also behind pointers, in lists, arrays, and maps with string keys, and embedded. When the call gives rules, they take the place of the form's own method, so that one isn't looked at |
| Where the report is | At the method's name, when the package that makes the call declares it. Otherwise at the field that holds the struct, or that embeds the type with the method, or else at the first call. A method that takes the request is right for `web.Request`, so the call of `validation.Validate` is reported |
| How many reports a method gets | One for each package, or one at each field that holds the struct or embeds the type when another package declares the method. For a method that takes the request, one for each form that `validation.Validate` is given |
| What an embedded struct's method is to the form | The report names the embedded struct. When input can't name the struct, as when it is unexported, the report names the form, which has the method too |
| What comes first in a form with several mistakes | In `validation.Validate`, a struct's method comes before the names of its fields and what is in them. A call of `web.Request` first looks for a misplaced `Sometimes` in the whole form |

> [!NOTE]
> A call of `web.Request` looks at the methods once the request is authorized and its input can be read. Before that, it panics on [two fields of one name](#two-fields-of-one-json-name), which are reported, on a field that input can't bind to, such as a `func()`, an `Authorize` method that it can't call, or an `Authorize` method that it runs on nil. [`webform`](web.md#webform) reports the last three, and this analyzer is silent on a form that has one of them, or that may run a method on nil.

#### A `Rules` method that validation can't reach

Validation calls the `Rules` method of a struct that is in a form, and of a struct that it embeds. Some types have a `Rules` method that it can never call. The framework panics on them rather than leave their rules out:

| Type with a `Rules` method | Why it is refused |
| --- | --- |
| An embedded struct, interface, or other type that is unexported | Validation can't call a method through an unexported field |
| An embedded struct that is tagged `json:"-"` | Input has none of its fields |
| An embedded type that isn't a struct, such as `type Tags []string` | It has no fields to add rules to |
| A struct in a form that implements `encoding.TextUnmarshaler` | Input fills it from one text, as a value without fields |

An embedded interface that is exported is looked at too. Its `Rules` method must be one that validation [can call](#a-rules-method-that-cant-be-called).

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
-type audit struct{ Actor string }
+type Audit struct{ Actor string }

-func (a *audit) Rules() validation.Rules {
+func (a *Audit) Rules() validation.Rules {
 	return validation.For(a)
 }

 type StorePost struct {
-	audit
+	Audit
 	Title string
 }

 r.Validate[StorePost]()
```

</td>
<td>❌ <code>unexported embedded struct requests.audit on requests.StorePost defines Rules, which Laravel cannot invoke; export requests.audit or call it from requests.StorePost's own Rules method (calling it isn't enough: Laravel refuses the unexported embed)</code></td>
</tr>
<tr>
<td>

```diff
 type Code struct{ Value string }

 func (c *Code) UnmarshalText(b []byte) error {
 	c.Value = string(b)
 	return nil
 }

-func (c *Code) Rules() validation.Rules {
-	return validation.For(c)
-}
-
 type StorePost struct {
 	Code Code
 }

+func (f *StorePost) Rules() validation.Rules {
+	return validation.For(f,
+		rule.Field(&f.Code, rule.Required),
+	)
+}
+
 r.Validate[StorePost]()
```

</td>
<td>❌ <code>nested struct requests.Code implements encoding.TextUnmarshaler and defines Rules; TextUnmarshaler types bind as scalar text, so validate the enclosing field instead (also give the field Code a type without a Rules method)</code></td>
</tr>
</tbody>
</table>

The report is the framework's panic message, without its `validation: ` prefix. Rules of the form's own don't stop the panic, whatever the message says: the framework refuses the type as long as it is embedded, or reads text, and has a method called `Rules`. So export the type, or change the field:

| Type with a `Rules` method | What to change |
| --- | --- |
| An unexported embedded struct | Export the type. Input can then fill its exported fields, which it can't before. So first add the tag `json:"-"` to each one that a request must not set |
| Another embedded type that is refused | Write the field with a name, such as `Tags Tags`, and keep its tag. A `json:"-"` keeps input out of it |
| A struct that reads text | Give the field a type without a `Rules` method |

| Question | Answer |
| --- | --- |
| Which calls are read | Those that are read for a [`Rules` method that can't be called](#a-rules-method-that-cant-be-called) |
| Where the report is | At the embedded field, or at the field that holds the struct that reads text, when the package that makes the call declares it. Otherwise at the call |
| What comes first | The struct's own `Rules` method, and then two fields of one name |
| Whether rules in the call change it | No. They take the place of the form's own method, and the embedded field stays refused |

#### Two fields of one JSON name

Input gives a value to a field by its JSON name, which is the name in its `json` tag, or its Go name without one. The fields of an embedded struct are the form's own. When two fields at the same depth have one name, neither gets a value, and a call that validates the form panics.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type StoreUser struct {
 	Name     string
-	FullName string `json:"Name"`
+	FullName string `json:"full_name"`
 }

 r.Validate[StoreUser]()
```

</td>
<td>❌ <code>struct requests.StoreUser has multiple fields with JSON name "Name"; rename one or tag it json:"-"</code></td>
</tr>
<tr>
<td>

```diff
 type Member struct{ Role string }

 type Admin struct {
-	Role string
+	Role string `json:"admin_role"`
 }

 type StoreUser struct {
 	Member
 	Admin
 }

 r.Validate[StoreUser]()
```

</td>
<td>❌ <code>struct requests.StoreUser has multiple fields with JSON name "Role"; rename one or tag it json:"-"</code></td>
</tr>
<tr>
<td>

```diff
 type OrderLine struct {
 	SKU  string `json:"sku"`
-	Code string `json:"sku"`
+	Code string `json:"code"`
 }

 type StoreOrder struct {
 	Lines []OrderLine `json:"lines"`
 }

 validation.Validate(ctx, &StoreOrder{})
```

</td>
<td>❌ <code>struct requests.OrderLine has multiple fields with JSON name "sku"; rename one or tag it json:"-"</code></td>
</tr>
</tbody>
</table>

The report is the framework's panic message, without its `web: ` or `validation: ` prefix.

| Question | Answer |
| --- | --- |
| Which calls are read | The same as for a [`Rules` method](#a-rules-method-that-cant-be-called). `Bind` and `BindInto` don't look at the names |
| Which structs are looked at | The form, and the structs in its fields, also behind pointers, in lists, arrays, and maps with string keys, and embedded |
| When two fields have one name | When the names are equal, letter for letter, and both are at the least depth that has the name. A field of the form hides those of its name in the structs it embeds. Two embedded structs that embed one struct by value or by pointer give each of its names twice |
| Where the report is | At the last field that has the name, or at the last embedded struct that brings it. When another package declares that, at the field that holds the struct, or else at the first call |
| What comes first in a form with several mistakes | In a call of `web.Request`, a misplaced `Sometimes` anywhere in the form. Then the two names, before a `Rules` method. In `validation.Validate`, a struct's `Rules` method, then its two names, and then what is in its fields |
| What `go vet` reports | Its `structtag` check also reports two fields whose tags have one name. It doesn't compare a field without a tag, as in the first two examples, and doesn't say that the form panics |

#### A JSON name with a dot

The keys of validation errors and rules are paths, such as `address.city`, and `*` stands for each item of a list. So a field's JSON name can't have a dot, and can't be `*`. A call that validates the form panics on such a name, whether or not a rule is given to the field.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
+type Billing struct {
+	Email string `json:"email"`
+}
+
 type StoreOrder struct {
-	Email string `json:"billing.email"`
+	Billing Billing `json:"billing"`
 }

 r.Validate[StoreOrder]()
```

</td>
<td>❌ <code>JSON name "billing.email" in requests.StoreOrder.billing.email contains validation path syntax; use a JSON name without dots or a literal *</code></td>
</tr>
<tr>
<td>

```diff
 type StoreFlags struct {
-	Any bool `json:"*"`
+	Any bool `json:"any"`
 }

 var form StoreFlags
 validation.Validate(ctx, &form)
```

</td>
<td>❌ <code>JSON name "*" in requests.StoreFlags.* contains validation path syntax; use a JSON name without dots or a literal *</code></td>
</tr>
</tbody>
</table>

The report is the framework's panic message, without its `validation: ` prefix, at the field. To bind an object such as `{"billing": {"email": …}}`, give the form a field `billing` of a struct type.

| Question | Answer |
| --- | --- |
| Which calls and structs are read | The same as for [two fields of one name](#two-fields-of-one-json-name) |
| Which names are fine | One with an asterisk among other characters, such as `any*` |
| What comes first in a form with several mistakes | The framework looks at the name of a field when it comes to it, after a problem in a field before. A call of `web.Request` first looks for a misplaced `Sometimes` and for two fields of one name in the whole form |
| When a rule is given to the field | `validation.For` panics on the pointer, which [`validationrule`](#field-pointers) reports |

### validationrule

#### Patterns

`rule.Regex` and `rule.NotRegex`, of `go.laravel.com/validation/rule`, compile their pattern with `regexp.MustCompile`, which panics on one that isn't a Go regular expression. A form's `Rules` method builds its rules on every request.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 func (f *StoreProduct) Rules() validation.Rules {
 	return validation.For(f,
 		rule.Field(&f.SKU,
 			rule.Required,
-			rule.Regex("^[A-Z"),
+			rule.Regex("^[A-Z]"),
 		),
 	)
 }
```

</td>
<td>❌ <code>regexp: Compile(`^[A-Z`): error parsing regexp: missing closing ]: `[A-Z`</code></td>
</tr>
<tr>
<td>

```diff
-rule.Regex(`^(?=.*\d).+$`)
+rule.Regex(`^.*\d.*$`)
```

</td>
<td>❌ <code>regexp: Compile(`^(?=.*\d).+$`): error parsing regexp: invalid or unsupported Perl syntax: `(?=` (Go has no lookarounds: check this with a rule.Func)</code></td>
</tr>
<tr>
<td>

```diff
-rule.NotRegex(`(a)\1`)
+rule.NotRegex(`aa`)
```

</td>
<td>❌ <code>regexp: Compile(`(a)\1`): error parsing regexp: invalid escape sequence: `\1` (Go has no backreferences: check this with a rule.Func)</code></td>
</tr>
<tr>
<td>

```diff
-const letters = "[a-z"
+const letters = "[a-z]"
 rule.Regex("^" + letters + "+$")
```

</td>
<td>❌ <code>regexp: Compile(`^[a-z+$`): error parsing regexp: missing closing ]: `[a-z+$`</code></td>
</tr>
<tr>
<td>

```diff
-rule.When(false, rule.Regex("a**"))
+rule.When(false, rule.Regex("a*"))
```

</td>
<td>❌ <code>regexp: Compile(`a**`): error parsing regexp: invalid nested repetition operator: `**`</code></td>
</tr>
</tbody>
</table>

The report is the whole panic message, at the pattern. Go's [`regexp` syntax](https://pkg.go.dev/regexp/syntax) has no lookarounds and no backreferences, so a pattern copied from PHP or JavaScript may not compile. The report then ends with a hint of the linter's own. A `rule.Func` can check anything, and some patterns need less:

| The pattern has | What to write |
| --- | --- |
| A lookahead that the whole text must match, as `^(?=.*\d)` | A `rule.Regex` for each condition, such as ``rule.Regex(`\d`)`` |
| A negative lookahead at the start, as `^(?!admin)` | ``rule.NotRegex(`^admin`)`` |
| Another lookaround, or a backreference to more than one text | A `rule.Func` |

> [!NOTE]
> Each function compiles its pattern before anything else, so the call panics also in a `rule.When` whose condition is false. The analyzer reports it wherever the call is, also in code that never runs, or that recovers from the panic.

> [!IMPORTANT]
> The analyzer compiles the pattern itself, so the Go version that built `laravelgolint` decides which patterns compile, and the words of the report. The application's Go version decides what the framework does. Build both with the same Go version when a report seems wrong: a later one may accept more patterns.

#### Patterns that no text matches

PHP writes a pattern between delimiters, as in `/^[a-z]+$/`. Go has none, and reads them as characters. No text has a character before its start or after its end, so `rule.Regex` with such a pattern fails for every value, and `rule.NotRegex` passes every text. The framework says only `The slug field format is invalid.`, or nothing.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
-rule.Regex("/^[a-z0-9-]+$/")
+rule.Regex("^[a-z0-9-]+$")
```

</td>
<td>❌ <code>rule.Regex fails for every value, since Go reads the / around `/^[a-z0-9-]+$/` as characters: write `^[a-z0-9-]+$`</code></td>
</tr>
<tr>
<td>

```diff
-rule.NotRegex("/^admin/i")
+rule.NotRegex("(?i)^admin")
```

</td>
<td>⚠️ <code>rule.NotRegex passes every text, since Go reads the / around `/^admin/i` as characters: write `(?i)^admin`</code></td>
</tr>
<tr>
<td>

```diff
-rule.Regex("#^[0-9a-f]{6}$")
+rule.Regex("^#[0-9a-f]{6}$")
```

</td>
<td>❌ <code>rule.Regex fails for every value, since no text matches `#^[0-9a-f]{6}$`, which needs a character before the start or after the end of the text</code></td>
</tr>
</tbody>
</table>

The report is in the linter's own words, at the pattern.

| Question | Answer |
| --- | --- |
| Which patterns are reported | A constant one where every way to match needs a character before `^` or `\A`, or after `$` or `\z`. The analyzer follows each branch and each repeat of the pattern, so one with a branch that can match isn't reported |
| When the report gives the pattern to write | When the pattern is between two of `/`, `#`, `~`, `@`, `%`, or `!`, the flags after it are of `i`, `m`, `s`, `U`, and `u`, a text can match what is inside, and Go reads that as PHP does. With `u`, it doesn't when the pattern has `\w`, `\d`, `\s`, `\b`, their capitals, or a class such as `[:alpha:]`: PHP then takes letters and digits of every script, and Go takes ASCII. In Go, write `\p{L}` for a letter and `\p{Nd}` for a digit |
| Where the pattern to write still differs | PHP's `$` also matches before a line feed at the end of the text, and without `u` PHP reads bytes, so `.` is a part of a character such as `é`. Go's `$` is the end of the text, and its `.` is a character |
| What a field without a value does | The framework doesn't check one that is missing, null, or blank |

#### Dates to compare with

`rule.After`, `rule.AfterOrEqual`, `rule.Before`, `rule.BeforeOrEqual`, and `rule.DateEquals` take a pointer to another field, a `date.Date`, or a `time.Time`. They take no text, as `after:2026-01-01` and `after:starts_on` do in PHP. On any other value they panic when the rule is built, which a form's `Rules` method does on every request.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
-rule.After("2026-01-01")
+rule.After(date.Date{
+	Year:  2026,
+	Month: time.January,
+	Day:   1,
+})
```

</td>
<td>❌ <code>rule.after takes a field pointer, date.Date, or time.Time, not string</code></td>
</tr>
<tr>
<td>

```diff
-rule.DateEquals(nil)
+rule.DateEquals(date.Today(r))
```

</td>
<td>❌ <code>rule.date_equals takes a field pointer, date.Date, or time.Time, not &lt;nil&gt;</code></td>
</tr>
<tr>
<td>

```diff
 rule.BeforeOrEqual(date.Date{
-	Year: 2026, Month: 2, Day: 29,
+	Year: 2026, Month: 2, Day: 28,
 })
```

</td>
<td>❌ <code>rule.before_or_equal requires a valid date.Date (pass &amp;f.Field to compare against another field)</code></td>
</tr>
<tr>
<td>

```diff
-rule.AfterOrEqual(time.Time{})
+rule.AfterOrEqual(time.Now())
```

</td>
<td>❌ <code>rule.after_or_equal requires a non-zero time.Time (pass &amp;f.Field to compare against another field)</code></td>
</tr>
</tbody>
</table>

The report is the framework's panic message, without its `validation: ` prefix, at the value.

| Question | Answer |
| --- | --- |
| Which types are reported | Every type but a pointer, `date.Date`, `time.Time`, and an interface, also when the value is in a variable. A type of your own made from one of them, such as `type Day date.Date`, is another type, and the framework refuses it |
| Which values of the right type are reported | A `date.Date` written with constants that is no day of the calendar, with a year from 1 to 9999, a `time.Time{}`, and a nil pointer such as `(*date.Date)(nil)` |
| What to write for a fixed date | `date.Date{Year: 2026, Month: time.January, Day: 1}`, or a `time.Time` for a field that holds a time |

#### Date layouts

`rule.DateFormat` takes Go's layouts, which write January 2, 2006 at 15:04:05 in the wanted form. Go finds no date or time in a layout of PHP, such as `Y-m-d`, and the rule then accepts that text alone. The user sees `The birthday field must match the format Y-m-d.` for every date. `rule.After` and the like read the field by the same layouts.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
-rule.DateFormat("Y-m-d")
+rule.DateFormat("2006-01-02")
```

</td>
<td>❌ <code>rule.DateFormat accepts only the text `Y-m-d`, since Go finds no date or time in it: write it with January 2, 2006 at 15:04:05, as in `2006-01-02`</code></td>
</tr>
<tr>
<td>

```diff
-rule.DateFormat("DD/MM/YYYY", "DD.MM.YYYY")
+rule.DateFormat("02/01/2006", "02.01.2006")
```

</td>
<td>❌ <code>rule.DateFormat accepts only the text `DD/MM/YYYY` or `DD.MM.YYYY`, since Go finds no date or time in them: write them with January 2, 2006 at 15:04:05, as in `2006-01-02`</code></td>
</tr>
</tbody>
</table>

The report is in the linter's own words, at the call. The analyzer asks Go's `time` package whether a layout has a part of a date or a time. It has no list of the letters of other languages.

| Question | Answer |
| --- | --- |
| Which calls are reported | One whose layouts are all constants, and none has a part of a date or a time |
| Why one good layout is enough | The rule then accepts dates, and the other may be there to accept a word, as in `rule.DateFormat("2006-01-02", "unknown")` |
| What a field without a value does | The framework doesn't check one that is missing, null, or blank |

#### Field pointers

`validation.For` finds the field of each `rule.Field` by its pointer. It panics when the pointer isn't of a field of the form that input can name. The pointer that a rule such as `rule.Same` or `rule.After` takes is found in the same way.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 var form struct {
 	Title  string
-	secret string
+	Secret string
 }
 validation.For(&form,
-	rule.Field(&form.secret, rule.Required),
+	rule.Field(&form.Secret, rule.Required),
 )
```

</td>
<td>❌ <code>field pointer of type *string on struct { Title string; secret string } refers to an unexported or json:"-" field</code></td>
</tr>
<tr>
<td>

```diff
-var form, other struct{ Email string }
+var form struct{ Email string }
 r.ValidateInto(&form,
-	rule.Field(&other.Email, rule.Required),
+	rule.Field(&form.Email, rule.Required),
 )
```

</td>
<td>❌ <code>field pointer of type *string does not point to a field of struct { Email string } (pass pointers to fields of the struct given to validation.For)</code></td>
</tr>
<tr>
<td>

```diff
-var form struct{ Password string }
-var confirmation string
+var form struct{ Password, Confirmation string }
 validation.For(&form,
 	rule.Field(&form.Password,
-		rule.Same(&confirmation),
+		rule.Same(&form.Confirmation),
 	),
 )
```

</td>
<td>❌ <code>field pointer of type *string does not point to a field of struct { Password string } (pass pointers to fields of the struct given to validation.For)</code></td>
</tr>
<tr>
<td>

```diff
+type Address struct{ City string }
+
+func (a *Address) Rules() validation.Rules {
+	return validation.For(a,
+		rule.Field(&a.City, rule.Required),
+	)
+}
+
 var form struct {
-	Address *struct{ City string }
+	Address *Address
 }
-validation.For(&form,
-	rule.Field(&form.Address.City, rule.Required),
-)
+validation.For(&form)
```

</td>
<td>❌ <code>cannot reference a field through pointer field struct { Address *struct { City string } }.Address; define rules on struct { City string } or guard with rule.When (declare that struct as a type, with a Rules method that gives these rules)</code></td>
</tr>
<tr>
<td>

```diff
 var form struct {
-	City string `json:"address.city"`
+	City string `json:"city"`
 }
 validation.For(&form,
 	rule.Field(&form.City, rule.Required),
 )
```

</td>
<td>❌ <code>JSON name "address.city" in struct { City string "json:\"address.city\"" }.address.city contains validation path syntax; use a JSON name without dots or a literal *</code></td>
</tr>
</tbody>
</table>

The report is the framework's panic message, without its `validation: ` prefix, at the pointer. A hint of the linter's own follows one of a pointer field, unless the rules name a variable of the function, such as the form, or the struct can't have a new `Rules` method.

| The pointer is of | The report says that it |
| --- | --- |
| An unexported field, one tagged `json:"-"`, an embedded struct, a field that another of its name hides, the `Value` of a `validation.Sometimes`, or the form itself, unless the next row is about it | refers to an unexported or `json:"-"` field |
| A part of a struct that input gives as text, such as the `Year` of a `date.Date`, or an embedded struct, or the form itself, that starts with such a struct | can't reference a subfield inside a scalar field |
| A field of a struct that a field of the form points to | can't reference a field through a pointer field |
| A field whose name has a dot or is `*`, or a field inside one | has a JSON name with path syntax |
| Another variable, or a part of one | doesn't point to a field of the form |

| Question | Answer |
| --- | --- |
| Which calls are read | `validation.For` and `validation.Validate`, and `ValidateInto`, `ValidateIntoBag`, and `QueryInto` of `web.Request` |
| Which pointers are read | Each one written as `&x.A.B` in the call: a `rule.Field`'s, and that of `rule.Same`, `rule.Different`, `rule.GT`, `rule.GTE`, `rule.LT`, `rule.LTE`, `rule.After`, `rule.AfterOrEqual`, `rule.Before`, `rule.BeforeOrEqual`, and `rule.DateEquals`, also inside a `rule.Each`, a `rule.When`, or a `rule.Message` |
| When another variable is reported | When it can't share memory with the form. Two variables never do. When one of them is a pointer, their types tell: a pointer to a type that the form holds may lead into the form, so it isn't reported |
| What an embedded pointer changes | The framework also looks into the struct that a pointer such as `*Base` leads to. A pointer to a place that such a struct may hold isn't reported, and neither is a `rule.Each` on it |

> [!NOTE]
> When the pointer goes through a field that is nil, as `&form.Address.City` does in a new form, the program panics in Go's words before `validation.For` runs. The advice of the report is the same: define the rules on the struct that the field points to. To do that, give its type a `Rules` method. Validation calls the method when the field isn't nil.

#### `rule.Each` on a field without items

`rule.Each` gives its rules to each item of a slice, an array, or a map with string keys. `validation.For` panics when the field holds anything else. A form's `Rules` method calls `For` on every request.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 var form struct{ Title string }
 validation.For(&form,
-	rule.Field(&form.Title, rule.Each(rule.Max(10))),
+	rule.Field(&form.Title, rule.Max(10)),
 )
```

</td>
<td>❌ <code>rule.Each on struct { Title string }.Title requires a slice, array, or map field, not string</code></td>
</tr>
<tr>
<td>

```diff
 var form struct{ Tags []string }
 r.ValidateInto(&form,
 	rule.Field(&form.Tags,
-		rule.Each(rule.Each(rule.Max(10))),
+		rule.Each(rule.Max(10)),
 	),
 )
```

</td>
<td>❌ <code>rule.Each on struct { Tags []string }.Tags.* requires a slice, array, or map field, not string</code></td>
</tr>
<tr>
<td>

```diff
-var form struct{ Scores map[int]int }
+var form struct{ Scores map[string]int }
 urgent := r.URL.Path == "/urgent"
 r.QueryInto(&form,
 	rule.Field(&form.Scores,
 		rule.When(urgent, rule.Each(rule.Max(10))),
 	),
 )
```

</td>
<td>❌ <code>rule.Each on struct { Scores map[int]int }.Scores requires a slice, array, or map field, not map[int]int (rule.Each takes only a map with string keys, such as map[string]int)</code></td>
</tr>
</tbody>
</table>

The report is the framework's panic message, without its `validation: ` prefix, at the `rule.Each`. It names the form's type, such as `requests.StorePost`, the field as input names it, and the field's type. `.*` in the field's name stands for its items. A hint of the linter's own follows it for a map with other keys. A request can't fill such a map either, since the keys of JSON are strings.

| Question | Answer |
| --- | --- |
| Which calls are read | `validation.For` and `validation.Validate`, and `ValidateInto`, `ValidateIntoBag`, and `QueryInto` of `web.Request` |
| Which rules are read | Each `rule.Each` written in the call: among the rules of a `rule.Field`, or inside a `rule.Each`, a `rule.When`, or a `rule.Message` there |
| Which fields hold items | A slice, an array, and a map with string keys, also behind pointers or in a `validation.Sometimes`. A field of an interface type may hold a list, so it isn't reported |

> [!NOTE]
> A `rule.When` drops its rules when its condition is false, so a `rule.Each` inside panics only on the requests where it is true. The analyzer reports it unless the condition is the constant `false`. In the same way, a call of `web.Request` panics only on a request that is authorized and whose input can be read.

#### A database rule on a list, a map, or a struct

`rule.Exists`, `rule.Unique`, `model.Exists`, and `model.Unique` look for the field's value in a column. They can't compare a list, a map, or a struct with one. The rule then fails for every value, without a query, and the user sees its usual message, such as `The selected name is invalid.`. Nothing says that the rule is on the wrong field.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 var form struct{ TagIDs []int64 }
 validation.For(&form,
-	rule.Field(&form.TagIDs, model.Exists[Tag]()),
+	rule.Field(&form.TagIDs,
+		rule.Each(model.Exists[Tag]()),
+	),
 )
```

</td>
<td>❌ <code>model.Exists on struct { TagIDs []int64 }.TagIDs fails for every value, since it can't compare []int64 with a column: put it in rule.Each</code></td>
</tr>
<tr>
<td>

```diff
 type StoreTags struct {
 	Names []string `json:"names"`
 }

 var form StoreTags
 r.ValidateInto(&form,
-	rule.Field(&form.Names, model.Unique[Tag]()),
+	rule.Field(&form.Names,
+		rule.Each(model.Unique[Tag]("name")),
+	),
 )
```

</td>
<td>❌ <code>model.Unique on requests.StoreTags.names fails for every value, since it can't compare []string with a column: put it in rule.Each, and name the column</code></td>
</tr>
<tr>
<td>

```diff
 type Author struct{ ID int64 }

 var form struct{ Author Author }
 validation.Validate(ctx, &form,
-	rule.Field(&form.Author,
+	rule.Field(&form.Author.ID,
 		rule.Exists("users", "id").Where("active", true),
 	),
 )
```

</td>
<td>❌ <code>rule.Exists on struct { Author requests.Author }.Author fails for every value, since it can't compare a struct with a column: give the rule to a field of requests.Author</code></td>
</tr>
</tbody>
</table>

The framework has no message that tells what is wrong, so the report is in the linter's own words, at the rule. A `rule.Max` for the number of elements goes beside the `rule.Each`.

| Question | Answer |
| --- | --- |
| Which types are reported | A list, a map, and a struct, also behind a pointer or in a `validation.Sometimes`. An empty list fails too. A field that is missing or null has no value, so the rule doesn't run |
| Which types the rules compare | A bool, a number, and a string, also of a named type, a `driver.Valuer`, such as `uuid.UUID` or `date.Date`, and a type that writes and reads text, such as `time.Time`, unless its pointer is a `sql.Scanner` |
| When the report names `rule.Each` | When the rule can compare the elements: those of a list or of a map with string keys. It doesn't for a struct, or for a list of structs: give the rule to a field inside instead. When a pointer or a list holds the struct, do that in a `Rules` method of the struct. It doesn't for bytes either, such as a `[]byte`, a `json.RawMessage`, or a `[32]byte`, since the rule would look for each byte |
| Why `model.Unique` needs a column in a `rule.Each` | Without one, it takes the column from the field's name. An element has none, so the framework panics |
| Which rules are read | One written in the call, where a `rule.Each` is read too. `Where`, `WhereGroup`, `Ignore`, `IgnoreCase`, and `Message` don't change the value that a rule compares |

> [!NOTE]
> `model.Unique[Tag]()` on a field whose name isn't a column of `Tag` panics first, in the framework's words. The report is what the rule does once it names a column.

#### `rule.Distinct` outside `rule.Each`

`rule.Distinct` compares a value with the others that the same `rule.Each` gives it. On the list itself there is only one value, the list, so the rule never fails, and repeats pass. The framework says nothing.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type StorePost struct {
 	Tags []string `json:"tags"`
 }

 var form StorePost
 validation.For(&form,
-	rule.Field(&form.Tags, rule.Max(5), rule.Distinct),
+	rule.Field(&form.Tags,
+		rule.Max(5),
+		rule.Each(rule.Distinct),
+	),
 )
```

</td>
<td>⚠️ <code>rule.Distinct on requests.StorePost.tags never fails, since it compares values only inside rule.Each: put it in rule.Each</code></td>
</tr>
<tr>
<td>

```diff
 type OrderLine struct{ SKU string }

-func (l *OrderLine) Rules() validation.Rules {
-	return validation.For(l,
-		rule.Field(&l.SKU, rule.Distinct),
-	)
-}
-
 type StoreOrder struct{ Lines []OrderLine }
+
+func (f *StoreOrder) Rules() validation.Rules {
+	return validation.For(f,
+		rule.Field(&f.Lines, rule.Func(f.distinct)),
+	)
+}
+
+func (f *StoreOrder) distinct(
+	_ context.Context, field validation.Field,
+) error {
+	seen := map[string]bool{}
+	for _, line := range f.Lines {
+		if seen[line.SKU] {
+			return field.Fail("Two lines have one SKU.")
+		}
+		seen[line.SKU] = true
+	}
+
+	return nil
+}
```

</td>
<td>⚠️ <code>rule.Distinct on requests.OrderLine.SKU never fails, since it compares values only inside rule.Each</code></td>
</tr>
</tbody>
</table>

The report is in the linter's own words, at the rule. It names no fix for a field that isn't a list of plain values, since only the form that holds the other values can compare them.

| Question | Answer |
| --- | --- |
| Which fields are reported | A field of any type, since the rule has one value there whatever it is |
| What of a form inside a list | Its `Rules` method gives the rule to one item at a time, so the items aren't compared with each other. That needs a `rule.Func` on the list |
| When the report names `rule.Each` | When the elements are bools, numbers, strings, or other values that a [database rule](#a-database-rule-on-a-list-a-map-or-a-struct) compares, but not bytes. `rule.Each(rule.Distinct)` also compares structs, lists, and the elements of an `any`, though the report doesn't say so |

#### An upload rule on a list

`rule.File`, `rule.Image`, `rule.Mimes`, and `rule.Extensions` check one upload. A field that is a list never has one: the framework gives the rule a list even when the request has a single file. So the rule fails for every value, and the user sees a message such as `The photos field must be an image.` for photos that are images.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type StoreAlbum struct {
 	Photos []*web.Upload `json:"photos"`
 }

 var form StoreAlbum
 r.ValidateInto(&form,
 	rule.Field(&form.Photos,
 		rule.Required,
-		rule.Image,
+		rule.Each(rule.Image),
 	),
 )
```

</td>
<td>❌ <code>rule.Image on requests.StoreAlbum.photos fails for every value, since it checks one upload, not []*web.Upload: put it in rule.Each</code></td>
</tr>
<tr>
<td>

```diff
-var form struct{ Pair [2]*web.Upload }
+var form struct{ Pair []*web.Upload }
 validation.For(&form,
-	rule.Field(&form.Pair, rule.Mimes("pdf")),
+	rule.Field(&form.Pair,
+		rule.Max(2),
+		rule.Each(rule.Mimes("pdf")),
+	),
 )
```

</td>
<td>❌ <code>rule.Mimes on struct { Pair [2]*web.Upload }.Pair fails for every value, since it checks one upload, not [2]*web.Upload: declare the field as []*web.Upload, and put the rule in rule.Each, beside a rule.Max(2)</code></td>
</tr>
</tbody>
</table>

The report is in the linter's own words, at the rule. To fix it, give the rule to each upload. `rule.Max` counts the uploads of a list, and measures one upload in kilobytes, so it works in both places:

```go
rule.Field(&form.Photos, rule.Max(10), rule.Each(rule.Image, rule.Max(2048)))
```

| Question | Answer |
| --- | --- |
| Which types are reported | A slice, an array, and a map, of any elements, also behind a pointer or in a `validation.Sometimes`. A field that is missing or null has no value, so the rule doesn't run |
| When the report names `rule.Each` | When a request can bind an upload to each element: in a `[]*web.Upload`, and in a map of `*web.Upload` with string keys. A request with a list of uploads for an array, or for a list type of your own, is refused before the rules run, so the report says to declare the field as a `[]*web.Upload`. An array has room for a fixed number of uploads, which a `rule.Max` then checks. Calls of `QueryInto` and `validation.Validate` have no uploads that the rules can read, so it isn't named there |

#### A date rule on another kind of date

A `date.Date` is a day, and a `time.Time` is a moment. A form's fields are filled before its rules run, so the rule for a `time.Time` field gets a `time.Time`, not the text of the request. `rule.Date` reads only days there, and `rule.DateTime` only moments. `rule.After` and the like read both, but never compare one with the other. On the wrong kind of field these rules fail for every value, and the user sees a message such as `The starts at field must be a valid date.` for a date that is valid.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type StoreEvent struct {
 	StartsAt time.Time `json:"starts_at"`
 }

 var form StoreEvent
 r.ValidateInto(&form,
-	rule.Field(&form.StartsAt, rule.Required, rule.Date),
+	rule.Field(&form.StartsAt, rule.Required, rule.DateTime),
 )
```

</td>
<td>❌ <code>rule.Date on requests.StoreEvent.starts_at fails for every value, since it checks a date.Date or text, not time.Time: use rule.DateTime</code></td>
</tr>
<tr>
<td>

```diff
 type StoreLease struct {
-	SignedAt time.Time `json:"signed_at"`
+	SignedAt date.Date `json:"signed_at"`
 	StartsOn date.Date `json:"starts_on"`
 }

 var form StoreLease
 r.ValidateInto(&form,
 	rule.Field(&form.StartsOn,
 		rule.AfterOrEqual(&form.SignedAt),
 	),
 )
```

</td>
<td>❌ <code>rule.AfterOrEqual on requests.StoreLease.starts_on fails for every value, since it can't compare starts_on, a date.Date, with signed_at, a time.Time: make both a date.Date, or both a time.Time</code></td>
</tr>
<tr>
<td>

```diff
 var form struct{ EndsOn date.Date }
 validation.For(&form,
-	rule.Field(&form.EndsOn, rule.After(time.Now())),
+	rule.Field(&form.EndsOn, rule.After(date.Today(r))),
 )
```

</td>
<td>❌ <code>rule.After on struct { EndsOn date.Date }.EndsOn fails for every value, since it can't compare EndsOn, a date.Date, with a time.Time: write date.Of(time.Now()), the day in its time zone</code></td>
</tr>
<tr>
<td>

```diff
 var form struct{ Birthday date.Date }
 validation.For(&form,
 	rule.Field(&form.Birthday,
 		rule.Required,
-		rule.DateFormat("2006-01-02"),
 	),
 )
```

</td>
<td>❌ <code>rule.DateFormat on struct { Birthday date.Date }.Birthday fails for every value, since the field is a date.Date, not text: remove the rule</code></td>
</tr>
<tr>
<td>

```diff
 var form struct{ Holidays []date.Date }
 validation.For(&form,
-	rule.Field(&form.Holidays, rule.TodayOrAfter),
+	rule.Field(&form.Holidays,
+		rule.Each(rule.TodayOrAfter),
+	),
 )
```

</td>
<td>❌ <code>rule.TodayOrAfter on struct { Holidays []date.Date }.Holidays fails for every value, since it checks a date.Date, a time.Time, or text, not []date.Date: put it in rule.Each</code></td>
</tr>
<tr>
<td>

```diff
 var form struct{ EndsOn string }
 validation.For(&form,
 	rule.Field(&form.EndsOn,
 		rule.Date,
-		rule.After(time.Now()),
+		rule.After(date.Today(r)),
 	),
 )
```

</td>
<td>❌ <code>rule.After on struct { EndsOn string }.EndsOn fails for every value that rule.Date passes, since it can't compare a day with a time.Time: write date.Of(time.Now()), the day in its time zone</code></td>
</tr>
<tr>
<td>

```diff
 type StoreShift struct {
-	Day      string
-	StartsAt string
+	StartsAt time.Time
 }

 var form StoreShift
 validation.For(&form,
-	rule.Field(&form.Day, rule.Date),
-	rule.Field(&form.StartsAt,
-		rule.DateFormat("15:04"), rule.After(date.Today(r))),
+	rule.Field(&form.StartsAt, rule.After(time.Now())),
 )
```

</td>
<td>❌ <code>rule.After on requests.StoreShift.StartsAt fails for every value that rule.DateFormat passes, since it can't compare a time of day with a date.Date</code></td>
</tr>
</tbody>
</table>

The report is in the linter's own words, at the rule. To compare a day with a moment, make both of one type. `date.Of` gives the day of a `time.Time` in the time's own zone, so `date.Of(time.Now())` is the server's day. `date.Today(r)` is the day of the application's clock, and `date.TodayIn` that of a user's zone. A request must then write the field in another form: a `date.Date` as `2006-01-02`, and a `time.Time` in RFC 3339. To take a date in a form such as `02/01/2006`, declare the field as a `string`, with `rule.DateFormat`. `rule.After` and the like then read the text by that layout. Your code still has to parse it.

| Question | Answer |
| --- | --- |
| Which fields each rule reads | `rule.Date` a `date.Date`, `rule.DateTime` a `time.Time`, and `rule.DateFormat` neither. `rule.After`, `rule.AfterOrEqual`, `rule.Before`, `rule.BeforeOrEqual`, `rule.DateEquals`, `rule.AfterToday`, `rule.TodayOrAfter`, `rule.BeforeToday`, and `rule.TodayOrBefore` read both. All of them read a `string`, also of a named type. The nine read it by the layouts of the field's own `rule.DateFormat` too, which may give a date and time without an offset, or a time of day. A comparison fails when the two sides aren't of one kind. A pointer or a `validation.Sometimes` counts as the type inside |
| What of a type of your own | `type Stamp time.Time`, or a struct that embeds a `time.Time`, is another type. No date rule reads it |
| Which comparisons are reported | One of a `date.Date` with a `time.Time`, whether the rule is given a field or a value, and one with a field that never holds a date, such as an `int`. A `string` beside a `rule.Date` is a day, and one beside a `rule.DateTime` a moment, so `rule.Date` and `rule.DateTime` on one field are reported too. Beside a `rule.DateFormat`, the layouts say what the text is: `02/01/2006` gives a day, a date and time with an offset gives a moment, and a time of day, a month, or a date and time without an offset can't be compared with a `date.Date` or a `time.Time` at all. With layouts of several kinds, as in `rule.DateFormat("15:04", "2006-01-02")`, the report names no fix, since none is right for each. Two `string` fields can have such texts, so a comparison of those isn't reported. The rules on today's date compare the day of both kinds |
| How to compare a `time.Time` field with a day `d` | By a midnight. For the day itself to pass or fail as a whole, the rule must fit: `rule.AfterOrEqual(d.In(zone))` for from `d` on, `rule.AfterOrEqual(d.AddDays(1).In(zone))` for after `d`, `rule.Before(d.In(zone))` for before `d`, and `rule.Before(d.AddDays(1).In(zone))` for until the end of `d`. For the day `d` alone, give the first and the last of these |
| What a field without a value does | The framework doesn't check one that is missing, null, or blank |
| Whether a `date.Date` or a `time.Time` needs `rule.Date` or `rule.DateTime` | No. The framework refuses any other text before the rules run |

#### A size rule on a field without a size

`rule.Min`, `rule.Max`, `rule.Between`, and `rule.Size` measure a field by its type: a text by its characters, a number by its value, a list or a map by its items, and an upload in kilobytes. A `bool` or a `time.Time` has no size, so the rule fails for every value, and the user sees a message such as `The starts at field must be at least 1 characters.`. To demand one value of a `bool`, use `rule.Accepted` or `rule.Declined`.

`rule.GT`, `rule.GTE`, `rule.LT`, and `rule.LTE` compare the sizes of two fields, which must be measured by the same thing. A text counts by its length, also when it holds a number, so the rule fails for a number and a text.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type StoreEvent struct {
 	Public bool `json:"public"`
 }

 var form StoreEvent
 validation.For(&form,
-	rule.Field(&form.Public, rule.Required, rule.Max(1)),
+	rule.Field(&form.Public, rule.Required),
 )
```

</td>
<td>❌ <code>rule.Max on requests.StoreEvent.public fails for every value, since a bool has no size: remove the rule</code></td>
</tr>
<tr>
<td>

```diff
 type StoreEvent struct {
 	StartsAt time.Time `json:"starts_at"`
 	EndsAt   time.Time `json:"ends_at"`
 }

 var form StoreEvent
 validation.For(&form,
-	rule.Field(&form.EndsAt, rule.GT(&form.StartsAt)),
+	rule.Field(&form.EndsAt, rule.After(&form.StartsAt)),
 )
```

</td>
<td>❌ <code>rule.GT on requests.StoreEvent.ends_at fails for every value, since a time.Time has no size: use rule.After to compare dates</code></td>
</tr>
<tr>
<td>

```diff
 type StoreRoom struct {
 	Guests  int  `json:"guests"`
 	Beds    int  `json:"beds"`
 	Limited bool `json:"limited"`
 }

 var form StoreRoom
 validation.For(&form,
-	rule.Field(&form.Guests, rule.LTE(&form.Limited)),
+	rule.Field(&form.Guests, rule.LTE(&form.Beds)),
 )
```

</td>
<td>❌ <code>rule.LTE on requests.StoreRoom.guests fails for every value, since limited is a bool, which has no size: give it a field that holds a number</code></td>
</tr>
<tr>
<td>

```diff
 type StoreOffer struct {
-	Minimum string `json:"minimum"`
+	Minimum int    `json:"minimum"`
 	Maximum int    `json:"maximum"`
 }

 var form StoreOffer
 validation.For(&form,
 	rule.Field(&form.Maximum, rule.GT(&form.Minimum)),
 )
```

</td>
<td>❌ <code>rule.GT on requests.StoreOffer.maximum fails for every value, since it can't compare the number in maximum with the length of minimum: make minimum a number, such as int, if it holds one</code></td>
</tr>
</tbody>
</table>

The framework has no message that tells what is wrong, so the report is in the linter's own words, at the rule.

| Question | Answer |
| --- | --- |
| Which types have no size | A `bool`, a type made from one, a `time.Time`, a `date.Date`, and any other struct that reads text, such as a `netip.Addr`, but for the two numbers below, also behind a pointer or in a `validation.Sometimes` |
| Which types are measured, and by what | A string by its length, an integer, a float, a `numeric.Decimal`, and a `big.Int` by their value, and a slice, an array, and a map by the number of their items. A `uuid.UUID` is an array, so its size is always 16 |
| Does another rule on the field change that | No. `rule.Integer` or `rule.Numeric` on a `string` leaves it measured by its length. To compare numbers, give the field a number's type |
| When the report names `rule.After` or one of its siblings | Always when `rule.GT` or the like has two fields that are both a `time.Time`, or both a `date.Date`. It is named too for a text that is compared with a date, since these rules read a date in a text. A single date with a `rule.Max` or the like may need no rule, or one of these |
| What a field without a value does | The framework doesn't check one that is missing or null. A `false` is a value |

#### A text rule on a field that isn't text

`rule.Email`, `rule.URL`, `rule.Lowercase`, and the like read a string. `rule.Alpha`, `rule.Regex`, `rule.Digits`, `rule.StartsWith`, and the like read a string or a number. A field's rule is given the value of its Go type, so on a field of another type these rules fail for every value, and the user sees a message such as `The age field must be a valid email address.` `rule.Password` takes a `string` exactly, and refuses a type that is made from one.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type StoreInvite struct {
 	Emails []string `json:"emails"`
 }

 var form StoreInvite
 validation.For(&form,
-	rule.Field(&form.Emails, rule.Email),
+	rule.Field(&form.Emails, rule.Each(rule.Email)),
 )
```

</td>
<td>❌ <code>rule.Email on requests.StoreInvite.emails fails for every value, since it checks text, not []string: put it in rule.Each</code></td>
</tr>
<tr>
<td>

```diff
 type Secret string

 type StoreAccount struct {
-	Password Secret `json:"password"`
+	Password string `json:"password"`
 }

 var form StoreAccount
 validation.For(&form,
 	rule.Field(&form.Password, rule.Required, rule.Password),
 )
```

</td>
<td>❌ <code>rule.Password on requests.StoreAccount.password fails for every value, since it checks only a string, not a requests.Secret: declare Password as string</code></td>
</tr>
</tbody>
</table>

The report is in the linter's own words, at the rule.

| Question | Answer |
| --- | --- |
| Which types are reported | A `bool`, a struct, a slice, an array, and a map, also behind a pointer or in a `validation.Sometimes`. For the rules that read a string only, a number too |
| When the report on `rule.Password` says to declare the field as `string` | Only when the field's type is a named type without methods. A method may have a purpose that a `string` loses, such as a `String` that keeps the password out of the logs. Such a type, a pointer, and a `validation.Sometimes` get the report without a fix |
| What about `rule.Alpha` on a number | It isn't reported. These rules read a number as it was submitted |
| What about `rule.UUID`, `rule.IP`, and `rule.MACAddress` | They aren't reported. They read a value's text as `MarshalText` gives it, so a `netip.Addr` may pass |

#### A list rule on a field without a list

`rule.Contains`, `rule.DoesntContain`, `rule.AllowedKeys`, `rule.RequiredKeys`, and `rule.List` look into a list or a map. On a field that holds one value, such as a `string`, they fail for every value.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type StoreMember struct {
 	Role string `json:"role"`
 }

 var form StoreMember
 validation.For(&form,
-	rule.Field(&form.Role, rule.Contains("admin")),
+	rule.Field(&form.Role, rule.In("admin")),
 )
```

</td>
<td>❌ <code>rule.Contains on requests.StoreMember.role fails for every value, since it checks a list or a map, not string</code></td>
</tr>
</tbody>
</table>

The report is in the linter's own words, at the rule. Which rule you meant depends on the check, such as `rule.In` for a value from a list, so the report names none.

| Question | Answer |
| --- | --- |
| Which types are reported | A bool, a number, a string, a `time.Time`, a `date.Date`, a `numeric.Decimal`, and a `big.Int` |
| What about another struct | It isn't reported. A request may give its rule a map, whose keys `rule.RequiredKeys` reads |

#### A field compared with itself

A comparison such as `rule.Same` takes a pointer to another field. Given the field's own, `rule.Same`, `rule.GTE`, and `rule.LTE` never fail, and neither do `rule.AfterOrEqual`, `rule.BeforeOrEqual`, and `rule.DateEquals` on a date. `rule.Different`, `rule.GT`, `rule.LT`, `rule.After`, and `rule.Before` fail for every value.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type ResetPassword struct {
 	Password string `json:"password"`
 	Confirm  string `json:"confirm"`
 }

 var form ResetPassword
 validation.For(&form,
-	rule.Field(&form.Confirm, rule.Same(&form.Confirm)),
+	rule.Field(&form.Confirm, rule.Same(&form.Password)),
 )
```

</td>
<td>⚠️ <code>rule.Same on requests.ResetPassword.confirm never fails, since it compares the field with itself: give it a pointer to the other field</code></td>
</tr>
</tbody>
</table>

The report is in the linter's own words, at the rule. Inside `rule.Each`, a pointer to the list isn't the item, so it isn't reported.

"Every value" leaves out a float that is a NaN or an infinity. No request can send one, but your code can set one before it calls `validation.Validate`. A NaN isn't equal to itself, so `rule.Same` fails for it, and `rule.Different` passes. `rule.GTE` and `rule.LTE` fail for both. The rule is a mistake all the same, since it never reads the other field.

#### Arguments that no value passes

Some rules can't pass any value for the constants that they are given. The user sees a message such as `The code field must be between 6 and 4 digits.`

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 var form struct{ Code string }
 validation.For(&form,
-	rule.Field(&form.Code, rule.DigitsBetween(6, 4)),
+	rule.Field(&form.Code, rule.DigitsBetween(4, 6)),
 )
```

</td>
<td>❌ <code>rule.DigitsBetween fails for every value, since its min, 6, is more than its max, 4: swap them</code></td>
</tr>
<tr>
<td>

```diff
 var form struct{ Password string }
 validation.For(&form,
-	rule.Field(&form.Password, rule.Password.Max(6)),
+	rule.Field(&form.Password, rule.Password.Max(64)),
 )
```

</td>
<td>❌ <code>rule.Password fails for every value, since it needs at least 8 characters, and Max allows 6: raise Max to 8 or more</code></td>
</tr>
</tbody>
</table>

The report is in the linter's own words, at the rule.

| Rule | What no value passes |
| --- | --- |
| `rule.Between`, `rule.DigitsBetween`, `rule.DecimalBetween` | A minimum above the maximum |
| `rule.Digits`, `rule.MaxDigits`, `rule.DigitsBetween` | Fewer than one digit |
| `rule.Decimal`, `rule.DecimalBetween` | Fewer than zero decimal places |
| `rule.MultipleOf` | Zero |
| `rule.UUIDVersion` | A version below 0 or above 15 |
| `rule.Password` | A `Max` below the `Min`, which is 8 once a method such as `Max` is called without `Min`. The report says to raise the `Max`, since a lower `Min` would accept weaker passwords |

#### A rule's method that validation never calls

A rule of your own may say that it runs on a blank field, with `Implicit() bool`. Validation looks for this method on the value that the rule is given as. A value doesn't have a method with a pointer receiver, so the framework skips the rule on a blank field, without a word.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 var form struct{ Terms string }
 validation.For(&form,
-	rule.Field(&form.Terms, MustAgree{}),
+	rule.Field(&form.Terms, &MustAgree{}),
 )
```

</td>
<td>⚠️ <code>requests.MustAgree is skipped on a blank field, since its Implicit method has a pointer receiver and the rule is a value: give a pointer to the rule</code></td>
</tr>
</tbody>
</table>

The report is in the linter's own words, at the rule. It comes too for an `Implicit` with no parameters and another result, such as `error`, and says how to declare it.

| Question | Answer |
| --- | --- |
| Which `Implicit` methods aren't reported | One that takes a value or gives a rule, one with another result that your package calls itself, also through an interface, and one that does nothing but return `false` |
| What about a `Bail` method | It isn't reported. Validation never runs the check of a rule whose `Bail() bool` gives `true`. It takes the rule as a mark that the others stop at their first failure, as `rule.Bail` is. So a rule whose `Bail` validation doesn't find still checks the field, and with the method it would check nothing. To stop after a failure, remove the method and add `rule.Bail` to the field's rules |
| What about a rule whose `Implicit` and `Bail` both have a pointer receiver | It isn't reported. A pointer to it would turn its check off |

## When it stays silent

### Silent cases of `validationform`

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
type UpdateProfile struct {
	Bio validation.Sometimes[*string] `json:"bio"`
	validation.Sometimes[string] `json:"name"`
}

r.Validate[UpdateProfile]()
```

</td>
<td>Each is the type of a named field. A <code>json</code> tag names an embedded one.</td>
</tr>
<tr>
<td>

```go
type UpdateProfile struct {
	Tags []validation.Sometimes[string]
}

var form any = &UpdateProfile{}
r.BindInto(form)
```

</td>
<td>The call doesn't show the form's type.</td>
</tr>
<tr>
<td>

```go
type Person struct{ Name string }

type StoreUser struct {
	Person
	Name     string
	Nickname string `json:"name"`
}

r.Validate[StoreUser]()
```

</td>
<td>The form's <code>Name</code> hides that of <code>Person</code>, and <code>name</code> is another name.</td>
</tr>
<tr>
<td>

```go
type StoreUser struct {
	Name     string
	FullName string `json:"Name"`
	City     string `json:"address.city"`
}

r.Bind[StoreUser]()
```

</td>
<td>Only a call that validates the form panics on its names. This one leaves out both fields called <code>Name</code>, and says nothing.</td>
</tr>
<tr>
<td>

```go
type Guard struct{}

func (*Guard) Authorize(r *web.Request) error { return nil }

type StoreOrder struct {
	*Guard
	Email string `json:"billing.email"`
}

var form StoreOrder
r.ValidateInto(&form)
```

</td>
<td>The framework first runs the <code>Authorize</code> method of the embedded pointer, and panics in other words when that is nil. The call doesn't show whether it is. <code>webform</code> reports one that does.</td>
</tr>
<tr>
<td>

```go
type UpdateProfile struct {
	Tags []validation.Sometimes[string]
}

func (f *UpdateProfile) Rules() validation.Rules {
	return validation.For(f)
}
```

</td>
<td><code>validation.For</code> doesn't look at the form's type. A call that binds or validates the form is reported.</td>
</tr>
<tr>
<td>

```go
type StorePost struct {
	Title string
}

func (f *StorePost) Rules() []validation.Rule { return nil }

var form StorePost
r.ValidateInto(&form, rule.Field(&form.Title, rule.Required))
```

</td>
<td>The rules in the call take the place of the form's method, which the framework never looks at.</td>
</tr>
<tr>
<td>

```go
type Report struct {
	Title string
}

func (f *Report) Rules() []string { return nil }

(&Report{}).Rules()
```

</td>
<td>No call gives the struct to the framework, so the method may be anything.</td>
</tr>
<tr>
<td>

```go
type Ruled interface{ Rules() validation.Rules }

type StorePost struct{ Ruled }

validation.Validate(ctx, &StorePost{})
```

</td>
<td>Validation can call the method of an embedded interface. A nil one panics later, and the call doesn't show whether it is nil.</td>
</tr>
</tbody>
</table>

| Cases | Fixtures |
| --- | --- |
| Misplaced `Sometimes` | [`sometimes.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/validation/sometimes/sometimes.go), [`once.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/validation/sometimes/once.go), [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/validation/sometimes/unsure.go) |
| `Rules` methods | [`signature`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/validation/signature) |
| Embedded types and structs that read text | [`embed.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/validation/signature/embed/embed.go) |
| JSON names | [`naming.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/validation/naming/naming.go), [`once.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/validation/naming/once.go), [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/validation/naming/unsure.go) |

### Silent cases of `validationrule`

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
rule.Regex(pattern)
```

</td>
<td>The pattern isn't a constant.</td>
</tr>
<tr>
<td>

```go
regex := rule.Regex
regex("^[A-Z")
```

</td>
<td>The call is through a variable, which may hold any function.</td>
</tr>
<tr>
<td>

```go
rule.Regex("^[A-Z]{3")
```

</td>
<td>The pattern compiles. Go reads a <code>{</code> that starts no repetition as the character itself.</td>
</tr>
<tr>
<td>

```go
rule.Regex("/[a-z]+/")
```

</td>
<td>A text with both <code>/</code>, such as <code>/posts/</code>, matches the pattern. The delimiters may be a mistake, or not.</td>
</tr>
<tr>
<td>

```go
rule.Regex("(?m)/^[a-z]+$/")
```

</td>
<td>Under <code>(?m)</code>, <code>^</code> is the start of a line, which may have text before it. Here none can, since the character before is a <code>/</code>, but the analyzer doesn't look at that.</td>
</tr>
<tr>
<td>

```go
var form struct{ StartsOn, EndsOn date.Date }
validation.For(&form,
	rule.Field(&form.EndsOn, rule.After(form.StartsOn)),
)
```

</td>
<td>The value of a variable isn't known. The framework panics when it is zero. To compare the fields, give <code>&amp;form.StartsOn</code>.</td>
</tr>
<tr>
<td>

```go
var launch any = "2026-01-01"
rule.After(launch)
```

</td>
<td>The interface may hold a date.</td>
</tr>
<tr>
<td>

```go
rule.DateFormat("2006-01-02", "unknown")
```

</td>
<td>The rule accepts dates, and one word.</td>
</tr>
<tr>
<td>

```go
rule.DateFormat("Y-m-d 15:04")
```

</td>
<td>Go reads a time in the layout, so the rule accepts a text such as <code>Y-m-d 09:30</code>. The analyzer reports only a layout with no part of a date or a time.</td>
</tr>
<tr>
<td>

```go
var form struct{ Title string }
items := rule.Each(rule.Max(10))
validation.For(&form, rule.Field(&form.Title, items))
```

</td>
<td>The <code>rule.Each</code> isn't written in the call.</td>
</tr>
<tr>
<td>

```go
var form struct{ Title string }
validation.For(&form,
	rule.Field(&form.Title,
		rule.When(false, rule.Each(rule.Max(10))),
	),
)
```

</td>
<td>The condition is a constant that is false, so the framework never sees the rule.</td>
</tr>
<tr>
<td>

```go
var form struct{ TagIDs []int64 }
validation.For(&form,
	rule.Field(&form.TagIDs, rule.Each(model.Exists[Tag]())),
)
```

</td>
<td>The rule looks for each element.</td>
</tr>
<tr>
<td>

```go
var form struct{ Tag any }
validation.For(&form, rule.Field(&form.Tag, model.Exists[Tag]()))
```

</td>
<td>The field may hold a list or a number.</td>
</tr>
<tr>
<td>

```go
type Codes []string

func (c *Codes) Value() (driver.Value, error) { return "", nil }

var form struct{ Codes Codes }
validation.For(&form,
	rule.Field(&form.Codes, rule.Exists("products", "codes")),
)
```

</td>
<td>The type has a method called <code>Value</code>, which may make it a <code>driver.Valuer</code>. Here it doesn't, since only the pointer has the method, and the rule fails for every value.</td>
</tr>
<tr>
<td>

```go
var form struct{ Tags []string }
validation.For(&form,
	rule.Field(&form.Tags, rule.Each(rule.Distinct)),
)
```

</td>
<td>The rule compares the elements.</td>
</tr>
<tr>
<td>

```go
var form struct{ File any }
validation.For(&form, rule.Field(&form.File, rule.Image))
```

</td>
<td>The field may hold one upload.</td>
</tr>
<tr>
<td>

```go
image := rule.Image

var form struct{ Photos []*web.Upload }
validation.For(&form, rule.Field(&form.Photos, image))
```

</td>
<td>The rule isn't written in the call.</td>
</tr>
<tr>
<td>

```go
var form struct {
	StartsAt time.Time
	EndsOn   string
}
validation.For(&form,
	rule.Field(&form.EndsOn, rule.After(&form.StartsAt)),
)
```

</td>
<td>The text may be a date with a time.</td>
</tr>
<tr>
<td>

```go
var form struct{ StartsOn any }
validation.For(&form, rule.Field(&form.StartsOn, rule.Date))
```

</td>
<td>The field may hold text.</td>
</tr>
<tr>
<td>

```go
var form struct{ StartsOn date.Date }
var launch any = time.Now()
validation.For(&form,
	rule.Field(&form.StartsOn, rule.After(launch)),
)
```

</td>
<td>The interface may hold a <code>date.Date</code>.</td>
</tr>
<tr>
<td>

```go
var form struct {
	Limit any
	Count int
}
validation.For(&form,
	rule.Field(&form.Limit, rule.Max(10), rule.GT(&form.Count)),
)
```

</td>
<td>The framework measures the value that the interface holds.</td>
</tr>
<tr>
<td>

```go
type Address struct{ City, Street string }

var form struct{ Shipping Address }
r.ValidateInto(&form, rule.Field(&form.Shipping, rule.Min(1)))
```

</td>
<td>A request gives the rule the struct as a map, and the rule counts its keys. In <code>validation.Validate</code> it fails for every value.</td>
</tr>
<tr>
<td>

```go
type StoreOrder struct {
	Shipping struct{ City string }
}

var form StoreOrder
shipping := &form.Shipping
validation.For(&form,
	rule.Field(&shipping.City, rule.Required),
)
```

</td>
<td>The variable points into the form, so the pointer is right. The analyzer reports no pointer variable whose type the form holds.</td>
</tr>
<tr>
<td>

```go
func rules(form, other *StoreProduct) validation.Rules {
	return validation.For(form,
		rule.Field(&other.SKU, rule.Required),
	)
}
```

</td>
<td>Both may point to one form.</td>
</tr>
<tr>
<td>

```go
var form struct{ Tags []string }
validation.For(&form, rule.Field(&form.Tags[0], rule.Required))
```

</td>
<td>The items of a list may be anywhere in memory. The framework refuses the pointer: give the rules to the items with <code>rule.Each</code>.</td>
</tr>
<tr>
<td>

```go
type StorePage[T any] struct {
	Total int
	Items []T
}

func (f *StorePage[T]) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Total, rule.Each(rule.Max(10))),
	)
}
```

</td>
<td>The message names the form's type, which depends on <code>T</code>. The same goes for a form whose type is declared in a generic function, or in a method of a generic type.</td>
</tr>
<tr>
<td>

```go
var form struct{ Address netip.Addr }
validation.For(&form, rule.Field(&form.Address, rule.IP))
```

</td>
<td>The rule reads the text that the address writes.</td>
</tr>
<tr>
<td>

```go
check := func(low, high int) rule.Check {
	return rule.Between(low, high)
}
_ = check
```

</td>
<td>The arguments aren't constants.</td>
</tr>
<tr>
<td>

```go
var form struct{ Terms string }
var agree validation.Rule = MustAgree{}
validation.For(&form, rule.Field(&form.Terms, agree))
```

</td>
<td>The rule is of an interface type, whose value the analyzer doesn't know.</td>
</tr>
<tr>
<td>

```go
var form struct{ Code string }
validation.For(&form, rule.Field(&form.Code, KnownCode{}))
```

</td>
<td>The <code>Bail</code> of <code>KnownCode</code> has a pointer receiver, so validation doesn't find it, and checks the code. With a pointer, it would never run the check.</td>
</tr>
<tr>
<td>

```go
var form struct{ StartsAt, EndsAt string }
validation.For(&form,
	rule.Field(&form.StartsAt, rule.DateFormat("15:04")),
	rule.Field(&form.EndsAt,
		rule.DateFormat("15:04"), rule.After(&form.StartsAt)),
)
```

</td>
<td>The rule reads both fields by the layout, and compares two times of day. Nor is a rule reported when one of the layouts gives a date that it can compare, or isn't a constant.</td>
</tr>
</tbody>
</table>

| Cases | Fixtures |
| --- | --- |
| Patterns | [`regex.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/validation/regex/regex.go), [`imports.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/validation/regex/imports.go), [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/validation/regex/unsure.go) |
| Patterns that no text matches | [`delimiter.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/validation/delimiter/delimiter.go), [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/validation/delimiter/unsure.go) |
| Dates to compare with | [`moment.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/validation/moment/moment.go), [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/validation/moment/unsure.go) |
| Date layouts | [`layout.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/validation/layout/layout.go), [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/validation/layout/unsure.go) |
| Field pointers | [`pointer.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/validation/pointer/pointer.go), [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/validation/pointer/unsure.go) |
| `rule.Each` | [`each.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/validation/each/each.go), [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/validation/each/unsure.go) |
| Database rules | [`database.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/validation/database/database.go), [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/validation/database/unsure.go) |
| `rule.Distinct` | [`distinct.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/validation/distinct/distinct.go), [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/validation/distinct/unsure.go) |
| Upload rules | [`upload.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/validation/upload/upload.go), [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/validation/upload/unsure.go) |
| Date rules | [`dated.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/validation/dated/dated.go), [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/validation/dated/unsure.go) |
| Size rules | [`size.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/validation/size/size.go), [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/validation/size/unsure.go) |
| Text and list rules | [`untext.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/validation/untext/untext.go), [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/validation/untext/unsure.go) |
| A field compared with itself | [`selfsame.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/validation/selfsame/selfsame.go), [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/validation/selfsame/unsure.go) |
| Arguments that no value passes | [`bounds.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/validation/bounds/bounds.go), [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/validation/bounds/unsure.go) |
| A rule's method | [`custom.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/validation/custom/custom.go), [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/validation/custom/unsure.go) |

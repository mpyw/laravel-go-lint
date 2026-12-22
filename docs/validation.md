# Validation

The `validation` analyzer checks two things in a form: the patterns of its rules, and the places of `validation.Sometimes` in its type. Each mistake panics on every request to the route, and the analyzer reports that panic before the program runs.

## What it reports

### Patterns

`rule.Regex` and `rule.NotRegex`, of `go.laravel.com/validation/rule`, compile their pattern with `regexp.MustCompile`, which panics on one that isn't a Go regular expression. A form's `Rules` method builds its rules on every request.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
func (f *StoreProduct) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SKU,
			rule.Required,
			rule.Regex("^[A-Z"),
		),
	)
}
```

</td>
<td><code>regexp: Compile(`^[A-Z`): error parsing regexp: missing closing ]: `[A-Z`</code></td>
</tr>
<tr>
<td>

```go
rule.Regex(`^(?=.*\d).+$`)
```

</td>
<td><code>regexp: Compile(`^(?=.*\d).+$`): error parsing regexp: invalid or unsupported Perl syntax: `(?=`</code></td>
</tr>
<tr>
<td>

```go
rule.NotRegex(`(a)\1`)
```

</td>
<td><code>regexp: Compile(`(a)\1`): error parsing regexp: invalid escape sequence: `\1`</code></td>
</tr>
<tr>
<td>

```go
const letters = "[a-z"
rule.Regex("^" + letters + "+$")
```

</td>
<td><code>regexp: Compile(`^[a-z+$`): error parsing regexp: missing closing ]: `[a-z+$`</code></td>
</tr>
<tr>
<td>

```go
rule.When(false, rule.Regex("a**"))
```

</td>
<td><code>regexp: Compile(`a**`): error parsing regexp: invalid nested repetition operator: `**`</code></td>
</tr>
</tbody>
</table>

The report is the whole panic message, at the pattern. Go's [`regexp` syntax](https://pkg.go.dev/regexp/syntax) has no lookarounds and no backreferences, so a pattern copied from PHP or JavaScript may not compile.

> [!NOTE]
> Each function compiles its pattern before anything else, so the call panics also in a `rule.When` whose condition is false. The analyzer reports it wherever the call is, also in code that never runs, or that recovers from the panic.

> [!IMPORTANT]
> The analyzer compiles the pattern itself, so the Go version that built `laravelgolint` decides which patterns compile, and the words of the report. The application's Go version decides what the framework does. Build both with the same Go version when a report seems wrong: a later one may accept more patterns.

### Misplaced `Sometimes`

`validation.Sometimes[T]` tells an omitted field from an empty one. It works only as the type of a struct's named field. The framework looks at the type of a form before it reads any input, and panics when a `Sometimes` is anywhere else: in a pointer, a slice, an array, or a map, inside another `Sometimes`, or embedded without a `json` tag. So every request to the route panics.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
type UpdateProfile struct {
	Tags []validation.Sometimes[string] `json:"tags"`
}

r.Validate[UpdateProfile]()
```

</td>
<td><code>validation.Sometimes[string] can only be used as a direct struct field</code></td>
</tr>
<tr>
<td>

```go
type UpdateProfile struct {
	Bio *validation.Sometimes[string] `json:"bio"`
}

r.Bind[UpdateProfile]()
```

</td>
<td><code>validation.Sometimes[string] can only be used as a direct struct field</code></td>
</tr>
<tr>
<td>

```go
type UpdateProfile struct {
	Age validation.Sometimes[validation.Sometimes[int]]
}

var form UpdateProfile
r.QueryInto(&form)
```

</td>
<td><code>validation.Sometimes[int] can only be used as a direct struct field</code></td>
</tr>
<tr>
<td>

```go
type UpdateProfile struct {
	validation.Sometimes[string]
}

var form UpdateProfile
validation.Validate(ctx, &form)
```

</td>
<td><code>validation.Sometimes[string] can only be used as a direct struct field</code></td>
</tr>
</tbody>
</table>

The report is the framework's panic message, without its `validation: ` prefix. In these examples, `r` is a `*web.Request`.

| Question | Answer |
| --- | --- |
| Which calls are read | `Bind`, `BindInto`, `Validate`, `ValidateInto`, `ValidateIn`, `ValidateIntoBag`, `Query`, and `QueryInto` of `web.Request`, and `validation.Validate` |
| Where the report is | At the field, when the package that makes the call declares it. Otherwise at the first call |
| How many reports a mistake gets | One for each package, however many calls bind the form |
| Which mistake is reported when a form has several | The one that the framework panics on, which is the first it meets. The next is reported once that one is fixed |

> [!NOTE]
> Two other panics can come first. Each call that takes a pointer to the form refuses a nil one, in other words. And `validation.Validate` first resolves the field pointers of the rules it is given, and panics on a wrong one.

## When it stays silent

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
rule.Regex("/^x$/")
```

</td>
<td>The pattern compiles, with the <code>/</code> delimiters of PHP as characters, so no text matches it. A check of this is planned.</td>
</tr>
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
type UpdateProfile struct {
	City string `json:"address.city"`
	Tags []validation.Sometimes[string]
}

var form UpdateProfile
validation.Validate(ctx, &form)
```

</td>
<td><code>validation.Validate</code> panics on another problem of the struct first, here the dot in a name. A call of <code>web.Request</code> doesn't look for it, and is reported.</td>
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
</tbody>
</table>

The cases of patterns are in [`regex.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/validation/regex/regex.go), [`imports.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/validation/regex/imports.go), and [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/validation/regex/unsure.go). Those of `Sometimes` are in [`sometimes.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/validation/sometimes/sometimes.go), [`once.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/validation/sometimes/once.go), and [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/validation/sometimes/unsure.go).

## How it is checked

| Check | What it shows |
| --- | --- |
| [Fixtures](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/validation) | The oracle runs each case of [`regex.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/validation/regex/regex.go), [`imports.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/validation/regex/imports.go), and [`sometimes.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/validation/sometimes/sometimes.go) against the framework. Each report must be the panic, word for word, and a case without a report must not panic. |
| [Random forms](https://github.com/mpyw/laravel-go-lint/blob/main/internal/validation/form/oracle_test.go) | Forms made at random are given to the framework, which must panic on the `Sometimes` that the analyzer finds, and on none when it finds none. |
| [Lean proofs](https://github.com/mpyw/laravel-go-lint/blob/main/proof/LaravelGoLint/Validation/Walk.lean) | A report is the framework's first panic. A form that a binding call accepts has no misplaced `Sometimes` at any depth. |
| [Controls](https://github.com/mpyw/laravel-go-lint/blob/main/scripts/controls.sh) | Each check above fails when a known bug is put in. |

The invariants are in [`INVARIANTS.md`](https://github.com/mpyw/laravel-go-lint/blob/main/proof/INVARIANTS.md), family K.

## What is still planned

- A field pointer that is not a JSON-visible field of the `For` target
- `rule.Each` on a field that is not a slice, array, or string-keyed map
- A `Rules` method with a signature the validator can't call
- A pattern with the delimiters of PHP, such as `"/^x$/"`

The plan is in [mpyw/laravel-go-lint#5](https://github.com/mpyw/laravel-go-lint/issues/5), which lists every planned check, in order of value.

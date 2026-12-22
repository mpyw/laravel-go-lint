# Validation

The `validation` analyzer checks the patterns of `rule.Regex` and `rule.NotRegex`, of `go.laravel.com/validation/rule`. Both compile their pattern with `regexp.MustCompile`, which panics on one that isn't a Go regular expression. A form's `Rules` method builds its rules on every request, so every request to the route panics. The analyzer reports that panic before the program runs, word for word.

## What it reports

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
</tbody>
</table>

The cases are in [`regex.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/validation/regex/regex.go), [`imports.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/validation/regex/imports.go), and [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/validation/regex/unsure.go).

## How it is checked

| Check | What it shows |
| --- | --- |
| [Fixtures](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/validation) | The oracle runs each case of [`regex.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/validation/regex/regex.go) and [`imports.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/validation/regex/imports.go) against the framework. Each report must be the panic, word for word, and a case without a report must not panic. |
| [Controls](https://github.com/mpyw/laravel-go-lint/blob/main/scripts/controls.sh) | Each check above fails when a known bug is put in. |

The invariants are in [`INVARIANTS.md`](https://github.com/mpyw/laravel-go-lint/blob/main/proof/INVARIANTS.md), family V.

## What is still planned

- A field pointer that is not a JSON-visible field of the `For` target
- `rule.Each` on a field that is not a slice, array, or string-keyed map
- `validation.Sometimes[T]` anywhere but a direct named struct field
- A `Rules` method with a signature the validator can't call
- A pattern with the delimiters of PHP, such as `"/^x$/"`

The plan is in [mpyw/laravel-go-lint#5](https://github.com/mpyw/laravel-go-lint/issues/5), which lists every planned check, in order of value.

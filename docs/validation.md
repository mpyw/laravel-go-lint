# Validation

> [!NOTE]
> Coming soon. The plan is in [mpyw/laravel-go-lint#5](https://github.com/mpyw/laravel-go-lint/issues/5).

## What it will check

- A field pointer that is not a JSON-visible field of the `For` target
- `rule.Each` on a field that is not a slice, array, or string-keyed map
- `rule.Regex` or `rule.NotRegex` with a constant pattern that does not compile
- `validation.Sometimes[T]` anywhere but a direct named struct field
- A `Rules` method with a signature the validator can't call

The issue lists every planned check, in order of value.

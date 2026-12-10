# Web requests and responses

> [!NOTE]
> Coming soon. The plan is in [mpyw/laravel-go-lint#8](https://github.com/mpyw/laravel-go-lint/issues/8).

## What it will check

- An `Authorize` method that Laravel would ignore or can't call
- A `Bind`, `Validate`, or `Query` destination that is not a non-nil pointer
- A transform tag that is unknown or in the wrong place
- A field type that a bound form can't hold
- Two fields with one JSON name at the same depth in a form

The issue lists every planned check, in order of value.

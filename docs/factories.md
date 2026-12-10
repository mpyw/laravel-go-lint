# Factories

> [!NOTE]
> Coming soon. The plan is in [mpyw/laravel-go-lint#9](https://github.com/mpyw/laravel-go-lint/issues/9).

## What it will check

- Factory relationship methods given a bad relationship name, kind, or model
- `For` or `Recycle` given a value that isn't a stored model, or a parent factory of the wrong model
- `InsertMany` on a factory with `Has`, `Attach`, or a `For` that would create a parent
- Faker calls with constant arguments that always panic

The issue lists every planned check, in order of value.

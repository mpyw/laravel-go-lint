# Application, config and console

> [!NOTE]
> Coming soon. The plan is in [mpyw/laravel-go-lint#11](https://github.com/mpyw/laravel-go-lint/issues/11).

## What it will check

- `ServicesOf[T]` for a type that nothing registers
- A checked feature flag that is not registered
- A prompt whose `Default`, `Defaults`, or `Validate` type differs from its answer type
- Background work that uses `r` or the outer ctx instead of the ctx it receives
- An optional command method with the wrong signature, which Laravel ignores

The issue lists every planned check, in order of value.

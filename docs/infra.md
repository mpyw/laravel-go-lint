# Storage, cache and HTTP client

> [!NOTE]
> Coming soon. The plan is in [mpyw/laravel-go-lint#3](https://github.com/mpyw/laravel-go-lint/issues/3).

## What it will check

- A storage path that `clean` rejects
- `numeric.MustParse` with a constant that isn't a decimal
- A cache lock with a constant lifetime that is not positive
- Acquiring a lock from `RestoreLock`
- An `httpclient` chain that breaks a client rule

The issue lists every planned check, in order of value.

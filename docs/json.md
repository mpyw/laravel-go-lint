# JSON values

> [!NOTE]
> Coming soon. The plan is in [mpyw/laravel-go-lint#15](https://github.com/mpyw/laravel-go-lint/issues/15).

## What it will check

- A job or callback type that `encoding/json/v2` can't encode
- A workflow, step, output, or resume value that can't encode
- A non-empty interface field set to a value the decode can't restore
- A queued message value that can't encode
- A cache, HTTP, response, session, crypt, db, or feature value that can't encode

The issue lists every planned check, in order of value.

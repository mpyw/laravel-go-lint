# Routes

> [!NOTE]
> Coming soon. The plan is in [mpyw/laravel-go-lint#7](https://github.com/mpyw/laravel-go-lint/issues/7).

## What it will check

- The dropped result of a builder that returns a copy
- Route parameters not given as name/value pairs
- Route path syntax that is not valid
- Two routes that conflict in `http.ServeMux`
- A route name used twice
- A route name or parameter that the route table lacks

The issue lists every planned check, in order of value.

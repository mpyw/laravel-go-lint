# Application context

> [!NOTE]
> Coming soon. The plan is in [mpyw/laravel-go-lint#14](https://github.com/mpyw/laravel-go-lint/issues/14).

## What it will check

- A framework function given a ctx with no application, such as `context.Background()`
- A method on an unbound receiver given such a ctx
- The function from `laravel.Once` or `OnceFor` called with such a ctx

The issue lists every planned check, in order of value.

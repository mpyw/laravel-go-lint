# Queues and workflows

> [!NOTE]
> Coming soon. The plan is in [mpyw/laravel-go-lint#12](https://github.com/mpyw/laravel-go-lint/issues/12).

## What it will check

- A dispatched job type with no valid `Handle` in its method set
- A listed job type that fails `define`
- A workflow type with no valid `Handle`, or a bad `Failed`
- A workflow that reaches one step, sleep, wait, or inbox name twice
- An optional method with a pointer receiver on a type used as a value, which the framework never calls

The issue lists every planned check, in order of value.

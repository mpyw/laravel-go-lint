# Scheduling, ticks, tasks and processes

> [!NOTE]
> Coming soon. The plan is in [mpyw/laravel-go-lint#13](https://github.com/mpyw/laravel-go-lint/issues/13).

## What it will check

- A cron expression, time of day, or numeric frequency the scheduler can't parse
- A task configured in a way `Check` rejects
- A `laravel.Tick` literal that `checkTicks` rejects
- `task.Map` or `task.Each` with a constant limit below 1, or `task.First` with no functions
- `process.Run` or `Start` given a whole command line as the program

The issue lists every planned check, in order of value.

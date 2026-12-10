# Database

> [!NOTE]
> Coming soon. The plan is in [mpyw/laravel-go-lint#10](https://github.com/mpyw/laravel-go-lint/issues/10).

## What it will check

- Operators that the query builder refuses
- `WhereIn`, `WhereNotIn`, or `db.In` given a value that isn't a slice
- Scan destinations that aren't pointers
- An update or delete on a query with joins, groups, an order, or a limit
- Problems in the migration list

The issue lists every planned check, in order of value.

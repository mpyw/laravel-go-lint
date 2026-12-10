# Search

> [!NOTE]
> Coming soon. The plan is in [mpyw/laravel-go-lint#2](https://github.com/mpyw/laravel-go-lint/issues/2).

## What it will check

- A `search` tag that is not valid
- A builder that filters or sorts on a column not tagged for it
- `Searchable` that lists a pointer or a value that is not a struct
- A hook method with the wrong signature
- A tag on a field that is not a column, or on a model that has a `SearchDocument`

The issue lists every planned check, in order of value.

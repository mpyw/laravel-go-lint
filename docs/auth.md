# Authentication and authorization

> [!NOTE]
> Coming soon. The plan is in [mpyw/laravel-go-lint#6](https://github.com/mpyw/laravel-go-lint/issues/6).

## What it will check

- An auth user type that isn't `auth.Authenticatable`
- `auth.Session[U]` where there is no session
- `Authenticate`, `RedirectIfAuthenticated`, or `RequireVerifiedEmail` before any guard
- `RequireVerifiedEmail` when no guarded user type implements `auth.MustVerifyEmail`
- Auth read with a user type that no guard logs in

The issue lists every planned check, in order of value.

// Package facts is the methods that the facts of credential are read from.
package facts

import (
	"strconv"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"example.com/app/auth/password/models"
)

type direct struct{ password string }

func (u direct) AuthPassword() string { return (u.password) }

type checked struct{ token *string }

func (u checked) AuthRememberToken() string {
	if u.token != nil {
		return *u.token
	}

	return ""
}

type other struct {
	password string
	token    *string
	inner    direct
}

var fallback = "x"

func (other) AuthPassword() string { return fallback }

func (u other) AuthRememberToken() string {
	if len(u.password) > 0 {
		return *u.token
	}

	return ""
}

type nested struct{ other }

func (u nested) AuthPassword() string { return u.inner.password }

func (u nested) AuthRememberToken() string {
	if u.password != "" {
		return u.password
	}

	return ""
}

type looped struct{ token *string }

func (u looped) AuthPassword() string {
	for {
		return ""
	}
}

func (u looped) AuthRememberToken() string {
	if t := u.token; t != nil {
		return *t
	}

	return ""
}

type converted struct{ id int64 }

func (u converted) AuthPassword() string { return strconv.FormatInt(u.id, 10) }

func (u converted) AuthRememberToken() string {
	if u.id == 0 {
		return ""
	}

	return "x"
}

type mismatched struct{ token, other *string }

func (u mismatched) AuthRememberToken() string {
	if u.token == nil {
		return ""
	}

	return *u.other
}

type unpointed struct{ token *string }

func (u unpointed) AuthRememberToken() string {
	if u.token == nil {
		return ""
	}

	return fallback
}

type long struct{ password string }

func (u long) AuthPassword() string {
	password := u.password
	password += ""

	return password
}

type pointer struct{ password string }

func (u *pointer) AuthPassword() string { return u.password }

type filled struct {
	Name, Email, Password string
	list                  []string
}

func (f *filled) Fill() {
	for f.Name, f.Email = range map[string]string{} {
	}
	for range f.list {
	}
}

type reset struct{ Name, Email, Password string }

func (f *reset) Reset() { *f = reset{} }

type read struct{ Name, Email, Password string }

func (f *read) Length() int { return len(f.Password) }

type ruled struct{ Name, Email, Password string }

func (f *ruled) Rules() []*string {
	return rules(f, &f.Password)
}

func rules(_ *ruled, fields ...*string) []*string { return fields }

// The next forms have rules.

type required struct{ Name, Email, Password string }

func (f *required) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required.Message("no name"), rule.Max(255)),
		rule.Field[string](&f.Email, rule.Required, model.Unique[models.User]("email")),
		rule.Field(&f.Password, rule.Min(8)),
	)
}

type panicking struct{ Name string }

func (f *panicking) Rules() validation.Rules { panic(f.Name) }

type looping struct{ Name string }

func (f *looping) Rules() validation.Rules {
	fields := rule.Field(&f.Name, rule.Required)

	return validation.For(f, fields)
}

type logins struct{ user, spare login }

type login struct{ Name, Email, Password string }

func (l *login) clear() { l.Password = "" }

func (l *logins) Clear() {
	l.user.clear()
	l.spare.Name = ""
}

type cleared struct{ Name, Email, Password string }

func (c *cleared) empty() { c.Name = "" }

func (c *cleared) Clear() { c.empty() }

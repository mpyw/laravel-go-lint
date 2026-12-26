// Package keyed holds the values of the cache that are stored for every visitor.
package keyed

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/cache"
	"go.laravel.com/web"
)

// A User is signed in.
type User struct {
	ID    int64
	Name  string
	Owner bool
}

func (u User) AuthIdentifier() string    { return strconv.FormatInt(u.ID, 10) }
func (u User) AuthPassword() string      { return "" }
func (u User) AuthRememberToken() string { return "" }

// A Report counts for everyone, and names who made it.
type Report struct {
	Total int
	By    string
}

var (
	key   = "dashboard"
	none  = 0
	named = func(ctx context.Context) (string, error) { return auth.ID(ctx), nil }
)

// Own is a cache of the application, which may have a prefix for each user.
var Own = cache.New(cache.NewMemoryStore(), "own:")

// statsOf is the statistics of one user.
func statsOf(_ context.Context, id string) (string, error) { return "stats of " + id, nil }

func statsNow(_ context.Context, id string) string { return "stats of " + id }

// titled is the name of a user on a page.
func titled(user *User) string { return "The " + user.Name }

// all is what everyone may see.
func all(context.Context) (string, error) { return "all", nil }

var errGuest = errors.New("guest")

// Cases store one visitor's value for all. Each gives the value.
var Cases = []func(r *web.Request) (string, error){
	func(r *web.Request) (string, error) {
		return cache.Remember(r, "dashboard", time.Hour, func(ctx context.Context) (string, error) { // want `every user sees the value of the first user, since the function reads auth\.ID and the key is "dashboard" for all: write "dashboard:"\+auth\.ID\(r\)$`
			return statsOf(ctx, auth.ID(ctx))
		})
	},
	func(r *web.Request) (string, error) {
		return cache.Flexible(r, "me:", time.Minute, time.Hour, func(ctx context.Context) (string, error) { // want `every user sees the value of the first user, since the function reads auth\.User and the key is "me:" for all: write "me:"\+auth\.ID\(r\)$`
			user := auth.User[User](ctx)
			return user.Name, nil
		})
	},
	func(r *web.Request) (string, error) {
		id := auth.ID(r)
		return cache.Use("memory").Remember(r, "profile", time.Hour, func(ctx context.Context) (string, error) { // want `every user sees the value of the first user, since the function reads auth\.ID and the key is "profile" for all: write "profile:"\+auth\.ID\(r\)`
			value, err := statsOf(ctx, id)
			return value, err
		})
	},
	func(r *web.Request) (string, error) {
		return cache.Memo().Remember[string](r, "memo", time.Hour, func(ctx context.Context) (value string, err error) { // want `every user sees the value of the first user, since the function reads r\.User and the key is "memo" for all: write "memo:"\+auth\.ID\(r\)`
			value = r.User[User]().Name
			return
		})
	},
	func(r *web.Request) (string, error) {
		return cache.From(r).Memo().Remember(r, "cart", time.Hour, func(context.Context) (string, error) { // want `every visitor sees the value of the first visitor, since the function reads r\.Session\(\) and the key is "cart" for all: put what it reads into the key$`
			cart, _ := r.Session().Get("cart").(string)
			return "cart of " + cart, nil
		})
	},
	func(r *web.Request) (string, error) {
		session := r.Session()
		var locale = session.ValueOr("locale", "en")
		return cache.Remember(r, "greeting", time.Hour, func(context.Context) (string, error) { // want `every visitor sees the value of the first visitor, since the function reads r\.Session\(\) and the key is "greeting" for all: put what it reads into the key`
			return "hello in " + locale, nil
		})
	},
	func(r *web.Request) (string, error) {
		return cache.Remember(r, "role", time.Hour, func(ctx context.Context) (string, error) { // want `every user sees the value of the first user, since the function reads auth\.User and the key is "role" for all: write "role:"\+auth\.ID\(r\)`
			owner := auth.User[User](ctx).Owner == true
			if owner {
				return "owner", nil
			}
			return strings.Repeat("-", len(auth.User[User](ctx).Name)), nil
		})
	},
}

// Ranged store what a loop reads of one visitor.
var Ranged = []func(r *web.Request) (string, error){
	func(r *web.Request) (string, error) {
		return cache.Remember(r, "roles", time.Hour, func(ctx context.Context) (string, error) { // want `every user sees the value of the first user, since the function reads auth\.User and the key is "roles" for all: write "roles:"\+auth\.ID\(r\)`
			var all, letter string
			for _, c := range auth.User[User](ctx).Name {
				letter = string(c)
				all += letter
			}
			return all, nil
		})
	},
}

// Made store what is made of one visitor beside what isn't.
var Made = []func(r *web.Request) (string, error){
	func(r *web.Request) (string, error) {
		report, err := cache.Remember(r, "page", time.Hour, func(ctx context.Context) (Report, error) { // want `every user sees the value of the first user, since the function reads auth\.ID and the key is "page" for all: write "page:"\+auth\.ID\(r\)`
			of, err := statsOf(ctx, auth.ID(ctx))
			return Report{Total: 3, By: of}, err
		})
		return report.By, err
	},
	func(r *web.Request) (string, error) {
		report, err := cache.Remember(r, "whole", time.Hour, func(ctx context.Context) (Report, error) { // want `every user sees the value of the first user, since the function reads auth\.User and the key is "whole" for all: write "whole:"\+auth\.ID\(r\)`
			user := auth.User[User](ctx)
			return Report{Total: int(user.ID), By: user.Name}, nil
		})
		return report.By, err
	},
	func(r *web.Request) (string, error) {
		names, err := cache.Remember(r, "list", time.Hour, func(ctx context.Context) ([]string, error) { // want `every user sees the value of the first user, since the function reads auth\.ID and the key is "list" for all: write "list:"\+auth\.ID\(r\)`
			return []string{"all", auth.ID(ctx)}, nil
		})
		return strings.Join(names, " "), err
	},
	func(r *web.Request) (string, error) {
		report, err := cache.Remember(r, "basket", time.Hour, func(context.Context) (map[string]any, error) { // want `every visitor sees the value of the first visitor, since the function reads r\.Session\(\) and the key is "basket" for all: put what it reads into the key`
			return map[string]any{"total": 3, "items": r.Session().Get("cart")}, nil
		})
		items, _ := report["items"].(string)
		return items, err
	},
	func(r *web.Request) (string, error) {
		report, err := cache.Remember(r, "token", time.Hour, func(context.Context) (Report, error) { // want `every visitor sees the value of the first visitor, since the function reads r\.Session\(\) and the key is "token" for all: put what it reads into the key`
			return Report{Total: 3, By: r.Session().Token()}, nil
		})
		return report.By, err
	},
	func(r *web.Request) (string, error) {
		report, err := cache.Remember(r, "literal", time.Hour, func(ctx context.Context) (Report, error) { // want `every user sees the value of the first user, since the function reads auth\.ID and the key is "literal" for all: write "literal:"\+auth\.ID\(r\)`
			return Report{Total: 3, By: statsNow(ctx, auth.ID(ctx))}, nil
		})
		return report.By, err
	},
	func(r *web.Request) (string, error) {
		long, err := cache.Remember(r, "long", time.Hour, func(ctx context.Context) (bool, error) { // want `every user sees the value of the first user, since the function reads auth\.User and the key is "long" for all: write "long:"\+auth\.ID\(r\)`
			return len(auth.User[User](ctx).Name) > 3, nil
		})
		return strconv.FormatBool(long), err
	},
}

// Same are values that are the same for every visitor, but for who made one.
var Same = []func(r *web.Request) (string, error){
	func(r *web.Request) (string, error) {
		report, err := cache.Remember(r, "made", time.Hour, func(ctx context.Context) (Report, error) {
			return Report{Total: 3, By: auth.ID(ctx)}, nil
		})
		return strconv.Itoa(report.Total), err
	},
	func(r *web.Request) (string, error) {
		report, err := cache.Remember(r, "joined", time.Hour, func(ctx context.Context) (Report, error) {
			return Report{Total: 3, By: "made by " + auth.ID(ctx)}, nil
		})
		return strconv.Itoa(report.Total), err
	},
	func(r *web.Request) (string, error) {
		report, err := cache.Remember(r, "pointed", time.Hour, func(ctx context.Context) (*Report, error) {
			user := auth.User[User](ctx)
			made := &Report{3, strings.TrimSpace(strconv.FormatInt(int64((*user).ID), 10))}
			return made, nil
		})
		return strconv.Itoa(report.Total), err
	},
	func(r *web.Request) (string, error) {
		report, err := cache.Remember(r, "mapped", time.Hour, func(ctx context.Context) (map[string]any, error) {
			return map[string]any{"total": 3, "by": auth.User[User](ctx).AuthIdentifier()}, nil
		})
		return fmt.Sprint(report["total"]), err
	},
	func(r *web.Request) (string, error) {
		report, err := cache.Remember(r, "titled", time.Hour, func(ctx context.Context) (Report, error) {
			return Report{Total: 3, By: titled(auth.User[User](ctx))}, nil
		})
		return strconv.Itoa(report.Total), err
	},
	// The variable gets the user after the call.
	func(r *web.Request) (string, error) {
		who := "all"
		value, err := cache.Remember(r, "before", time.Hour, func(context.Context) (string, error) {
			return who, nil
		})
		who = auth.ID(r)
		_ = who
		return value, err
	},
	func(r *web.Request) (string, error) {
		value, err := cache.Remember(r, "length", time.Hour, func(ctx context.Context) (bool, error) {
			id := auth.ID(ctx)
			n := len(id)
			return n > none && len(id) > 0 && 0 < len(id) && len(id) >= 1 && 1 <= len(id) && !(len(id) == 0), nil
		})
		return strconv.FormatBool(value), err
	},
}

// Right are values that are the same for every visitor, or that have a key for each.
var Right = []func(r *web.Request) (string, error){
	func(r *web.Request) (string, error) {
		return cache.Remember(r, "dashboard:"+auth.ID(r), time.Hour, func(ctx context.Context) (string, error) {
			return statsOf(ctx, auth.ID(ctx))
		})
	},
	func(r *web.Request) (string, error) {
		return cache.Remember(r, "all", time.Hour, all)
	},
	func(r *web.Request) (string, error) {
		return cache.Remember(r, "all", time.Hour, func(ctx context.Context) (string, error) {
			return all(ctx)
		})
	},
	// The user is only asked for.
	func(r *web.Request) (string, error) {
		return cache.Remember(r, "guarded", time.Hour, func(ctx context.Context) (string, error) {
			if auth.ID(ctx) == "" {
				return "", errGuest
			}
			user := auth.User[User](ctx)
			if user == nil || !user.Owner {
				return "", errGuest
			}
			return all(ctx)
		})
	},
	func(r *web.Request) (string, error) {
		return cache.Remember(r, "signed", time.Hour, func(ctx context.Context) (string, error) {
			signed := auth.ID(ctx) != ""
			_ = auth.Authenticated(ctx)
			if signed {
				return all(ctx)
			}
			return "", auth.Authenticated(ctx)
		})
	},
	// Behind the login, whether anyone is signed in is the same for all.
	func(r *web.Request) (string, error) {
		return cache.Remember(r, "open", time.Hour, func(ctx context.Context) (string, error) {
			return strconv.FormatBool(auth.ID(ctx) != "" && auth.Check(ctx)), nil
		})
	},
	// The key is for the visitors that the condition lets through.
	func(r *web.Request) (string, error) {
		if auth.ID(r) == "1" {
			return cache.Remember(r, "owner", time.Hour, func(ctx context.Context) (string, error) {
				return statsOf(ctx, auth.ID(ctx))
			})
		}
		switch auth.ID(r) {
		case "2":
			return cache.Remember(r, "second", time.Hour, func(ctx context.Context) (string, error) {
				return statsOf(ctx, auth.ID(ctx))
			})
		}
		switch {
		case r.User[User]() == nil:
			return cache.Remember(r, "guest", time.Hour, func(ctx context.Context) (string, error) {
				return statsOf(ctx, auth.ID(ctx))
			})
		}
		return "", nil
	},
	// Only one visitor gets past the guard.
	func(r *web.Request) (string, error) {
		if auth.ID(r) != "1" {
			return "", nil
		}
		return cache.Remember(r, "guarded", time.Hour, func(ctx context.Context) (string, error) {
			return statsOf(ctx, auth.ID(ctx))
		})
	},
	// The guard is a function of the application.
	func(r *web.Request) (string, error) {
		switch {
		case !owns(r):
			return "", nil
		}
		return cache.Remember(r, "switched", time.Hour, func(ctx context.Context) (string, error) {
			return statsOf(ctx, auth.ID(ctx))
		})
	},
	func(r *web.Request) (string, error) {
		if !owns(r) {
			return "", nil
		}
		return cache.Remember(r, "called", time.Hour, func(ctx context.Context) (string, error) {
			return statsOf(ctx, auth.ID(ctx))
		})
	},
	func(r *web.Request) (string, error) {
		if owns(r) {
			return cache.Remember(r, "theirs", time.Hour, func(ctx context.Context) (string, error) {
				return statsOf(ctx, auth.ID(ctx))
			})
		}
		return "", nil
	},
	func(r *web.Request) (string, error) {
		for _, other := range []bool{owns(r)} {
			if other {
				return "", nil
			}
		}
		return cache.Remember(r, "looped", time.Hour, func(ctx context.Context) (string, error) {
			return statsOf(ctx, auth.ID(ctx))
		})
	},
	// A cache of the application's own, and one that a variable holds.
	func(r *web.Request) (string, error) {
		return cache.New(cache.NewMemoryStore(), auth.ID(r)).Memo().Remember(r, "memoized", time.Hour, func(ctx context.Context) (string, error) {
			return auth.ID(ctx), nil
		})
	},
	func(r *web.Request) (string, error) {
		return Own.Remember(r, "mine", time.Hour, func(ctx context.Context) (string, error) {
			return auth.ID(ctx), nil
		})
	},
	func(r *web.Request) (string, error) {
		store := cache.Use("memory")
		return store.Remember(r, "stored", time.Hour, func(ctx context.Context) (string, error) {
			return auth.ID(ctx), nil
		})
	},
	// Nothing is stored.
	func(r *web.Request) (string, error) {
		return cache.Remember(r, "none", 0, func(ctx context.Context) (string, error) {
			return auth.ID(ctx), nil
		})
	},
	// The key isn't known, and nor is what a function given by name reads.
	func(r *web.Request) (string, error) {
		return cache.Remember(r, key, time.Hour, func(ctx context.Context) (string, error) {
			return auth.ID(ctx), nil
		})
	},
	func(r *web.Request) (string, error) {
		return cache.Remember(r, "named", time.Hour, named)
	},
	// The value of a function inside is another's.
	func(r *web.Request) (string, error) {
		return cache.Remember(r, "inner", time.Hour, func(ctx context.Context) (string, error) {
			who := func() string { return auth.ID(ctx) }
			_ = who
			return all(ctx)
		})
	},
}

func owns(r *web.Request) bool { return auth.ID(r) == "1" }

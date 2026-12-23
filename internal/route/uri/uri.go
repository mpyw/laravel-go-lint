// Package uri tells whether go.laravel.com/routing can read a route's path,
// and why not, in the framework's words.
//
// Its declarations but for [Problem] are the framework's own, taken from
// internal/routepattern/routepattern.go and routing/pattern.go of
// go.laravel.com v0.5.0 (MIT License, Copyright (c) Laravel Holdings Inc.).
// TestTheParserIsTheFrameworks compares each with the framework's source, so
// change one only when the framework does. proof/LaravelGoLint/Route/Path.lean
// is a port of them.
package uri

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Problem is why the framework rejects a route whose path is parts, each
// prefix of its router and then its own path, or "" when the framework can
// read the path. A route can have other problems, such as a conflict with
// another route.
//
// The router may have a prefix before parts that the caller can't see. A
// path with a problem has one after any prefix. It is the same one unless
// the prefix has a problem of its own, holds an optional parameter or a
// {path...}, which nothing may follow, or a parameter that parts name too.
func Problem(parts ...string) string {
	uri := "/"
	for _, part := range parts {
		uri = join(uri, part)
	}
	if _, _, err := expand(uri); err != nil {
		return err.Error()
	}

	return ""
}

// kind is what a path segment or domain label stands for.
type kind int

const (
	// literal is text the URL carries as written.
	literal kind = iota
	// parameter is {name}.
	parameter
	// optional is {name?}.
	optional
	// wildcard is {name...}, the rest of the path.
	wildcard
)

var identifier = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// isName reports whether s can name a parameter: ASCII letters, digits, and
// underscores, not starting with a digit.
func isName(s string) bool {
	return identifier.MatchString(s)
}

// parse parses one segment of a route's path: the parameter's name, the
// field after its colon, as slug in {post:slug}, and its kind. A part that
// doesn't parse is a literal with an error saying why.
func parse(part string) (name, field string, kind kind, err error) {
	if part == "" {
		return "", "", literal, errors.New("a path can't have an empty segment")
	}
	if !strings.ContainsAny(part, "{}") {
		return "", "", literal, nil
	}
	if !strings.HasPrefix(part, "{") || !strings.HasSuffix(part, "}") {
		return "", "", literal, fmt.Errorf("%q mixes text and a parameter: a parameter fills a whole segment, as in /users/{user}", part)
	}

	name, kind = part[1:len(part)-1], parameter
	if trimmed, ok := strings.CutSuffix(name, "?"); ok {
		name, kind = trimmed, optional
	} else if trimmed, ok := strings.CutSuffix(name, "..."); ok {
		name, kind = trimmed, wildcard
	}
	name, field, hasField := strings.Cut(name, ":")
	if !isName(name) || hasField && (kind == wildcard || !isName(field)) {
		return "", "", literal, fmt.Errorf("%q isn't a parameter: write {name}, {name?}, {name...}, or {name:field}, where name and field have letters, digits, and underscores", part)
	}

	return name, field, kind, nil
}

// expand returns the [http.ServeMux] paths a route's URI stands for, and
// its parameters' names. A URI with optional parameters is one path for
// each form: /posts/{post?} is /posts/{post} and /posts.
func expand(uri string) (paths, params []string, err error) {
	if strings.ContainsAny(uri, " \t") {
		return nil, nil, errors.New("a route's path can't contain spaces")
	}
	if uri == "/" {
		return []string{"/{$}"}, nil, nil
	}

	segments := strings.Split(strings.TrimPrefix(uri, "/"), "/")
	required := len(segments)
	for i, segment := range segments {
		name, _, kind, err := parse(segment)
		if err != nil {
			return nil, nil, err
		}

		switch kind {
		case parameter, optional:
			segments[i] = "{" + name + "}"
		case wildcard:
			segments[i] = "{" + name + "...}"
		}

		switch {
		case kind == optional:
			required = min(required, i)
		case required < len(segments):
			return nil, nil, fmt.Errorf("only the last parameters of a path may be optional, and %q follows one", segment)
		case kind == wildcard && i < len(segments)-1:
			return nil, nil, fmt.Errorf("%q matches the rest of the path, so it must come last", segment)
		}

		if kind != literal {
			if slices.Contains(params, name) {
				return nil, nil, fmt.Errorf("the parameter %q appears twice", name)
			}
			params = append(params, name)
		}
	}

	for n := len(segments); n >= max(required, 1); n-- {
		paths = append(paths, "/"+strings.Join(segments[:n], "/"))
	}
	if required == 0 {
		paths = append(paths, "/{$}")
	}

	return paths, params, nil
}

// join joins a prefix and a URI into a path with one leading slash and no
// trailing one.
func join(prefix, uri string) string {
	joined := strings.Trim(prefix, "/") + "/" + strings.Trim(uri, "/")

	return "/" + strings.Trim(joined, "/")
}

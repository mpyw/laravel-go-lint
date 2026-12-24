// Package uri tells whether go.laravel.com/routing can read a route's path
// and domain, and why not, in the framework's words, and registers the paths
// it stands for as the framework does.
//
// Its declarations but for the exported ones are the framework's own, taken
// from internal/routepattern/routepattern.go, routing/pattern.go, and
// routing/table.go of go.laravel.com v0.5.0 (MIT License, Copyright (c)
// Laravel Holdings Inc.).
// TestTheParserIsTheFrameworks compares each with the framework's source, so
// change one only when the framework does. proof/LaravelGoLint/Route/Path.lean
// is a port of those that read a path.
package uri

import (
	"errors"
	"fmt"
	"net/http"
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
	if _, _, err := expand(Joined(parts...)); err != nil {
		return err.Error()
	}

	return ""
}

// Joined is the path of a route whose router has every part but the last as
// a prefix.
func Joined(parts ...string) string {
	uri := "/"
	for _, part := range parts {
		uri = join(uri, part)
	}

	return uri
}

// Paths returns the [http.ServeMux] paths that a route's joined path stands
// for, and its parameters with the domain's, as the framework's place does
// (routing/table.go:181-202). It returns false for a path or a domain that
// the framework can't read, and for a parameter that both have. The domain
// is "" for none.
func Paths(domain, path string) (paths, params []string, ok bool) {
	paths, params, err := expand(path)
	if err != nil {
		return nil, nil, false
	}
	if domain == "" {
		return paths, params, true
	}
	host, err := parseDomain(domain)
	if err != nil || slices.ContainsFunc(host.params, func(name string) bool { return slices.Contains(params, name) }) {
		return nil, nil, false
	}

	return paths, append(params, host.params...), true
}

// Needed returns those of a route's parameters that its URL can't leave out:
// all but the optional ones of its path (urls/urls.go:444-455).
func Needed(path string, params []string) []string {
	return slices.DeleteFunc(slices.Clone(params), func(param string) bool {
		return slices.ContainsFunc(strings.Split(path, "/"), func(segment string) bool {
			name, _, kind, _ := parse(segment)

			return name == param && kind == optional
		})
	})
}

// Fills reports whether the framework can fill a redirect's destination from
// the parameters of its route.
func Fills(to string, params []string) bool {
	return checkDestination(to, params) == nil
}

// Nameable reports whether a parameter of a path or a domain can have a name.
func Nameable(name string) bool {
	return isName(name)
}

// Add registers a pattern in mux, and returns what the framework says when
// mux refuses it, or "". The words are those of the net/http that the
// program is built with.
func Add(mux *http.ServeMux, pattern string) string {
	if err := register(mux, pattern, http.NotFoundHandler()); err != nil {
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

// isHostLabel reports whether label is one non-empty label of a host name.
func isHostLabel(label string) bool {
	return label != "" && strings.Trim(label, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-_") == ""
}

// A domain is a host pattern, such as {account}.example.com.
type domain struct {
	labels []label
	params []string
}

// A label is one of a domain's labels: a lowercase host label, or the name
// of a parameter.
type label struct {
	text  string
	param bool
}

func parseDomain(pattern string) (*domain, error) {
	parsed := &domain{}
	for _, text := range strings.Split(pattern, ".") {
		if name, ok := strings.CutPrefix(text, "{"); ok && strings.HasSuffix(name, "}") {
			name = strings.TrimSuffix(name, "}")
			if !isName(name) {
				return nil, fmt.Errorf("%q isn't a domain parameter: write {name}", text)
			}
			parsed.labels = append(parsed.labels, label{text: name, param: true})
			parsed.params = append(parsed.params, name)
			continue
		}

		if !isHostLabel(text) {
			return nil, fmt.Errorf("the domain %q must be host labels or {parameters}, without a scheme or a port", pattern)
		}
		parsed.labels = append(parsed.labels, label{text: strings.ToLower(text)})
	}

	return parsed, nil
}

var placeholder = regexp.MustCompile(`\{([A-Za-z_][A-Za-z0-9_]*)(?::[A-Za-z_][A-Za-z0-9_]*)?(\?|\.\.\.)?\}`)

// checkDestination reports a redirect destination that uses a parameter its
// route doesn't have.
func checkDestination(to string, params []string) error {
	for _, groups := range placeholder.FindAllStringSubmatch(to, -1) {
		if !slices.Contains(params, groups[1]) {
			return fmt.Errorf("it redirects to %q, but the route has no %q parameter", to, groups[1])
		}
	}

	return nil
}

var registeredAt = regexp.MustCompile(` \(registered at [^)]*\)`)

// register adds a pattern to a mux, which panics when the pattern doesn't
// parse or conflicts with another. The panic becomes the error, without the
// source locations, which are all this file.
func register(mux *http.ServeMux, pattern string, handler http.Handler) (err error) {
	defer func() {
		if value := recover(); value != nil {
			message := registeredAt.ReplaceAllString(fmt.Sprint(value), "")
			err = errors.New(strings.Join(strings.Fields(message), " "))
		}
	}()

	mux.Handle(pattern, handler)

	return nil
}

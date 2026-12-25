package handler

import (
	"fmt"
	"slices"
	"strings"

	"go.laravel.com/str"

	"github.com/mpyw/laravel-go-lint/internal/suggest"
)

// words is the report of the package at path on a read of a parameter that none of the routes
// has.
func words(path string, reader Reader, read Read, routes []serving) string {
	var named []string
	for _, s := range routes {
		methods := "ANY"
		if len(s.Methods) > 0 {
			methods = strings.Join(s.Methods, "|")
		}
		text := methods + " " + s.domain + s.path
		// The report is at the route when the package has it.
		if s.Package != path {
			text += " at " + s.Place
		}
		if !slices.Contains(named, text) {
			named = append(named, text)
		}
	}
	since := "its routes " + strings.Join(named, " and ") + " don't have it"
	if len(named) == 1 {
		has := "has no parameters"
		if params := routes[0].params; len(params) > 0 {
			has = "has only {" + strings.Join(params, "} and {") + "}"
		}
		since = "its route " + named[0] + " " + has
	}
	fix := ""
	if name := meant(reader, read, routes); name != "" {
		fix = fmt.Sprintf(": read %q", name)
		if strings.HasPrefix(read.Func, "FromRoute") {
			fix = fmt.Sprintf(": pass %q to %s", name, read.Func)
		}
	}

	place := " at " + read.Place
	if reader.Literal && !read.Below && routes[0].Package == path {
		// The report is at the literal that holds the read.
		place = ""
	}

	return fmt.Sprintf("%s always gets an empty %q%s, since %s%s", reader.Words, read.Name, place, since, fix)
}

// meant is the parameter that a read is certain to mean, or "". Every route has it, and the
// handler doesn't read it.
//
// A read in a function that the handler calls has no such parameter: another handler may
// call the function for a route that has the one that it reads.
func meant(reader Reader, read Read, routes []serving) string {
	if slices.ContainsFunc(reader.Reads, func(r Read) bool { return r.Name == read.Name && (r.Below || r.Func != read.Func) }) {
		return ""
	}
	name := ""
	for i, s := range routes {
		var fits []string
		for _, param := range s.params {
			if !slices.ContainsFunc(reader.Reads, func(r Read) bool { return r.Name == param }) && fit(reader, read, s, param) {
				fits = append(fits, param)
			}
		}
		if len(fits) != 1 || i > 0 && fits[0] != name {
			return ""
		}
		name = fits[0]
	}

	return name
}

// fit reports whether param, of a route's path or domain, holds what a read means. The handler may be on the
// wrong route, so the names have to say it: a read of "user" on /teams/{id} would find the
// user that has the ID of a team.
func fit(reader Reader, read Read, s serving, param string) bool {
	field, after := "", ""
	parts := strings.Split(s.path, "/")
	for i, part := range parts {
		name, bound, _ := strings.Cut(strings.Trim(part, "{}?."), ":")
		if strings.HasPrefix(part, "{") && name == param {
			field, after = bound, parts[i-1]
		}
	}
	finds := read.Func == "FromRoute"
	switch {
	case finds && param == read.Model:
		// FromRoute finds the model by the field of the segment, when it has one.
		return true
	case field != "":
		// The segment holds that column.
		return plain(field) == plain(read.Name)
	case plain(param) == plain(read.Name), suggest.Nearest(read.Name, s.params) == param:
		return true
	case read.Func == "FromRouteBy", strings.HasSuffix(plain(param), "id") && finds && !read.ByID:
		// The segment may hold another column than the one that it is looked up in.
		return false
	case plain(param) == plain(read.Name)+"id", plain(param)+"id" == plain(read.Name):
		return true
	case param == "id":
		return plain(str.Singular(after)) == plain(read.Name)
	case plain(read.Name) == "id":
		return plain(str.Singular(reader.Package)) == plain(param)
	}

	return false
}

// plain is a name without its case and its separators, as in postId and post_id.
func plain(name string) string {
	return strings.ToLower(strings.NewReplacer("_", "", "-", "").Replace(name))
}

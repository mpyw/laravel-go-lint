package cors

import (
	"regexp"

	"go.laravel.com"
	"go.laravel.com/middleware"
	"go.laravel.com/web"
)

var (
	origins = []string{"https://app.example.com"}
	preview = regexp.MustCompile(`https://.*\.example\.com`)
	allowed = `https://.*\.example\.com`
	on      = true
)

func pattern() *regexp.Regexp { return preview }

// Right has settings that let in what they say, or that the code doesn't show.
// It is a literal, since a declared function has no report of its own.
var Right = func(s *web.Stack, m *laravel.Middleware, debug bool, credentials bool, cfg []*regexp.Regexp) {
	s.Replace(middleware.HandleCORS{})
	s.Replace(middleware.HandleCORS{AllowedOrigins: []string{"*"}})
	s.Replace(middleware.HandleCORS{AllowCredentials: false})
	s.Replace(middleware.HandleCORS{AllowCredentials: credentials})
	s.Replace(middleware.HandleCORS{AllowCredentials: true, AllowedOrigins: origins})
	s.Replace(middleware.HandleCORS{AllowCredentials: true, AllowedOriginPatterns: cfg})
	s.Replace(middleware.HandleCORS{AllowCredentials: true, AllowedOrigins: []string{"https://*.example.com"}})
	// Every field, in the order of the framework.
	s.Replace(middleware.HandleCORS{nil, nil, nil, nil, nil, nil, 0, true})
	// Patterns that end where the origin does, with or without a port.
	s.Replace(middleware.HandleCORS{AllowedOriginPatterns: []*regexp.Regexp{
		regexp.MustCompile(`^https://app\.example\.com$`),
		regexp.MustCompile(`\Ahttps://app\.example\.com\z`),
		regexp.MustCompile(`https://[a-z]+\.example\.com$`),
		regexp.MustCompile(`^http://localhost:\d+`),
		regexp.MustCompile(`^https://app\.example\.com/`),
		regexp.MustCompile(`^https://app\.example\.com$|^https://admin\.example\.com$`),
		regexp.MustCompile(`\.example\.com$`),
		regexp.MustCompile(`app\.example\.com$`),
		// Only the owner of example.com has evil-app.example.com.
		regexp.MustCompile(`^https://(app|admin)\.example.com$`),
		regexp.MustCompile(`^https://v.\.example\.com$`),
		regexp.MustCompile(`^https://`),
		regexp.MustCompile(`^https://pr-\d+\.`),
		regexp.MustCompile(`^chrome-extension://abcdefgh`),
		regexp.MustCompile(allowed + "$"),
		preview,
		pattern(),
		regexp.MustCompile(preview.String()),
		must(`https://.*\.example\.com`),
		// Domains that nobody lists, by a class.
		regexp.MustCompile(`\w+\.com$`),
		regexp.MustCompile(`^https://shop\d\.com`),
		regexp.MustCompile(`^https?://.*$`),
		regexp.MustCompile(`^https?://.*\.test$`),
		regexp.MustCompile(`\.local$`),
		regexp.MustCompile(`example\.org$|[a-z]+\.com$`),
		// Each asks for a . before the domain, or names what may stand there.
		regexp.MustCompile(`^https://(www\.|api\.)?example\.com(:\d+)?$`),
		regexp.MustCompile(`^https://([^/]+\.)?example\.com$`),
		// No origin is matched, or too many ways lead through it.
		regexp.MustCompile(`(`),
		regexp.MustCompile(`[^\x00-\x{10FFFF}]`),
		regexp.MustCompile(`^https://Example\.com`),
		regexp.MustCompile(`^(a?b?c?d?e?f?g?)$`),
	}})
	// Every origin is allowed, so that no pattern is asked.
	s.Replace(middleware.HandleCORS{AllowedOrigins: []string{"*"}, AllowedOriginPatterns: []*regexp.Regexp{regexp.MustCompile(`https://.*\.example\.com`)}})
	s.Replace(middleware.HandleCORS{AllowedOrigins: origins, AllowedOriginPatterns: []*regexp.Regexp{regexp.MustCompile(`https://.*\.example\.com`)}})
	s.Replace(middleware.HandleCORS{AllowedOrigins: []string{origins[0]}, AllowedOriginPatterns: []*regexp.Regexp{regexp.MustCompile(`https://.*\.example\.com`)}})
	// Kept in a variable, which may change.
	cors := middleware.HandleCORS{AllowCredentials: true}
	cors.AllowedOrigins = origins
	s.Replace(cors)
	// Only its type is read.
	s.Remove(middleware.HandleCORS{AllowCredentials: true})
	// Added under a condition, as on a developer's machine.
	if debug {
		s.Replace(middleware.HandleCORS{AllowCredentials: true})
	}
	switch {
	case on:
		m.Replace(middleware.HandleCORS{AllowCredentials: true})
	}
	for range origins {
		m.Web.Append(middleware.HandleCORS{AllowCredentials: true})
	}
	keep(middleware.HandleCORS{AllowCredentials: true})
}

func keep(web.Middleware) {}

func must(pattern string) *regexp.Regexp { return regexp.MustCompile(pattern + "$") }

// Literals has a literal in a function that is written where it is called.
func Literals(add func(func(s *web.Stack))) {
	if on {
		add(func(s *web.Stack) {
			s.Replace(middleware.HandleCORS{AllowCredentials: true})
		})
	}
}

// Guarded leaves before it opens the application, but on a developer's machine.
var Guarded = func(s *web.Stack, local bool) {
	if !local {
		return
	}
	s.Replace(middleware.HandleCORS{AllowCredentials: true})
}

// Helper may be called on a developer's machine only.
func Helper(m *laravel.Middleware) {
	m.Replace(middleware.HandleCORS{AllowCredentials: true})
}

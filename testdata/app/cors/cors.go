// Package cors holds settings of middleware.HandleCORS that let other sites in
// than the ones they are written for. The oracle runs each case of Cases, and
// sends a request of the origin that the report names, or of another site.
package cors

import (
	"regexp"

	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// A Case adds a HandleCORS to a stack that has one already.
type Case = func(s *web.Stack)

// Cases are the cases that the oracle runs.
var Cases = []Case{
	func(s *web.Stack) {
		s.Replace(middleware.HandleCORS{AllowCredentials: true}) // want `any site may call these paths with the visitor's cookies and read the answers, since AllowCredentials is set and no origin is listed: list the origins in AllowedOrigins, or remove AllowCredentials`
	},
	func(s *web.Stack) {
		s.Replace(middleware.HandleCORS{AllowCredentials: true, AllowedOrigins: []string{}, AllowedOriginPatterns: nil}) // want `any site may call these paths with the visitor's cookies and read the answers, since AllowCredentials is set and no origin is listed: list the origins in AllowedOrigins, or remove AllowCredentials`
	},
	func(s *web.Stack) {
		s.Replace(&middleware.HandleCORS{AllowCredentials: true, AllowedOrigins: []string{"https://app.example.com", "*"}}) // want `any site may call these paths with the visitor's cookies and read the answers, since AllowCredentials is set and AllowedOrigins has "\*": list the origins in AllowedOrigins, or remove AllowCredentials`
	},
	func(s *web.Stack) {
		s.Replace(middleware.HandleCORS{AllowedOriginPatterns: []*regexp.Regexp{regexp.MustCompile(`https://.*\.example\.com`)}}) // want `this pattern also matches the origin of another site, such as https://a\.example\.com\.evil\.test, since no \$ ends its match: end it with \$, or with \(:\\d\+\)\?\$ to allow any port`
	},
	func(s *web.Stack) {
		s.Replace(middleware.HandleCORS{AllowCredentials: true, AllowedOriginPatterns: []*regexp.Regexp{
			regexp.MustCompile(`^https://pr-\d+\.example\.com$`),
			regexp.MustCompile(`(?i)^https?://(www\.)?Example\.org(:\d+)?`), // want `this pattern also matches the origin of another site, such as https://www\.example\.org\.evil\.test, since`
		}})
	},
	func(s *web.Stack) {
		s.Replace(middleware.HandleCORS{AllowedOriginPatterns: []*regexp.Regexp{regexp.MustCompile(`example\.com$`)}}) // want `this pattern also matches the origin of another site, such as https://evil-example\.com, since no \^ starts its match: write \^https\?://\(\[\^/\]\+\\\.\)\?example\\\.com\$$`
	},
	func(s *web.Stack) {
		s.Replace(middleware.HandleCORS{AllowedOriginPatterns: []*regexp.Regexp{
			// The dot is any character, and the pattern allows a port.
			regexp.MustCompile(`example.com`),                    // want `such as https://evil-example\.com, since no \^ starts its match: write \^https\?://\(\[\^/\]\+\\\.\)\?example\\\.com\(:\\d\+\)\?\$$`
			regexp.MustCompile(`(example\.com|example\.org)$`),   // want `such as https://evil-example\.com, since no \^ starts its match: start it with \^https\?://\(\[\^/\]\+\\\.\)\?$`
			regexp.MustCompile(`example\.com(:\d+)?$`),           // want `such as https://evil-example\.com, since no \^ starts its match: start it with \^https\?://\(\[\^/\]\+\\\.\)\?$`
			regexp.MustCompile(`example\.com$|example\.org$`),    // want `such as https://evil-example\.com, since no \^ starts its match: put it in a group, and write \^https\?://\(\[\^/\]\+\\\.\)\? before that$`
			regexp.MustCompile(`example\.com$|^https://a\.org$`), // want `such as https://evil-example\.com, since no \^ starts its match: start it with \^https\?://\(\[\^/\]\+\\\.\)\?$`
		}})
	},
	func(s *web.Stack) {
		// Each of these also has a branch that the start would break.
		s.Replace(middleware.HandleCORS{AllowedOriginPatterns: []*regexp.Regexp{
			regexp.MustCompile(`^https://a\.org$|example\.com$`),    // want `such as https://evil-example\.com, since no \^ starts its match$`
			regexp.MustCompile(`://example\.org$|example\.com$`),    // want `such as https://evil-example\.com, since no \^ starts its match$`
			regexp.MustCompile(`\.example\.org$|example\.com$`),     // want `such as https://evil-example\.com, since no \^ starts its match$`
			regexp.MustCompile(`-app\.example\.org$|example\.com$`), // want `such as https://evil-example\.com, since no \^ starts its match$`
		}})
	},
	func(s *web.Stack) {
		s.Replace(middleware.HandleCORS{AllowedOriginPatterns: []*regexp.Regexp{
			regexp.MustCompile(`^https://a\.com|https://b\.com$`),  // want `such as https://a\.com\.evil\.test, since no \$ ends its match: put it in a group, and end that with \$, or with \(:\\d\+\)\?\$ to allow any port$`
			regexp.MustCompile(`^https://a\.com$|^https://b\.com`), // want `such as https://b\.com\.evil\.test, since no \$ ends its match: end it with \$, or with \(:\\d\+\)\?\$ to allow any port$`
			// A $ at the end is a text here, or comes after any other.
			regexp.MustCompile(`^\Qhttps://a.com`),  // want `such as https://a\.com\.evil\.test, since no \$ ends its match$`
			regexp.MustCompile(`^https://a\.com.*`), // want `such as https://a\.coma\.evil\.test, since no \$ ends its match$`
		}})
	},
	func(s *web.Stack) {
		s.Replace(middleware.HandleCORS{AllowedOriginPatterns: []*regexp.Regexp{
			regexp.MustCompilePOSIX(`^https://[x-z]{3}\.example\.com`),         // want `such as https://xxx\.example\.com\.evil\.test, since`
			regexp.MustCompile(`^https://(a\.example\.com|b\.example\.org)\b`), // want `such as https://a\.example\.com\.evil\.test, since`
			regexp.MustCompile(`^https://(www\.){0,2}example\.net()`),          // want `such as https://www\.example\.net\.evil\.test, since`
		}})
	},
	func(s *web.Stack) {
		name := func() string { return "api" }
		_ = name
		s.Replace(middleware.HandleCORS{AllowCredentials: true}) // want `any site may call these paths with the visitor's cookies and read the answers, since AllowCredentials is set and no origin is listed: list the origins in AllowedOrigins, or remove AllowCredentials`
	},
}

// Options names a declared function for the application to call.
var Options = laravel.Options{Middleware: open}

func open(m *laravel.Middleware, _ *config.Config) {
	m.Replace(middleware.HandleCORS{AllowCredentials: true}) // want `any site may call these paths with the visitor's cookies`
}

var _ = routing.New().Middleware(middleware.HandleCORS{AllowCredentials: true}) // want `any site may call these paths with the visitor's cookies`

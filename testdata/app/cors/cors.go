// Package cors holds settings of middleware.HandleCORS that let other sites in
// than the ones they are written for. The oracle runs each case of Cases, and
// sends a request of the origin that the report names, or of another site.
package cors

import (
	"regexp"

	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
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
			regexp.MustCompile(`example.com`),                    // want `such as https://evil-example\.com, since no \^ starts its match: write \^https\?://\(\[\^/\]\+\\\.\)\?example\\\.com\$, or end it with \(:\\d\+\)\?\$ to allow any port$`
			regexp.MustCompile(`(example\.com|example\.org)$`),   // want `such as https://evil-example\.com, since no \^ starts its match$`
			regexp.MustCompile(`example\.com(:\d+)?$`),           // want `such as https://evil-example\.com, since no \^ starts its match: write \^https\?://\(\[\^/\]\+\\\.\)\?example\\\.com\(:\\d\+\)\?\$$`
			regexp.MustCompile(`example\.com$|example\.org$`),    // want `such as https://evil-example\.com, since no \^ starts its match$`
			regexp.MustCompile(`example\.com$|^https://a\.org$`), // want `such as https://evil-example\.com, since no \^ starts its match$`
		}})
	},
	func(s *web.Stack) {
		// More than one host is written here, so what to write isn't certain.
		s.Replace(middleware.HandleCORS{AllowedOriginPatterns: []*regexp.Regexp{
			regexp.MustCompile(`^https://a\.org$|example\.com$`),    // want `such as https://evil-example\.com, since no \^ starts its match$`
			regexp.MustCompile(`://example\.org$|example\.com$`),    // want `such as https://evil-example\.com, since no \^ starts its match$`
			regexp.MustCompile(`\.example\.org$|example\.com$`),     // want `such as https://evil-example\.com, since no \^ starts its match$`
			regexp.MustCompile(`-app\.example\.org$|example\.com$`), // want `such as https://evil-example\.com, since no \^ starts its match$`
		}})
	},
	func(s *web.Stack) {
		s.Replace(middleware.HandleCORS{AllowedOriginPatterns: []*regexp.Regexp{
			regexp.MustCompile(`^https://a\.com|https://b\.com$`),  // want `such as https://a\.com\.evil\.test, since no \$ ends its match$`
			regexp.MustCompile(`^https://a\.com$|^https://b\.com`), // want `such as https://b\.com\.evil\.test, since no \$ ends its match$`
			// A $ at the end is a text here, or comes after any other.
			regexp.MustCompile(`^\Qhttps://a.com`),  // want `such as https://a\.com\.evil\.test, since no \$ ends its match$`
			regexp.MustCompile(`^https://a\.com.*`), // want `such as https://a\.com\.evil\.test, since no \$ ends its match: write \^https://a\\\.com\$, or end it with \(:\\d\+\)\?\$ to allow any port$`
		}})
	},
	func(s *web.Stack) {
		s.Replace(middleware.HandleCORS{AllowedOriginPatterns: []*regexp.Regexp{
			regexp.MustCompilePOSIX(`^https://[x-z]{3}\.example\.com`), // want `such as https://xxx\.example\.com\.evil\.test, since no \$ ends its match$`
			// The fix for any port has a \d, which MustCompilePOSIX panics on.
			regexp.MustCompilePOSIX(`^https://app\.example\.com`),              // want `such as https://app\.example\.com\.evil\.test, since no \$ ends its match$`
			regexp.MustCompile(`^https://(a\.example\.com|b\.example\.org)\b`), // want `such as https://a\.example\.com\.evil\.test, since`
			regexp.MustCompile(`^https://(www\.){0,2}example\.net()`),          // want `such as https://www\.example\.net\.evil\.test, since`
		}})
	},
	func(s *web.Stack) {
		// A dot isn't escaped, or a domain that ends like the host gets in too.
		s.Replace(middleware.HandleCORS{AllowedOriginPatterns: []*regexp.Regexp{
			regexp.MustCompile(`https://.*.example.com`),                        // want `such as https://a\.example\.com\.evil\.test, since no \$ ends its match: write https://\.\*\\\.example\\\.com\$, or end it with \(:\\d\+\)\?\$ to allow any port$`
			regexp.MustCompile(`^https://app.example.com`),                      // want `such as https://app\.example\.com\.evil\.test, since no \$ ends its match: write \^https://app\\\.example\\\.com\$, or end it with \(:\\d\+\)\?\$ to allow any port$`
			regexp.MustCompile(`^https://a.example.com|^https://b.example.com`), // want `such as https://a\.example\.com\.evil\.test, since no \$ ends its match$`
			regexp.MustCompile(`^https://.*example\.com`),                       // want `such as https://example\.com\.evil\.test, since no \$ ends its match: write \^https://\(\[\^/\]\+\\\.\)\?example\\\.com\$, or end it with \(:\\d\+\)\?\$ to allow any port$`
			regexp.MustCompile(`^http://.*example\.com`),                        // want `such as http://example\.com\.evil\.test, since no \$ ends its match: write \^http://\(\[\^/\]\+\\\.\)\?example\\\.com\$, or end it with \(:\\d\+\)\?\$ to allow any port$`
		}})
	},
	func(s *web.Stack) {
		// Neither the start nor the end is there.
		s.Replace(middleware.HandleCORS{AllowedOriginPatterns: []*regexp.Regexp{
			regexp.MustCompile(`example\.com(:\d+)?`),       // want `such as https://evil-example\.com, since no \^ starts its match: write \^https\?://\(\[\^/\]\+\\\.\)\?example\\\.com\(:\\d\+\)\?\$$`
			regexp.MustCompile(`example\.com|example\.org`), // want `such as https://evil-example\.com, since no \^ starts its match$`
			regexp.MustCompile(`example\.co\.jp$`),          // want `such as https://evil-example\.co\.jp, since no \^ starts its match: write \^https\?://\(\[\^/\]\+\\\.\)\?example\\\.co\\\.jp\$$`
		}})
	},
	func(s *web.Stack) {
		// A letter may stand where a dot isn't escaped.
		s.Replace(middleware.HandleCORS{AllowedOriginPatterns: []*regexp.Regexp{
			regexp.MustCompile(`^https://app.example.com$`), // want `this pattern also matches the origin of another site, such as https://appxexample\.com, since a \. in it matches any character: escape it with a \\, as in \^https://app\\\.example\\\.com\$$`
			regexp.MustCompile(`https://.*.example\.com$`),  // want `such as https://evil-example\.com, since a \. in it matches any character: escape it with a \\, as in https://\.\*\\\.example\\\.com\$$`
			regexp.MustCompile(`^https://example.co.jp$`),   // want `such as https://examplexco\.jp, since a \. in it matches any character: escape it with a \\, as in \^https://example\\\.co\\\.jp\$$`
		}})
	},
	func(s *web.Stack) {
		// The hole is certain, and what the pattern is written for isn't.
		s.Replace(middleware.HandleCORS{AllowedOriginPatterns: []*regexp.Regexp{
			regexp.MustCompile(`^https://.*-example\.com$`),        // want `such as https://evil-example\.com, since any name may stand before -example\.com$`
			regexp.MustCompile(`^https?://.*\.example\.com:?.*$`),  // want `such as https://a\.example\.com\.evil\.test, since its host may go on before the \$$`
			regexp.MustCompile(`^https://.*example\.com(:3000)?$`), // want `such as https://evil-example\.com, since it doesn't require a \\\. before example\.com: write \^https://\(\[\^/\]\+\\\.\)\?example\\\.com\(:3000\)\?\$$`
		}})
	},
	func(s *web.Stack) {
		name := func() string { return "api" }
		_ = name
		s.Replace(middleware.HandleCORS{AllowCredentials: true}) // want `any site may call these paths with the visitor's cookies and read the answers, since AllowCredentials is set and no origin is listed: list the origins in AllowedOrigins, or remove AllowCredentials`
	},
	func(s *web.Stack) {
		// The names of a group are written out, and a scheme shows where each begins.
		s.Replace(middleware.HandleCORS{AllowedOriginPatterns: []*regexp.Regexp{
			regexp.MustCompile(`(app|api)\.example\.com`),                 // want `such as https://api\.example\.com\.evil\.test, since no \$ ends its match$`
			regexp.MustCompile(`(www)\.example\.com(:\d+)?`),              // want `such as https://www\.example\.com\.evil\.test, since no \$ ends its match$`
			regexp.MustCompile(`(my-app|my-admin)\.vercel\.app`),          // want `such as https://my-app\.vercel\.app\.evil\.test, since no \$ ends its match$`
			regexp.MustCompile(`^https://(my-app|my-admin)\.vercel\.app`), // want `such as https://my-app\.vercel\.app\.evil\.test, since no \$ ends its match: end it with \$, or with \(:\\d\+\)\?\$ to allow any port$`
			regexp.MustCompile(`^https://.my-app\.vercel\.app`),           // want `such as https://amy-app\.vercel\.app\.evil\.test, since no \$ ends its match$`
		}})
	},
	func(s *web.Stack) {
		// A part that isn't written out holds the name of the site, so there is no advice.
		s.Replace(middleware.HandleCORS{AllowedOriginPatterns: []*regexp.Regexp{
			regexp.MustCompile(`^https://[a-z0-9-]*example\.co\.uk$`), // want `such as https://evil-example\.co\.uk, since it doesn't require a \\\. before example\.co\.uk$`
			regexp.MustCompile(`^https://.*-example\.co\.uk$`),        // want `such as https://evil-example\.co\.uk, since any name may stand before -example\.co\.uk$`
			regexp.MustCompile(`^https://[\w.-]*example\.co\.uk`),     // want `such as https://example\.co\.uk\.evil\.test, since no \$ ends its match$`
			regexp.MustCompile(`^https://.*?example\.me\.uk`),         // want `such as https://aexample\.me\.uk\.evil\.test, since no \$ ends its match$`
			regexp.MustCompile(`^https://pr-\d+\.example\.com`),       // want `such as https://pr-1\.example\.com\.evil\.test, since no \$ ends its match$`
		}})
	},
	func(s *web.Stack) {
		// More patterns that let other sites in.
		s.Replace(middleware.HandleCORS{AllowedOriginPatterns: []*regexp.Regexp{
			regexp.MustCompile(`^.*example\.com$`),                     // want `such as https://evil-example\.com, since it doesn't require a \\\. before example\.com: write \^https\?://\(\[\^/\]\+\\\.\)\?example\\\.com\$$`
			regexp.MustCompile(`^(https?://[^/]+)?example\.com$`),      // want `such as https://evil-example\.com, since it doesn't require a \\\. before example\.com$`
			regexp.MustCompile(`^https://[a-z]*example\.com$`),         // want `such as https://evilexample\.com, since it doesn't require a \\\. before example\.com$`
			regexp.MustCompile(`^https://.*example\.com$`),             // want `such as https://evil-example\.com, since it doesn't require a \\\. before example\.com: write \^https://\(\[\^/\]\+\\\.\)\?example\\\.com\$$`
			regexp.MustCompile(`.example.com$`),                        // want `such as https://evil-example\.com, since no \^ starts its match$`
			regexp.MustCompile(`.*example.com`),                        // want `such as https://evil-example\.com, since no \^ starts its match: write \^https\?://\(\[\^/\]\+\\\.\)\?example\\\.com\$, or end it with \(:\\d\+\)\?\$ to allow any port$`
			regexp.MustCompile(`app.example.com`),                      // want `such as https://app\.example\.com\.evil\.test, since no \$ ends its match$`
			regexp.MustCompile(`app\.example\.com`),                    // want `such as https://app\.example\.com\.evil\.test, since no \$ ends its match$`
			regexp.MustCompile(`^https://app\.example\.com(:\d+)?`),    // want `such as https://app\.example\.com\.evil\.test, since no \$ ends its match: end it with \$$`
			regexp.MustCompile(`^https://app\.example\.com.*$`),        // want `such as https://app\.example\.com\.evil\.test, since its host may go on before the \$: write \^https://app\\\.example\\\.com\$, or end it with \(:\\d\+\)\?\$ to allow any port$`
			regexp.MustCompile(`^https://app\.example\.com(:\d+)?.*$`), // want `such as https://app\.example\.com\.evil\.test, since its host may go on before the \$: write \^https://app\\\.example\\\.com\(:\\d\+\)\?\$$`
		}})
	},
}

// Options names a declared function for the application to call.
var Options = laravel.Options{Middleware: Open}

// Open lets every site in.
func Open(m *laravel.Middleware, _ *config.Config) {
	m.Replace(middleware.HandleCORS{AllowCredentials: true}) // want `any site may call these paths with the visitor's cookies`
}

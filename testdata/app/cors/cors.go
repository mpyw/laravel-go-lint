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
		s.Replace(middleware.HandleCORS{AllowCredentials: true}) // want `any site can read these answers with the visitor's cookies \(open CORS\), since AllowCredentials is set and no origin is listed: list your sites in AllowedOrigins`
	},
	func(s *web.Stack) {
		s.Replace(middleware.HandleCORS{AllowCredentials: true, AllowedOrigins: []string{}, AllowedOriginPatterns: nil}) // want `any site can read these answers with the visitor's cookies \(open CORS\), since AllowCredentials is set and no origin is listed: list your sites in AllowedOrigins`
	},
	func(s *web.Stack) {
		s.Replace(&middleware.HandleCORS{AllowCredentials: true, AllowedOrigins: []string{"https://app.example.com", "*"}}) // want `any site can read these answers with the visitor's cookies \(open CORS\), since AllowCredentials is set and AllowedOrigins has "\*": list your sites in AllowedOrigins`
	},
	func(s *web.Stack) {
		s.Replace(middleware.HandleCORS{AllowedOriginPatterns: []*regexp.Regexp{regexp.MustCompile(`https://.*\.example\.com`)}}) // want `https://a\.example\.com\.evil\.test can read your answers too, since no \$ ends the match of this pattern: end it with \$`
	},
	func(s *web.Stack) {
		s.Replace(middleware.HandleCORS{AllowCredentials: true, AllowedOriginPatterns: []*regexp.Regexp{
			regexp.MustCompile(`^https://pr-\d+\.example\.com$`),
			regexp.MustCompile(`(?i)^https?://(www\.)?Example\.org(:\d+)?`), // want `https://www\.example\.org\.evil\.test can read your answers too, since no \$ ends the match of this pattern`
		}})
	},
	func(s *web.Stack) {
		s.Replace(middleware.HandleCORS{AllowedOriginPatterns: []*regexp.Regexp{regexp.MustCompile(`example\.com$`)}}) // want `https://evil-example\.com can read your answers too, since no \^ starts the match of this pattern: write \^https\?://\(\[\^/\]\+\\\.\)\?example\\\.com\$$`
	},
	func(s *web.Stack) {
		s.Replace(middleware.HandleCORS{AllowedOriginPatterns: []*regexp.Regexp{
			// The dot is any character, and the pattern allows a port.
			regexp.MustCompile(`example.com`),                    // want `https://evil-example\.com can read your answers too, since no \^ starts the match of this pattern: write \^https\?://\(\[\^/\]\+\\\.\)\?example\\\.com\$$`
			regexp.MustCompile(`(example\.com|example\.org)$`),   // want `https://evil-example\.com can read your answers too, since no \^ starts the match of this pattern$`
			regexp.MustCompile(`example\.com(:\d+)?$`),           // want `https://evil-example\.com can read your answers too, since no \^ starts the match of this pattern: write \^https\?://\(\[\^/\]\+\\\.\)\?example\\\.com\(:\\d\+\)\?\$$`
			regexp.MustCompile(`example\.com$|example\.org$`),    // want `https://evil-example\.com can read your answers too, since no \^ starts the match of this pattern$`
			regexp.MustCompile(`example\.com$|^https://a\.org$`), // want `https://evil-example\.com can read your answers too, since no \^ starts the match of this pattern$`
		}})
	},
	func(s *web.Stack) {
		// More than one host is written here, so what to write isn't certain.
		s.Replace(middleware.HandleCORS{AllowedOriginPatterns: []*regexp.Regexp{
			regexp.MustCompile(`^https://a\.org$|example\.com$`),    // want `https://evil-example\.com can read your answers too, since no \^ starts the match of this pattern$`
			regexp.MustCompile(`://example\.org$|example\.com$`),    // want `https://evil-example\.com can read your answers too, since no \^ starts the match of this pattern$`
			regexp.MustCompile(`\.example\.org$|example\.com$`),     // want `https://evil-example\.com can read your answers too, since no \^ starts the match of this pattern$`
			regexp.MustCompile(`-app\.example\.org$|example\.com$`), // want `https://evil-example\.com can read your answers too, since no \^ starts the match of this pattern$`
		}})
	},
	func(s *web.Stack) {
		s.Replace(middleware.HandleCORS{AllowedOriginPatterns: []*regexp.Regexp{
			regexp.MustCompile(`^https://a\.com|https://b\.com$`),  // want `https://a\.com\.evil\.test can read your answers too, since no \$ ends the match of this pattern$`
			regexp.MustCompile(`^https://a\.com$|^https://b\.com`), // want `https://b\.com\.evil\.test can read your answers too, since no \$ ends the match of this pattern$`
			// A $ at the end is a text here, or comes after any other.
			regexp.MustCompile(`^\Qhttps://a.com`),  // want `https://a\.com\.evil\.test can read your answers too, since no \$ ends the match of this pattern$`
			regexp.MustCompile(`^https://a\.com.*`), // want `https://a\.com\.evil\.test can read your answers too, since no \$ ends the match of this pattern: write \^https://a\\\.com\$$`
		}})
	},
	func(s *web.Stack) {
		s.Replace(middleware.HandleCORS{AllowedOriginPatterns: []*regexp.Regexp{
			regexp.MustCompilePOSIX(`^https://[x-z]{3}\.example\.com`), // want `https://xxx\.example\.com\.evil\.test can read your answers too, since no \$ ends the match of this pattern$`
			// The fix for any port has a \d, which MustCompilePOSIX panics on.
			regexp.MustCompilePOSIX(`^https://app\.example\.com`),              // want `https://app\.example\.com\.evil\.test can read your answers too, since no \$ ends the match of this pattern$`
			regexp.MustCompile(`^https://(a\.example\.com|b\.example\.org)\b`), // want `https://a\.example\.com\.evil\.test can read your answers too, since no \$ ends the match of this pattern`
			regexp.MustCompile(`^https://(www\.){0,2}example\.net()`),          // want `https://www\.example\.net\.evil\.test can read your answers too, since no \$ ends the match of this pattern`
		}})
	},
	func(s *web.Stack) {
		// A dot isn't escaped, or a domain that ends like the host gets in too.
		s.Replace(middleware.HandleCORS{AllowedOriginPatterns: []*regexp.Regexp{
			regexp.MustCompile(`https://.*.example.com`),                        // want `https://a\.example\.com\.evil\.test can read your answers too, since no \$ ends the match of this pattern: write https://\.\*\\\.example\\\.com\$$`
			regexp.MustCompile(`^https://app.example.com`),                      // want `https://app\.example\.com\.evil\.test can read your answers too, since no \$ ends the match of this pattern: write \^https://app\\\.example\\\.com\$$`
			regexp.MustCompile(`^https://a.example.com|^https://b.example.com`), // want `https://a\.example\.com\.evil\.test can read your answers too, since no \$ ends the match of this pattern$`
			regexp.MustCompile(`^https://.*example\.com`),                       // want `https://example\.com\.evil\.test can read your answers too, since no \$ ends the match of this pattern: write \^https://\(\[\^/\]\+\\\.\)\?example\\\.com\$$`
			regexp.MustCompile(`^http://.*example\.com`),                        // want `http://example\.com\.evil\.test can read your answers too, since no \$ ends the match of this pattern: write \^http://\(\[\^/\]\+\\\.\)\?example\\\.com\$$`
		}})
	},
	func(s *web.Stack) {
		// Neither the start nor the end is there.
		s.Replace(middleware.HandleCORS{AllowedOriginPatterns: []*regexp.Regexp{
			regexp.MustCompile(`example\.com(:\d+)?`),       // want `https://evil-example\.com can read your answers too, since no \^ starts the match of this pattern: write \^https\?://\(\[\^/\]\+\\\.\)\?example\\\.com\(:\\d\+\)\?\$$`
			regexp.MustCompile(`example\.com|example\.org`), // want `https://evil-example\.com can read your answers too, since no \^ starts the match of this pattern$`
			regexp.MustCompile(`example\.co\.jp$`),          // want `https://evil-example\.co\.jp can read your answers too, since no \^ starts the match of this pattern: write \^https\?://\(\[\^/\]\+\\\.\)\?example\\\.co\\\.jp\$$`
		}})
	},
	func(s *web.Stack) {
		// A letter may stand where a dot isn't escaped.
		s.Replace(middleware.HandleCORS{AllowedOriginPatterns: []*regexp.Regexp{
			regexp.MustCompile(`^https://app.example.com$`), // want `https://appxexample\.com can read your answers too, since a \. in this pattern matches any character: write \\\., as in \^https://app\\\.example\\\.com\$$`
			regexp.MustCompile(`https://.*.example\.com$`),  // want `https://evil-example\.com can read your answers too, since a \. in this pattern matches any character: write \\\., as in https://\.\*\\\.example\\\.com\$$`
			regexp.MustCompile(`^https://example.co.jp$`),   // want `https://examplexco\.jp can read your answers too, since a \. in this pattern matches any character: write \\\., as in \^https://example\\\.co\\\.jp\$$`
		}})
	},
	func(s *web.Stack) {
		// The hole is certain, and what the pattern is written for isn't.
		s.Replace(middleware.HandleCORS{AllowedOriginPatterns: []*regexp.Regexp{
			regexp.MustCompile(`^https://.*-example\.com$`),        // want `https://evil-example\.com can read your answers too, since this pattern lets any name stand before -example\.com$`
			regexp.MustCompile(`^https?://.*\.example\.com:?.*$`),  // want `https://a\.example\.com\.evil\.test can read your answers too, since the host may go on before the \$ of this pattern$`
			regexp.MustCompile(`^https://.*example\.com(:3000)?$`), // want `https://evil-example\.com can read your answers too, since this pattern doesn't require a \\\. before example\.com: write \^https://\(\[\^/\]\+\\\.\)\?example\\\.com\(:3000\)\?\$$`
		}})
	},
	func(s *web.Stack) {
		name := func() string { return "api" }
		_ = name
		s.Replace(middleware.HandleCORS{AllowCredentials: true}) // want `any site can read these answers with the visitor's cookies \(open CORS\), since AllowCredentials is set and no origin is listed: list your sites in AllowedOrigins`
	},
	func(s *web.Stack) {
		// The names of a group are written out, and a scheme shows where each begins.
		s.Replace(middleware.HandleCORS{AllowedOriginPatterns: []*regexp.Regexp{
			regexp.MustCompile(`(app|api)\.example\.com`),                 // want `https://api\.example\.com\.evil\.test can read your answers too, since no \$ ends the match of this pattern$`
			regexp.MustCompile(`(www)\.example\.com(:\d+)?`),              // want `https://www\.example\.com\.evil\.test can read your answers too, since no \$ ends the match of this pattern$`
			regexp.MustCompile(`(my-app|my-admin)\.vercel\.app`),          // want `https://my-app\.vercel\.app\.evil\.test can read your answers too, since no \$ ends the match of this pattern$`
			regexp.MustCompile(`^https://(my-app|my-admin)\.vercel\.app`), // want `https://my-app\.vercel\.app\.evil\.test can read your answers too, since no \$ ends the match of this pattern: end it with \$$`
			regexp.MustCompile(`^https://.my-app\.vercel\.app`),           // want `https://amy-app\.vercel\.app\.evil\.test can read your answers too, since no \$ ends the match of this pattern$`
		}})
	},
	func(s *web.Stack) {
		// A part that isn't written out holds the name of the site, so there is no advice.
		s.Replace(middleware.HandleCORS{AllowedOriginPatterns: []*regexp.Regexp{
			regexp.MustCompile(`^https://[a-z0-9-]*example\.co\.uk$`), // want `https://evil-example\.co\.uk can read your answers too, since this pattern doesn't require a \\\. before example\.co\.uk$`
			regexp.MustCompile(`^https://.*-example\.co\.uk$`),        // want `https://evil-example\.co\.uk can read your answers too, since this pattern lets any name stand before -example\.co\.uk$`
			regexp.MustCompile(`^https://[\w.-]*example\.co\.uk`),     // want `https://example\.co\.uk\.evil\.test can read your answers too, since no \$ ends the match of this pattern$`
			regexp.MustCompile(`^https://.*?example\.me\.uk`),         // want `https://aexample\.me\.uk\.evil\.test can read your answers too, since no \$ ends the match of this pattern$`
			regexp.MustCompile(`^https://pr-\d+\.example\.com`),       // want `https://pr-1\.example\.com\.evil\.test can read your answers too, since no \$ ends the match of this pattern$`
		}})
	},
	func(s *web.Stack) {
		// More patterns that let other sites in.
		s.Replace(middleware.HandleCORS{AllowedOriginPatterns: []*regexp.Regexp{
			regexp.MustCompile(`^.*example\.com$`),                     // want `https://evil-example\.com can read your answers too, since this pattern doesn't require a \\\. before example\.com: write \^https\?://\(\[\^/\]\+\\\.\)\?example\\\.com\$$`
			regexp.MustCompile(`^(https?://[^/]+)?example\.com$`),      // want `https://evil-example\.com can read your answers too, since this pattern doesn't require a \\\. before example\.com$`
			regexp.MustCompile(`^https://[a-z]*example\.com$`),         // want `https://evilexample\.com can read your answers too, since this pattern doesn't require a \\\. before example\.com$`
			regexp.MustCompile(`^https://.*example\.com$`),             // want `https://evil-example\.com can read your answers too, since this pattern doesn't require a \\\. before example\.com: write \^https://\(\[\^/\]\+\\\.\)\?example\\\.com\$$`
			regexp.MustCompile(`.example.com$`),                        // want `https://evil-example\.com can read your answers too, since no \^ starts the match of this pattern$`
			regexp.MustCompile(`.*example.com`),                        // want `https://evil-example\.com can read your answers too, since no \^ starts the match of this pattern: write \^https\?://\(\[\^/\]\+\\\.\)\?example\\\.com\$$`
			regexp.MustCompile(`app.example.com`),                      // want `https://app\.example\.com\.evil\.test can read your answers too, since no \$ ends the match of this pattern$`
			regexp.MustCompile(`app\.example\.com`),                    // want `https://app\.example\.com\.evil\.test can read your answers too, since no \$ ends the match of this pattern$`
			regexp.MustCompile(`^https://app\.example\.com(:\d+)?`),    // want `https://app\.example\.com\.evil\.test can read your answers too, since no \$ ends the match of this pattern: end it with \$$`
			regexp.MustCompile(`^https://app\.example\.com.*$`),        // want `https://app\.example\.com\.evil\.test can read your answers too, since the host may go on before the \$ of this pattern: write \^https://app\\\.example\\\.com\$$`
			regexp.MustCompile(`^https://app\.example\.com(:\d+)?.*$`), // want `https://app\.example\.com\.evil\.test can read your answers too, since the host may go on before the \$ of this pattern: write \^https://app\\\.example\\\.com\(:\\d\+\)\?\$$`
		}})
	},
}

// Options names a declared function for the application to call.
var Options = laravel.Options{Middleware: Open}

// Open lets every site in.
func Open(m *laravel.Middleware, _ *config.Config) {
	m.Replace(middleware.HandleCORS{AllowCredentials: true}) // want `any site can read these answers with the visitor's cookies \(open CORS\), since AllowCredentials is set and no origin is listed: list your sites in AllowedOrigins`
}

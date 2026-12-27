# Middleware and CORS

The middleware that an application adds, leaves out, or replaces, and the origins that CORS lets in are checked today.

| Analyzer | Reports |
| --- | --- |
| [`middlewarestack`](#middlewarestack) | [A second middleware](#a-middleware-beside-the-default-one) that only loosens a default one, such as a `ValidateCSRFToken` with an `Except`, which changes nothing, and a [setting that stops the boot](#a-setting-that-stops-the-boot), such as a `TrustedProxies` with a name |
| [`corsorigin`](#corsorigin) | [CORS settings](#cors-that-lets-other-sites-in) that let other sites in |
| [`middlewareexclusion`](#middlewareexclusion) | `Without`, `Remove`, and `Replace` that match no middleware, for a [function literal](#a-function-literal) or a [global middleware](#a-global-middleware), and a `Without` that takes off [every check of scopes](#a-check-of-scopes-that-takes-off-the-others) |

## What it reports

| Label | What happens |
| --- | --- |
| ❌ | The code fails when it runs: a panic, an error, an error response, or a boot that stops |
| ⚠️ | Nothing fails, but the result is wrong |

In the examples, `route` is a `*routing.Router`, and `show` is a handler.

Each example is a diff. The code with the `-` lines has the report, and the code with the `+` lines has none.

### middlewarestack

Laravel puts `TrimStrings` and `ConvertEmptyStrings` in every request's stack, and `EncryptCookies` and `ValidateCSRFToken` in the web group. Their settings, such as `Except`, only loosen them. A second one that `Append` or `Prepend` adds runs beside the default one, which still refuses, trims, or encrypts what the second one was to leave alone. `Replace` puts yours in its place.

The framework says nothing about a second middleware, so that report is in the analyzer's own words.

#### A middleware beside the default one

A webhook that the second `ValidateCSRFToken` excepts still gets a 403 from the first. Another package may take the default one out, so the report is in package `main`, which imports all the others: at the middleware when it is there, and else at the `main` function, with the file and the line of the middleware.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 func bootstrap() laravel.Options {
 	return laravel.Options{
 		Middleware: func(m *laravel.Middleware, _ *config.Config) {
-			m.Web.Append(middleware.ValidateCSRFToken{
+			m.Replace(middleware.ValidateCSRFToken{
 				Except: []string{"webhooks/*"},
 			})
 		},
 	}
 }
```

</td>
<td>❌ <code>this Except has no effect, since the default middleware.ValidateCSRFToken still runs: pass your middleware.ValidateCSRFToken to m.Replace</code></td>
</tr>
<tr>
<td>

```diff
 func bootstrap() laravel.Options {
 	return laravel.Options{
 		Middleware: func(m *laravel.Middleware, _ *config.Config) {
-			m.Web.Append(middleware.ValidateCSRFToken{
-				Except: []string{"webhooks/*"},
+			m.Replace(middleware.ValidateCSRFToken{
+				Except:        []string{"webhooks/*"},
+				AllowSameSite: true,
 			})
-			m.Web.Append(middleware.ValidateCSRFToken{AllowSameSite: true})
 		},
 	}
 }
```

</td>
<td>❌ <code>this Except has no effect, since the default middleware.ValidateCSRFToken still runs: put all settings in one middleware.ValidateCSRFToken, and pass it to m.Replace</code></td>
</tr>
</tbody>
</table>

#### A setting that stops the boot

`laravel.New` checks the settings beside the stacks when the application starts, and refuses a text that it can't use. `TrustedProxies` takes IP addresses, networks, and `*`, and no host names. The report is in the framework's words, and is in package `main`, as for a middleware, since another package may change the setting later. It is in each `main` that names the function or the variable with the options, or one of the same package that uses it.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 func bootstrap() laravel.Options {
 	return laravel.Options{
 		Middleware: func(m *laravel.Middleware, _ *config.Config) {
-			m.TrustedProxies = []string{"load-balancer"}
+			m.TrustedProxies = []string{"10.0.0.0/8"}
 		},
 	}
 }
```

</td>
<td>❌ <code>"load-balancer" isn't an IP address or network, such as 10.0.0.0/8</code>. Use <code>*</code> only when nothing but your proxy can reach the application: with it, a visitor who gets there directly chooses the IP address and the host that the application sees</td>
</tr>
<tr>
<td>

```diff
 func bootstrap() laravel.Options {
 	return laravel.Options{
 		Middleware: func(m *laravel.Middleware, _ *config.Config) {
-			m.TrustedHeaders = []string{"X-Real-IP"}
+			m.TrustedHeaders = []string{"X-Forwarded-For"}
 		},
 	}
 }
```

</td>
<td>❌ <code>"X-Real-IP" isn't a forwarded header: use Forwarded, X-Forwarded-For, X-Forwarded-Host, X-Forwarded-Port, X-Forwarded-Prefix, X-Forwarded-Proto</code></td>
</tr>
<tr>
<td>

```diff
 func bootstrap() laravel.Options {
 	return laravel.Options{
 		Middleware: func(m *laravel.Middleware, _ *config.Config) {
 			m.Web.Append(auth.Session[Owner]{})
 			m.Tokens = true
-			m.TokenPrefix = "app:"
+			m.TokenPrefix = "app_"
 		},
 	}
 }
```

</td>
<td>❌ <code>a token prefix may contain only ASCII letters, digits, and -._~+/</code>. The framework reads the prefix only with <code>Tokens</code></td>
</tr>
</tbody>
</table>

A setting in an `if` has a report too, such as one for production alone: the application then stops there, and not on your machine.

### corsorigin

#### CORS that lets other sites in

Browsers refuse a credentialed response that is open to `*`. `middleware.HandleCORS` names each origin instead, so with `AllowCredentials` every site may read the responses with the visitor's cookies. A pattern of `AllowedOriginPatterns` matches any part of an origin, so it needs `^` and `$`. No request fails for either. When no other site needs the cookies, remove `AllowCredentials`. The reports are in our words.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 func bootstrap() laravel.Options {
 	return laravel.Options{
 		Middleware: func(m *laravel.Middleware, _ *config.Config) {
-			m.Replace(middleware.HandleCORS{AllowCredentials: true})
+			m.Replace(middleware.HandleCORS{
+				AllowCredentials: true,
+				AllowedOrigins:   []string{"https://app.example.com"},
+			})
 		},
 	}
 }
```

</td>
<td>⚠️ <code>any site can read these answers with the visitor's cookies (open CORS), since AllowCredentials is set and no origin is listed: list your sites in AllowedOrigins</code></td>
</tr>
<tr>
<td>

```diff
 func bootstrap() laravel.Options {
 	return laravel.Options{
 		Middleware: func(m *laravel.Middleware, _ *config.Config) {
 			m.Replace(middleware.HandleCORS{
 				AllowedOriginPatterns: []*regexp.Regexp{
-					regexp.MustCompile(`^https://.*\.example\.com`),
+					regexp.MustCompile(`^https://.*\.example\.com$`),
 				},
 			})
 		},
 	}
 }
```

</td>
<td>⚠️ <code>https://a.example.com.evil.test can read your answers too, since no $ ends the match of this pattern: end it with $</code></td>
</tr>
<tr>
<td>

```diff
 func bootstrap() laravel.Options {
 	return laravel.Options{
 		Middleware: func(m *laravel.Middleware, _ *config.Config) {
 			m.Replace(middleware.HandleCORS{
 				AllowedOriginPatterns: []*regexp.Regexp{
-					regexp.MustCompile(`^https://app.example.com$`),
+					regexp.MustCompile(`^https://app\.example\.com$`),
 				},
 			})
 		},
 	}
 }
```

</td>
<td>⚠️ <code>https://appxexample.com can read your answers too, since a . in this pattern matches any character: write \., as in ^https://app\.example\.com$</code></td>
</tr>
<tr>
<td>

```diff
 func bootstrap() laravel.Options {
 	return laravel.Options{
 		Middleware: func(m *laravel.Middleware, _ *config.Config) {
 			m.Replace(middleware.HandleCORS{
 				AllowedOriginPatterns: []*regexp.Regexp{
-					regexp.MustCompile(`^https://.*example\.com$`),
+					regexp.MustCompile(`^https://([^/]+\.)?example\.com$`),
 				},
 			})
 		},
 	}
 }
```

</td>
<td>⚠️ <code>https://evil-example.com can read your answers too, since this pattern doesn't require a \. before example.com: write ^https://([^/]+\.)?example\.com$</code></td>
</tr>
</tbody>
</table>

A missing `^` is reported for a pattern of a domain without a subdomain, such as `example\.com$`, which `https://evil-example.com` matches. The report tells you to write `^https?://([^/]+\.)?example\.com$`, which lets in the domain and its subdomains. A pattern that already says which ports it takes, such as with `(:3000)?`, keeps them. One of `localhost` or `127.0.0.1` gets an end of `(:\d+)?$`, which lets in every port. For another host, write that end yourself if you need it.

The report says how to fix a domain alone or after a `.*`, such as `example\.com$`, and a pattern that begins with `https://`, `http://`, or `https?://` and goes on with hosts that are written out, such as `^https://(app|admin)\.example\.com`, or with one wildcard and a dot before them, such as `^https://.*\.example\.com` or `^https://([a-z0-9-]+\.)?example\.com`. For any other, such as `(app|admin)\.example\.com` or `^https://pr-\d+\.example\.com`, it says what is wrong and no more. A fix only takes origins away, so a wildcard still lets in every name under its domain: for a host that anyone gets a name under, such as `vercel.app`, write out your own names instead. A pattern that writes out no site, such as `^https?://.*$`, `\.local$`, or `^https://shop\d\.com`, has no report.

### middlewareexclusion

The framework says nothing when a middleware to leave out or replace isn't there. The middleware that the code meant runs as it did.

#### A function literal

Middleware of a type is matched by the type. A function, made with `web.MiddlewareFunc` or `web.WrapMiddleware`, is matched by its code. So a function literal that is written in the call matches nothing, also when its body is that of the middleware.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
-route.Get("/about", show).Without(web.MiddlewareFunc(
-	func(r *web.Request, next web.Next) *web.Response {
-		return noIndex(r, next)
-	},
-))
+route.Get("/about", show).Without(web.MiddlewareFunc(noIndex))
```

</td>
<td>⚠️ <code>Without excludes nothing here, since no middleware is this function literal: give it the function that you added as middleware</code></td>
</tr>
</tbody>
</table>

The same holds for `Remove` and `Replace` of a `web.Stack` and of `*laravel.Middleware`.

`Replace` gives the stack the function that it looks for, so it can't put one function in the place of another. The report on it asks for two calls: `Remove` takes the old middleware out, and `Append` or `Prepend` adds the new one. The new one is then at the end or the start of the stack, not in the old one's place, so check that the order is still right:

```go
m.Web.Remove(web.MiddlewareFunc(noIndex))
m.Web.Append(web.MiddlewareFunc(noArchive))
```

#### A global middleware

Laravel runs its global middleware on every request before it chooses a route. A route's `Without` takes middleware out of the stack of the route only, so it can't turn one of these off: `SecurityHeaders`, `TrustHosts`, `HandleCORS`, `SpoofMethods`, `TrimStrings`, and `ConvertEmptyStrings`.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 _ = laravel.Options{
 	Routes: laravel.Routes{
 		Web: func(route *routing.Router, _ *config.Config) {
-			route.Post("/snippets", show).Without(middleware.TrimStrings{})
+			route.Post("/snippets", show)
 		},
 	},
 }
```

</td>
<td>⚠️ <code>Without excludes no middleware.TrimStrings, since Laravel runs it on every request before it chooses a route: remove it from Without</code></td>
</tr>
</tbody>
</table>

The fix changes nothing that the program does: the input of the route is trimmed, as it was. To turn `TrimStrings`, `ConvertEmptyStrings`, or `SecurityHeaders` off for the route, keep the `Without`, and move the middleware to the `web` group in the `Middleware` function of `laravel.Options`:

```go
m.Remove(middleware.TrimStrings{})
m.Web.Prepend(middleware.TrimStrings{})
```

The routes of `API` and `Bare` then run without it. Add it to `m.API` too when they need it. To leave single fields as they are, name them in `Except` instead, as in `m.Replace(middleware.TrimStrings{Except: []string{"snippet"}})`, and remove the `Without`. `ConvertEmptyStrings` has an `Except` too.

The report is only in a program, package `main`, since `main` may change the options that another package builds. The call is mostly in another package. Then the report is at the `main` function, and names the call:

⚠️ `cmd/server/main.go:9:6: Without, in the call at app/routes/web.go:12, excludes no middleware.TrimStrings in this application, since Laravel runs it on every request before it chooses a route`

This report names no fix. Another application of the module may share the route and move the middleware, and then it needs the call.

#### A check of scopes that takes off the others

`auth.RequireScopes` and `auth.RequireAnyScope` make middleware of one type, whatever scopes they name, and `Without` matches middleware by its type. So a `Without` of one check takes off each other that the route has, or gets later. The route is then open to a token with any scopes.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
-route.Middleware(auth.RequireScopes("orders:read")).Group(
-	func(route *routing.Router) {
-		route.Get("/orders", show)
-		route.Post("/orders", show).
-			Middleware(auth.RequireScopes("orders:write")).
-			Without(auth.RequireScopes("orders:read"))
-	})
+route.Get("/orders", show).
+	Middleware(auth.RequireScopes("orders:read"))
+route.Post("/orders", show).
+	Middleware(auth.RequireScopes("orders:write"))
```

</td>
<td>⚠️ <code>Without takes off auth.RequireScopes("orders:write") too, since it leaves out every check of scopes, whatever it names: remove it, and register the route on a router without auth.RequireScopes("orders:read")</code></td>
</tr>
</tbody>
</table>

## When it stays silent

### Silent cases of `middlewarestack`

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
func bootstrap() laravel.Options {
	return laravel.Options{
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Remove(middleware.TrimStrings{})
			m.Web.Append(middleware.TrimStrings{Except: []string{"bio"}})
		},
	}
}
```

</td>
<td>The default one is taken out, so the one that is added runs alone.</td>
</tr>
<tr>
<td>

```go
func bootstrap() laravel.Options {
	return laravel.Options{
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Web.Append(middleware.ValidateCSRFToken{OriginOnly: true})
		},
	}
}
```

</td>
<td>`OriginOnly` makes the check stricter, which a second middleware does.</td>
</tr>
<tr>
<td>

```go
func bootstrap(paths []string) laravel.Options {
	return laravel.Options{
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			for _, path := range paths {
				m.Web.Append(middleware.ValidateCSRFToken{
					Except: []string{path},
				})
			}
		},
	}
}
```

</td>
<td>Of one `Replace` for each path, only the last would stay.</td>
</tr>
<tr>
<td>

```go
func bootstrap() laravel.Options {
	return laravel.Options{
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			configure(m)
			m.Web.Append(middleware.TrimStrings{Except: []string{"bio"}})
		},
	}
}
```

</td>
<td>A function that gets `m` may take the default one out.</td>
</tr>
<tr>
<td>

```go
func bootstrap() laravel.Options {
	options := laravel.Options{
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Web.Append(middleware.ValidateCSRFToken{
				Except: []string{"webhooks/*"},
			})
		},
	}
	base := options.Middleware
	options.Middleware = func(m *laravel.Middleware, c *config.Config) {
		m.Remove(middleware.ValidateCSRFToken{})
		base(m, c)
	}

	return options
}
```

</td>
<td>The program reads the option, so another function may run the first one after it changes the stacks.</td>
</tr>
<tr>
<td>

```go
func bootstrap() laravel.Options {
	return laravel.Options{
		Middleware: func(m *laravel.Middleware, c *config.Config) {
			if c.App.Debug {
				m.Web.Append(middleware.ValidateCSRFToken{
					Except: []string{"*"},
				})
			} else {
				m.Web.Append(middleware.ValidateCSRFToken{
					Except: []string{"webhooks/*"},
				})
			}
		},
	}
}
```

</td>
<td>Neither has an effect, but no single one can take the place of both.</td>
</tr>
<tr>
<td>

```go
func bootstrap() laravel.Options {
	return laravel.Options{
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.StatefulAPI = true
			m.Web.Append(middleware.ValidateCSRFToken{
				Except: []string{"api/webhooks/*"},
			})
		},
	}
}
```

</td>
<td>With <code>StatefulAPI</code>, API routes run the last <code>EncryptCookies</code> and <code>ValidateCSRFToken</code> of the web group, so the setting works there. On web routes it still has no effect. Pass yours to <code>m.Replace</code>, which works on both.</td>
</tr>
<tr>
<td>

```go
func bootstrap() laravel.Options {
	return laravel.Options{
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.TrustedProxies = []string{cfg.App.Name, "load-balancer"}
		},
	}
}
```

</td>
<td>The first entry isn't constant. It may be a <code>*</code>, after which nothing is read. Only a list that is written in the assignment is read, and not one of a variable or of <code>append</code>.</td>
</tr>
<tr>
<td>

```go
func bootstrap() laravel.Options {
	return laravel.Options{
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.TrustedProxies = []string{"load-balancer"}
			if cfg.App.Debug {
				m.TrustedProxies = nil
			}
		},
	}
}
```

</td>
<td>Only the last place that names the setting is read, since a later one may change it. A function that is given <code>m</code> may change it too.</td>
</tr>
<tr>
<td>

```go
func bootstrap() laravel.Options {
	return laravel.Options{
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.TokenPrefix = "app:"
			m.Tokens = cfg.App.Debug
		},
	}
}
```

</td>
<td>Without <code>Tokens</code>, the framework ignores the prefix. It has to be set to <code>true</code> wherever the prefix is set.</td>
</tr>
</tbody>
</table>

Only a middleware that is written out in a function that `laravel.Options.Middleware` names is read. A program that anywhere reads that option, sets a whole stack, or takes out what the analyzer can't tell has no report. Nor has a middleware whose type the program takes out, or adds in other code. A function that a package gives by another name, such as one that another package declares, isn't followed. The cases are in [`loosened`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/app/loosened), and those of the settings in [`untrusted.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/app/untrusted/untrusted.go).

### Silent cases of `corsorigin`

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
func bootstrap(origins []string) laravel.Options {
	return laravel.Options{
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Replace(middleware.HandleCORS{
				AllowCredentials: true,
				AllowedOrigins:   origins,
			})
		},
	}
}
```

</td>
<td>The origins aren't written here.</td>
</tr>
<tr>
<td>

```go
func bootstrap() laravel.Options {
	return laravel.Options{
		Middleware: func(m *laravel.Middleware, c *config.Config) {
			if c.App.Debug {
				m.Replace(middleware.HandleCORS{AllowCredentials: true})
			}
		},
	}
}
```

</td>
<td>The middleware is added only sometimes, as on a developer's machine.</td>
</tr>
<tr>
<td>

```go
func open(m *laravel.Middleware) {
	m.Replace(middleware.HandleCORS{AllowCredentials: true})
}
```

</td>
<td>The function may be called only sometimes. A function that the package itself gives to <code>laravel.Options.Middleware</code> is read.</td>
</tr>
<tr>
<td>

```go
func bootstrap() laravel.Options {
	return laravel.Options{
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Replace(middleware.HandleCORS{
				AllowedOriginPatterns: []*regexp.Regexp{
					regexp.MustCompile(`\w+\.com$`),
				},
			})
		},
	}
}
```

</td>
<td>The pattern lets in domains that nobody lists.</td>
</tr>
<tr>
<td>

```go
func bootstrap() laravel.Options {
	return laravel.Options{
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Replace(middleware.HandleCORS{
				AllowedOriginPatterns: []*regexp.Regexp{
					regexp.MustCompile(`app\.example\.com$`),
				},
			})
		},
	}
}
```

</td>
<td>It matches <code>https://evil-app.example.com</code> too, which only the owner of <code>example.com</code> can have.</td>
</tr>
<tr>
<td>

```go
func bootstrap() laravel.Options {
	return laravel.Options{
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Replace(middleware.HandleCORS{
				AllowedOriginPatterns: []*regexp.Regexp{
					regexp.MustCompile(`^http://localhost:\d+`),
				},
			})
		},
	}
}
```

</td>
<td>No host can follow the port.</td>
</tr>
</tbody>
</table>

The cases are in [`cors`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/app/cors).

### Silent cases of `middlewareexclusion`

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
skipped := web.MiddlewareFunc(
	func(r *web.Request, next web.Next) *web.Response {
		return next(r)
	},
)
route.Middleware(skipped).Get("/about", show).Without(skipped)
```

</td>
<td>A function literal in a variable may be added as middleware too.</td>
</tr>
<tr>
<td>

```go
route.Get("/about", show).Without(middleware.ValidateCSRFToken{})
```

</td>
<td>The <code>web</code> group runs this middleware, and <code>Without</code> takes it out.</td>
</tr>
<tr>
<td>

```go
orders := route.Middleware(auth.RequireScopes("orders:read"),
	auth.RequireScopes("orders:write"))
orders.Get("/orders", show).Without(auth.RequireScopes())
```

</td>
<td>A check that names no scope stands for all of them. So does a <code>Without</code> that names each one. The order of the names makes no difference: <code>auth.RequireScopes("a", "b")</code> and <code>auth.RequireScopes("b", "a")</code> are one check.</td>
</tr>
<tr>
<td>

```go
orders := route.Middleware(auth.RequireScopes("orders:write"))
orders.Get("/orders", show).Without(auth.RequireScopes("any"))
```

</td>
<td>No check with that name is there, so the <code>Without</code> may be meant for the one that is. Nor is one reported beside a check whose scopes aren't constants, or on a router that the package gets from elsewhere without a check that shows here.</td>
</tr>
</tbody>
</table>

A global middleware isn't reported either when:

- the program names its type anywhere else, such as `m.Web.Append(middleware.TrimStrings{})`, since a route may then have it in its stack,
- the program reads `Global` of `*laravel.Middleware` other than to call a method, such as `m.Web = append(m.Web, m.Global...)`,
- the program doesn't know the function that changes its stacks where it gives it to the application, such as one in a variable or a parameter in `laravel.Options{Middleware: change}`, or assigns it, as in `o.Middleware = change`,
- no program that builds `laravel.Options` imports the call's package,
- the call is in a package of another module, whose docs may ask the application to move the middleware,
- the call is in a test.

The cases are in [`excluded`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/route/excluded).

package cors

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"pgregory.net/rapid"

	"github.com/mpyw/laravel-go-lint/internal/random"
)

// obeyed are the patterns that a reader writes who does what an advice says, in each
// way that it names. whole is the one that takes the ports that the first pattern takes.
func obeyed(t rapid.TB, pattern, advice string) (all []string, whole string) {
	const port = `(:\d+)?$`
	first, second := "", ""
	switch {
	case strings.HasPrefix(advice, ": end it with $"):
		first, second = pattern+"$", ", or with "+port+" to allow any port"
		if rest := strings.TrimPrefix(advice, ": end it with $"); rest == "" {
			return []string{first}, first
		} else if rest != second {
			t.Fatalf("no one knows how to do %q", advice)
		}

		return []string{first, pattern + port}, pattern + port
	case strings.HasPrefix(advice, `: escape it with a \, as in `):
		first = strings.TrimPrefix(advice, `: escape it with a \, as in `)

		return []string{first}, first
	case !strings.HasPrefix(advice, ": write "):
		t.Fatalf("no one knows how to do %q", advice)
	}
	first, offered := strings.CutSuffix(strings.TrimPrefix(advice, ": write "), ", or end it with "+port+" to allow any port")
	if !offered {
		return []string{first}, first
	}
	whole = strings.TrimSuffix(first, "$") + port

	return []string{first, whole}, whole
}

// Origins of the sites that the patterns of the tests name, and of others.
var owned, foreign = func() (owned, foreign []string) {
	all := func(host string) []string {
		var origins []string
		for _, port := range []string{"", ":1", ":3000", ":9999"} {
			origins = append(origins, "https://"+host+port, "http://"+host+port)
		}

		return origins
	}
	for _, name := range []string{"example.com", "example.org", "example.co.jp", "example.co.uk", "my-shop.com", "vercel.app", "myapp.test"} {
		// No one can register a name under .test.
		if name != "myapp.test" {
			foreign = append(foreign, slices.Concat(all("evil"+name), all("x-evil-"+name))...)
		}
		for _, sub := range []string{"", "www.", "app.", "admin.", "my-app-1.", "a.b.", "app.staging.", "pr-12.preview.", "12."} {
			owned = append(owned, all(sub+name)...)
			foreign = append(foreign, all(sub+name+".attacker.net")...)
			foreign = append(foreign, all(sub+strings.Replace(name, ".", "x.", 1))...)
			if sub != "" && name != "myapp.test" {
				foreign = append(foreign, all(strings.TrimSuffix(sub, ".")+"x"+name)...)
			}
		}
	}
	for _, name := range []string{"localhost", "127.0.0.1"} {
		owned = append(owned, all(name)...)
		foreign = append(foreign, all(name+".attacker.net")...)
	}
	for _, host := range []string{"a", "attacker.net", "nas.local", "a.co.jp", "10.0.0.5", "10.attacker.net", "192.168.1.2"} {
		foreign = append(foreign, all(host)...)
	}

	return owned, foreign
}()

// follow does what a report on a pattern says. Each pattern that comes of it must be another
// than the first, match no origin that the first one refused, and none of another site, and
// have no report of its own. One of them must match each origin of the named sites that the
// first one did.
func follow(t rapid.TB, pattern, advice string) {
	old := regexp.MustCompile(pattern)
	all, whole := obeyed(t, pattern, advice)
	for _, write := range all {
		if write == pattern {
			t.Errorf("the advice for %s is to leave it as it is", pattern)
		}
		fixed, err := regexp.Compile(write)
		if err != nil {
			t.Fatal(err)
		}
		if i := slices.IndexFunc(foreign, fixed.MatchString); i >= 0 {
			t.Errorf("%s, in place of %s, lets %s in", write, pattern, foreign[i])
		}
		if other, _ := hole(write); other != "" {
			t.Errorf("%s, in place of %s, has a report, for %s", write, pattern, other)
		}
		for _, o := range owned {
			// A pattern that names its ports isn't written for another.
			named := !strings.Contains(pattern, "3000") || strings.HasSuffix(o, ":3000") || strings.Count(o, ":") == 1
			switch {
			case fixed.MatchString(o) && !old.MatchString(o):
				t.Errorf("%s lets %s in, which %s refused", write, o, pattern)
			case !fixed.MatchString(o) && old.MatchString(o) && named && (write == whole || strings.Count(o, ":") == 1):
				t.Errorf("%s refuses %s, which %s let in", write, o, pattern)
			}
		}
	}
}

// TestAdviceLetsInTheMeantOriginsOnly follows the report on each of many usual
// patterns.
func TestAdviceLetsInTheMeantOriginsOnly(t *testing.T) {
	const none, silent = "none", "silent"
	for pattern, want := range map[string]string{
		// No $ ends these.
		`https://.*\.example\.com`:                       "$ ends",
		`https://.*.example.com`:                         "$ ends",
		`https://.+.example.com`:                         "$ ends",
		`https://.*example.com`:                          "$ ends",
		`^https://.*example\.com`:                        "$ ends",
		`^https?://.*example\.com`:                       "$ ends",
		`^https://.*example\.co\.jp`:                     "$ ends",
		`^https://app.example.com`:                       "$ ends",
		`^https://app\.example\.com`:                     "$ ends",
		`^https://app.staging.example.com`:               "$ ends",
		`^https://(app|admin)\.example\.com`:             "$ ends",
		`^https://(app|admin).example.com`:               "$ ends",
		`https://(.+\.)?example\.com`:                    "$ ends",
		`https?://([a-z0-9-]+\.)*example\.com`:           "$ ends",
		`^https:\/\/pr-\d+\.preview\.example\.com`:       "$ ends",
		`^https:\/\/pr-\d+.preview.example.com`:          "$ ends",
		`https://my-app-.*\.vercel\.app`:                 "$ ends",
		`https://my-app-.*.vercel.app`:                   "$ ends",
		`^https://example\.com|^https://example\.org`:    none,
		`^https://www.example.com|^https://example.org`:  none,
		`^(https://)?example\.com`:                       none,
		`^https://[a-z]+\.example\.com(:[0-9]+)?`:        "$ ends",
		`(?i)^https://example\.com`:                      none,
		`http://localhost(:\d+)?`:                        "$ ends",
		`^https?://localhost`:                            "$ ends",
		`^http://127.0.0.1`:                              "$ ends",
		`^https?://(localhost|app\.example\.com)(:\d+)?`: none,
		`^https://example\.co\.jp`:                       "$ ends",
		// The group is of names that must be there.
		`(app|api)\.example\.com`:     "$ ends",
		`(staging|www)\.example\.com`: "$ ends",
		`(www)\.example\.com(:\d+)?`:  "$ ends",
		`(app|api)-eu\.example\.com`:  "$ ends",
		`(app|api)\.example\.com$`:    silent,
		`(app|api).example.com`:       none,
		// The name of the site is in a part that isn't written out.
		`^https://[a-z0-9-]*example\.co\.uk$`: none,
		`^https://[a-z0-9-]*example\.co\.uk`:  none,
		`^https://.*-example\.co\.uk$`:        none,
		`^https://[\w.-]*example\.co\.uk`:     none,
		`https://.+?example\.co\.uk:\d.*`:     none,
		`^https://.*?example\.co\.jp$`:        none,
		`^https://.*?example\.com\.au$`:       none,
		`^https://[a-z]*example.co.uk$`:       none,
		`^https://www.example.co.jp`:          "$ ends",
		// The site may be the whole host, and its start is open.
		`example\.me\.uk`:              none,
		`(www\.)?example.me.uk$`:       none,
		`https://.*example\.me\.uk`:    none,
		`^https://.+app\.example\.com`: none,
		`^https://example\.me\.uk`:     "$ ends",
		`^https://.*\.example\.me\.uk`: "$ ends",
		// No ^ starts these.
		`example.com`:                             "^ starts",
		`example\.com`:                            "^ starts",
		`example\.com$`:                           "^ starts",
		`(?i)example\.com$`:                       none,
		`example\.com(:\d+)?`:                     "^ starts",
		`example.com(:\d+)?$`:                     "^ starts",
		`(www\.)?example\.com$`:                   "^ starts",
		`(www\.)?example\.com`:                    "^ starts",
		`(www.)?example.com`:                      "^ starts",
		`(.+\.)?example\.com$`:                    "^ starts",
		`\bexample\.com$`:                         none,
		`example\.(com|org)$`:                     none,
		`example\.(com|org)`:                      none,
		`example\.com|example\.org`:               none,
		`[^.]+\.example\.com$|example\.com$`:      none,
		`my-shop\.com$`:                           "^ starts",
		`example\.co\.jp$`:                        "^ starts",
		`example.co.jp`:                           "^ starts",
		`(example\.com|example\.co\.jp)(:\d+)?$`:  none,
		`^https://example\.com$|example\.org$`:    none,
		`example\.com$|^https?://localhost:\d+$`:  none,
		`example\.com$|^https://www\.my-shop.com`: none,
		// Only a dot is left of these.
		`^https://app.example.com$`:            ". in",
		`https://.*.example.com$`:              ". in",
		`https://.*.example.com(:\d+)?$`:       ". in",
		`^https://(www.)?example.com$`:         ". in",
		`^https://pr-\d+.preview.example.com$`: ". in",
		`^https://www.example.co.jp$`:          ". in",
		// A name that ends with the domain gets in.
		`^https://.*example\.com$`: "require a",
		// These let in what they say, or what no advice here would mend.
		`^https://app\.example\.com$`:              silent,
		`^https://example.com$`:                    silent,
		`\.example\.com$`:                          silent,
		`(^|\.)example\.com$`:                      silent,
		`^https?://([^/]+\.)?example\.com(:\d+)?$`: silent,
		`app\.example\.com$`:                       silent,
		`//example\.com$`:                          silent,
		`^https://example\.com:8443`:               silent,
		`localhost:\d+`:                            silent,
		`\d+\.example\.com$`:                       silent,
		`^https://[a-z-]+\.example\.com$`:          silent,
		// Their hole is certain, and what they are written for isn't.
		`^https://.*-example\.com$`:              none,
		`^https?://.*\.example\.com:?.*$`:        none,
		`^\Qhttps://a.com`:                       none,
		`^https://app\.example\.com$|^https?://`: silent,
		// The pattern names its ports.
		`^https://.*example\.com(:3000)?$`:        "require a",
		`^https://.*example\.com(:(3000|8080))?$`: "require a",
		`^https://app\.example\.com(:3000)?`:      "$ ends",
		`^https://app\.example\.com:3000.*`:       silent,
		`^https://app\.example\.com.*$`:           "before the $",
		// A right visitor may be one of my-dev.example.com, and not of example.com.
		`^https://.*dev\.example\.com`: none,
		`https://.+example\.com$`:      "require a",
		// No one can register a name like a private one, but a host may go on.
		`^https://.*myapp\.test$`: silent,
		`^https?://myapp\.test`:   "$ ends",
		`myapp\.local$`:           silent,
		// These name no site.
		`^https?://.*$`:                   silent,
		`^https://.+$`:                    silent,
		`^https?://[^/]+$`:                silent,
		`^https?://[\w.-]+(:\d+)?$`:       silent,
		`^https?://.*\.test$`:             silent,
		`^https?://.+\.local(:\d+)?$`:     silent,
		`\.local$`:                        silent,
		`\.internal$`:                     silent,
		`\.corp$`:                         silent,
		`\.test$`:                         silent,
		`\.dev$`:                          silent,
		`\.co\.jp$`:                       silent,
		`^https://.*\.co\.jp$`:            silent,
		`.*`:                              silent,
		`^https?://.*:3000$`:              silent,
		`^http://10\..*$`:                 silent,
		`^http://192\.168\..*$`:           silent,
		`^https://shop\d\.com`:            silent,
		`^https://[a-z]+\.com$`:           silent,
		`^https?://([\w-]+\.)+[a-z]{2,}$`: silent,
	} {
		t.Run(pattern, func(t *testing.T) {
			_, cause := hole(pattern)
			advice := ""
			if cause != "" {
				advice = mend(pattern)
			}
			switch {
			case want == silent && cause != "", want != silent && cause == "",
				want == none && advice != "", want != silent && want != none && (!strings.Contains(cause, want) || advice == ""):
				t.Fatalf("the report is %q, with %q", cause, advice)
			case advice != "":
				follow(t, pattern, advice)
			}
		})
	}
}

// TestAdviceOnRandomPatterns follows the report on patterns that are put together from
// usual starts, hosts, and ends. Some name no site, and have no report.
func TestAdviceOnRandomPatterns(t *testing.T) {
	sites := []string{`example\.com`, `example.com`, `app\.example\.com`, `app.example.com`, `example\.co\.jp`, `example.co.jp`, `example\.co\.uk`, `example.co.uk`, `(example\.com|example\.org)`, `(app|admin).example.com`, `(?:www\.)?my-shop.com`, `my-app-.*\.vercel\.app`, `[a-z]*example\.com`, `-example\.com`, `myapp\.test`, `example[.]com`, "localhost", `127.0.0.1`, `example\.com$|example\.org`}
	nameless := []string{"", ".*", ".+", "[^/]+", `[\w.-]+`, `[a-z]+\.com`, `shop\d\.com`, `.*\.test`, `\.local`, `.*\.internal`, `\.co\.jp`, `10\..*`, `192\.168\..*`}
	pick := func(of ...string) *rapid.Generator[string] {
		return rapid.Custom(func(t *rapid.T) string { return random.Pick(random.From(t), of...) })
	}
	starts := pick("", "^", "https://", "^https://", "^https?://", "http://", `^https:\/\/`, "^(https?://)?", "//", "(?i)^https://")
	befores := pick("", ".", `\.`, ".*", ".+", `.*\.`, `.+\.`, `.*.`, `.+.`, "[^/]+", "[^/]*", `[^.]+\.`, `[^.]+.`, `(.*\.)?`, `(.+.)?`, `(^|\.)`, `(www.)?`, `(www\.|api\.)?`, `[a-z0-9-]+\.`, `([a-z0-9-]+\.)*`, `pr-\d+.preview.`,
		`(app|api)\.`, `(app|admin).`, `(staging|www)\.`, `(?:www)\.`, `(app|admin)-x\.`, `[a-z0-9-]*`, `[\w.-]*`, `[a-z]+`, `.*?`, `.+?`, `.*?\.`, `.*-`, `[a-z]*-`)
	ends := pick("", "$", ".*", ".*$", ".+$", `(:\d+)?`, `(:\d+)?$`, `:\d+$`, `(:3000)?`, `(:3000)?$`, `(:(3000|8080))?$`, ":3000$", `:3000`, `\b`, "/?$", "|localhost", `$|^https?://.*\.test$`)
	advised, bare, none := 0, 0, 0
	random.Check(t, 3000, func(t *rapid.T) {
		if rapid.IntRange(0, 4).Draw(t, "nameless") == 4 {
			pattern := pick("^https?://", "^https://", "^http://", "").Draw(t, "start") + pick(nameless...).Draw(t, "host") + pick("", "$", `(:\d+)?$`, ":3000$").Draw(t, "end")
			if other, cause := hole(pattern); other != "" {
				t.Fatalf("%s names no site, and has a report: %s, since %s", pattern, other, cause)
			}
			none++

			return
		}
		pattern := starts.Draw(t, "start") + befores.Draw(t, "before") + pick(sites...).Draw(t, "host") + ends.Draw(t, "end")
		other, _ := hole(pattern)
		if other == "" {
			return
		}
		if !regexp.MustCompile(pattern).MatchString(other) {
			t.Fatalf("%s doesn't match %s", pattern, other)
		}
		if advice := mend(pattern); advice != "" {
			advised++
			follow(t, pattern, advice)
		} else {
			bare++
		}
	})
	t.Logf("%d with advice, %d without, and %d that name no site", advised, bare, none)
	if min(advised, bare, none) < 200 {
		t.Error("one of them is rare")
	}
}

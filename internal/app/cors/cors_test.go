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
	for _, host := range []string{"my-app-evil.vercel.app", "a", "attacker.net", "nas.local", "a.co.jp", "10.0.0.5", "10.attacker.net", "192.168.1.2"} {
		foreign = append(foreign, all(host)...)
	}

	return owned, foreign
}()

// suffixes are the names of two labels in the tests that anyone registers a name under.
var suffixes = []string{"co.jp", "co.uk", "com.au", "me.uk", "vercel.app"}

// owner is the name that someone has registered of host, or "" for a suffix itself.
func owner(host string) string {
	labels := strings.Split(host, ".")
	n := 2
	if slices.ContainsFunc(suffixes, func(suffix string) bool { return host == suffix || strings.HasSuffix(host, "."+suffix) }) {
		n = 3
	}
	if len(labels) < n {
		return ""
	}

	return strings.Join(labels[len(labels)-n:], ".")
}

var (
	// unwritten are the parts of a pattern that stand for more than what is written.
	unwritten = regexp.MustCompile(`\\[bdw]|\[[^\[\]]*\]|\.[*+]`)
	// host is a name of a domain among the rest of a pattern.
	host = regexp.MustCompile(`[a-z0-9-]+(?:\.[a-z0-9-]+)*\.[a-z]{2,}`)
	// inner is a group without another in it.
	inner = regexp.MustCompile(`\((?:\?:)?([^()]*)\)([?*]?)`)
)

// ungrouped are the patterns that a pattern with groups stands for: each has one name of each
// group in its place, or none where the group may be left out.
func ungrouped(pattern string) []string {
	m := inner.FindStringSubmatchIndex(pattern)
	if m == nil {
		return []string{pattern}
	}
	names := strings.Split(pattern[m[2]:m[3]], "|")
	if m[4] < m[5] {
		names = append(names, "")
	}
	var all []string
	for _, name := range names {
		all = append(all, ungrouped(pattern[:m[0]]+name+pattern[m[1]:])...)
	}

	return all
}

// attacks are origins of others than the owners of the hosts that a pattern writes out, made
// from these hosts: longer names, hosts that go on, and hosts with a letter for a dot. It
// asks nothing of the check.
func attacks(pattern string) []string {
	var written []string
	for _, one := range ungrouped(pattern) {
		plain := strings.NewReplacer(`\.`, ".", "[.]", ".", `\/`, "/").Replace(one)
		written = append(written, host.FindAllString(unwritten.ReplaceAllString(plain, "#"), -1)...)
	}
	owners := map[string]bool{}
	for _, name := range written {
		owners[owner(name)] = true
	}
	var origins []string
	for _, name := range written {
		if owner(name) == "" || strings.HasSuffix(name, ".test") {
			continue
		}
		names := []string{"x" + name, "evil" + name, "evil-" + name, "evil1" + name, "a.evil-" + name, "my-app-evil" + name, name + ".evil.net", "www." + name + ".evil.net"}
		for i := range strings.LastIndexByte(name, '.') {
			if name[i] == '.' {
				names = append(names, name[:i]+"x"+name[i+1:], "www."+name[:i]+"x"+name[i+1:])
			}
		}
		for _, other := range names {
			if own := owner(other); own != "" && !owners[own] {
				for _, port := range []string{"", ":3000", ":8443"} {
					origins = append(origins, "https://"+other+port, "http://"+other+port)
				}
			}
		}
	}

	return origins
}

// TestAttacksFindTheOtherSite holds that attacks gets into patterns that only end a match
// where a name before a host is written out in part.
func TestAttacksFindTheOtherSite(t *testing.T) {
	for _, pattern := range []string{
		`^https://.*?example\.me\.uk$`, `^https://[\w-]+example\.me\.uk$`, `^https://.*-example\.me\.uk$`, `^https://[a-z]*example\.me\.uk(:\d+)?$`,
		`^https://.*?example\.com$`, `^https://www.example.com$`, `^https://example\.com`,
		`(my-app|my-admin)\.vercel\.app$`, `(?:my-app|my-admin)\.vercel\.app(:\d+)?$`, `^https://.*(my-app|x)\.vercel\.app$`, `^https://.my-app\.vercel\.app$`, `^https://.(my-app|x)\.vercel\.app$`,
	} {
		if !slices.ContainsFunc(attacks(pattern), regexp.MustCompile(pattern).MatchString) {
			t.Errorf("no attack gets into %s", pattern)
		}
	}
	for _, pattern := range []string{`^https://([^/]+\.)?example\.me\.uk$`, `^https://app\.example\.com(:\d+)?$`, `^https://(my-app|my-admin)\.vercel\.app$`} {
		if i := slices.IndexFunc(attacks(pattern), regexp.MustCompile(pattern).MatchString); i >= 0 {
			t.Errorf("%s gets into %s", attacks(pattern)[i], pattern)
		}
	}
}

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
		for _, others := range [][]string{foreign, attacks(pattern)} {
			if i := slices.IndexFunc(others, fixed.MatchString); i >= 0 {
				t.Errorf("%s, in place of %s, lets %s in", write, pattern, others[i])
			}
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
		`^https:\/\/[a-z]+\.preview\.example\.com`:       "$ ends",
		`^https:\/\/\d+.preview.example.com`:             none,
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
		// Each name of the group may be the end of another.
		`(my-app|my-admin)\.vercel\.app`:            none,
		`(my-app|my-admin)\.vercel\.app(:\d+)?`:     none,
		`(?:my-app|my-admin)\.vercel\.app(:3000)?`:  none,
		`^https://.my-app\.vercel\.app`:             none,
		`^https://.(my-app|my-admin)\.vercel\.app`:  none,
		`^https://.*(my-app|my-admin)\.vercel\.app`: none,
		`^https://(.*\.|example\.)co\.uk`:           none,
		`^https://(.*\.|example\.)me\.uk`:           none,
		`^https://(app|api)?example\.me\.uk`:        none,
		`^https://(my-app|my-admin)\.vercel\.app`:   "$ ends",
		`https://(my-app|my-admin).vercel.app$`:     ". in",
		`^https://.*\.(app|api)\.example\.com`:      "$ ends",
		`(app|api)\.example\.com`:                   none,
		`(staging|www)\.example\.com`:               none,
		`(www)\.example\.com(:\d+)?`:                none,
		`(app|api)-eu\.example\.com`:                none,
		`(app|api)\.example\.com$`:                  silent,
		`(app|api).example.com`:                     none,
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
		// A name before the host is written out in part, and the host may be one that
		// anyone registers a name under.
		`^https://.*?example\.me\.uk`:                 none,
		`^https://.*?example\.me\.uk$`:                silent,
		`^https://.*?example.me.uk$`:                  none,
		`^https://.+?example\.me\.uk(:\d+)?`:          none,
		`^https://[\w-]+example\.me\.uk`:              none,
		`^https://[\w-]*example\.me\.uk:3000$`:        silent,
		`^https://.*-example\.me\.uk`:                 none,
		`^https://[a-z]*example\.me\.uk`:              none,
		`^https://(www\.)?[a-z]*example\.me\.uk`:      none,
		`^https://[a-z]example\.me\.uk`:               none,
		`^https://\w+example\.me\.uk`:                 none,
		`^https://\dexample.me.uk`:                    none,
		`^https://a*example\.me\.uk`:                  none,
		`^https://(a|b)*example\.me\.uk`:              none,
		`^https://(.*?example\.)?me\.uk`:              none,
		`^https:\/\/pr-\d+\.preview\.example\.com`:    none,
		`^https://pr-\d+.preview.example.com$`:        none,
		`https://my-app-.*\.vercel\.app`:              none,
		`https://my-app-.*.vercel.app`:                none,
		`^https://(app|api)-eu\.example\.me\.uk`:      none,
		`^https://[a-z-]+\.example\.me\.uk(:\d+)?`:    "$ ends",
		`^https://([a-z-]+\.)?example\.me\.uk:3000.*`: silent,
		// No ^ starts these.
		`example.com`:                             "^ starts",
		`example\.com`:                            "^ starts",
		`example\.com$`:                           "^ starts",
		`(?i)example\.com$`:                       none,
		`example\.com(:\d+)?`:                     "^ starts",
		`example.com(:\d+)?$`:                     "^ starts",
		`(www\.)?example\.com$`:                   none,
		`(www\.)?example\.com`:                    none,
		`(www.)?example.com`:                      none,
		`(.+\.)?example\.com$`:                    none,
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
		`^https://app.example.com$`:         ". in",
		`https://.*.example.com$`:           ". in",
		`https://.*.example.com(:\d+)?$`:    ". in",
		`^https://(www.)?example.com$`:      ". in",
		`^https://\d+.preview.example.com$`: none,
		`^https://(\d+.)?example.com$`:      none,
		`^https://www.example.co.jp$`:       ". in",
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
		`https://.+example\.com$`:      none,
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
	sites := []string{`example\.com`, `example.com`, `app\.example\.com`, `app.example.com`, `example\.co\.jp`, `example.co.jp`, `example\.co\.uk`, `example.co.uk`, `example\.me\.uk`, `example.me.uk`, `app\.example\.me\.uk`, `example\.com\.au`, `(example\.com|example\.org)`, `(app|admin).example.com`, `(?:www\.)?my-shop.com`, `my-app-.*\.vercel\.app`, `[a-z]*example\.com`, `-example\.com`, `myapp\.test`, `example[.]com`, "localhost", `127.0.0.1`, `example\.com$|example\.org`, `my-app\.vercel\.app`, `(my-app|my-admin)\.vercel\.app`}
	nameless := []string{"", ".*", ".+", "[^/]+", `[\w.-]+`, `[a-z]+\.com`, `shop\d\.com`, `.*\.test`, `\.local`, `.*\.internal`, `\.co\.jp`, `10\..*`, `192\.168\..*`}
	pick := func(of ...string) *rapid.Generator[string] {
		return rapid.Custom(func(t *rapid.T) string { return random.Pick(random.From(t), of...) })
	}
	starts := pick("", "^", "https://", "^https://", "^https://", "^https://", "https://", "^https?://", "http://", `^https:\/\/`, "^(https?://)?", "//", "(?i)^https://")
	befores := pick("", ".", `\.`, ".*", ".+", `.*\.`, `.+\.`, `.*.`, `.+.`, "[^/]+", "[^/]*", `[^.]+\.`, `[^.]+.`, `(.*\.)?`, `(.+.)?`, `(^|\.)`, `(www.)?`, `(www\.|api\.)?`, `[a-z0-9-]+\.`, `([a-z0-9-]+\.)*`, `pr-\d+.preview.`,
		`(app|api)\.`, `(app|admin).`, `(staging|www)\.`, `(?:www)\.`, `(app|admin)-x\.`, `[a-z0-9-]*`, `[\w.-]*`, `[a-z]+`, `.*?`, `.+?`, `.*?\.`, `.*-`, `[a-z]*-`, `[\w-]+`, `\w*`, `[a-z]`, `.*?www\.`, `\d+-app\.`, `app-\d+\.`, `(.*?app\.)?`)
	// Groups of any names, with what may come after them.
	groups := rapid.Custom(func(t *rapid.T) string {
		names := rapid.SliceOfN(pick("app", "api", "my-app", "www", "eu-1", "app", "api", `app\.`, "www.", ".*", `[a-z]+\.`, `pr-\d+`), 1, 3).Draw(t, "names")

		return pick("", "", ".", ".*", `.*\.`).Draw(t, "ahead") + pick("(", "(?:").Draw(t, "open") + strings.Join(names, "|") + ")" + pick("", "", "?", "*").Draw(t, "times") + pick(`\.`, `\.`, ".", "", `-x\.`).Draw(t, "after")
	})
	ends := pick("", "$", ".*", ".*$", ".+$", `(:\d+)?`, `(:\d+)?$`, `:\d+$`, `(:3000)?`, `(:3000)?$`, `(:(3000|8080))?$`, ":3000$", `:3000`, `\b`, "/?$", "|localhost", `$|^https?://.*\.test$`)
	advised, grouped, bare, none := 0, 0, 0, 0
	random.Check(t, 10000, func(t *rapid.T) {
		if rapid.IntRange(0, 4).Draw(t, "nameless") == 4 {
			pattern := pick("^https?://", "^https://", "^http://", "").Draw(t, "start") + pick(nameless...).Draw(t, "host") + pick("", "$", `(:\d+)?$`, ":3000$").Draw(t, "end")
			if other, cause := hole(pattern); other != "" {
				t.Fatalf("%s names no site, and has a report: %s, since %s", pattern, other, cause)
			}
			none++

			return
		}
		before := rapid.OneOf(befores, groups).Draw(t, "before")
		pattern := starts.Draw(t, "start") + before + pick(sites...).Draw(t, "host") + ends.Draw(t, "end")
		other, _ := hole(pattern)
		if other == "" {
			return
		}
		if !regexp.MustCompile(pattern).MatchString(other) {
			t.Fatalf("%s doesn't match %s", pattern, other)
		}
		if advice := mend(pattern); advice != "" {
			advised++
			if strings.Contains(before, "(") {
				grouped++
			}
			follow(t, pattern, advice)
		} else {
			bare++
		}
	})
	t.Logf("%d with advice, %d of them with a group, %d without, and %d that name no site", advised, grouped, bare, none)
	if min(advised, grouped, bare, none) < 100 {
		t.Error("one of them is rare")
	}
}

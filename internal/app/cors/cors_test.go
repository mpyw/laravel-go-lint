package cors

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

// obeyed are the patterns that a reader writes who does what a report's advice
// says, in each way that it names.
func obeyed(t *testing.T, pattern, advice string) []string {
	t.Helper()
	const port = `, or with (:\d+)?$ to allow any port`
	group := "(" + pattern + ")"
	ends := func(p string) []string { return []string{p + "$", p + `(:\d+)?$`} }
	shown := func(p string) []string { return ends(strings.TrimSuffix(p, "$")) }
	alone := func(p string) []string { return []string{p + "$"} }
	forms := []struct {
		words string
		write func(shown string) []string
	}{
		{`^: end it with \$` + regexp.QuoteMeta(port) + `$`, func(string) []string { return ends(pattern) }},
		{`^: put it in a group, and end that with \$` + regexp.QuoteMeta(port) + `$`, func(string) []string { return ends(group) }},
		{`^: escape its dots(?:, put it in a group, and end that| and end it) with \$, as in (.+)` + regexp.QuoteMeta(port) + `$`, shown},
		// A pattern that names its ports is offered no second part for one.
		{`^: end it with \$$`, func(string) []string { return alone(pattern) }},
		{`^: put it in a group, and end that with \$$`, func(string) []string { return alone(group) }},
		{`^: escape its dots(?:, put it in a group, and end that| and end it) with \$, as in ([^,]+\$)$`, func(s string) []string { return []string{s} }},
		{`^: put it in a group, write (\S+) before that, and end it with \$$`, func(s string) []string { return alone(s + group) }},
		{`^: write (.+\$), or end it with \(:\\d\+\)\?\$ to allow any port$`, shown},
		{`^: write (\S+)$`, func(s string) []string { return []string{s} }},
		{`^: escape it with a \\, as in (\S+)$`, func(s string) []string { return []string{s} }},
		{`^: start it with (\S+)$`, func(s string) []string { return []string{s + pattern} }},
		{`^: put it in a group, and write (\S+) before that$`, func(s string) []string { return []string{s + group} }},
		{`^: put it in a group, write (\S+) before that, and end it with \$` + regexp.QuoteMeta(port) + `$`, func(s string) []string { return ends(s + group) }},
	}
	for _, form := range forms {
		if m := regexp.MustCompile(form.words).FindStringSubmatch(advice); m != nil {
			return form.write(m[len(m)-1])
		}
	}
	t.Fatalf("no one knows how to do %q", advice)

	return nil
}

// registered are hosts by the site that they are of.
var registered = map[string][]string{
	"example.com":    {"example.com", "www.example.com", "app.example.com", "admin.example.com", "a.b.example.com", "app.staging.example.com", "pr-12.preview.example.com", "12.example.com"},
	"example.org":    {"example.org", "www.example.org"},
	"example.co.jp":  {"example.co.jp", "www.example.co.jp"},
	"my-shop.com":    {"my-shop.com", "www.my-shop.com"},
	"vercel.app":     {"my-app-1.vercel.app"},
	"localhost":      {"localhost"},
	"127.0.0.1":      {"127.0.0.1"},
	"wwwexample.com": nil,
}

// foreign are origins of other sites, which look like those of registered.
func foreign() []string {
	var evil []string
	for name, own := range registered {
		others := []string{name + ".evil.test", name + "evil.test"}
		if strings.Contains(name, ".") && name != "127.0.0.1" {
			others = append(others, "evil-"+name, "evil"+name, "x-evil-"+name)
		}
		for _, host := range own {
			others = append(others, host+".evil.test")
			for i := range host {
				if other := host[:i] + "x" + host[i+1:]; host[i] == '.' && strings.Contains(host[i+1:], ".") && !strings.HasSuffix(other, "."+name) && name != "127.0.0.1" {
					others = append(others, other)
				}
			}
		}
		for _, other := range others {
			evil = append(evil, "https://"+other, "http://"+other, "https://"+other+":3000")
		}
	}

	return evil
}

// follow does what a report on a pattern says. The pattern that comes of it must
// match the origins that the first one is written for, and none of another site,
// and have no report of its own.
func follow(t *testing.T, pattern, advice string, evil []string) {
	t.Helper()
	meant := regexp.MustCompile(pattern)
	for _, write := range obeyed(t, pattern, advice) {
		fixed, err := regexp.Compile(write)
		if err != nil {
			t.Fatal(err)
		}
		if i := slices.IndexFunc(evil, fixed.MatchString); i >= 0 {
			t.Errorf("%s lets %s in", write, evil[i])
		}
		if other, _, _ := hole(write); other != "" {
			t.Errorf("%s has a report, for %s", write, other)
		}
		for _, own := range registered {
			for _, host := range own {
				for _, o := range []string{"https://" + host, "http://" + host, "https://" + host + ":3000", "http://" + host + ":3000"} {
					port := strings.HasSuffix(o, ":3000")
					if port && !strings.HasSuffix(write, `(:\d+)?$`) && !meant.MatchString(o) {
						continue
					}
					// A $ alone leaves out the ports, as the advice says.
					if port && strings.Contains(advice, "to allow any port") && !strings.HasSuffix(write, `(:\d+)?$`) {
						continue
					}
					if meant.MatchString(o) != fixed.MatchString(o) {
						t.Errorf("%s matches %s: %t", write, o, fixed.MatchString(o))
					}
				}
			}
		}
	}
}

// TestAdviceLetsInTheMeantOriginsOnly follows the report on each of many usual
// patterns.
func TestAdviceLetsInTheMeantOriginsOnly(t *testing.T) {
	evil := foreign()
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
		`^https://example\.com|^https://example\.org`:    "$ ends",
		`^https://www.example.com|^https://example.org`:  "$ ends",
		`^(https://)?example\.com`:                       "$ ends",
		`^https://[a-z]+\.example\.com(:[0-9]+)?`:        "$ ends",
		`(?i)^https://example\.com`:                      "$ ends",
		`http://localhost(:\d+)?`:                        "$ ends",
		`^https?://localhost`:                            "$ ends",
		`^http://127.0.0.1`:                              "$ ends",
		`^https?://(localhost|app\.example\.com)(:\d+)?`: "$ ends",
		`^https://example\.co\.jp`:                       "$ ends",
		`^https://www.example.co.jp`:                     "$ ends",
		// No ^ starts these.
		`example.com`:                             "^ starts",
		`example\.com`:                            "^ starts",
		`example\.com$`:                           "^ starts",
		`(?i)example\.com$`:                       "^ starts",
		`example\.com(:\d+)?`:                     "^ starts",
		`example.com(:\d+)?$`:                     "^ starts",
		`(www\.)?example\.com$`:                   "^ starts",
		`(www\.)?example\.com`:                    "^ starts",
		`(www.)?example.com`:                      "^ starts",
		`(.+\.)?example\.com$`:                    "^ starts",
		`\bexample\.com$`:                         "^ starts",
		`example\.(com|org)$`:                     "^ starts",
		`example\.(com|org)`:                      "^ starts",
		`example\.com|example\.org`:               "^ starts",
		`[^.]+\.example\.com$|example\.com$`:      "^ starts",
		`my-shop\.com$`:                           "^ starts",
		`example\.co\.jp$`:                        "^ starts",
		`example.co.jp`:                           "^ starts",
		`(example\.com|example\.co\.jp)(:\d+)?$`:  "^ starts",
		`^https://example\.com$|example\.org$`:    none,
		`example\.com$|^https?://localhost:\d+$`:  "^ starts",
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
	} {
		t.Run(pattern, func(t *testing.T) {
			_, cause, advice := hole(pattern)
			switch {
			case want == silent:
				if cause != "" {
					t.Fatalf("there is a report: %s%s", cause, advice)
				}

				return
			case want == none:
				if cause == "" || advice != "" {
					t.Fatalf("the report is %q, with %q", cause, advice)
				}

				return
			case !strings.Contains(cause, want) || advice == "":
				t.Fatalf("the report is %q, with %q", cause, advice)
			}
			follow(t, pattern, advice, evil)
		})
	}
}

// TestAdviceOnEachMixtureOfParts follows the report on each pattern that is put
// together from usual starts, hosts, and ends.
func TestAdviceOnEachMixtureOfParts(t *testing.T) {
	evil := foreign()
	advised := 0
	for _, start := range []string{"", "^", "https://", "^https://", "^https?://", "http://", "^(https?://)?", "//", `\.`, `(^|\.)`, `^https://.*`, `https://.*.`, `https://.+\.`, `^https://(.*\.)?`, `^https?://(www\.)?`, `(www.)?`, `[a-z0-9-]+\.`, `^https://[^/]+`} {
		for _, host := range []string{`example\.com`, `example.com`, `app\.example\.com`, `app.example.com`, `example\.co\.jp`, `example.co.jp`, `(example\.com|example\.org)`, `(app|admin).example.com`, `(?:www\.)?my-shop.com`, "localhost", `example\.com|example\.org`} {
			for _, end := range []string{"", "$", `(:\d+)?`, `(:\d+)?$`, `:\d+$`, `\b`, "/?$", ".*", "|localhost"} {
				pattern := start + host + end
				if _, _, advice := hole(pattern); advice != "" {
					advised++
					follow(t, pattern, advice, evil)
				}
			}
		}
	}
	if advised < 300 {
		t.Errorf("only %d patterns have advice", advised)
	}
}

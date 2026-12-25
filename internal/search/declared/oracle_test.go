//go:build schemaoracle

package declared

import (
	"fmt"
	"go/types"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/generated"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/random"
)

// Each seed has oracleCases packages, of oracleModels models each.
const (
	oracleCases  = 10
	oracleModels = 8
)

// oracleColumns are the columns that each model is searched by: those that the
// fields of the generated structs have, and one that none has.
var oracleColumns = []string{"id", "code", "title", "body", "user_id", "votes", "at", "place", "box_e0_title", "box_e1_votes", "nope"}

const oracleHead = `package w0

import (
	"context"
	"time"
)

var _ context.Context

type Level string

type Point struct{ X, Y int }

func (*Point) MarshalText() ([]byte, error) { return nil, nil }

var _ time.Time

`

// oracleMain runs each model alone, then the searches of those of its package that New
// takes, on an application that lists them all. Its engine finds nothing. It takes the
// imports of the packages, the columns, and the models of each package.
const oracleMain = `package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"strings"

	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/search"

%s)

var columns = %#v

type result struct {
	Errors   []string          ` + "`json:\"errors\"`" + `
	Searches map[string]string ` + "`json:\"searches\"`" + `
}

type model struct {
	value  any
	search func(ctx context.Context) map[string]string
}

func searches[T any](ctx context.Context) map[string]string {
	out := map[string]string{}
	for _, column := range columns {
		_, err := search.Query[T]("x").WhereEq(column, 1).Get(ctx)
		if err != nil {
			out["filter "+column] = err.Error()
		}
		if _, err = search.Query[T]("x").OrderBy(column).Get(ctx); err != nil {
			out["sort "+column] = err.Error()
		}
	}

	return out
}

func main() {
	_ = json.NewEncoder(os.Stdout).Encode([][]result{
%s	})
}

func run(models ...model) []result {
	out := make([]result, len(models))
	var listed []any
	for i, m := range models {
		if _, err := search.New(search.Config{Models: []any{m.value}}); err != nil {
			out[i].Errors = strings.Split(err.Error(), "\n")
			continue
		}
		listed = append(listed, m.value)
	}
	cfg := config.FromEnv(config.NewEnv(map[string]string{
		"APP_ENV":        string(config.Testing),
		"APP_KEY":        crypt.GenerateKey(crypt.AES256CBC),
		"CACHE_STORE":    "memory",
		"DATABASE_URL":   "sqlite::memory:",
		"FEATURE_STORE":  "memory",
		"SEARCH_ENGINE":  "discard",
		"SESSION_DRIVER": "memory",
	}))
	app, err := laravel.New(laravel.Options{Config: cfg, Drivers: []db.Driver{sqlite.Driver}, Logger: slog.New(slog.DiscardHandler), Searchable: listed})
	if err != nil {
		panic(err)
	}
	for i, m := range models {
		if out[i].Errors == nil {
			out[i].Searches = m.search(app.Context(context.Background()))
		}
	}

	return out
}
`

// An oracleGen writes structs at random. counts holds how many it wrote of each
// shape that the floor asks for.
type oracleGen struct {
	r      random.Rand
	src    strings.Builder
	embeds []string
	counts map[string]int
}

func (g *oracleGen) pick(of []string) string { return of[g.r.IntN(len(of))] }

// oracleTag gives a search tag, most often one that the framework takes for a
// string.
func (g *oracleGen) oracleTag() string {
	switch 11 - g.r.IntN(12) {
	case 0:
		return g.pick([]string{"txt", "", "text,", "weight", "weight=0", "text,weight=-1", "text,weight=two", "filterable;sortable", "Text", "text,weight=1.5"})
	case 1:
		return g.pick([]string{"text,prefix", "fulltext,filterable,fulltext", "weight=2,filterable", "prefix,text,txt"})
	case 2, 3, 4:
		return g.pick([]string{"filterable", "sortable", "filterable, sortable", "sortable,sortable"})
	}

	return g.pick([]string{"text", "prefix", "fulltext", "text,weight=3", "weight=2 , text", "text,filterable", "prefix,filterable,sortable"})
}

// oracleStruct writes a struct called name. key is the line of its key, or "".
func (g *oracleGen) oracleStruct(name, key string) {
	fmt.Fprintf(&g.src, "type %s struct {\n%s", name, key)
	used := map[string]bool{}
	for range 1 + g.r.IntN(6) {
		if len(g.embeds) > 0 && g.r.OneIn(4) {
			embed := g.pick(g.embeds)
			if used[embed] {
				continue
			}
			used[embed] = true
			switch star := g.pick([]string{"", "", "*"}); {
			case g.r.OneIn(3):
				g.counts["an embed with columns of its own"]++
				fmt.Fprintf(&g.src, "\tBox%s %s `db:\",embed\"`\n", strings.ToUpper(embed), embed)
			default:
				g.counts["an embedded "+star+embed[:1]]++
				fmt.Fprintf(&g.src, "\t%s%s\n", star, embed)
			}
			continue
		}
		field := g.pick([]string{"Title", "Title", "Body", "UserID", "Votes", "At", "Place", "title"})
		if used[field] {
			continue
		}
		used[field] = true
		typ := g.pick([]string{"string", "string", "string", "Level", "*string", "**Level", "int64", "uint8", "*bool", "float64", "time.Time", "Point", "*Point", "[]string", "complex64", "map[string]int", "uintptr", "any"})
		if g.r.OneIn(2) {
			typ = "string"
		}
		var tags []string
		switch 11 - g.r.IntN(12) {
		case 0:
			tags = append(tags, `db:"-"`)
		case 1:
			tags = append(tags, fmt.Sprintf("db:%q", g.pick([]string{"title", "code", "id", "body"})))
		}
		if g.r.IntN(3) > 0 {
			tags = append(tags, fmt.Sprintf("search:%q", g.oracleTag()))
		}
		tag := ""
		if tags != nil {
			tag = " `" + strings.Join(tags, " ") + "`"
		}
		fmt.Fprintf(&g.src, "\t%s %s%s\n", field, typ, tag)
	}
	g.src.WriteString("}\n\n")
}

// oracleSource writes a package of models, M0 and so on.
func (g *oracleGen) oracleSource() string {
	g.src.WriteString(oracleHead)
	for _, name := range []string{"E0", "E1", "e2"} {
		g.oracleStruct(name, "")
		g.embeds = append(g.embeds, name)
	}
	keys := []string{"\tID int64\n", "\tID int64\n", "\tID string `db:\"code\"`\n", "\tID string `search:\"filterable\"`\n", "\tID int64\n", "\tID string\n", "\tID string `search:\"text\"`\n"}
	for i := range oracleModels {
		name := fmt.Sprintf("M%d", i)
		if g.r.OneIn(3) {
			g.counts["a document"]++
			g.oracleStruct("D"+name, g.pick(append(keys, "", "", "")))
			fmt.Fprintf(&g.src, "func (%s%s) SearchDocument(context.Context) (D%s, error) { return D%s{}, nil }\n\n", g.pick([]string{"", "*"}), name, name, name)
			if g.r.IntN(5) > 0 {
				// The model's own tags stop the boot.
				fmt.Fprintf(&g.src, "type %s struct {\n\tID int64%s\n\tTitle string\n}\n\n", name, g.pick([]string{"", " `db:\"code\"`"}))
				continue
			}
		}
		g.oracleStruct(name, g.pick(keys))
	}

	return g.src.String()
}

// oracleIdle matches the two errors that no analyzer reports, of a tag that does
// nothing where it is.
var oracleIdle = regexp.MustCompile(`has a search tag, but it isn't a column: |'s search tag does nothing: move it to `)

// TestReadAgreesWithTheFramework gives generated models, and the documents of some, to
// search.New, and holds the problems that Read finds to its errors: the same ones, in
// its order, but for those that oracleIdle matches. Then it searches each model that
// New takes by each of oracleColumns, and holds Refused to the error of each search.
//
// It runs the framework, so it builds with the schemaoracle tag, and needs
// go.laravel.com in the module cache.
func TestReadAgreesWithTheFramework(t *testing.T) {
	seeds := 10
	if n, err := strconv.Atoi(os.Getenv("LGL_ORACLE_SEEDS")); err == nil {
		seeds = n
	}
	counts := map[string]int{}
	imports := generated.Load(t, "context", "time")
	draw := func(r random.Rand) string { return (&oracleGen{r: r, counts: counts}).oracleSource() }
	random.Batch(t, seeds, oracleCases, draw, func(sources []string, fail random.Fail) {
		files := map[string]string{}
		var list, models strings.Builder
		for i, src := range sources {
			files[fmt.Sprintf("w%d/w0.go", i)] = src
			fmt.Fprintf(&list, "\tw%d \"example.com/app/w%d\"\n", i, i)
			models.WriteString("\t\trun(")
			for k := range oracleModels {
				fmt.Fprintf(&models, "model{w%d.M%d{}, searches[w%d.M%d]}, ", i, k, i, k)
			}
			models.WriteString("),\n")
		}
		files["main.go"] = fmt.Sprintf(oracleMain, list.String(), oracleColumns, models.String())
		var framework [][]oracleResult
		generated.Run(t, files, &framework)
		for i, src := range sources {
			wrong := func(format string, args ...any) { fail(i, "%s, in\n%s", fmt.Sprintf(format, args...), src) }
			scope := imports.Check(t, "example.com/app/w0", src).Types.Scope()
			for k, want := range framework[i] {
				oracleCompare(scope.Lookup(fmt.Sprintf("M%d", k)).Type(), want, counts, wrong)
			}
		}
	})
	// A generator that drifts so that New refuses every model, or none, would pass
	// while comparing little.
	t.Logf("generated: %v", counts)
	for _, kind := range []string{
		"clean", "idle", "a document", "an embed with columns of its own", "an embedded E", "an embedded *E", "an embedded e", "an embedded *e",
		"option", "twice", "key", "weight", "not text", "not indexable", "no match",
		"search: ", "search: untagged", "search: no column", "search: no field",
	} {
		if counts[kind] < seeds {
			t.Errorf("the generator gave only %d of %q", counts[kind], kind)
		}
	}
}

// oracleResult is what the framework says of a model: the errors of New, and the
// error of each search.
type oracleResult struct {
	Errors   []string          `json:"errors"`
	Searches map[string]string `json:"searches"`
}

// oracleCompare holds what the package says of a model to the framework, and gives
// each difference to wrong.
func oracleCompare(model types.Type, want oracleResult, counts map[string]int, wrong func(format string, args ...any)) {
	m := Read(schema.NewReader(nil), model)
	if m == nil {
		wrong("Read can't read %s", model)
		return
	}
	var got, errors []string
	for _, problem := range m.Problems {
		got = append(got, "search: "+problem.Words)
	}
	for _, e := range want.Errors {
		if oracleIdle.MatchString(e) {
			counts["idle"]++
			continue
		}
		counts[oracleKind(e)]++
		errors = append(errors, e)
	}
	if !slices.Equal(got, errors) {
		wrong("%s: the framework says %q, but Read finds %q", model, errors, got)
	}
	if want.Errors == nil {
		counts["clean"]++
	}
	for _, column := range oracleColumns {
		for action, use := range map[string]Use{"filter": Filter, "sort": Sort} {
			words := m.Refused(column, use, "").Words
			if words != "" {
				words = "search: " + words
			}
			e := want.Searches[action+" "+column]
			if words != e {
				wrong("a search of %s that uses %s to %s: the framework says %q, but Refused says %q", model, column, action, e, words)
			}
			if want.Errors == nil {
				counts["search: "+oracleKind(e)]++
			}
		}
	}
}

// oracleKind names an error of the framework, or gives "" for none.
func oracleKind(e string) string {
	for _, kind := range [][2]string{
		{"has the search tag option", "option"},
		{"more than one of text", "twice"},
		{"is the model's key", "key"},
		{"has a weight but", "weight"},
		{"is tagged to match text", "not text"},
		{"which an index can't hold", "not indexable"},
		{"no field that a search matches", "no match"},
		{"which isn't tagged", "untagged"},
		{"has no column", "no column"},
		{"has no field for", "no field"},
	} {
		if strings.Contains(e, kind[0]) {
			return kind[1]
		}
	}

	return e
}

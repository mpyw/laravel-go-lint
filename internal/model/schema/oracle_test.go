//go:build schemaoracle

package schema

import (
	"fmt"
	"go/types"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/generated"
	"github.com/mpyw/laravel-go-lint/internal/random"
)

// The schema oracle generates struct types at random, has the framework
// read each as a model, and requires the Reader to agree: it panics with
// one of the problems the Reader finds, or, when the Reader finds none, it
// reads the same columns. The fixtures in testdata cover the cases someone
// thought of. This covers the shapes nobody wrote down.
//
// It runs the framework, so it builds with the schemaoracle tag and needs
// go.laravel.com in the module cache. testdata/go.sum pins the version.

// oracleColumnIndices returns the index of each of t's columns, read the way
// columnsOf reads them.
func oracleColumnIndices(t types.Type) [][]int {
	columns, _, _ := fieldColumns(t, nil, 0, nil)
	var indices [][]int
	for _, c := range dedupeColumns(columns) {
		indices = append(indices, c.index)
	}

	return indices
}

// oracleNames are field names, chosen so that their columns collide in
// snake case, and so that some are the key.
var oracleNames = []string{"ID", "Name", "UserID", "UserId", "Title", "HTTPCode", "CreatedAt", "Amount", "Total"}

// oracleColumns are names for db tags, some of them equal to the columns of
// oracleNames.
var oracleColumns = []string{"id", "name", "user_id", "title", "amount", "code"}

type oracleGen struct {
	r     random.Rand
	src   strings.Builder
	embed []string // embeddable struct types declared so far
	// shapes counts the fields written of each shape that the coverage
	// floor asks for.
	shapes map[string]int
}

// oracleStruct writes the fields of one struct type. It embeds only types
// declared before it, so value embeds never form a cycle.
func (g *oracleGen) oracleStruct(name string, key bool) {
	used := map[string]bool{}
	fmt.Fprintf(&g.src, "type %s struct {\n", name)
	if key {
		used["ID"] = true
		g.src.WriteString("\tID int64\n")
	}
	for range g.r.IntN(5) {
		switch k := 11 - g.r.IntN(12); {
		case k < 2 && len(g.embed) > 0, k == 3 && len(g.embed) > 0:
			e := g.embed[g.r.IntN(len(g.embed))]
			if used[e] {
				continue
			}
			used[e] = true
			star := ""
			if g.r.OneIn(3) {
				star = "*"
			}
			// An embedded struct tagged db:",embed" is flattened like
			// any other, with no prefix, and an unexported pointer to
			// one has no columns.
			tag := ""
			if k == 3 {
				tag = " `db:\",embed\"`"
				g.shapes["tagged "+star+e[:1]]++
			}
			fmt.Fprintf(&g.src, "\t%s%s%s\n", star, e, tag)
		case k == 5:
			// The framework's base struct, go.laravel.com/model.Model, has
			// only unexported fields, so it adds no column, by value or
			// by pointer, tagged or not. Embedded in an E, it may reach a
			// model twice.
			if used["Model"] {
				continue
			}
			used["Model"] = true
			star := ""
			if g.r.OneIn(3) {
				star = "*"
			}
			tag := ""
			if g.r.OneIn(4) {
				tag = " `db:\",embed\"`"
			}
			g.shapes[star+"model.Model"]++
			fmt.Fprintf(&g.src, "\t%smodel.Model%s\n", star, tag)
		case k == 4:
			// An embedded time.Time is a column, not flattened.
			if used["Time"] {
				continue
			}
			used["Time"] = true
			star := ""
			if g.r.OneIn(2) {
				star = "*"
			}
			g.shapes[star+"time.Time"]++
			fmt.Fprintf(&g.src, "\t%stime.Time\n", star)
		case k < 3 && len(g.embed) > 0:
			e := g.embed[g.r.IntN(len(g.embed))]
			f := "Box" + e
			if used[f] {
				continue
			}
			used[f] = true
			fmt.Fprintf(&g.src, "\t%s %s `db:\",embed\"`\n", f, e)
		default:
			f := oracleNames[g.r.IntN(len(oracleNames))]
			if used[f] {
				continue
			}
			used[f] = true
			typ := []string{"int64", "string", "time.Time", "*int64"}[g.r.IntN(4)]
			tag := ""
			switch 7 - g.r.IntN(8) {
			case 0:
				tag = " `db:\"-\"`"
			case 1, 2:
				tag = fmt.Sprintf(" `db:%q`", oracleColumns[g.r.IntN(len(oracleColumns))])
			case 3:
				// Rare, since it breaks every model it reaches.
				if g.r.OneIn(6) {
					tag = " `db:\",embed\"`"
				}
			}
			fmt.Fprintf(&g.src, "\t%s %s%s\n", f, typ, tag)
		}
	}
	g.src.WriteString("}\n\n")
}

// oracleFramework is what the framework does with one type: the panic it
// raises reading it as a model, or the columns it reads.
type oracleFramework struct {
	Panic   string   `json:"panic"`
	Columns []string `json:"columns"`
	Indices [][]int  `json:"indices"`
}

const oracleMain = `package main

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"

	"go.laravel.com/db"
	"go.laravel.com/model"

%s)

func main() {
	_ = json.NewEncoder(os.Stdout).Encode([][]result{
%s	})
}

func read[T any]() (got result) {
	defer func() {
		if r := recover(); r != nil {
			got = result{Panic: fmt.Sprint(r)}
		}
	}()
	model.Query[T]()
	for _, f := range db.Fields(reflect.TypeFor[T]()) {
		got.Columns = append(got.Columns, f.Column)
		got.Indices = append(got.Indices, f.Index)
	}
	return got
}

type result struct {
	Panic   string   ` + "`json:\"panic\"`" + `
	Columns []string ` + "`json:\"columns\"`" + `
	Indices [][]int  ` + "`json:\"indices\"`" + `
}
`

// oracleCase is a package of models, and of the types that they embed.
type oracleCase struct {
	src    string
	models []string
}

const (
	// oracleCases is how many packages each seed has.
	oracleCases  = 10
	oracleModels = 10
)

func oracleCaseOf(r random.Rand, shapes map[string]int) oracleCase {
	g := &oracleGen{r: r, shapes: shapes}
	g.src.WriteString("package w0\n\nimport (\n\t\"time\"\n\n\t\"go.laravel.com/model\"\n)\n\nvar (\n\t_ time.Time\n\t_ model.Model\n)\n\n")
	for _, name := range []string{"E0", "E1", "e2", "E3"} {
		g.oracleStruct(name, false)
		g.embed = append(g.embed, name)
	}
	c := oracleCase{}
	for i := range oracleModels {
		name := fmt.Sprintf("M%d", i)
		// Most models have a key of their own, so that the framework
		// gets past it and reads their columns.
		g.oracleStruct(name, !g.r.OneIn(4))
		c.models = append(c.models, name)
	}
	c.src = g.src.String()

	return c
}

func TestReaderAgreesWithTheFramework(t *testing.T) {
	seeds := 10
	if n, err := strconv.Atoi(os.Getenv("LGL_ORACLE_SEEDS")); err == nil {
		seeds = n
	}
	total := map[string]int{}
	shapes := map[string]int{}
	imports := generated.Load(t, "time", "go.laravel.com/model")
	draw := func(r random.Rand) oracleCase { return oracleCaseOf(r, shapes) }
	random.Batch(t, seeds, oracleCases, draw, func(cases []oracleCase, fail random.Fail) {
		files := map[string]string{}
		var list, reads strings.Builder
		for i, c := range cases {
			files[fmt.Sprintf("w%d/w0.go", i)] = c.src
			fmt.Fprintf(&list, "\tw%d \"example.com/app/w%d\"\n", i, i)
			reads.WriteString("\t\t{")
			for _, name := range c.models {
				fmt.Fprintf(&reads, "read[w%d.%s](), ", i, name)
			}
			reads.WriteString("},\n")
		}
		files["main.go"] = fmt.Sprintf(oracleMain, list.String(), reads.String())
		var framework [][]oracleFramework
		generated.Run(t, files, &framework)
		for i, c := range cases {
			scope := imports.Check(t, "example.com/app/w0", c.src).Types.Scope()
			reader := NewReader(nil)
			for k, name := range c.models {
				want := framework[i][k]
				total[oracleOutcome(want.Panic)]++
				if wrong := oracleCompare(reader.Read(scope.Lookup(name).Type()), want); wrong != "" {
					fail(i, "%s: %s, in\n%s", name, wrong, c.src)
				}
			}
		}
	})
	t.Logf("outcomes: %v, shapes: %v", total, shapes)
	// A generator that drifts so that every model panics, or none does,
	// would pass while comparing nothing.
	n := seeds * oracleCases * oracleModels
	if total["reads"] < n/2 || total["model: a model's key"] == 0 || total["db embed"] == 0 {
		t.Errorf("the generated models cover too little: %v of %d", total, n)
	}
	for _, shape := range []string{"tagged E", "tagged *E", "tagged e", "tagged *e", "time.Time", "*time.Time", "model.Model", "*model.Model"} {
		if shapes[shape] == 0 {
			t.Errorf("no generated field is a %s, as the coverage asks: %v", shape, shapes)
		}
	}
}

// oracleOutcome names what the framework did by its panic.
func oracleOutcome(p string) string {
	if p == "" {
		return "reads"
	}
	if strings.HasPrefix(p, "db: ") {
		return "db embed"
	}
	outcome, _, _ := strings.Cut(p, " is ")

	return outcome
}

// oracleCompare says how what the Reader finds in a model differs from what the
// framework does, or gives "".
func oracleCompare(m *Model, want oracleFramework) string {
	found := m.Issues
	if m.Problem != "" {
		found = append(found, Issue{Message: m.Problem})
	}
	messages := make([]string, len(found))
	for i, is := range found {
		messages[i] = is.Message
	}
	panicked := strings.TrimPrefix(strings.TrimPrefix(want.Panic, "model: "), "db: ")
	// The framework panics at the first problem, so the Reader's
	// first must be that one, not merely one of them.
	switch {
	case m.Problem != "" && len(m.Issues) > 0:
		return fmt.Sprintf("the Reader finds the problem %q after the issues %q, but the framework panics once", m.Problem, messages)
	case want.Panic == "" && (len(messages) > 0 || m.opaque):
		return fmt.Sprintf("the Reader finds %q, opaque %v, but the framework reads it", messages, m.opaque)
	case want.Panic != "" && (len(messages) == 0 || messages[0] != panicked):
		return fmt.Sprintf("the framework panics with %q, but the Reader finds %q first", want.Panic, messages)
	case want.Panic == "" && !slices.Equal(m.Columns, want.Columns):
		return fmt.Sprintf("the framework reads the columns %q, but the Reader reads %q", want.Columns, m.Columns)
	case want.Panic == "":
		if got := oracleColumnIndices(m.Type); !slices.EqualFunc(got, want.Indices, slices.Equal) {
			return fmt.Sprintf("the framework's columns %q have the indices %v, but the Reader's have %v", want.Columns, want.Indices, got)
		}
	}

	return ""
}

//go:build schemaoracle

package schema

import (
	"encoding/json"
	"fmt"
	"go/types"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"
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
	r     *rand.Rand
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
		switch k := g.r.IntN(12); {
		case k < 2 && len(g.embed) > 0, k == 3 && len(g.embed) > 0:
			e := g.embed[g.r.IntN(len(g.embed))]
			if used[e] {
				continue
			}
			used[e] = true
			star := ""
			if g.r.IntN(3) == 0 {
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
			if g.r.IntN(3) == 0 {
				star = "*"
			}
			tag := ""
			if g.r.IntN(4) == 0 {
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
			if g.r.IntN(2) == 0 {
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
			switch g.r.IntN(8) {
			case 0:
				tag = " `db:\"-\"`"
			case 1, 2:
				tag = fmt.Sprintf(" `db:%q`", oracleColumns[g.r.IntN(len(oracleColumns))])
			case 3:
				// Rare, since it breaks every model it reaches.
				if g.r.IntN(6) == 0 {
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

const oracleMain = `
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

func TestReaderAgreesWithTheFramework(t *testing.T) {
	root, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	sum, err := os.ReadFile(filepath.Join(root, "testdata", "go.sum"))
	if err != nil {
		t.Fatal(err)
	}
	seeds := uint64(10)
	if n, err := strconv.ParseUint(os.Getenv("LGL_ORACLE_SEEDS"), 10, 64); err == nil {
		seeds = n
	}
	total := map[string]int{}
	shapes := map[string]int{}
	for seed := range seeds {
		g := &oracleGen{r: rand.New(rand.NewPCG(seed, 7)), shapes: shapes}
		g.src.WriteString("package main\n\nimport (\n\t\"encoding/json\"\n\t\"fmt\"\n\t\"os\"\n\t\"reflect\"\n\t\"time\"\n\n\t\"go.laravel.com/db\"\n\t\"go.laravel.com/model\"\n)\n\nvar _ time.Time\n\n")
		for i := range 12 {
			name := fmt.Sprintf("E%d", i)
			if i%4 == 3 {
				name = fmt.Sprintf("e%d", i)
			}
			g.oracleStruct(name, false)
			g.embed = append(g.embed, name)
		}
		var models []string
		for i := range 100 {
			name := fmt.Sprintf("M%d", i)
			// Most models have a key of their own, so that the framework
			// gets past it and reads their columns.
			g.oracleStruct(name, g.r.IntN(4) != 0)
			models = append(models, name)
		}
		g.src.WriteString(oracleMain)
		g.src.WriteString("\nfunc main() {\n\tout := map[string]result{}\n")
		for _, m := range models {
			fmt.Fprintf(&g.src, "\tout[%q] = read[%s]()\n", m, m)
		}
		g.src.WriteString("\t_ = json.NewEncoder(os.Stdout).Encode(out)\n}\n")

		dir := t.TempDir()
		files := map[string]string{
			"go.mod":  "module oracle\n\ngo 1.27.0\n\nrequire go.laravel.com v0.5.0\n",
			"go.sum":  string(sum),
			"main.go": g.src.String(),
		}
		for name, body := range files {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		env := append(os.Environ(), "GOFLAGS=-mod=mod", "GOPROXY=off")
		cmd := exec.Command("go", "run", ".")
		cmd.Dir, cmd.Env = dir, env
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("seed %d: the generated program failed: %v\n%s", seed, err, g.src.String())
		}
		var framework map[string]oracleFramework
		if err := json.Unmarshal(out, &framework); err != nil {
			t.Fatal(err)
		}

		pkgs, err := packages.Load(&packages.Config{Mode: packages.NeedTypes | packages.NeedName, Dir: dir, Env: env}, ".")
		if err != nil || len(pkgs) != 1 || len(pkgs[0].Errors) > 0 {
			t.Fatalf("seed %d: loading the generated package: %v %v", seed, err, pkgs)
		}
		reader := NewReader(nil)
		outcomes := map[string]int{}
		for _, name := range models {
			outcome := "reads"
			if p := framework[name].Panic; p != "" {
				outcome, _, _ = strings.Cut(p, " is ")
				if strings.HasPrefix(p, "db: ") {
					outcome = "db embed"
				}
			}
			outcomes[outcome]++
			m := reader.Read(pkgs[0].Types.Scope().Lookup(name).Type())
			want := framework[name]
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
			case want.Panic == "" && (len(messages) > 0 || m.opaque):
				t.Errorf("seed %d %s: the Reader finds %q, opaque %v, but the framework reads it", seed, name, messages, m.opaque)
			case want.Panic != "" && (len(messages) == 0 || messages[0] != panicked):
				t.Errorf("seed %d %s: the framework panics with %q, but the Reader finds %q first", seed, name, want.Panic, messages)
			case want.Panic == "" && !slices.Equal(m.Columns, want.Columns):
				t.Errorf("seed %d %s: the framework reads the columns %q, but the Reader reads %q", seed, name, want.Columns, m.Columns)
			case want.Panic == "":
				if got := oracleColumnIndices(m.Type); !slices.EqualFunc(got, want.Indices, slices.Equal) {
					t.Errorf("seed %d %s: the framework's columns %q have the indices %v, but the Reader's have %v", seed, name, want.Columns, want.Indices, got)
				}
			}
		}
		t.Logf("seed %d: %v", seed, outcomes)
		for k, v := range outcomes {
			total[k] += v
		}
		if t.Failed() {
			t.Logf("seed %d source:\n%s", seed, g.src.String())
			return
		}
	}
	// A generator that drifts so that every model panics, or none does,
	// would pass while comparing nothing.
	n := int(seeds) * 100
	if total["reads"] < n/2 || total["model: a model's key"] == 0 || total["db embed"] == 0 {
		t.Errorf("the generated models cover too little: %v of %d", total, n)
	}
	for _, shape := range []string{"tagged E", "tagged *E", "tagged e", "tagged *e", "time.Time", "*time.Time", "model.Model", "*model.Model"} {
		if shapes[shape] == 0 {
			t.Errorf("no generated field is a %s, as the coverage asks: %v", shape, shapes)
		}
	}
}

//go:build leanmodel || factoryoracle

// The generator serves the check tests alone, so it joins check.go's
// namespace.
//
//declscope:namespace check

package check

import (
	"cmp"
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"strings"
)

// The generator of factory worlds, which TestFactoryAgreesWithLean runs
// the analyzer on and TestLeanRuntimeAgreesWithTheFramework runs the
// framework on, each against the Lean model.

// A genType is a type of a generated world. The world's types are, in
// order, the models Alpha, Bravo, and Charlie, AlphaLink holding Alpha
// with its join row, Nokey with no ID, the interface Ownable that the
// morph_to relationships hold, Loop, which the framework can't read in
// words the reader gives, and a type parameter P.
type genType struct {
	name   string
	fields []string
	cols   map[string]bool
	// colTypes are the Go types of the key and of the columns that a
	// local_key names.
	colTypes map[string]string
	// owns reports that *T implements Ownable.
	owns bool
	rels []map[string]any
	// methods are declarations after the type's.
	methods []string
}

const (
	genModels  = 3
	genLink    = 3
	genNokey   = 4
	genIface   = 5
	genLoop    = 6
	genParam   = 7
	genTypeNum = 8
)

var (
	genNames     = []string{"Alpha", "Bravo", "Charlie", "AlphaLink", "Nokey", "Ownable", "Loop", "P"}
	genFactories = []string{"alphas", "bravos", "charlies", "alphaLinks", "nokeys", "ownables", "loops", "ps"}
	genRelations = []string{"alphas", "bravos", "charlies", "owner", "items", "links"}
	genKinds     = []string{
		"belongs_to", "has_one", "has_many", "belongs_to_many", "morph_to", "morph_one", "morph_many",
		"morph_to_many", "morphed_by_many", "has_one_through", "has_many_through",
	}
	// genMorphs are the names that morph relationships give their
	// inverse, whose columns some models have.
	genMorphs  = []string{"owner", "links"}
	genMethods = []string{"For", "Has", "HasOne", "HasWith", "AttachTo", "AttachWith"}
)

// genLoopTag is a Loop's field whose tag has an option has_many doesn't
// take, which relationsOf panics on (model/relation.go:162): the field,
// the option, the kind, and the options has_many takes, in the order the
// framework's format takes them after the type's name. The reader gives
// an Issue for it and no Problem, since modeltag reports the tag where
// it's declared, so the Lean model reads that Loop as unread, as it does
// the other Loop, a pointer to itself. The runtime oracle renders the
// framework's panic from them.
var genLoopTag = []string{"Bad", "nope=x", "has_many", "foreign_key, local_key, scope"}

// genTarget returns a random target of a relationship of kind: the
// interface for morph_to, and for the others a model, Nokey, or Loop, or
// for a join table AlphaLink too. A join row is a target only of a kind
// with a join table: the reader gives the others an Issue.
func genTarget(r *rand.Rand, kind string) int {
	switch kind {
	case "morph_to":
		return genIface
	case "belongs_to_many", "morph_to_many", "morphed_by_many":
		return []int{0, 1, 2, 0, 1, 2, genNokey, genLink, genLoop}[r.IntN(9)]
	}

	// Mostly a model, whose keys relates reads.
	return []int{0, 1, 2, 0, 1, 2, genNokey, genLoop}[r.IntN(8)]
}

// genKeys returns what relater reads on a new m for rel, as the Lean
// model's Keys: the local key, the null in it, and the keys on the
// target, which relates must agree with.
func genKeys(types []*genType, m *genType, kind, local, foreign, morph string, target int) map[string]any {
	keys := map[string]any{"local": true, "null": "no", "foreign": true}
	if target >= genModels {
		// The analyzer doesn't read the keys of a target that isn't a
		// model.
		return keys
	}
	t := types[target]
	ok := true
	switch kind {
	case "has_one", "has_many":
		keys["foreign"] = t.cols[foreign]
	case "morph_one", "morph_many":
		var inverse map[string]any
		for _, rel := range t.rels {
			if rel["name"] == morph {
				inverse = rel
			}
		}
		ok = inverse != nil && inverse["kind"] == "morph_to" && m.owns
		keys["foreign"] = t.cols[morph+"_id"] && t.cols[morph+"_type"]
	default:
		return keys
	}
	// The local key is the local_key column, or by default the key.
	column := cmp.Or(local, "id")
	ok = ok && m.cols[column]
	switch m.colTypes[column] {
	case "*string", "*int64":
		keys["null"] = "yes"
	case "Ref":
		// Ref's Value returns nil for its zero value.
		keys["null"], keys["value"] = "valuer", "null"
	}
	// string, int64, and uuid.UUID, whose Value returns its string, are
	// "no", the default.
	keys["local"] = ok

	return keys
}

// genWorld generates the source of package pkg and the Lean model's world
// of it. It generates the keys of each has_one, has_many, morph_one, or
// morph_many relationship with the world's keys for it, which relates
// must agree with.
//
// A runnable world is one the framework can run every call on: its Loop
// has a tag the framework panics on (genLoopTag), not a pointer to
// itself, which overflows the stack, and the source declares Tables, the
// columns of a table for each model, so that Create can insert one. A
// world that isn't runnable has either Loop.
//
// A model's columns, its key's type, whether *T implements Ownable, and
// the bad-tag Loop's tag are in the world for the runtime oracle, which
// renders the framework's panics past the checks with them. The Lean
// model doesn't read them.
func genWorld(r *rand.Rand, pkg string, runnable bool) (string, []map[string]any) {
	types := make([]*genType, genTypeNum)
	for i := range genModels {
		// The key, which is the default local key: its zero value is null,
		// not null, or what a driver.Valuer's Value says. Mostly int64.
		id := []string{"int64", "int64", "*int64", "string", "uuid.UUID", "Ref"}[r.IntN(6)]
		t := &genType{
			name: genNames[i], cols: map[string]bool{"id": true}, colTypes: map[string]string{"id": id},
			fields: []string{"ID " + id}, owns: r.IntN(2) == 0,
		}
		if r.IntN(2) == 0 {
			// A local_key column, of the same kinds.
			typ := []string{"string", "*string", "Ref", "uuid.UUID"}[r.IntN(4)]
			t.fields = append(t.fields, "Code "+typ)
			t.cols["code"], t.colTypes["code"] = true, typ
		}
		if r.IntN(3) == 0 {
			t.fields = append(t.fields, "OwnerRef int64")
			t.cols["owner_ref"] = true
		}
		// The foreign keys of the others' has_one and has_many
		// relationships, and the columns of a morph relationship's
		// inverse.
		for j := range genModels {
			if r.IntN(2) == 0 {
				t.fields = append(t.fields, genNames[j]+"ID int64")
				t.cols[strings.ToLower(genNames[j])+"_id"] = true
			}
		}
		for _, morph := range genMorphs {
			if r.IntN(2) == 0 {
				field := strings.ToUpper(morph[:1]) + morph[1:]
				t.fields = append(t.fields, field+"ID int64", field+"Type string")
				t.cols[morph+"_id"], t.cols[morph+"_type"] = true, true
			}
		}
		if t.owns {
			t.methods = append(t.methods, fmt.Sprintf("func (*%s) isOwnable() {}", t.name))
		}
		types[i] = t
	}
	type genRel struct {
		name, kind, field, local, foreign, morph string
		target                                   int
		hops                                     []string
	}
	// Now and then a model with no relationship, whose lookup
	// schema.relation fails in other words, as M or as a morph
	// relationship's model. The others mostly have a morph_to relationship
	// first, which a morph relationship of another model mostly names as
	// its inverse.
	bare, inverses := make([]bool, genModels), make([]string, genModels)
	for i := range genModels {
		bare[i] = r.IntN(6) == 0
		if !bare[i] && r.IntN(3) != 0 {
			inverses[i] = genMorphs[r.IntN(len(genMorphs))]
		}
	}
	rels := make([][]genRel, genModels)
	for i := range genModels {
		if bare[i] {
			continue
		}
		m := types[i]
		names := slices.Clone(genRelations)
		r.Shuffle(len(names), func(a, b int) { names[a], names[b] = names[b], names[a] })
		names = names[:1+r.IntN(5)]
		fields := map[string]bool{}
		inverse := inverses[i] != ""
		if inverse {
			names = append([]string{inverses[i]}, names...)
		}
		// Now and then a second relationship of a name, which shadows the
		// first: its field's name is in capitals, as in OWNER, whose snake
		// case is owner too.
		if r.IntN(3) == 0 {
			names = append(names, names[r.IntN(len(names))])
		}
		for k, name := range names {
			field := strings.ToUpper(name[:1]) + name[1:]
			if fields[field] {
				field = strings.ToUpper(name)
			}
			if fields[field] {
				continue
			}
			fields[field] = true
			kind := genKinds[r.IntN(len(genKinds))]
			if inverse && k == 0 {
				kind = "morph_to"
			}
			rel := genRel{name: name, kind: kind, field: field, target: genTarget(r, kind), hops: []string{}}
			var opts []string
			switch kind {
			case "has_one", "has_many", "morph_one", "morph_many":
				if r.IntN(3) == 0 {
					opts = append(opts, "local_key=code")
					rel.local = "code"
				}
			}
			switch kind {
			case "has_one", "has_many":
				rel.foreign = strings.ToLower(m.name) + "_id"
				if r.IntN(3) == 0 {
					opts = append(opts, "foreign_key=owner_ref")
					rel.foreign = "owner_ref"
				}
			case "morph_one", "morph_many", "morph_to_many", "morphed_by_many":
				rel.morph = genMorphs[r.IntN(len(genMorphs))]
				if (kind == "morph_one" || kind == "morph_many") && rel.target < genModels && inverses[rel.target] != "" && r.IntN(3) != 0 {
					rel.morph = inverses[rel.target]
				}
				opts = append(opts, "name="+rel.morph)
			case "has_one_through", "has_many_through":
				rel.hops = []string{genRelations[r.IntN(len(genRelations))], genRelations[r.IntN(len(genRelations))]}
				opts = append(opts, "through="+rel.hops[0]+"."+rel.hops[1])
			}
			typ := "[]" + genNames[rel.target]
			switch kind {
			case "morph_to":
				typ = "Ownable"
			case "has_one", "belongs_to", "morph_one", "has_one_through":
				typ = "*" + genNames[rel.target]
			}
			tag := strings.Join(append([]string{kind}, opts...), ",")
			m.fields = append(m.fields, fmt.Sprintf("%s %s `model:%q`", field, typ, tag))
			// morph, local, and foreign are the runtime oracle's, which
			// renders relater's panics with them. The Lean model doesn't
			// read them.
			m.rels = append(m.rels, map[string]any{
				"name": name, "kind": kind, "target": rel.target, "hops": rel.hops,
				"morph": rel.morph, "local": rel.local, "foreign": rel.foreign,
			})
			rels[i] = append(rels[i], rel)
		}
	}
	// The keys, once every model's relationships are there: a morph
	// relationship's inverse is the target's.
	for i := range genModels {
		for j, rel := range rels[i] {
			types[i].rels[j]["keys"] = genKeys(types, types[i], rel.kind, rel.local, rel.foreign, rel.morph, rel.target)
		}
	}
	types[genLink] = &genType{name: "AlphaLink", fields: []string{"Alpha", "Join Pivot `model:\"join\"`"}, rels: types[0].rels}
	types[genNokey] = &genType{name: "Nokey", fields: []string{"Name string"}}
	types[genIface] = &genType{name: "Ownable"}
	types[genLoop] = &genType{name: "Loop", fields: []string{"ID int64", "*Loop"}}
	badTag := runnable || r.IntN(2) == 0
	if badTag {
		tag := genLoopTag
		types[genLoop].fields = []string{"ID int64", fmt.Sprintf("%s []Alpha `model:\"%s,%s\"`", tag[0], tag[2], tag[1])}
	}
	types[genParam] = &genType{name: "P"}

	var src strings.Builder
	fmt.Fprintf(&src, "package %s\n\nimport (\n\t\"context\"\n\t\"database/sql/driver\"\n\n\t\"github.com/google/uuid\"\n\n\t\"go.laravel.com/db\"\n\t\"go.laravel.com/factory\"\n)\n\n", pkg)
	src.WriteString("var (\n\t_ context.Context\n\t_ uuid.UUID\n)\n\n")
	src.WriteString("type Pivot struct {\n\tLevel string\n}\n\n")
	src.WriteString("type Ref struct {\n\tS string\n}\n\n")
	src.WriteString("func (r Ref) Value() (driver.Value, error) {\n\tif r.S == \"\" {\n\t\treturn nil, nil\n\t}\n\n\treturn r.S, nil\n}\n\n")
	// Scan lets the framework read a Ref back once Create inserts it.
	src.WriteString("func (r *Ref) Scan(v any) error {\n\tswitch v := v.(type) {\n\tcase string:\n\t\tr.S = v\n\tcase []byte:\n\t\tr.S = string(v)\n\tdefault:\n\t\tr.S = \"\"\n\t}\n\n\treturn nil\n}\n\n")
	src.WriteString("type Ownable interface {\n\tisOwnable()\n}\n\n")
	for i, t := range types[:genParam] {
		if i == genIface {
			continue
		}
		fmt.Fprintf(&src, "type %s struct {\n\t%s\n}\n\n", t.name, strings.Join(t.fields, "\n\t"))
		for _, method := range t.methods {
			src.WriteString(method + "\n\n")
		}
	}
	src.WriteString("var (\n\tlinks map[int]db.Values\n")
	for i, t := range types[:genParam] {
		zero := t.name + "{}"
		if i == genIface {
			zero = "nil"
		}
		fmt.Fprintf(&src, "\t%s = factory.New(func(*factory.Faker) %s { return %s })\n", genFactories[i], t.name, zero)
	}
	src.WriteString(")\n\n")
	if runnable {
		src.WriteString(genTables(types[:genModels]))
	}

	world := make([]map[string]any, genTypeNum)
	for i, t := range types {
		rels := t.rels
		if rels == nil {
			rels = []map[string]any{}
		}
		w := map[string]any{"name": t.name, "type": pkg + "." + t.name, "schema": "model", "seen": i != genParam, "rels": rels}
		if i < genModels {
			w["columns"], w["owns"], w["key"] = slices.Sorted(maps.Keys(t.cols)), t.owns, t.colTypes["id"]
		}
		switch i {
		case genLink:
			// *AlphaLink has the methods of the Alpha it embeds.
			w["name"], w["schema"], w["embedded"], w["owns"] = "Alpha", "joinRow", 0, types[0].owns
		case genNokey:
			w["schema"], w["problem"] = "problem", fmt.Sprintf("a model's key is its ID field, but %s.Nokey has no ID column", pkg)
		case genIface:
			w["schema"], w["problem"] = "problem", fmt.Sprintf("a model is a struct with an ID field, but %s.Ownable is a interface", pkg)
		case genLoop:
			w["schema"] = "unread"
			if badTag {
				w["tag"] = genLoopTag
			}
		case genParam:
			w["type"] = "P"
		}
		world[i] = w
	}

	return src.String(), world
}

// genCall generates a factory call on the world and its request to the
// Lean model.
func genCall(r *rand.Rand, world []map[string]any) (string, map[string]any) {
	method := genMethods[r.IntN(len(genMethods))]
	m, rel := r.IntN(genTypeNum), r.IntN(genTypeNum)
	// Half the calls are on a model, whose checks go on past M's.
	if r.IntN(2) == 0 {
		m = r.IntN(genModels)
	}
	names := append(slices.Clone(genRelations), "zzz")
	name := names[r.IntN(len(names))]
	// Mostly a name the model has, whose checks go on past the lookup.
	if rels := world[m]["rels"].([]map[string]any); len(rels) > 0 && r.IntN(4) != 0 {
		// For Relate, mostly a relationship whose keys relater reads, and
		// for For one that Associated goes on past.
		var kinds []string
		switch method {
		case "Has", "HasOne", "HasWith":
			kinds = []string{"has_one", "has_many", "morph_one", "morph_many"}
		case "For":
			kinds = []string{"belongs_to", "morph_to"}
		}
		preferred := slices.DeleteFunc(slices.Clone(rels), func(rel map[string]any) bool {
			return !slices.Contains(kinds, rel["kind"].(string))
		})
		if len(preferred) > 0 && r.IntN(3) != 0 {
			rels = preferred
		}
		found := rels[r.IntN(len(rels))]
		name = found["name"].(string)
		// Mostly the relationship's model, whose checks go on past
		// Relate's, and For's lookup's on a belongs_to relationship. For
		// a morph_to one, mostly a type whose pointer implements the
		// interface, which For's lookup goes on past.
		if r.IntN(3) != 0 {
			rel = found["target"].(int)
			if found["kind"] == "morph_to" {
				var owners []int
				for t := range genLink + 1 {
					if owns, _ := world[t]["owns"].(bool); owns {
						owners = append(owners, t)
					}
				}
				if len(owners) > 0 {
					rel = owners[r.IntN(len(owners))]
				}
			}
		}
	}
	// For's parent is a factory of R, which For reads no ID of.
	var code string
	switch method {
	case "For":
		code = fmt.Sprintf("%s.For(%s, %q)", genFactories[m], genFactories[rel], name)
	case "Has":
		code = fmt.Sprintf("%s.Has(1, %s, %q)", genFactories[m], genFactories[rel], name)
	case "HasOne":
		code = fmt.Sprintf("%s.HasOne(%s, %q)", genFactories[m], genFactories[rel], name)
	case "HasWith":
		code = fmt.Sprintf("%s.HasWith(1, %s, nil, %q)", genFactories[m], genFactories[rel], name)
	case "AttachTo":
		code = fmt.Sprintf("%s.AttachTo(%q, 1)", genFactories[m], name)
	case "AttachWith":
		code = fmt.Sprintf("%s.AttachWith(links, %q)", genFactories[m], name)
	}
	request := map[string]any{"fn": "factory", "models": world, "method": method, "m": m, "n": name, "r": rel, "rKnown": rel != genParam}

	return code, request
}

// genCalls is the number of calls on each world.
const genCalls = 40

// genTables declares Tables, each model's columns for a CREATE TABLE.
// SQLite takes columns without a type. An int64 or *int64 key is an
// INTEGER PRIMARY KEY, which SQLite fills in. The framework generates only
// a key of the standard library's uuid.UUID (model/model.go:344), not
// github.com/google/uuid's, so a uuid.UUID key that Create leaves out is
// NULL, and a string or Ref key the empty string.
func genTables(models []*genType) string {
	var b strings.Builder
	b.WriteString("var Tables = map[string]string{\n")
	for _, t := range models {
		var cols []string
		for _, c := range slices.Sorted(maps.Keys(t.cols)) {
			if c != "id" {
				cols = append(cols, c)
			}
		}
		id := "id DEFAULT ''"
		switch t.colTypes["id"] {
		case "int64", "*int64":
			id = "id INTEGER PRIMARY KEY"
		case "uuid.UUID":
			id = "id PRIMARY KEY"
		}
		fmt.Fprintf(&b, "\t%q: %q,\n", t.name, strings.Join(append([]string{id}, cols...), ", "))
	}
	b.WriteString("}\n\n")

	return b.String()
}

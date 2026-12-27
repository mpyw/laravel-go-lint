package oracle_test

import (
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// unrun are the declarations whose wants no case runs, by the reason. Only
// the analyzers' own tests check these wants, so a declaration belongs here
// only when the oracle can't run it.
var unrun = map[string][]string{
	"it is generic, so it can't be a case of a group": {
		"json/jsoncolumn.Row", "database/defaults.generic", "database/embedding.generic", "database/list.generic", "database/operator.generic", "event/listener.watch", "infra/closed.ofType", "model/held.Generic", "queue/released.Handle", "schedule/task.race",
	},
	"the framework fails for another reason first": {
		"app/background.Finish", "app/background.Props", "app/background.Stream", "app/background.Then", "database/defaults.Later", "database/list.later", "database/operator.later", "factory/relation.Chains", "route/constraint.Later", "schedule/cron.Unsure", "search/hooks.Later", "search/tags.Partly", "validation/database.later", "validation/dated.later", "validation/size.refused",
	},
	"its application needs a second connection":        {"app/background.Elsewhere", "app/outlived.Elsewhere"},
	"only its package can run its agents":              {"ai/leaving.Asked", "ai/leaving.own"},
	"nothing gives the context of its package a value": {"database/paged.Contexts"},
	"another case has its types under their own names, which Go runs as the same code": {
		"app/outlived/aliasedwork.Store", "event/shadowed/aliasedchannels.Routes", "model/column/aliasedquery.Find",
		"route/named/aliasedurls.Note", "route/named/aliasedurls.Post",
		"route/table/aliasedroutes.Conflicts", "route/table/aliasedroutes.Fallbacks", "route/table/aliasedroutes.Names", "route/table/aliasedroutes.Routes",
		"web/committed/aliasedresponse.Store", "web/raw/aliasedinput.Index", "web/raw/aliasedinput.List",
	},
	"no login dispatches its event":               {"event/signedin.Unsure"},
	"no query returns its error":                  {"app/background.Unknown", "app/outlived.Cleanup", "database/list.unbound"},
	"its panic is recovered, or its call skipped": {"schedule/task.unreached", "validation/regex.unreached"},
	"no case gives its rules a value":             {"validation/dated.queried", "validation/upload.forms", "validation/upload.queried"},
	"its call panics only for some arguments":     {"validation/each.unmet"},
	"it lists a command as another case does":     {"app/ignored.Registered"},
	"two analyzers report its uses":               {"app/background.Forms", "app/background.Kept", "app/background.Shared"},
	"its event has a type without a name":         {"event/method.Unnamed"},
	"its want is in a function inside the case":   {"appcontext/unbound.Changed", "appcontext/unbound.Shadowed", "appcontext/unbound.Started", "auth/password/stored.transaction", "infra/response/dropped.closure"},
	"it panics in a goroutine of its own":         {"queue/instep.Waiting"},
	"its line would run or install programs of the machine": {
		"web/raw/holes.ComposeRun", "web/raw/holes.CondaRun", "web/raw/holes.DockerExe", "web/raw/holes.Dockered", "web/raw/holes.Git", "web/raw/holes.GoRun",
		"web/raw/holes.Installed", "web/raw/holes.Logged", "web/raw/holes.OwnProgram", "web/raw/holes.Packaged", "web/raw/holes.Pnpx", "web/raw/holes.PoetryRun",
		"web/raw/holes.RFile", "web/raw/holes.Submodules", "web/raw/holes.Taskset", "web/raw/holes.Tsx", "web/raw/holes.UvRun",
	},
	"a case of its package does the same in a plainer way": {
		"auth/unenforced.Unchecked", "json/acted.Unsure", "json/answered.Unsure", "json/cached.Unsure", "json/carried.Sure", "json/carried.literal", "json/broadcasted.BroadcastWith", "json/jsoncolumn.Column", "json/mailed.Unsure", "infra/uploadname.store",
	},
	"a case of another package lists or dispatches such a type in a plainer way": {"queue/optional.Stick", "queue/optional.Unsure", "queue/uncalled.Unsure", "queue/unknown.Unsure", "queue/onlypointer.Unsure", "queue/unstarted.Unsure"},
	"another case loses the same column":                                         {"json/hidden.Handle"},
	"a package registers its routes":                                             {"route/handled/mounts.Register", "route/handled/mounts.routes"},
	"it ends the process":                                                        {"schedule/tick.Main", "infra/rate.VAT"},
	"no package can import a command":                                            {"infra/closed/daemon.main", "route/signed/signer.main", "infra/closed/daemon.stop", "app/loosened/assigned.main", "app/loosened/inline.main", "app/loosened/kit.options", "app/plainly/inline.main", "app/untrustedcommand.main", "auth/guards/aliased.main", "auth/lacking/kiosk.api", "auth/lacking/kiosk.chosen", "auth/lacking/kiosk.found", "auth/lacking/kiosk.inside", "auth/lacking/kiosk.issue", "auth/lacking/kiosk.signIn", "auth/lacking/mixed.api", "auth/session/ownapp.main", "auth/social/added.Own", "auth/session/ownapp.routes", "appcontext/program.early", "appcontext/program.main", "appcontext/program.setUp", "infra/response/notifier.notify", "model/trashed/server.main", "model/trashed/server.moveToTrash", "queue/concurrent/worker.Handle", "validation/command.form", "route/excluded/app/serving.api", "route/excluded/app/serving.main", "web/unrun/publisher.note"},
	"no package can import a test":                                               {"app/ignored.Aliases", "route/builder.guest", "route/builder.release", "route/named.Stubs"},
	"only a fuzz test has its argument":                                          {"appcontext/bare.Fuzz"},
	"it only shows where a duration goes":                                        {"infra/unitless.given"},
	"it is a handler's, not a case's":                                            {"app/outlived.Served", "route/named/routes.Redirect"},
	"it takes the application, which no case of package writing does":            {"app/writing.Application", "app/writing.Handlers", "app/writing.Serve"},
	"its check is another case's, in a function with other results": {
		"auth/unenforced.Counted", "auth/unenforced.NoFix", "auth/unenforced.Paired", "auth/unenforced.Signed", "auth/unenforced.Unattempted", "auth/unenforced.Visited",
	},
	"its report is at a method or a field, or at the first of the calls that share it": {
		"auth/enrolling.Member",
		"queue/wholemodel.Embedding", "queue/wholemodel.Onboard", "queue/wholemodel.Remind",
		"validation/distinct.Rules",
		"validation/naming.Contact", "validation/naming.List", "validation/naming.Once", "validation/naming.Return", "validation/naming.Shipment", "validation/naming.Table",
		"validation/signature/own.Calls", "validation/signature/own.Client", "validation/signature/own.Rules", "validation/signature/own.Shipment",
		"validation/signature/own.Token",
		"validation/sometimes.Contact", "validation/sometimes.List", "validation/sometimes.Nested",
		"validation/sometimes.Once", "validation/sometimes.Paired", "validation/sometimes.Sack",
		"validation/sometimes.Table", "validation/sometimes.Wrapper",
		"web/authorize.Authorize", "web/authorize.Basket", "web/authorize.Crate", "web/authorize.Draft", "web/authorize.StoreCart", "web/authorize.StoreNote", "web/authorize.StoreOrder", "web/authorize.StoreTeam",
		"web/authorize.Table", "web/authorize.Voter",
		"web/binding.Counted", "web/binding.Keyed", "web/binding.Once", "web/binding.Rack", "web/binding.StoreAge", "web/binding.StoreCrate",
		"web/binding.StoreHook", "web/binding.StoreMixed", "web/binding.StorePallet", "web/binding.StorePrinted", "web/binding.StoreShelf", "web/binding.StoreStack",
		"web/binding.StoreWire", "web/binding.Table", "web/binding.Trimmed", "web/binding.UpdateWire",
		"web/untagged.Cases", "web/untagged.Filled", "web/untagged.Queried", "web/untagged.Renamed", "web/untagged.SignUp",
	},
}

// A place is a line of a fixture on which a case starts.
type place struct {
	file string
	line int
}

var (
	// fileWants caches readWants.
	fileWants = map[string]map[int][]*regexp.Regexp{}
	// ran holds the place of each case whose wants a test asked for.
	ran = map[place]bool{}
)

// wantsAt returns the wants of the case that starts on a line of file. Every
// test gets its wants here, so that TestMain knows the wants that none got.
func wantsAt(t *testing.T, file string, line int) []*regexp.Regexp {
	t.Helper()
	if fileWants[file] == nil {
		wants, err := readWants(file)
		if err != nil {
			t.Fatal(err)
		}
		fileWants[file] = wants
	}
	ran[place{file, line}] = true

	return fileWants[file][line]
}

// commandWants returns the wants at the main function of the command in a folder of
// testdata, each of which names the line of a case in another package, by that case: the one
// of starts that is the last before the line.
func commandWants(t *testing.T, folder string, starts []int) map[int][]*regexp.Regexp {
	t.Helper()
	file, err := filepath.Abs(filepath.Join("..", folder, filepath.Base(folder)+".go"))
	if err != nil {
		t.Fatal(err)
	}
	f, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	source, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	line := 0
	for _, decl := range f.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok && fn.Name.Name == "main" {
			line = 1 + strings.Count(string(source[:fn.Pos()]), "\n")
		}
	}
	wants := map[int][]*regexp.Regexp{}
	for _, want := range wantsAt(t, file, line) {
		at := regexp.MustCompile(`\.go:(\d+)`).FindStringSubmatch(want.String() + hintOf[want])
		if at == nil {
			t.Fatalf("the want %s names no line", want)
		}
		named, err := strconv.Atoi(at[1])
		if err != nil {
			t.Fatal(err)
		}
		of := 0
		for _, start := range starts {
			if start <= named {
				of = max(of, start)
			}
		}
		wants[of] = append(wants[of], want)
	}

	return wants
}

// TestMain fails when unrun isn't exactly the declarations whose wants no
// test asked for. A run of some of the tests can't tell, and skips this.
func TestMain(m *testing.M) {
	code := m.Run()
	filtered := slices.ContainsFunc([]string{"test.run", "test.skip", "test.list"}, func(name string) bool {
		return flag.Lookup(name).Value.String() != ""
	})
	if code == 0 && !filtered {
		for _, problem := range unrunProblems() {
			fmt.Println(problem)
			code = 1
		}
	}
	os.Exit(code)
}

func unrunProblems() (problems []string) {
	found, err := findUnrun()
	if err != nil {
		return []string{err.Error()}
	}
	named := slices.Concat(slices.Collect(maps.Values(unrun))...)
	for name, at := range found {
		if !slices.Contains(named, name) {
			problems = append(problems, fmt.Sprintf("%s:%d: no case runs this want of %s: add a case to a group, or name it in unrun", at.file, at.line, name))
		}
	}
	for _, name := range named {
		if _, ok := found[name]; !ok {
			problems = append(problems, fmt.Sprintf("unrun names %s, which has no want that isn't run", name))
		}
	}

	return problems
}

// findUnrun returns each declaration of a fixture with a want that no test
// asked for, such as database/list.later, and the place of one.
func findUnrun() (map[string]place, error) {
	found := map[string]place{}
	root, err := filepath.Abs("..")
	if err != nil {
		return nil, err
	}
	err = filepath.WalkDir(root, func(file string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case d.IsDir() && file == filepath.Join(root, "oracle"):
			return filepath.SkipDir
		case filepath.Ext(file) != ".go":
			return nil
		}
		wants, err := readWants(file)
		if err != nil {
			return err
		}
		dir, err := filepath.Rel(root, filepath.Dir(file))
		if err != nil {
			return err
		}
		for line := range wants {
			if at := (place{file, line}); !ran[at] {
				name, err := declaredAt(at)
				if err != nil {
					return err
				}
				found[filepath.ToSlash(dir)+"."+name] = at
			}
		}

		return nil
	})

	return found, err
}

// declaredAt returns the name of the package-level declaration at a place.
func declaredAt(at place) (string, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, at.file, nil, 0)
	if err != nil {
		return "", err
	}
	holds := func(n ast.Node) bool {
		return fset.Position(n.Pos()).Line <= at.line && at.line <= fset.Position(n.End()).Line
	}
	for _, decl := range f.Decls {
		switch decl := decl.(type) {
		case *ast.FuncDecl:
			if holds(decl) {
				return decl.Name.Name, nil
			}
		case *ast.GenDecl:
			for _, spec := range decl.Specs {
				if !holds(spec) {
					continue
				}
				switch spec := spec.(type) {
				case *ast.TypeSpec:
					return spec.Name.Name, nil
				case *ast.ValueSpec:
					return spec.Names[0].Name, nil
				}
			}
		}
	}

	return "", fmt.Errorf("%s:%d: a want outside any declaration", at.file, at.line)
}

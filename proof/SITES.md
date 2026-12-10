# Sites

This file accounts for every panic and fixed error of the framework packages the analyzers check: `go.laravel.com/model`, `go.laravel.com/factory`, and `go.laravel.com/schedule`, at the version `testdata/go.mod` requires.
Each site has one row, which says whether an analyzer reports it, and if not, why not.
`TestEverySiteHasARow` in `internal/sites` holds the table to the framework's source. It parses the source and runs none of it.

## Which sites are listed

A site is a call in a non-test file of one of the packages that writes the words of a panic or an error.
The test finds each one in the source, so the list isn't chosen by hand. It lists:

- every call of `panic`, `fmt.Errorf`, and `errors.New`, wherever the error goes,
- every call of a recorder: a function that writes `fmt.Sprintf` of its own format parameter to a field, as `schedule`'s `Task.fail` keeps the first problem in `Task.invalid`,
- every string literal or `fmt.Sprintf` assigned to a holder: a variable that a function starts from a recorder's field, as `Task.check` starts `problem` from `Task.invalid` and returns it.

The test finds the recorders and holders too. It fails on a write to a recorder's field outside the recorder, since the list would miss the words it writes.

The list includes errors that no boundary the analyzers check returns, such as `Schedule.Run`'s. Their rows say so.
A runtime panic that no `panic` call raises, such as the shift of T3, isn't a site.

## Dispositions

| Disposition | Meaning | Detail |
| --- | --- | --- |
| Reported | An analyzer reports it, when it can decide the call. | The analyzer, a colon, and the INVARIANTS rows that state the report. A `;` comes before each other analyzer that reports it. |
| Missed | A mistake in the user's code that an analyzer could find from the source, and doesn't. | Items of "Missed reports still open" in `INVARIANTS.md`, or the issues that plan the check, split by `, `. |
| Out of scope | It depends on something the source doesn't hold, such as a value at run time or the configuration. | The reason. |
| Internal | No user sees its words on their own. | The reason. |

## What the test checks

The test fails when:

- a site has no row, or a row names a site that isn't there. A row is keyed by its site, kind, and format, so a framework upgrade that moves a line or changes the words fails until the row is updated. The message gives the row to add.
- a row repeats a site and kind, has no detail, or has a disposition other than the four above. One line can hold two sites of different kinds, as `panic(fmt.Errorf(...))` does.
- a Reported row names an analyzer that isn't in `analyzers.All` or a row that isn't in `INVARIANTS.md`, or none of each analyzer's `// want` comments in `testdata` is an instance of the format. The oracle requires each want to be the framework's message, so the want ties the row to a report. A format that is only `%v`, which forwards another site's error, matches any want.
- a Missed row names something that is neither an item of "Missed reports still open" nor an issue.
- the Counts table lacks a line for a package that has rows, has a line for one that has none, or doesn't match the rows.

A Reported row says that the analyzer gives the site's words. It doesn't say that it reports every call that reaches the site. The INVARIANTS rows it names say when it does.

## Counts

| package | Reported | Missed | Out of scope | Internal | total |
| --- | --- | --- | --- | --- | --- |
| `model` | 67 | 16 | 3 | 1 | 87 |
| `factory` | 0 | 19 | 5 | 0 | 24 |
| `schedule` | 11 | 9 | 1 | 0 | 21 |
| total | 78 | 44 | 9 | 1 | 132 |

## Sites

The sites are in the order of the files, as `go list` gives them, and of the lines.

| site | kind | format | disposition | detail |
| --- | --- | --- | --- | --- |
| `model/aggregate.go:173` | panic | `"model: %s's %s is a morph_to relationship, which refers to one model, so it has no %s: filter with Has instead"` | Reported | modelrelation: D4, E6 |
| `model/aggregate.go:181` | panic | `` "model: %s's %s has no count field: add %sCount *int `json:\"%s_count,omitzero\" model:\"count\"`" `` | Reported | modelrelation: E9 |
| `model/aggregate.go:187` | panic | `"model: %s has no field for the %s of its %s: add a field tagged model:%q"` | Reported | modelrelation: E9 |
| `model/associate.go:35` | panic | `"model: %s's %s is a %s, but Associate was given a %s"` | Reported | modelrelation: D6, E11 |
| `model/associate.go:48` | panic | `"model: Associate sets %s.%s to the %s's key: %v"` | Missed | MR10 |
| `model/associate.go:85` | panic | `"model: Relate sets a foreign key that refers to the %s, but %s's %s is the %s's own foreign key: use Associate"` | Reported | modelrelation: E7, P8 |
| `model/associate.go:90` | panic | `"model: %s's %s are %s models, but Relate was given a %s"` | Reported | modelrelation: D8, P8 |
| `model/associate.go:110` | panic | `"model: %s reads a foreign key of the %s, but %s's %s is a %s relationship, not belongs_to or morph_to"` | Reported | modelrelation: E7, P8 |
| `model/attach.go:448` | panic | `"model: %s writes a join table, but %s's %s is a %s relationship, not belongs_to_many, morph_to_many, or morphed_by_many"` | Reported | modelrelation: D5, E7, P8 |
| `model/belongs.go:38` | panic | `"model: %s takes a pointer to the model that %s's %s refers to, not %T"` | Reported | modelrelation: D6, E12 |
| `model/belongs.go:45` | panic | `"model: %s's %s refers to a %s, not a %s"` | Reported | modelrelation: D6, E12 |
| `model/belongs.go:57` | panic | `"model: %s's %s refers to a %s, which *%s doesn't implement"` | Reported | modelrelation: D6, E12 |
| `model/belongs.go:70` | panic | `"model: %s keeps models by a belongs_to or morph_to relationship, but %s's %s is %s: query the related models with model.Related"` | Reported | modelrelation: D6, E12 |
| `model/clauses.go:215` | error | `"model: Cursor can't read the join-row columns of %T; use LazyByID"` | Missed | MR11 |
| `model/embed.go:64` | panic | `"model: %s's %s is a %s, which spans the columns %s_*, but it was given a %T"` | Reported | modelcolumn: E14, E15 |
| `model/embed.go:101` | panic | `"model: %s's %s spans several columns, so a condition on it compares with =, not %s: compare one of its columns, such as %s_%s"` | Reported | modelcolumn: E14, N5 |
| `model/encrypted.go:37` | error | `"model: %s's %s column is a %s, which the value can't fill: %w"` | Missed | MR12 |
| `model/hooks.go:69` | panic | `"model: %s's %s method is %s, but a hook is %s, so it would never run"` | Reported | modelcolumn: B11 |
| `model/hooks.go:86` | error | `"model: %s's Creating hook needs a %s, but the value for %s can't fill it: %w"` | Missed | MR12 |
| `model/hooks.go:131` | error | `"a %s isn't a %s"` | Internal | The words of `assign`, which reach no user on their own: every caller wraps them in its own site (`associate.go:48`, `encrypted.go:37`, `hooks.go:86`, `morph.go:282`, `write.go:224`, `:228`), and `events.go:92` drops them. |
| `model/model.go:216` | panic | `"model: a model is a struct value with an ID field, not a pointer: use %s instead of %s"` | Reported | modelcolumn: B11, E2; modeltag: H8 |
| `model/model.go:219` | panic | `"model: a model is a struct with an ID field, but %s is a %s"` | Reported | modelcolumn: B12, B12b |
| `model/model.go:266` | panic | `"model: a model's key is its ID field, but %s has no ID column"` | Reported | modelcolumn: A13, B11 |
| `model/model.go:313` | panic | `"model: %s.%s can't be tagged with both uuid and ulid"` | Reported | modeltag: B11 |
| `model/model.go:317` | panic | `"model: %s.%s is tagged db:\",ulid\", so its type must be string (or a defined string type), not %s"` | Reported | modeltag: B11 |
| `model/model.go:324` | panic | `"model: %s.%s is tagged db:\",uuid\", so its type must be uuid.UUID or string, not %s"` | Reported | modeltag: B11 |
| `model/model.go:374` | panic | `` "model: %s holds a join row, so it embeds the related model and has one other field, a struct tagged model:\"join\", as in struct { Role; Join Membership `model:\"join\"` }" `` | Reported | modelcolumn: B5b |
| `model/model.go:457` | panic | `"model: %s has no column %q: its columns are %s"` | Reported | modelcolumn: E13, E16; modeltag: H7 |
| `model/morph.go:44` | panic | `"model: FindMorph's type argument is a morph_to relationship's interface, such as Commentable, but %s is a %s"` | Reported | modelrelation: N8 |
| `model/morph.go:92` | panic | `"model: %s and %s both implement %s and have the morph name %q: give one a MorphName method"` | Missed | MR4 |
| `model/morph.go:97` | panic | `"model: %s reads the models that implement %s, but laravel.Options.Morphs lists none: add them, such as models.Post{}"` | Missed | MR4 |
| `model/morph.go:107` | panic | `"model: the %s relationship holds a %s, but %s was given a function of a *model.Builder[%s], and *%[4]s doesn't implement %[2]s"` | Reported | modelrelation: D7, E10 |
| `model/morph.go:117` | panic | `"model: %s's %s names %s's %s, which is a %s relationship, not morph_to"` | Reported | modeltag: H6 |
| `model/morph.go:120` | panic | `"model: %s's %s reads %s's %s, which holds a %s, but *%s doesn't implement %[5]s"` | Reported | modeltag: H6 |
| `model/morph.go:164` | panic | `"model: WhereHas reads %s's %s as a %s, but laravel.Options.Morphs doesn't list it: add %[3]s{}"` | Missed | MR4 |
| `model/morph.go:219` | error | `"model: a %s's %s is %q, but no model in laravel.Options.Morphs that implements %s has that morph name"` | Out of scope | The morph name is a value of a row, read from the database when `Load` runs. |
| `model/morph.go:271` | panic | `"model: %s's %s holds a %s, but Associate was given a %T, which doesn't implement it"` | Reported | modelrelation: D6, E11 |
| `model/morph.go:282` | panic | `"model: Associate sets %s.%s to the %s's: %v"` | Missed | MR10 |
| `model/query.go:53` | panic | `"model: %s holds a %s with its join row, so it's read through the relationship that joins them, with model.Related[%[1]s] or With"` | Reported | modelcolumn: E3 |
| `model/reflected.go:18` | error | `"model: a model is a struct with an ID field, but %s is a %s"` | Missed | #12 |
| `model/reflected.go:21` | error | `"model: %s holds a join row, so it isn't a model of its own"` | Missed | #12 |
| `model/reflected.go:24` | error | `"model: a model's key is its ID field, but %s has no ID field"` | Missed | #12 |
| `model/reflected.go:49` | error | `"model: %s has no method func (%[1]s) %[2]s(q *model.Builder[%[1]s]) *model.Builder[%[1]s]"` | Missed | #2 |
| `model/relation.go:159` | panic | `"model: %s.%s's tag has the option %q, but a %s relationship takes no options"` | Reported | modeltag: C1, C4 |
| `model/relation.go:162` | panic | `"model: %s.%s's tag has the option %q, but a %s relationship takes %s, each with a value"` | Reported | modeltag: C1, C4 |
| `model/relation.go:188` | panic | `"model: %s.%s is a %s relationship, so its tag names the morph_to relationship or the join table's columns it reads, as in model:\"%s,name=commentable\""` | Reported | modeltag: C4 |
| `model/relation.go:191` | panic | `"model: %s.%s is a %s relationship, so its tag names this model's relationship to the intermediate model and that model's relationship to the related model, as in model:\"%s,through=environments.deployments\""` | Reported | modeltag: C4 |
| `model/relation.go:202` | panic | `"model: %s.%s is tagged model:%q, but an aggregate names a relationship and its model's column, as in sum=posts.votes, or a relationship alone for exists, as in exists=posts"` | Reported | modeltag: C3, C8 |
| `model/relation.go:205` | panic | `"model: %s.%s aggregates a morph_to relationship, which refers to one model: filter with Has instead"` | Reported | modeltag: C8 |
| `model/relation.go:208` | panic | `"model: %s.%s is tagged model:%q, so it's %s or a pointer to one, but it's a %s"` | Reported | modeltag: C9 |
| `model/relation.go:223` | panic | `"model: %s.%s is a count, so its name is a relationship's followed by Count, such as CommentsCount for Comments"` | Reported | modeltag: C8 |
| `model/relation.go:226` | panic | `"model: %s.%s counts a morph_to relationship, which refers to one model, so it has no count: filter with Has instead"` | Reported | modeltag: C8 |
| `model/relation.go:264` | panic | `"model: %s.%s's tag has the option of_many=%s, but of_many is latest, oldest, max:column, or min:column"` | Reported | modeltag: C4, C13 |
| `model/relation.go:276` | panic | `"model: %s.%s is a morph_to relationship, so it's an interface that its models implement, such as Commentable, but it's a %s"` | Reported | modeltag: C5 |
| `model/relation.go:281` | panic | `"model: %s.%s is a %s relationship, so it's a pointer to a model, but it's a %s"` | Reported | modeltag: C5 |
| `model/relation.go:286` | panic | `"model: %s.%s is a %s relationship, so it's a slice of models, but it's a %s"` | Reported | modeltag: C5 |
| `model/relation.go:290` | panic | `"model: %s.%s's tag is model:%q, but a model tag is belongs_to, has_one, has_many, belongs_to_many, morph_to, morph_one, morph_many, morph_to_many, morphed_by_many, has_one_through, has_many_through, count, or an aggregate such as sum=posts.votes"` | Reported | modeltag: C3, C4 |
| `model/relation.go:293` | panic | `"model: %s.%s is a %s relationship, but %s holds a join row, which only a belongs_to_many relationship has"` | Reported | modeltag: C5 |
| `model/relation.go:317` | panic | `"model: %s has no relationship %q: it has none, so tag a field such as model:\"has_many\""` | Reported | modelrelation: C11, E4; modeltag: H5 |
| `model/relation.go:323` | panic | `"model: %s has no relationship %q: its relationships are %s"` | Reported | modelrelation: C11, E4; modeltag: H5, H6 |
| `model/relation.go:335` | panic | `"model: %s's %s is a morph_to relationship, so %q can't load past it: load each model's relationships with WithQuery(%q, func(q *model.Builder[M]) *model.Builder[M] { return q.With(...) })"` | Reported | modelrelation: E4 |
| `model/relation.go:360` | panic | `"model: %s's %s are %s models, but %s was given a function of a *model.Builder[%s]"` | Reported | modelrelation: D7, E10 |
| `model/relation.go:363` | panic | `"model: %s holds a join row, but %s's %s is a %s relationship, which has none"` | Reported | modelrelation: D7 |
| `model/relation.go:595` | panic | `"model: %s's tag has the option scope=%s, so %s has the method func (%[3]s) %[2]s(q *model.Builder[%[3]s]) *model.Builder[%[3]s]"` | Reported | modeltag: H8 |
| `model/relation.go:652` | panic | `"model: the %s relationship reads %s's %s column, but %s has no field for it"` | Reported | modeltag: H4, N9 |
| `model/relation.go:902` | panic | `"model: %s's %s is a morph_to relationship, which can point to different tables: filter it with WhereHas[Model](%q, ...)"` | Reported | modelrelation: D4, E7 |
| `model/relation.go:952` | panic | `"model: a count compares with =, <>, <, <=, >, or >=, not %q"` | Reported | modelrelation: E18 |
| `model/relation.go:966` | panic | `"model: %s's %s is a morph_to relationship, which refers to one model, so it has no count: filter with Has instead"` | Reported | modelrelation: D4 |
| `model/relation.go:1026` | panic | `"model: %s's %s is a morph_to relationship, which refers to one model, so it has no count to order by"` | Reported | modelrelation: D4, E7 |
| `model/relation.go:1077` | panic | `"model: %s's %s is a morph_to relationship, which Related can't query: load it with model.Load, or read it with model.FindMorph"` | Reported | modelrelation: D4 |
| `model/route.go:86` | error | `"model: %s has no %s column"` | Missed | #7 |
| `model/route.go:126` | panic | `"model: %s's RouteKeyName names %q, which isn't one of its columns"` | Reported | modelcolumn: B11 |
| `model/rule.go:85` | panic | `"model: Unique[%s].Ignore takes a %s, *%[1]s, or an ID, not %T"` | Reported | modelcolumn: N7 |
| `model/rule.go:305` | panic | `"model: %s[%s] requires a model type, not a join-row wrapper"` | Reported | modelcolumn: E3 |
| `model/rule.go:320` | panic | `"model: %s[%s] accepts at most one column name, got %d"` | Reported | modelcolumn: D2, E19 |
| `model/rule.go:330` | panic | `"model: Unique[%s]() inferred column %q from field %q, but %s has no such column (its columns are %s; pass the column name explicitly, as in model.Unique[%[1]s](\"column\"))"` | Missed | MR2 |
| `model/through.go:22` | panic | `"model: %s.%s reads %s models, but %s's %s reads %s models"` | Reported | modeltag: H5 |
| `model/through.go:37` | panic | `"model: %s.%s reaches its models through %s's %s, which is a %s relationship, but a through relationship reaches them through has_one, has_many, morph_one, or morph_many relationships without of_many"` | Reported | modeltag: H5 |
| `model/through.go:64` | panic | `"model: %s writes through %s's %s, but a through relationship only reads: write through %s's %s relationship instead"` | Reported | modelrelation: E7, P8 |
| `model/write.go:157` | panic | `"model: %s creates a model whose row refers to the %s, but %s's %s is the %s's own type and key columns: create the parent with model.Create, then set it with model.Associate"` | Reported | modelrelation: D4, E7 |
| `model/write.go:162` | panic | `"model: %s's %s are %s models, but %s was given a %s"` | Reported | modelrelation: D8 |
| `model/write.go:165` | panic | `"model: %s creates a model whose row refers to the %s, but %s's %s is the %s's foreign key: create the %s with model.Create, then set the key"` | Reported | modelrelation: E8 |
| `model/write.go:209` | error | `"model: %s sets the keys of %s's %s, which refer to its %s, but this %s's %s is null"` | Out of scope | The parent's key is a value at run time: null only for a nil pointer or interface (P12). |
| `model/write.go:224` | error | `"model: %s sets %s.%s to the %s's %s: %w"` | Missed | MR10 |
| `model/write.go:228` | error | `"model: %s sets %s.%s to the %s's morph name: %w"` | Missed | MR10 |
| `model/write.go:242` | panic | `"model: %s takes a model, but %s holds a %s with its join row: pass the %[3]s it embeds, such as &x.%[3]s"` | Reported | modelcolumn: E3, P16 |
| `model/write.go:788` | error | `"model: %s writes a %s that exists, but this one's ID is zero: insert it with model.Create"` | Out of scope | The model's ID is a value at run time, zero until the model is inserted (I2, P20). |
| `factory/factory.go:397` | error | `"factory: InsertMany doesn't create related models, but the %s factory has a Has or Attach: use CreateMany"` | Missed | #9 |
| `factory/factory.go:478` | error | `"factory: InsertMany can't create a %s for the %s relationship: pass For a model that exists, or Recycle one"` | Missed | #9 |
| `factory/factory.go:611` | panic | `"factory: %s takes a model or a factory, but was given a %T"` | Missed | #9 |
| `factory/factory.go:614` | panic | `"factory: %s takes a %s that exists, but its ID is zero: create it first"` | Missed | #9 |
| `factory/faker.go:185` | panic | `"factory: Words requires a non-negative count"` | Missed | #9 |
| `factory/faker.go:235` | panic | `"factory: Paragraphs requires a non-negative count"` | Missed | #9 |
| `factory/faker.go:252` | panic | `"factory: Number requires low to be less than or equal to high"` | Missed | #9 |
| `factory/faker.go:268` | panic | `"factory: Decimal supports 0 to 18 decimal places"` | Missed | #9 |
| `factory/faker.go:271` | panic | `"factory: Decimal requires low to be less than or equal to high"` | Missed | #9 |
| `factory/faker.go:280` | panic | `"factory: Decimal range overflows when scaled"` | Missed | #9 |
| `factory/faker.go:310` | panic | `"factory: Float bounds must be finite numbers"` | Missed | #9 |
| `factory/faker.go:313` | panic | `"factory: Float requires low to be less than or equal to high"` | Missed | #9 |
| `factory/faker.go:331` | panic | `"factory: Pick needs at least one item"` | Missed | #9 |
| `factory/faker.go:353` | panic | `"factory: %v requires a non-negative duration"` | Missed | #9 |
| `factory/faker.go:367` | panic | `"factory: Between requires start to be on or before end"` | Out of scope | `Between` takes two `time.Time` values, which are never constants. #9 leaves it out. |
| `factory/faker.go:380` | panic | `"factory: PastDate requires a non-negative duration"` | Missed | #9 |
| `factory/faker.go:391` | panic | `"factory: FutureDate requires a non-negative duration"` | Missed | #9 |
| `factory/faker.go:402` | panic | `"factory: DateBetween requires start to be on or before end"` | Out of scope | `DateBetween` takes two `time.Time` values, which are never constants. #9 leaves it out. |
| `factory/faker.go:542` | panic | `"factory: Alphanumeric requires a non-negative length"` | Missed | #9 |
| `factory/faker.go:568` | panic | `"factory: the faker's hasher can't hash a password: %v"` | Out of scope | The hasher's rounds come from configuration at run time. #9 lists it as not planned (R-10). |
| `factory/faker.go:664` | panic | `"factory: Unique().Alphanumeric requires a non-negative length"` | Missed | #9 |
| `factory/faker.go:672` | panic | `"factory: Unique().Alphanumeric(%d) gave out nearly every string of %[1]d characters"` | Out of scope | Running out depends on how many strings one faker has given out over a run. #9 lists it as not planned (R-9). |
| `factory/faker.go:680` | panic | `"factory: Unique().Number requires low to be less than or equal to high"` | Missed | #9 |
| `factory/faker.go:697` | panic | `"factory: Unique().Number gave out every number from %d to %d"` | Out of scope | Running out depends on how many numbers one faker has given out over a run. #9 lists it as not planned (R-9). |
| `schedule/cron.go:57` | error | `"the cron expression %q: %w"` | Reported | schedule: T1, T4 |
| `schedule/cron.go:73` | error | `"the cron expression %q needs five fields, such as */5 8-17 * * MON-FRI"` | Reported | schedule: T4, T7 |
| `schedule/cron.go:102` | error | `"the %s step %q isn't a whole number above zero"` | Reported | schedule: T4, T18 |
| `schedule/cron.go:119` | error | `"the %s range %q runs backward"` | Reported | schedule: T4, T18 |
| `schedule/cron.go:147` | error | `"the %s %q isn't from %d to %d"` | Reported | schedule: T4, T18 |
| `schedule/frequencies.go:40` | error | `"%v"` | Reported | schedule: T7, T10 |
| `schedule/frequencies.go:138` | error | `"%v"` | Reported | schedule: T6, T10 |
| `schedule/run.go:109` | error | `"schedule: a scheduled task failed"` | Out of scope | `Run` returns it after a task fails at run time. It isn't `Check`'s. |
| `schedule/schedule.go:152` | error | `"the command line %q %v"` | Missed | #13 |
| `schedule/schedule.go:154` | error | `"the command line is empty"` | Missed | #13 |
| `schedule/schedule.go:280` | error | `"has an unmatched quote or escape"` | Missed | #13 |
| `schedule/task.go:149` | error | `"the overlap lock needs a lifetime longer than zero, but it was given %s"` | Missed | #13 |
| `schedule/task.go:180` | error | `"%v"` | Reported | schedule: T6, T10 |
| `schedule/task.go:184` | error | `"%v"` | Reported | schedule: T6, T10 |
| `schedule/task.go:271` | error | `"a function needs a name"` | Missed | #13 |
| `schedule/task.go:273` | error | `"only commands, programs, and shell commands have output to send to a file: log from a function or job instead"` | Missed | #13 |
| `schedule/task.go:275` | error | `"OnQueue and OnConnection only apply to jobs scheduled with Schedule.Job"` | Missed | #13 |
| `schedule/task.go:277` | error | `"the scheduler's commands can't be scheduled"` | Missed | #13 |
| `schedule/task.go:279` | error | `"the application has no command named %s"` | Missed | MR13 |
| `schedule/task.go:287` | error | `"schedule: the task %s: %s"` | Reported | schedule: T1, T18 |
| `schedule/task.go:380` | error | `"the time %q isn't a time of day such as 13:00"` | Reported | schedule: T6, T18 |

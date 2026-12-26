# Console

The methods, the prompts, and the markup of a console command are checked today. The other checks are [planned](#what-is-still-planned).

| Analyzer | Reports |
| --- | --- |
| [`consolecommand`](#consolecommand) | [Methods of a command](#a-method-that-is-never-called), such as `Flags`, that Laravel ignores, [options](#an-option-that-is-lost) that `Run` never sees, and [`Many`](#many-before-the-last-argument) on an argument that isn't the last |
| [`consoleprompt`](#consoleprompt) | [Defaults and checks](#a-default-or-a-check-of-another-type) of another type than a prompt's answer, and [a default of a search](#a-default-of-a-search) |
| [`consolemarkup`](#consolemarkup) | [Tags that `Markup` prints as text](#a-tag-that-is-printed), such as `<info>` |

## What it reports

| Label | What happens |
| --- | --- |
| ❌ | The code fails when it runs: a panic, an error, an error response, or a boot that stops |
| ⚠️ | Nothing fails, but the result is wrong |

In the examples, `c` is the `*console.Console` of a command. `Base` is a struct with the `Name`, `Description`, and `Run` methods that make a type a command.

Each example is a diff. The code with the `-` lines has the report, and the code with the `+` lines has none.

### consolecommand

#### A method that is never called

A command may have a `Flags`, `Arguments`, `Isolation`, `Signals`, `Aliases`, `LongRunning`, or `WithTicks` method. Laravel looks for each by its exact signature, in the value that is listed. It ignores a method with another signature, or one with a pointer receiver when the command is listed as a value. It runs the command as if the method weren't there. Without `Isolation`, the command has no `--isolated` option. Without `LongRunning`, no tick runs while the command does.

`WithTicks` counts only for a command whose `LongRunning` returns `true`.

The framework says nothing about the mistake, so the report is in the analyzer's own words.

> [!NOTE]
> Fixed in the framework by [7efd02d](https://github.com/laravel/go-framework/commit/7efd02d63b3a1ea2e82b9f3b5d88d04fb82fce27), and not released yet. v0.5.0 still has the bug. With the fix, each of these mistakes stops the boot.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type Prune struct{ Base }

-func (p *Prune) Arguments() []string {
-	return []string{"team"}
+func (p *Prune) Arguments() []laravel.Argument {
+	return []laravel.Argument{{Name: "TEAM"}}
 }
```

</td>
<td>❌ <code>requests.Prune accepts no arguments, since its Arguments method has the wrong signature: declare it as Arguments() []laravel.Argument</code></td>
</tr>
<tr>
<td>

```diff
 type Prune struct{ Base }

-func (p *Prune) Isolation() console.Isolation {
+func (p *Prune) Isolation(args []string) console.Isolation {
 	return console.Isolation{Always: true}
 }
```

</td>
<td>⚠️ <code>requests.Prune has no --isolated option, so two runs may overlap, since its Isolation method has the wrong signature: declare it as Isolation(args []string) console.Isolation</code></td>
</tr>
<tr>
<td>

```diff
 type Work struct{ Base }

+func (w *Work) LongRunning() bool { return true }
+
 func (w *Work) WithTicks() bool { return true }
```

</td>
<td>⚠️ <code>no tick runs while requests.Work does, since WithTicks needs a LongRunning method: declare LongRunning() bool on requests.Work, and return true</code></td>
</tr>
<tr>
<td>

```diff
 type Prune struct{ Base }

 func (p *Prune) Signals() []os.Signal {
 	return []os.Signal{os.Interrupt}
 }

 laravel.New(laravel.Options{
-	Commands: []laravel.Command{Prune{}},
+	Commands: []laravel.Command{&Prune{}},
 })
```

</td>
<td>⚠️ <code>requests.Prune traps no signal, since its Signals method has a pointer receiver and the command is a value: list a *requests.Prune</code></td>
</tr>
</tbody>
</table>

A user who gives an ignored option or argument gets an error, such as ``unexpected argument `--days` ``, which doesn't name the cause. The other methods are ignored without a trace. In the second example, two runs overlap though the command asks to run alone.

#### An option that is lost

A `Flags` method with a value receiver gets a copy of the command. An option that it binds to a field of that copy is parsed, checked, and shown in the help. `Run` never sees it, nor its default. It finds the field as it was when the command was listed, which is most often the zero value. This holds for a command that is listed as a pointer too.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type Prune struct {
 	Base
 	days int
 }

-func (p Prune) Flags(flags *flag.FlagSet) {
+func (p *Prune) Flags(flags *flag.FlagSet) {
 	flags.IntVar(&p.days, "days", 30, "The age in `days`")
 }

 func (p *Prune) Run(ctx context.Context, c *console.Console) error {
 	c.Linef("Deleting drafts older than %d days", p.days)

 	return nil
 }

 laravel.New(laravel.Options{
 	Commands: []laravel.Command{&Prune{}},
 })
```

</td>
<td>⚠️ <code>p.days is never set in Run, since Flags has a value receiver and sets it on a copy: give Flags the receiver *requests.Prune, and list a *requests.Prune</code></td>
</tr>
</tbody>
</table>

A method that binds several options has one report, at the first.

#### Many before the last argument

Laravel reads `Many` on the last argument of `Arguments` alone. On another one it does nothing, and a run with more values than arguments fails. When the argument takes one value, remove `Many`. The report is in our words, and reads a method that starts by returning a literal.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type Prune struct{ Base }

 func (p *Prune) Arguments() []laravel.Argument {
 	return []laravel.Argument{
-		{Name: "IDS", Many: true},
 		{Name: "MODE"},
+		{Name: "IDS", Many: true},
 	}
 }
```

</td>
<td>❌ <code>IDS takes only one value, since Many works only on the last argument: list it last</code></td>
</tr>
</tbody>
</table>

### consoleprompt

#### A default or a check of another type

A prompt of a command returns an error each time, before it asks, when a default isn't of the type of its answers, or when `console.Validate` has a function of another type. The answers of `Ask`, `Secret`, `Choice`, and `MultiChoice` are strings. Those of the others have the type of the values of their items.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
-c.Ask(ctx, "Which port?", console.Default(8080))
+c.Ask(ctx, "Which port?", console.Default("8080"))
```

</td>
<td>❌ <code>the default 8080 of the prompt "Which port?" is a int, but its answers are string</code></td>
</tr>
<tr>
<td>

```diff
 type Env string

 c.Select(ctx, "Where?", []console.Item[Env]{
 	{Value: "production"},
 	{Value: "staging"},
-}, console.Default("staging"))
+}, console.Default(Env("staging")))
```

</td>
<td>❌ <code>the default staging of the prompt "Where?" is a string, but its answers are requests.Env</code></td>
</tr>
<tr>
<td>

```diff
 c.MultiChoice(ctx, "Which?", []string{"1", "2"},
-	console.Defaults(1, "2"))
+	console.Defaults("1", "2"))
```

</td>
<td>❌ <code>the default 1 of the prompt "Which?" is a int, but its answers are string</code></td>
</tr>
<tr>
<td>

```diff
 c.Ask(ctx, "Which port?",
-	console.Validate(func(port int) error {
+	console.Validate(func(port string) error {
-		return nil
+		_, err := strconv.Atoi(port)
+
+		return err
 	}))
```

</td>
<td>❌ <code>the prompt "Which port?" validates its answers as int, but they're string (give Validate a func(string) error, and parse the number in it)</code></td>
</tr>
</tbody>
</table>

#### A default of a search

The results of a `Search` come from its function, so it takes no default. A prompt that needs one can be a `Select`.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 func find(context.Context, string) ([]console.Item[int], error) {
 	return nil, nil
 }

-c.Search(ctx, "Which user?", find, console.Default(1))
+c.Search(ctx, "Which user?", find)
```

</td>
<td>❌ <code>the search prompt "Which user?" doesn't accept a default</code></td>
</tr>
</tbody>
</table>

### consolemarkup

#### A tag that is printed

`Markup` styles its text with tags of `fg`, `bg`, and `options`, such as `<fg=red;options=bold>`. It prints a tag that it doesn't know as it is. The tags of Laravel's console, such as `<info>`, are among those. The report is in the analyzer's own words.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
-c.Markup("<info>Done</info>")
+c.Markup("<fg=green>Done</>")
```

</td>
<td>⚠️ <code>Markup prints &lt;info&gt; as text, since it isn't a style of Markup: write &lt;fg=green&gt;...&lt;/&gt;</code></td>
</tr>
<tr>
<td>

```diff
-c.Markup("<fg=grey>3 drafts kept</>")
+c.Markup("<fg=gray>3 drafts kept</>")
```

</td>
<td>⚠️ <code>Markup prints &lt;fg=grey&gt; as text, since it doesn't know fg=grey</code></td>
</tr>
</tbody>
</table>

## When it stays silent

### Silent cases of `consolecommand`

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
type Report struct{ ID int64 }

func (r Report) Arguments() []string { return nil }
```

</td>
<td>The type has no <code>Run</code> method of a command, so the method is its own.</td>
</tr>
<tr>
<td>

```go
type Prune struct{ Base }

func (p *Prune) Arguments() []string {
	return []string{"team"}
}

func (p *Prune) Usage() string {
	return strings.Join(p.Arguments(), " ")
}
```

</td>
<td>The package calls the method itself, or the same method of an interface. A call in a test doesn't count, and one in another package isn't seen. A method that the command has from a type of another package isn't reported, since that package may call it.</td>
</tr>
<tr>
<td>

```go
type Prune struct{ Base }

func (p *Prune) LongRunning() time.Duration { return time.Hour }
```

</td>
<td>The method has a purpose of its own. Each method is reported only when it gives or takes what the framework's does, such as a <code>bool</code> here, or when it takes and returns nothing.</td>
</tr>
<tr>
<td>

```go
type Limits struct{ days int }

type Prune struct {
	Base
	limits *Limits
}

func (p Prune) Flags(flags *flag.FlagSet) {
	flags.IntVar(&p.limits.days, "days", 30, "")
}
```

</td>
<td>This is right. The copy has the same pointer, so <code>Run</code> sees the option. An option in a variable of the package works too.</td>
</tr>
<tr>
<td>

```go
type Prune struct {
	Base
	days int
}

func bind(days *int, flags *flag.FlagSet) {
	flags.IntVar(days, "days", 30, "")
}

func (p Prune) Flags(flags *flag.FlagSet) { bind(&p.days, flags) }
```

</td>
<td>This option is lost too. But another function may keep the pointer, so the analyzer reports only a binding in the <code>Flags</code> method itself.</td>
</tr>
<tr>
<td>

```go
type Prune struct{ Base }

func (p *Prune) Aliases() []string { return []string{"prune"} }

func add(list []laravel.Command) []laravel.Command {
	return append(list, Prune{})
}
```

</td>
<td>This alias is ignored too. Only a command in a <code>[]laravel.Command{...}</code>, or given to a registrar's <code>Commands</code>, is read as a value.</td>
</tr>
<tr>
<td>

```go
type Push struct{ Base }

func (p *Push) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "REMOTE"},
		{Name: "BRANCH", Required: true},
	}
}

func (p *Push) Run(ctx context.Context, c *console.Console) error {
	return push(ctx, c.Args[len(c.Args)-1])
}
```

</td>
<td>This is right. Laravel only counts the required arguments, and <code>c.Args</code> has the values as the user wrote them. So <code>Run</code> says which value is which argument. A <code>Run</code> that reads the branch from <code>c.Args[1]</code> panics when the remote is left out, and isn't reported.</td>
</tr>
</tbody>
</table>

It is silent too on an option bound with `flags.Var` or `flags.TextVar`, whose value may keep the pointer, and on a `Flags` method that keeps the copy, a field's address, or the flag set in any other way.

The cases are in [`ignored`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/app/ignored), [`copied`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/app/copied), and [`arguments`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/app/arguments).

### Silent cases of `consoleprompt`

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
port := 8080
c.Ask(ctx, "Which port?", console.Default(port))
```

</td>
<td>This fails too. The message holds the default and the question, so the analyzer reads only constants.</td>
</tr>
<tr>
<td>

```go
validate := console.Validate(func(port int) error {
	return nil
})
c.Ask(ctx, "Which port?", validate)
```

</td>
<td>This fails too. Only the options written in the call are read.</td>
</tr>
<tr>
<td>

```go
func ask(ctx context.Context, c *console.Console, last console.Option) {
	c.Ask(ctx, "Which port?", console.Default(8080), last)
}
```

</td>
<td>The last default counts, and <code>last</code> may be one.</td>
</tr>
<tr>
<td>

```go
c.Choice(ctx, "Where?", []string{"production", "staging"},
	console.Default("stage"))
```

</td>
<td>This fails too, since the default isn't one of the choices. The check is planned.</td>
</tr>
</tbody>
</table>

The cases are in [`prompted.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/app/prompted/prompted.go) and [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/app/prompted/unsure.go).

### Silent cases of `consolemarkup`

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
c.Markup("usage: app greet <name>")
```

</td>
<td>Nothing closes the tag, so it may be meant as text.</td>
</tr>
<tr>
<td>

```go
c.Markup("Use <comment>...</comment> tags")
```

</td>
<td>No letter or digit stands between the tags, so they may be meant as text.</td>
</tr>
<tr>
<td>

```go
c.Markup("usage: build <error> <fg=red>required</>")
```

</td>
<td>The <code>&lt;/&gt;</code> closes the last tag that is open, which is another one. A tag with a value for the reader to choose, such as <code>&lt;fg=COLOR&gt;</code>, isn't reported either.</td>
</tr>
<tr>
<td>

```go
c.Markup("<info>" + url + "</info>")
```

</td>
<td>Only a constant text is read.</td>
</tr>
</tbody>
</table>

The cases are in [`marked`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/app/marked).

## What is still planned

- A menu whose default isn't one of its choices
- A command's name, alias, or option that stops the boot, such as one that Laravel has

The plan is in [mpyw/laravel-go-lint#11](https://github.com/mpyw/laravel-go-lint/issues/11), which lists every planned check, in order of value.

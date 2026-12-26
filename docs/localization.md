# Localization

One mistake with `go.laravel.com/lang` is checked today: a placeholder of a translated text that no name fills. It compiles, and the page or the email shows it as written.

| Analyzer | Reports |
| --- | --- |
| [`translation`](#translation) | A [placeholder that no name fills](#a-placeholder-that-no-name-fills) in a text of `lang.Get` or `lang.Choice` |

Each report is the output of `laravelgolint` on the example. In the examples, `ctx` is a context of the application, `name` is a string, and `count` is an int. The language files are in `lang`, and none translates these texts.

## What it reports

| Label | What happens |
| --- | --- |
| ❌ | The code fails when it runs: a panic, an error, an error response, or a boot that stops |
| ⚠️ | Nothing fails, but the result is wrong |

### translation

The framework says nothing about this mistake, so the report is in the analyzer's own words.

#### A placeholder that no name fills

`lang.Get` and `lang.Choice` fill `:name` with the value that follows `"name"`. They also fill `:Name` and `:NAME`. A name that the text doesn't have is ignored, and a placeholder that no name fills stays in the text.

The report needs both: a name that fills nothing, and a placeholder that is left. A call whose names are all used is left alone, since the code may fill the rest afterwards.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
-_ = lang.Get(ctx, "Welcome, :name!", "user", name)
+_ = lang.Get(ctx, "Welcome, :name!", "name", name)
```

</td>
<td>⚠️ <code>lang.Get shows ":name" as it is, since nothing fills it: rename "user" to "name"</code></td>
</tr>
<tr>
<td>

```diff
-_ = lang.Choice(ctx, count, "One of :total files", ":count of :total files", "all", 9)
+_ = lang.Choice(ctx, count, "One of :total files", ":count of :total files", "total", 9)
```

</td>
<td>⚠️ <code>lang.Choice shows ":total" as it is, since nothing fills it: rename "all" to "total"</code></td>
</tr>
</tbody>
</table>

## When it stays silent

### Silent cases of `translation`

The translations are read from the JSON files of the `lang` folders: that of the package's folder, and those of the folders above it, up to the module's. There is no report without such a file, or with one that the framework refuses. Keep the files that `laravel.Options.Translations` reads in one of those folders, or the analyzer can't see which names they read. When only a language file has changed, `go vet` keeps the result of its last run, and `laravelgolint` reads the file again.

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
_ = lang.Get(ctx, "Welcome, :name!")
_ = lang.Get(ctx, "From :name on :date", "name", name)
```

</td>
<td>Every name that is given is used. The code may fill the rest afterwards.</td>
</tr>
<tr>
<td>

```go
_ = lang.Get(ctx, "messages.welcome:name", "user", name)
```

</td>
<td>A text without a space may be a key, whose line is elsewhere</td>
</tr>
<tr>
<td>

```go
var text, key string
_ = lang.Get(ctx, text, "user", name)
_ = lang.Get(ctx, "Welcome, :name!", key, name)
```

</td>
<td>A text or a name that isn't a constant</td>
</tr>
</tbody>
</table>

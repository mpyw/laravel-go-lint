# HTTP client

The responses of writes over HTTP are checked today. The other checks are [planned](#what-is-still-planned).

| Analyzer | Reports |
| --- | --- |
| [`httpresult`](#httpresult) | A `Post`, `Put`, or `Patch` whose [response is dropped](#a-dropped-response), so that a status such as 500 goes unnoticed |

## What it reports

| Label | What happens |
| --- | --- |
| ❌ | The code fails when it runs: a panic, an error, an error response, or a boot that stops |
| ⚠️ | Nothing fails, but the result is wrong |

In the examples, `r` is the `*web.Request` of a handler, `order` is a model, and `url` is a string.

Each example is a diff. The code with the `-` lines has the report, and the code with the `+` lines has none.

### httpresult

A status such as 500 is no error for `httpclient`: `Post`, `Put`, and `Patch` return a response, and a nil error. Code that reads the response can check its status. Code that drops it, and reads only the error, takes a refused write for a successful one.

The framework says nothing about the mistake, so the report is in the analyzer's own words.

#### A dropped response

`EnsureSuccessful` gives an error for each status outside 200 to 299.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
-_, err := httpclient.JSON(order).Post(r, url)
+_, err := httpclient.JSON(order).EnsureSuccessful().Post(r, url)
 fmt.Println(err)
```

</td>
<td>⚠️ <code>a status such as 500 from this Post goes unnoticed, since the response is dropped and the error is nil for any status: call EnsureSuccessful() before Post</code></td>
</tr>
</tbody>
</table>

When one status is fine, such as a 409 for an order that is already there, `EnsureSuccessful` would make an error of it. Read the response there instead, and check its status:

```go
response, err := httpclient.JSON(order).Put(r, url)
if err != nil {
	return err
}
if response.Status != http.StatusConflict {
	return response.EnsureSuccessful()
}
```

`laravel.Options.HTTP` sets up the client that every function of `httpclient` starts from, and may add `EnsureSuccessful` to it. So the report is in package `main`, which imports all the others, and only when no package of the program names that option: at the call when it is there, and else at the `main` function, with the file and the line of the call. A program that makes no `laravel.Options` has no report. A client that `httpclient.New` makes has none of the application's options, so its call is reported where it is, in any package.

## When it stays silent

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
_, _ = httpclient.Post(r, url)
```

</td>
<td>The code drops the error too, so it doesn't ask whether the request worked.</td>
</tr>
<tr>
<td>

```go
response, err := httpclient.Post(r, url)
fmt.Println(response.Status, err)
```

</td>
<td>The code has the response, and may read its status.</td>
</tr>
<tr>
<td>

```go
_, err := httpclient.Retry(3, time.Second).Post(r, url)
fmt.Println(err)
```

</td>
<td>`Retry` makes a status that fails an error.</td>
</tr>
<tr>
<td>

```go
_, err := api.Post(r, url)
fmt.Println(err)
```

</td>
<td>The client isn't written out whole, so it may fail a refused request.</td>
</tr>
<tr>
<td>

```go
_, err := httpclient.Get(r, url)
fmt.Println(err)
```

</td>
<td>A `Get` changes nothing, and may only ask whether the server answers.</td>
</tr>
<tr>
<td>

```go
_ = laravel.Options{HTTP: func(c *httpclient.Client) *httpclient.Client {
	return c.EnsureSuccessful()
}}
_, err := httpclient.Post(r, url)
fmt.Println(err)
```

</td>
<td>The application sets its client up, which may fail a refused request.</td>
</tr>
</tbody>
</table>

A chain with `AfterResponse`, `Transport`, or `CheckRedirect` has no report, since each may fail a request. Nor has a file of a test. The cases are in [`response`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/infra/response).

## What is still planned

- An `httpclient` chain that breaks a client rule

The plan is in [mpyw/laravel-go-lint#3](https://github.com/mpyw/laravel-go-lint/issues/3), which lists every planned check, in order of value.

# Migrate from httpclient v0.4

The client now uses Go's `net/http` package. The module path stays `goforj.dev/httpclient`, and the minimum Go version stays at 1.27. Existing calls that pass options to `New` or request methods need edits. Keep your v0.4.0 pin until you can migrate all callers in the module together.

## Move options onto the client

A v0.4 request might pass authentication to the constructor and a path value to the request.

```go
client := httpclient.New(
	httpclient.BaseURL("https://api.example.test"),
	httpclient.Bearer(token),
)
order, err := client.Get[Order](ctx, "/orders/{id}", httpclient.Path("id", 42))
```

Chain the same settings before the request. Each method returns a derived client that shares the transport.

```go
client := httpclient.New().
	BaseURL("https://api.example.test").
	Bearer(token)

order, err := client.Path("id", 42).Get[Order](ctx, "/orders/{id}")
```

Replace slices of `httpclient.Option` and `OptionBuilder` with conditional assignments. Keep request-specific credentials on a local variable.

```go
request := client
if token != "" {
	request = request.Bearer(token)
}
resp, err := request.Send(ctx, http.MethodGet, "/health")
if err != nil {
	return err
}
defer resp.Body.Close()
```

## Review transport behavior

| Previous use | Change |
| --- | --- |
| `Query` with multiple pairs, `Queries`, or `Paths` | Call `Query(key, value)` or `Path(name, value)` for each pair. Repeated query keys retain their values. |
| `Raw`, `Req`, or `Do` with a req request | Use `Send` for status and streaming. For a prebuilt `*http.Request`, use `http.Client.Do` directly. |
| `Middleware`, proxy settings, or custom TLS | Supply an `http.RoundTripper` with `Transport`. Clone the default transport before changing it. Use `Before` for request edits. |
| `ErrorMapper` | Inspect `*httpclient.HTTPError` with `errors.As`, or handle the status from `Send`. Typed errors retain up to 64 KiB and set `Truncated` when more data was available. |
| `Retry`, `RetryHook`, or `RetryInterval` | Use `RetryCount` with `RetryBackoff` or `RetryFixedInterval`. Use a transport wrapper for per-attempt instrumentation. |
| `TraceAll`, `Trace()`, `HTTP_TRACE`, or dump helpers | Pass a separate `Trace(&timing)` destination per call. Use `DumpTo(writer)` for metadata. The environment variable no longer enables logging. |
| `OutputFile`, byte uploads, and progress callbacks | Copy the body returned by `Send` into a file with `io.Copy`. Use `Body` for a reader and `File` for each local multipart file. Wrap readers or writers to track progress. |
| Browser profiles, TLS fingerprints, Brotli, or Zstandard | These features have no built-in replacement. Keep a separate specialized transport or stay on v0.4.0 if your application requires them. |

Review any code that follows redirects. The default policy stops when the scheme, host, or port changes. `Send` returns that redirect response. Typed methods report an HTTP error. A custom `Redirect` callback replaces both the origin check and the ten-request limit.

The default timeout is ten seconds per attempt. Set a context deadline for the entire operation. `RetryCount` retries transport failures for GET, HEAD, OPTIONS, PUT, and DELETE. A custom `RetryCondition` replaces this policy. Check whether the operation is safe to repeat before enabling retries on writes. When a server's `Retry-After` exceeds the allowed wait, the client returns the last response.

A `Before` hook receives a standard `*http.Request` with `GetBody` cleared. If you replace the body, close the previous stream and set a matching `GetBody` to permit replay. For long-lived uploads, use a reader whose `Close` interrupts a pending read.

## Update generated GoForj apps

If your project includes `internal/cmd/health_cmd.go`, apply the conditional bearer example above and keep the existing request context and health endpoint. Check auth tests for `httpclient.Option` slices and move request bodies to `client.Body(body).Send(ctx, method, path)`.

If your monitoring demo calls `AsChrome`, keep the existing dependency until you have chosen how to handle browser impersonation. A User-Agent header alone changes only the header. For the HTTP/1 fallback, configure a dedicated transport.

```go
transport := http.DefaultTransport.(*http.Transport).Clone()
transport.Protocols = new(http.Protocols)
transport.Protocols.SetHTTP1(true)
client := httpclient.New().Transport(transport)
```

## Verify the migration

After updating the dependency and all callers, run these commands from the consuming module.

```sh
go mod tidy
go test ./...
go vet ./...
```

Check that your tests cover error responses, redirects, and retry behavior. Use the recording transport in [the testing example](../../examples/testing/main.go) to verify the actual request sequence.

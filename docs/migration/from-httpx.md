# Migrate from Httpx

httpclient is the successor to Httpx v2. Use it to send HTTP requests and decode responses into Go types.

## Update a V2 Consumer

From the root of your app module, add httpclient.

```bash
go get goforj.dev/httpclient
```

Change imports from `github.com/goforj/httpx/v2` to `goforj.dev/httpclient` and change package qualifiers from `httpx.` to `httpclient.`. Then apply the context and client method changes below. If you use options, `Req`, or `Raw`, follow the [v0.4 migration guide](from-v0.4.md) too.

Run `go mod tidy` and `go test ./...`. If your code checks error text that starts with `httpx:`, update the prefix to `httpclient:`. If your service filters requests by user agent, its default value now identifies `httpclient`.

## Update a v0.1.0 Consumer

Starting with v0.2.0, request methods take a context as the first argument. Remove the `Ctx` suffix from existing calls and move their context to the first argument. For calls that previously relied on an implicit context, pass the caller's context or use `context.Background()` at the program entry point.

| v0.1.0 | v0.2.0 |
| --- | --- |
| `client.Get[Order](path)` | `client.Get[Order](ctx, path)` |
| `client.GetCtx[Order](ctx, path)` | `client.Get[Order](ctx, path)` |
| `httpclient.GetCtx[Order](client, ctx, path)` | `client.Get[Order](ctx, path)` |
| `httpclient.Do[Order](request)` | Use the typed client method for the HTTP verb or call `http.Client.Do` with a standard Go request. |

Use `client.Send(ctx, method, path)` for status, headers, and a streaming response body. Typed methods continue to decode successful bodies and return an `HTTPError` for unsuccessful statuses.

## Switch to Client Methods

Call `Get`, `Post`, `Put`, `Patch`, `Delete`, `Head`, and `Options` on a `*httpclient.Client`. Move the client from the argument list to the receiver. For `Post`, `Put`, and `Patch`, specify the response type and pass the request body as a value.

For example, use `client.Get[Order](ctx, "/orders/42")` to fetch an order and `client.Post[Order](ctx, "/orders", orderInput)` to create one.

If you passed a nil client to use the shared client, call the method on `httpclient.Default()`.

## Keep an Existing Httpx Dependency

The [legacy repository](https://github.com/goforj/httpx) serves the original `github.com/goforj/httpx` and `github.com/goforj/httpx/v2` module paths. Existing version pins keep their original source. If you use the v1 API, review the [Httpx v2 release notes](https://github.com/goforj/httpx/releases/tag/v2.0.0) before changing imports. httpclient requires Go 1.27 or newer.

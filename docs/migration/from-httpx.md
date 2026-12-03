# Migrate from Httpx

httpclient continues the Httpx v2 API under a name that describes its job. Use it to send HTTP requests and decode responses into Go types.

## Update a V2 Consumer

From the root of your app module, add httpclient.

```bash
go get github.com/goforj/httpclient
```

Change imports from `github.com/goforj/httpx/v2` to `github.com/goforj/httpclient` and change package qualifiers from `httpx.` to `httpclient.`. Then follow the context changes below. The `Req` and `Raw` accessors keep their signatures.

Run `go mod tidy` and `go test ./...`. If your code checks error text that starts with `httpx:`, update the prefix to `httpclient:`. If your service filters requests by user agent, its default value now identifies `httpclient`.

## Update a v0.1.0 Consumer

Version 0.2.0 takes a context as the first argument of every request method and package-level request helper. Remove the `Ctx` suffix from existing calls and move their context to the first argument. For calls that previously relied on an implicit context, pass the caller's context or use `context.Background()` at the program entry point.

| v0.1.0 | v0.2.0 |
| --- | --- |
| `client.Get[Order](path)` | `client.Get[Order](ctx, path)` |
| `client.GetCtx[Order](ctx, path)` | `client.Get[Order](ctx, path)` |
| `httpclient.GetCtx[Order](client, ctx, path)` | `httpclient.Get[Order](ctx, client, path)` |
| `httpclient.Do[Order](request)` | `httpclient.Do[Order](ctx, request)` |

Use `client.Send(ctx, method, path)` for status, headers, and a streaming response body. Typed methods continue to decode successful bodies and return an `HTTPError` for unsuccessful statuses.

## Keep an Existing Httpx Dependency

The [legacy repository](https://github.com/goforj/httpx) serves the original `github.com/goforj/httpx` and `github.com/goforj/httpx/v2` module paths. Existing version pins keep their original source. If you use the v1 API, review the [Httpx v2 release notes](https://github.com/goforj/httpx/releases/tag/v2.0.0) before changing imports. httpclient requires Go 1.27 or newer.

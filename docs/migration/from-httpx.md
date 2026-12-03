# Migrate from Httpx

HTTPClient continues the Httpx v2 API under a name that describes its job. Use it to send HTTP requests and decode responses into Go types.

## Update a V2 Consumer

From the root of your app module, add HTTPClient.

```bash
go get github.com/goforj/httpclient
```

Change imports from `github.com/goforj/httpx/v2` to `github.com/goforj/httpclient` and change package qualifiers from `httpx.` to `httpclient.`. The typed `Client` methods, package-level helpers, and `req` accessors keep their signatures.

Run `go mod tidy` and `go test ./...`. If your code checks error text that starts with `httpx:`, update the prefix to `httpclient:`. If your service filters requests by user agent, its default value now identifies `httpclient`.

## Keep an Existing Httpx Dependency

The [legacy repository](https://github.com/goforj/httpx) serves the original `github.com/goforj/httpx` and `github.com/goforj/httpx/v2` module paths. Existing version pins keep their original source. If you use the v1 API, review the [Httpx v2 release notes](https://github.com/goforj/httpx/releases/tag/v2.0.0) before changing imports. HTTPClient requires Go 1.27 or newer.

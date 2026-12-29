# Workbench

Workbench is a small Go HTTP server for trying out handlers and service integrations.
It uses the standard library’s `net/http` server and method-aware `http.ServeMux`.

## Run locally

With Go 1.25 or newer, run the server from the repository root.

```sh
go run .
```

In a second terminal, check the response.

```sh
curl -i http://localhost:8080/health
```

The server listens on port 8080. It defaults to `ENV=local` and `REGION=us-west-2`.
Set `ELASTICACHE_ENDPOINT` to enable cache discovery or `WEATHER_API_KEY` to
log the current Seattle temperature at startup. Both are optional.

For hot reload with Air, local DynamoDB and Memcached, run `make` with Docker
Compose installed. Run `make shutdown` to stop the stack.

## Routes

| Request | Response |
| --- | --- |
| `GET /` or `GET /health` | The JSON string `"health"` |
| `GET /debug/vars` | Go runtime and application variables from `expvar` |
| `GET /swagger/` | Swagger UI with the embedded OpenAPI specification |

Register new endpoints in [handlers/route_registry.go](handlers/route_registry.go).
Use an exact root pattern (`GET /{$}`) to keep unknown paths from matching the
health check. The mux also accepts HEAD for GET routes and returns 405 for
unsupported methods on known paths.

[HTTP middleware](api_common/router/router.go) handles CORS, request logging
and panic recovery. Handlers have five seconds to respond before the server
returns HTTP 408 with `"request timeout"`. Pass `r.Context()` to downstream
operations so they can stop when the request ends.

Swagger files in `swaggerui/` are embedded at build time. Rebuild the binary
after editing them. The server drains active requests for up to ten seconds
on SIGINT or SIGTERM.

## Checks

```sh
go test -race ./...
go vet ./...
```

## License
```text
Copyright 2023 Rachel Sheikh

Permission is hereby granted, free of charge, to any person obtaining a copy of this software and associated documentation files (the “Software”), to deal in the Software without restriction, including without limitation the rights to use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies of the Software, and to permit persons to whom the Software is furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED “AS IS”, WITHOUT WARRANTY OF ANY KIND, EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.
```

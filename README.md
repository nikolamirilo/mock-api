# Mock API

A small Go service that returns social-media style dummy data in **JSON, XML, CSV or YAML**.
Use it to test integrations: there's no auth, no database, and no configuration.

## Endpoints

All data endpoints follow one pattern:

```
GET /api/{format}/{resource}
GET /api/{format}/{resource}/{id}
```

| `{format}` | Content-Type         |
|------------|----------------------|
| `json`     | `application/json`   |
| `xml`      | `application/xml`    |
| `csv`      | `text/csv`           |
| `yaml`     | `application/yaml`   |

| `{resource}` | Items |
|--------------|-------|
| `users`      | 6     |
| `posts`      | 8     |
| `comments`   | 10    |
| `likes`      | 10    |
| `messages`   | 6     |

Other routes:

| Route                 | Description                        |
|-----------------------|------------------------------------|
| `/swagger/index.html` | Interactive API docs (Swagger UI)  |
| `/swagger/doc.json`   | OpenAPI (Swagger 2.0) spec         |
| `/health`             | Health check, returns `ok`         |
| `/`                   | Redirects to the Swagger UI        |

Errors come back in the requested format, for example `GET /api/xml/users/99`:

```xml
<?xml version="1.0" encoding="UTF-8"?>
<error>
  <status>404</status>
  <message>user 99 not found</message>
</error>
```

## Examples

```bash
curl http://localhost:8080/api/xml/users
```

```bash
curl http://localhost:8080/api/json/posts/1
```

```bash
curl http://localhost:8080/api/csv/comments
```

```bash
curl http://localhost:8080/api/yaml/messages/2
```

## Simulating failures and latency

Every `/api/...` endpoint accepts these query parameters, so you can test how a client handles slow or failing APIs:

| Parameter     | Example          | Effect |
|---------------|------------------|--------|
| `delay`       | `500`, `2s`      | Wait before responding. A bare number is milliseconds. Max `30s`. |
| `status`      | `503`            | Fail with this status (400–599). On its own it fails every request. |
| `fail_rate`   | `0.3`            | Fail this share of requests (0–1), with `status` or `500` when `status` isn't set. |
| `retry_after` | `60`             | `Retry-After` header in seconds on a simulated failure. `status=429` sends `5` by default. |

Simulated errors use the same body and format as real ones, for example `GET /api/json/users?status=429`:

```
HTTP/1.1 429 Too Many Requests
Retry-After: 5
X-Mock-Simulated: true

{
  "status": 429,
  "message": "simulated too many requests"
}
```

The delay applies to failures too, so `?delay=3s&status=504` behaves like a slow gateway timeout.
A delayed response has an `X-Mock-Delay` header, and invalid values return `400` with a message.

```bash
# 30% of requests fail with 503
curl -i "http://localhost:8080/api/json/posts?status=503&fail_rate=0.3"

# rate limited, retry after 60 seconds
curl -i "http://localhost:8080/api/xml/users?status=429&retry_after=60"

# slow response to test client timeouts
curl -i "http://localhost:8080/api/json/users/1?delay=5s"
```

## Run locally

Requires Go 1.24+.

```bash
make run
```

The server listens on port `8080`. If the platform sets a `PORT` environment variable, that port is used instead.

## Development

```bash
make test
```

```bash
make docs
```

`make docs` regenerates the Swagger spec in `docs/` from the `@` annotations on the handlers.
Run it after changing an endpoint or model. `swag` is pinned as a Go tool in `go.mod`, so you don't need to install it.

## Docker

```bash
make docker
```

```bash
docker run -p 8080:8080 mock-api
```

## Project structure

```
cmd/server/          entrypoint: HTTP server setup and graceful shutdown
internal/model/      entity types (User, Post, ...) and their CSV representation
internal/store/      in-memory dummy data, generic Collection[T] with All/Get
internal/render/     Format interface with one implementation per output format
internal/handler/    HTTP handlers, one file per resource, and failure/latency simulation
internal/server/     routes and middleware (CORS, request logging)
docs/                generated Swagger spec (do not edit by hand)
```

### Adding a new format

Create a type in `internal/render` that implements `Format` and register it in the `formats` map in `format.go`.

### Adding a new resource

1. Add the model to `internal/model` with `CSVHeader` and `CSVRow` methods.
2. Add seed data and a `Collection` field in `internal/store`.
3. Add `List`/`Get` handlers in `internal/handler` and register them in `internal/server/routes.go`.
4. Run `make docs`.

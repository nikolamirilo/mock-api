# Mock API

A small Go service that returns social-media style dummy data in **JSON, XML, CSV or YAML**.
Use it to test integrations: there's no database and no configuration, and auth is optional (see [Optional auth](#optional-auth)).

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

## Optional auth

Every data route is also served under a `/secure` prefix, which checks for a Bearer token or an API key.
The open routes stay as they are, so you can point a client at either base URL:

```
GET /api/{format}/{resource}            no credentials needed
GET /secure/api/{format}/{resource}     credentials required
```

The credentials are fixed and public, since they exist only to exercise your client's auth handling:

| Header                                 | Result                     |
|----------------------------------------|----------------------------|
| `Authorization: Bearer mock-valid-token`     | `200`, normal response     |
| `Authorization: Bearer mock-forbidden-token` | `403 Forbidden`            |
| `X-API-Key: mock-valid-key`            | `200`, normal response     |
| `X-API-Key: mock-forbidden-key`        | `403 Forbidden`            |
| Any other token, key or auth scheme    | `401 Unauthorized`         |
| No credentials                         | `401 Unauthorized`         |

A `401` carries a `WWW-Authenticate: Bearer realm="mock-api"` header (with `error="invalid_token"` when the credentials were wrong).
If both headers are sent, `Authorization` wins. Auth is checked before the resource lookup, so an unknown id without credentials returns `401`, not `404`.
Errors come back in the requested format, for example `GET /secure/api/json/users` with no credentials:

```json
{
  "status": 401,
  "message": "missing credentials: send an Authorization: Bearer token or an X-API-Key header"
}
```

```bash
curl -H "Authorization: Bearer mock-valid-token" http://localhost:8080/secure/api/json/users
```

```bash
curl -H "X-API-Key: mock-forbidden-key" http://localhost:8080/secure/api/xml/posts/1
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
internal/handler/    HTTP handlers, one file per resource, plus the auth check (auth.go)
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

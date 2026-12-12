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

## Pagination and filtering

List endpoints (`GET /api/{format}/{resource}`) accept query parameters. The response body stays a plain list in every format; paging details come back in headers.

### Filters

Any field of the item can be used as a filter, by its name in the JSON output:

```bash
curl 'http://localhost:8080/api/json/posts?userId=1'
curl 'http://localhost:8080/api/json/messages?senderId=1&read=false'
curl 'http://localhost:8080/api/json/posts?tags=photography'   # matches any one of the post's tags
curl 'http://localhost:8080/api/json/posts?userId=1&userId=3'  # repeat a filter to match any of its values
```

Different filters are combined with AND. An unknown field returns `400`.

### Page pagination

| Parameter | Default | Description |
|-----------|---------|-------------|
| `page`    | `1`     | Page number, starting at 1 |
| `limit`   | `10`    | Items per page, from 1 to 100 |

Without `page`, `limit` or `cursor`, every matching item is returned. A page past the end returns an empty list.

```bash
curl -i 'http://localhost:8080/api/json/posts?page=2&limit=3'
```

```
X-Total-Count: 8
Link: <http://localhost:8080/api/json/posts?limit=3&page=1>; rel="first", <http://localhost:8080/api/json/posts?limit=3&page=1>; rel="prev", <http://localhost:8080/api/json/posts?limit=3&page=3>; rel="next", <http://localhost:8080/api/json/posts?limit=3&page=3>; rel="last"
```

### Cursor pagination

Send `cursor` (empty for the first page) with an optional `limit`. Each response has an `X-Next-Cursor` header and a `rel="next"` link until the last page. Cursors are opaque strings.

```bash
curl -i 'http://localhost:8080/api/json/comments?cursor=&limit=4'
curl -i 'http://localhost:8080/api/json/comments?cursor=aWQ6NA&limit=4'
```

### Response headers

| Header          | Description |
|-----------------|-------------|
| `X-Total-Count` | Number of items that match the filters, on every list response |
| `Link`          | `first`, `prev`, `next` and `last` page URLs ([RFC 8288](https://www.rfc-editor.org/rfc/rfc8288)), when paging. Cursor paging has `first` and `next` only |
| `X-Next-Cursor` | Cursor for the next page, when paging by cursor |

These headers are exposed through CORS, so browser clients can read them.

Using `page` and `cursor` together, an invalid `page`, `limit` or `cursor`, or an unknown filter returns `400` in the requested format.

## Errors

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
internal/store/      in-memory dummy data, generic Collection[T] with All/Get/ID
internal/render/     Format interface with one implementation per output format
internal/handler/    HTTP handlers, one file per resource; list.go has paging and filters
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

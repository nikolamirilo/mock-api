# Mock API

A small Go service that returns social-media style dummy data in **JSON, XML, CSV or YAML**.
Use it to test integrations: there's no database and no configuration, and auth is optional (see [Optional auth](#optional-auth)).
You can also create, replace and delete records, and subscribe a URL to signed webhook events.

## Endpoints

All data endpoints follow one pattern:

```
GET    /api/{format}/{resource}
POST   /api/{format}/{resource}
GET    /api/{format}/{resource}/{id}
PUT    /api/{format}/{resource}/{id}
DELETE /api/{format}/{resource}/{id}
```

`{format}` picks the response format. Request bodies are read from the `Content-Type`, see [Writing data](#writing-data).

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
| `webhooks`   | 0, see [Webhooks](#webhooks) |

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

## Writing data

Data lives in memory: writes are visible to every client right away and are lost when the server restarts.

The request body can be JSON, XML or YAML. Set `Content-Type` to `application/json`, `application/xml` or `application/yaml`;
a request without one is read as JSON. The response uses `{format}` from the path, so you can send JSON and get XML back.

| Method   | Success                                   | Errors                       |
|----------|-------------------------------------------|------------------------------|
| `POST`   | `201 Created` with the record and a `Location` header | `400`, `409`, `415`, `422` |
| `PUT`    | `200 OK` with the record                  | `400`, `404`, `409`, `415`, `422` |
| `DELETE` | `204 No Content`                          | `400`, `404`                 |

| Status | When |
|--------|------|
| `400`  | The body is empty, malformed, or a field has the wrong type; or the `id` in the path is not a number |
| `404`  | No record with that `id` |
| `409`  | The `id` sent in a `POST` is already taken; a username or email is already used by another user; the user already likes that post |
| `415`  | The `Content-Type` is not JSON, XML or YAML (note that `curl -d` sends a form type by default) |
| `422`  | Validation failed. The message lists every problem, for example `validation failed: post 42 does not exist; body is required` |

Rules:

- Leave out `id` on `POST` to get the next free one. If you send an `id` that is free, it is used.
- `PUT` replaces the whole record. `createdAt` (`sentAt` for messages) is kept from the stored record; on `POST` it defaults to now.
- References must exist: `userId`, `postId`, `senderId` and `recipientId` must point at a stored user or post.
- Required fields: users need `username` (3-30 letters, digits, `.` or `_`), `name` and a valid `email`; posts need `content`;
  comments and messages need `body`. Text fields are limited to 500 characters and counts can't be negative.
- Deletes don't cascade, so a deleted user's posts stay.

```bash
curl -i -X POST http://localhost:8080/api/json/posts \
  -H 'Content-Type: application/json' \
  -d '{"userId": 1, "content": "Hello from my integration test"}'
```

```bash
curl -X PUT http://localhost:8080/api/xml/posts/1 \
  -H 'Content-Type: application/yaml' \
  --data-binary $'userId: 1\ncontent: Edited\n'
```

```bash
curl -i -X DELETE http://localhost:8080/api/json/posts/1
```

## Webhooks

Subscribe a URL and the service POSTs an event to it after every successful write.

```bash
curl -X POST http://localhost:8080/api/json/webhooks \
  -H 'Content-Type: application/json' \
  -d '{"url": "https://example.com/hooks/mock-api", "events": ["post.*", "comment.created"], "secret": "my-secret"}'
```

- `events` filters what is sent: `post.created`, `post.updated`, `post.deleted`, `post.*` (and the same for `user`, `comment`,
  `like`, `message`), or `*`. Leave it empty to get everything.
- Leave out `secret` and one is generated (`whsec_...`) and returned in the response.
- `GET`, `PUT` and `DELETE /api/{format}/webhooks/{id}` work like the other resources.
- `POST /api/{format}/webhooks/{id}/ping` sends a `ping` event right away.
- `GET /api/{format}/webhooks/{id}/deliveries` lists the last 50 delivery attempts with status code, error and timing.

Each delivery is a `POST` with a JSON body:

```json
{
  "id": "evt_8d67d537867ecfa9510772be",
  "type": "post.created",
  "createdAt": "2026-12-12T11:58:14.434Z",
  "data": { "id": 9, "userId": 3, "content": "Hello", "...": "..." }
}
```

For `*.deleted` events, `data` is the record as it was before it was deleted.

| Header                | Value |
|-----------------------|-------|
| `X-Webhook-Id`        | The event `id`, the same on every retry. Use it to drop duplicates. |
| `X-Webhook-Event`     | The event type, for example `post.created` |
| `X-Webhook-Timestamp` | Unix time in seconds when this attempt was sent |
| `X-Webhook-Signature` | `sha256=` + hex HMAC-SHA256 of `<timestamp>.<raw body>`, keyed with the webhook secret |

To verify a delivery, compute the HMAC over the timestamp header, a dot, and the raw request body, and compare it in constant time:

```js
const crypto = require("crypto");
const expected = "sha256=" + crypto.createHmac("sha256", secret).update(`${timestamp}.${rawBody}`).digest("hex");
const valid = crypto.timingSafeEqual(Buffer.from(expected), Buffer.from(signatureHeader));
```

A response with a `2xx` status counts as delivered. Anything else, or no response within 5 seconds, is retried twice,
after 1 and then 2 seconds. Deliveries run in the background, so events can arrive out of order.

The service sends requests to whatever URL you register, so don't expose it on a network where that matters.

## Optional auth

Every data route, writes and webhooks included, is also served under a `/secure` prefix, which checks for a Bearer token or an API key.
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

## Simulating failures and latency

Every `/api/...` and `/secure/api/...` endpoint, writes included, accepts these query parameters, so you can test how a client handles slow or failing APIs.
A simulated failure on a write returns before anything is stored, so no record changes and no webhook fires:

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
internal/store/      in-memory data, generic Collection[T] with All/Get/ID/Create/Replace/Delete
internal/render/     Format interface with one implementation per output format
internal/handler/    HTTP handlers, one file per resource; list.go paging and filters, auth.go the auth check,
                     simulate.go failure/latency simulation, write.go and validate.go for writes
internal/webhook/    webhook dispatcher: event matching, signing, retries, delivery log
internal/server/     routes and middleware (CORS, request logging)
docs/                generated Swagger spec (do not edit by hand)
```

### Adding a new format

Create a type in `internal/render` that implements `Format` and register it in the `formats` map in `format.go`.

### Adding a new resource

1. Add the model to `internal/model` with `CSVHeader` and `CSVRow` methods.
2. Add seed data and a `Collection` field in `internal/store`.
3. Add a `resource` in `handler.New` with its `validate` and `prepare` functions, then `List`/`Get`/`Create`/`Replace`/`Delete`
   handlers in `internal/handler`, and register them in `internal/server/routes.go`.
4. Add its events to `webhookEventFilters` in `internal/handler/validate.go`.
5. Run `make docs`.

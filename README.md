# Smol-URL

A tiny URL-shortener pet project written in Go.

## What it does

- Accepts a long URL and returns a short code
- Redirects short codes to the original URL
- Deletes short codes
- Stores mappings in SQLite

Save link (requires basic auth):

```sh
curl -u admin:secret -H 'Content-Type: application/json' \
  -d '{"url":"https://google.com"}' http://localhost:8080/url

> {"status":"OK","alias":"c1UPzQ"}
```

`POST /url` returns HTTP `200` with the alias on success. The destination must be an absolute `http` or `https` URL with a hostname and at most 2,048 bytes. Set `alias` to a custom code of 1–64 ASCII letters, digits, underscores, or hyphens. Aliases are case-sensitive. Omit `alias` or pass an empty string to generate a code.

Smol-URL returns API errors as JSON with `status` set to `Error` and a human-readable `error` message. For example, an invalid create request returns HTTP `400`, a taken custom alias returns HTTP `409`, and a create body larger than 16 KiB returns HTTP `413`.

```json
{"status":"Error","error":"alias already taken"}
```

Open the link in your browser:

```
http://localhost:8080/c1UPzQ
```

Delete the link (requires basic auth):

```sh
curl -u admin:secret -X DELETE "localhost:8080/url/c1UPzQ"

> {"status":"OK"}
```

## Quick start

Requirements: Go 1.27+

```sh
make init
make run
```

`make run` and `make test-functional` create the database directory for the default local config. For a custom config, create its database directory before starting the service.

The `http_server.timeout` setting applies to HTTP reads and writes, and `idle_timeout` controls how long an idle connection stays open. On Ctrl-C or SIGTERM, the server stops accepting connections, gives active requests up to five seconds to finish, and closes SQLite.

Run unit tests:

```sh
make test
```

Run functional tests (starts and stops the server automatically):

```sh
make test-functional
```

## Git hooks

Install Lefthook, then run these commands once per clone. [Lefthook installation](https://github.com/evilmartians/lefthook#install)

```sh
make lint-install
lefthook install
```

Commits check staged changes for whitespace errors. Pushes run `make lint test` using the pinned golangci-lint v2 binary in `bin/tools`.

## Check available links

```bash
sqlite3 -readonly storage/storage.db \
  "SELECT * FROM url;"
```

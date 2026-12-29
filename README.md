# Smol-URL

A tiny URL-shortener pet project written in Go.

## What it does

- Accepts a long URL and returns a short code
- Redirects short codes to the original URL
- Deletes short codes
- Stores mappings in SQLite

Save link (requires basic auth):

```sh
curl -u admin:secret -X POST -d '{"URL": "https://google.com"}' "localhost:8080/url"

> {"status":"OK","alias":"c1UPzQ"}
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

Run unit tests:

```sh
make test
```

Run functional tests (starts and stops the server automatically):

```sh
make test-functional
```

## Check available links

```bash
sqlite3 -readonly storage/storage.db \
  "SELECT * FROM url;"
```

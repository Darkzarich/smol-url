# Smol-URL

A tiny URL-shortener pet project written in Go.

## What it does

- Accepts a long URL and returns a short code
- Redirects short codes to the original URL
- Stores mappings in SQLite

Save link:

```sh
curl -X POST -d '{"URL": "https://google.com"}' "localhost:8080/url"

> {"status":"OK","alias":"c1UPzQ"}
```

Open the link in your browser:

```
http://localhost:8080/c1UPzQ
```

## Quick start

Requirements: Go 1.27+

```sh
make init
make run
```

## Check available links

```bash
sqlite3 -readonly storage/storage.db \
  "SELECT * FROM url;"
```

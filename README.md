# Smol-URL

A tiny URL-shortener pet project written in Go.

## What it does

- Accepts a long URL and returns a short code
- Redirects short codes to the original URL
- Stores mappings in SQLite

## Quick start

Requirements: Go 1.27+

```sh
CONFIG_PATH=./config/local.yaml go run cmd/main.go

# After build
CONFIG_PATH=./config/local.yaml ./main
```

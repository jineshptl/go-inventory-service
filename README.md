# Go Inventory Service

[![Security](https://github.com/jineshptl/go-inventory-service/actions/workflows/security.yml/badge.svg?branch=main)](https://github.com/jineshptl/go-inventory-service/actions/workflows/security.yml)

Checked by [security-platform](https://github.com/jineshptl/security-platform).

A small Go API for testing my security-platform. Uses fake data.

```bash
go run .
curl http://localhost:8080/health
```

## How it works

    request -> main.go -> fake items
    pull request -> scan -> merge

## Files

- `main.go`: the API, has `/health` and `/items`
- `go.mod`: packages it needs, the scan reads this
- `go.sum`: checksums, so a package can't be swapped
- `.github/workflows/security.yml`: runs the security scan

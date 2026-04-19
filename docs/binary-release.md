# Binary Release Guide

## 1. Goal
This guide explains how to build distributable binaries for supabase-chat.

## 2. Local Production Build
Build one optimized binary for the current OS/arch.

```bash
go build -trimpath -ldflags="-s -w" -o dist/supabase-chat .
```

Run:

```bash
./dist/supabase-chat --help
```

## 3. Cross-Platform Builds (Manual)
Build Linux, macOS, and Windows binaries.

```bash
mkdir -p dist

GOOS=linux   GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o dist/supabase-chat-linux-amd64 .
GOOS=linux   GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o dist/supabase-chat-linux-arm64 .
GOOS=darwin  GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o dist/supabase-chat-darwin-amd64 .
GOOS=darwin  GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o dist/supabase-chat-darwin-arm64 .
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o dist/supabase-chat-windows-amd64.exe .
```

## 4. Integrity Files (SHA256)
Generate checksums for release assets.

```bash
cd dist
sha256sum * > SHA256SUMS
```

## 5. Reproducibility and Metadata
Recommended flags:
- -trimpath: remove local file-system paths
- -ldflags "-s -w": smaller binaries

Optional version metadata:

```bash
VERSION=v0.1.0
COMMIT=$(git rev-parse --short HEAD)
DATE=$(date -u +%Y-%m-%dT%H:%M:%SZ)

go build -trimpath \
  -ldflags="-s -w -X main.version=${VERSION} -X main.commit=${COMMIT} -X main.buildDate=${DATE}" \
  -o dist/supabase-chat .
```

If metadata flags are used, define variables in main package:
- version
- commit
- buildDate

## 6. Minimal Release Checklist
1. go test ./...
2. go build ./...
3. run smoke tests:
   - ./dist/supabase-chat doctor -v -u shinnk -r general
   - ./dist/supabase-chat send -v -u shinnk -r general -m "release smoke"
4. build all target binaries
5. generate SHA256SUMS
6. upload binaries + SHA256SUMS to release page

## 7. Optional: GoReleaser (Recommended for CI)
For repeatable multi-platform release pipelines, use GoReleaser.

Install:

```bash
go install github.com/goreleaser/goreleaser@latest
```

Then use a .goreleaser.yaml config to:
- build matrix binaries
- archive artifacts
- generate checksums
- publish GitHub releases

## 8. Security Notes
- Do not embed SECRET_KEY in binaries.
- Load credentials from environment or .env at runtime.
- Prefer PUBLISHABLE_KEY for client-side operations where possible.

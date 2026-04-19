# Binary Release Guide

## 1. Goal
This guide explains how to build and verify distributable binaries for supabase-chat.

## 2. Prerequisites
- Go 1.24+
- clean working tree recommended
- validated runtime config for smoke tests

## 3. Local Production Build
Build optimized binary for current OS/arch:

```bash
mkdir -p dist
go build -trimpath -ldflags="-s -w" -o dist/supabase-chat .
```

Quick check:

```bash
./dist/supabase-chat --help
```

## 4. Cross-Platform Builds

```bash
mkdir -p dist

GOOS=linux   GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o dist/supabase-chat-linux-amd64 .
GOOS=linux   GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o dist/supabase-chat-linux-arm64 .
GOOS=darwin  GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o dist/supabase-chat-darwin-amd64 .
GOOS=darwin  GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o dist/supabase-chat-darwin-arm64 .
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o dist/supabase-chat-windows-amd64.exe .
```

## 5. Integrity Files

```bash
cd dist
sha256sum * > SHA256SUMS
```

## 6. Optional Build Metadata

```bash
VERSION=v0.1.0
COMMIT=$(git rev-parse --short HEAD)
DATE=$(date -u +%Y-%m-%dT%H:%M:%SZ)

go build -trimpath \
  -ldflags="-s -w -X main.version=${VERSION} -X main.commit=${COMMIT} -X main.buildDate=${DATE}" \
  -o dist/supabase-chat .
```

If using metadata flags, define variables in main package:
- version
- commit
- buildDate

## 7. Release Validation Checklist
1. go test ./...
2. go build ./...
3. doctor smoke:
   - ./dist/supabase-chat doctor -v -u shinnk -r general
4. send/watch smoke:
   - ./dist/supabase-chat watch -v -d 20s -u shinnk -r general
   - ./dist/supabase-chat send -v -u shinnk -r general -m "release smoke"
5. interactive smoke:
   - ./dist/supabase-chat interactive -u shinnk -r general
   - Ctrl+J multiline 입력 확인
   - multiline paste 후 즉시 multi-send가 발생하지 않는지 확인
6. create SHA256SUMS
7. upload binaries + SHA256SUMS

## 8. Security Notes
- Do not embed SECRET_KEY in binaries.
- Load credentials from env or .env at runtime.
- Prefer publishable/anon key for client-facing operations.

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

One-line build with embedded defaults (copy-paste):

```bash
mkdir -p dist && go build -trimpath -ldflags="-s -w -X 'github.com/shinnk10000/supabase-chat/internal/config.BuildDefaultSupabaseURL=https://YOUR-PROJECT.supabase.co' -X 'github.com/shinnk10000/supabase-chat/internal/config.BuildDefaultPublishableKey=YOUR_PUBLISHABLE_KEY'" -o dist/supabase-chat-linux-amd64 .
```

Same command using shell variables (safer for repeated builds):

```bash
DEFAULT_SUPABASE_URL="https://YOUR-PROJECT.supabase.co" DEFAULT_PUBLISHABLE_KEY="YOUR_PUBLISHABLE_KEY" mkdir -p dist && go build -trimpath -ldflags="-s -w -X github.com/shinnk10000/supabase-chat/internal/config.BuildDefaultSupabaseURL=${DEFAULT_SUPABASE_URL} -X github.com/shinnk10000/supabase-chat/internal/config.BuildDefaultPublishableKey=${DEFAULT_PUBLISHABLE_KEY}" -o dist/supabase-chat-linux-amd64 .
```

If you want runtime defaults embedded in binary (used when no `.env` exists):

```bash
mkdir -p dist
go build -trimpath \
   -ldflags="-s -w \
   -X 'github.com/shinnk10000/supabase-chat/internal/config.BuildDefaultSupabaseURL=https://YOUR-PROJECT.supabase.co' \
   -X 'github.com/shinnk10000/supabase-chat/internal/config.BuildDefaultPublishableKey=YOUR_PUBLISHABLE_KEY'" \
   -o dist/supabase-chat .
```

Precedence remains:
- environment variables
- .env
- embedded build defaults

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

### 4.1 Cross-Platform One-Liners with Embedded Defaults (bash/zsh)

```bash
DEFAULT_SUPABASE_URL="https://YOUR-PROJECT.supabase.co"
DEFAULT_PUBLISHABLE_KEY="YOUR_PUBLISHABLE_KEY"

mkdir -p dist && GOOS=linux   GOARCH=amd64 go build -trimpath -ldflags="-s -w -X github.com/shinnk10000/supabase-chat/internal/config.BuildDefaultSupabaseURL=${DEFAULT_SUPABASE_URL} -X github.com/shinnk10000/supabase-chat/internal/config.BuildDefaultPublishableKey=${DEFAULT_PUBLISHABLE_KEY}" -o dist/supabase-chat-linux-amd64 .
mkdir -p dist && GOOS=linux   GOARCH=arm64 go build -trimpath -ldflags="-s -w -X github.com/shinnk10000/supabase-chat/internal/config.BuildDefaultSupabaseURL=${DEFAULT_SUPABASE_URL} -X github.com/shinnk10000/supabase-chat/internal/config.BuildDefaultPublishableKey=${DEFAULT_PUBLISHABLE_KEY}" -o dist/supabase-chat-linux-arm64 .
mkdir -p dist && GOOS=darwin  GOARCH=amd64 go build -trimpath -ldflags="-s -w -X github.com/shinnk10000/supabase-chat/internal/config.BuildDefaultSupabaseURL=${DEFAULT_SUPABASE_URL} -X github.com/shinnk10000/supabase-chat/internal/config.BuildDefaultPublishableKey=${DEFAULT_PUBLISHABLE_KEY}" -o dist/supabase-chat-darwin-amd64 .
mkdir -p dist && GOOS=darwin  GOARCH=arm64 go build -trimpath -ldflags="-s -w -X github.com/shinnk10000/supabase-chat/internal/config.BuildDefaultSupabaseURL=${DEFAULT_SUPABASE_URL} -X github.com/shinnk10000/supabase-chat/internal/config.BuildDefaultPublishableKey=${DEFAULT_PUBLISHABLE_KEY}" -o dist/supabase-chat-darwin-arm64 .
mkdir -p dist && GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w -X github.com/shinnk10000/supabase-chat/internal/config.BuildDefaultSupabaseURL=${DEFAULT_SUPABASE_URL} -X github.com/shinnk10000/supabase-chat/internal/config.BuildDefaultPublishableKey=${DEFAULT_PUBLISHABLE_KEY}" -o dist/supabase-chat-windows-amd64.exe .
```

### 4.2 Cross-Platform One-Liners with Embedded Defaults (PowerShell)

```powershell
$env:DEFAULT_SUPABASE_URL = "https://YOUR-PROJECT.supabase.co"
$env:DEFAULT_PUBLISHABLE_KEY = "YOUR_PUBLISHABLE_KEY"

New-Item -ItemType Directory -Force dist | Out-Null; $ld="-s -w -X github.com/shinnk10000/supabase-chat/internal/config.BuildDefaultSupabaseURL=$env:DEFAULT_SUPABASE_URL -X github.com/shinnk10000/supabase-chat/internal/config.BuildDefaultPublishableKey=$env:DEFAULT_PUBLISHABLE_KEY"; $env:GOOS="linux";   $env:GOARCH="amd64";  go build -trimpath -ldflags "$ld" -o dist/supabase-chat-linux-amd64 .
New-Item -ItemType Directory -Force dist | Out-Null; $ld="-s -w -X github.com/shinnk10000/supabase-chat/internal/config.BuildDefaultSupabaseURL=$env:DEFAULT_SUPABASE_URL -X github.com/shinnk10000/supabase-chat/internal/config.BuildDefaultPublishableKey=$env:DEFAULT_PUBLISHABLE_KEY"; $env:GOOS="linux";   $env:GOARCH="arm64";  go build -trimpath -ldflags "$ld" -o dist/supabase-chat-linux-arm64 .
New-Item -ItemType Directory -Force dist | Out-Null; $ld="-s -w -X github.com/shinnk10000/supabase-chat/internal/config.BuildDefaultSupabaseURL=$env:DEFAULT_SUPABASE_URL -X github.com/shinnk10000/supabase-chat/internal/config.BuildDefaultPublishableKey=$env:DEFAULT_PUBLISHABLE_KEY"; $env:GOOS="darwin";  $env:GOARCH="amd64";  go build -trimpath -ldflags "$ld" -o dist/supabase-chat-darwin-amd64 .
New-Item -ItemType Directory -Force dist | Out-Null; $ld="-s -w -X github.com/shinnk10000/supabase-chat/internal/config.BuildDefaultSupabaseURL=$env:DEFAULT_SUPABASE_URL -X github.com/shinnk10000/supabase-chat/internal/config.BuildDefaultPublishableKey=$env:DEFAULT_PUBLISHABLE_KEY"; $env:GOOS="darwin";  $env:GOARCH="arm64";  go build -trimpath -ldflags "$ld" -o dist/supabase-chat-darwin-arm64 .
New-Item -ItemType Directory -Force dist | Out-Null; $ld="-s -w -X github.com/shinnk10000/supabase-chat/internal/config.BuildDefaultSupabaseURL=$env:DEFAULT_SUPABASE_URL -X github.com/shinnk10000/supabase-chat/internal/config.BuildDefaultPublishableKey=$env:DEFAULT_PUBLISHABLE_KEY"; $env:GOOS="windows"; $env:GOARCH="amd64";  go build -trimpath -ldflags "$ld" -o dist/supabase-chat-windows-amd64.exe .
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

Quick smoke sequence (dist binary):

```bash
./dist/supabase-chat-linux-amd64 doctor -v -u shinnk -r general
./dist/supabase-chat-linux-amd64 watch -v -d 20s -u shinnk -r general
./dist/supabase-chat-linux-amd64 send -v -u shinnk -r general -m "release smoke"
./dist/supabase-chat-linux-amd64 interactive -u shinnk -r general
```

## 8. Security Notes
- Do not embed SECRET_KEY in binaries.
- Load credentials from env or .env at runtime.
- Prefer publishable/anon key for client-facing operations.

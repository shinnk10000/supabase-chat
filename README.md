# supabase-chat

Supabase Realtime 기반 터미널 채팅 CLI입니다.

현재 목표:
- 안정적인 메시지 전송
- Realtime 장애 시에도 watch 지속
- 터미널 환경에서 예측 가능한 입력 UX

## 현재 상태 요약

- 명령어: send, watch, interactive, doctor
- TUI 입력 키맵:
  - Enter: 전송
  - Ctrl+J: 줄바꿈
  - Ctrl+S: 전송 (보조)
  - Ctrl+L: 화면 클리어
  - Up/Down: 입력 히스토리 탐색
  - PgUp/PgDn: 대화기록 페이지 스크롤
  - Home/End: 대화기록 맨 위/맨 아래 이동
  - Mouse Wheel: 대화기록 스크롤
  - 우측 스크롤바: 현재 위치 표시
- 붙여넣기 안전 처리(paste-aware): 긴 multiline paste 중 Enter가 즉시 전송되지 않음
- 방 입장 시 최근 대화기록 선조회 후 realtime 구독 시작
- 이미지 첨부/렌더링: 현재 범위에서 제외

## 기술 스택

- CLI: spf13/cobra
- TUI: charmbracelet/bubbletea, charmbracelet/bubbles, charmbracelet/lipgloss
- Supabase: supabase-community/supabase-go
- Config: spf13/viper, joho/godotenv

## 요구사항

- Go 1.24+
- Supabase 프로젝트
- public.messages 테이블 (필요 시 supabase.sql 실행)

## 배포 바이너리 기본 설정 내장

배포 시 `SUPABASE_URL`, `PUBLISHABLE_KEY`를 바이너리에 기본값으로 내장할 수 있습니다.

우선순위:
- 환경변수
- .env
- 빌드 시 내장한 기본값

즉, `.env`가 없으면 내장 기본값을 사용하고, `.env`가 있으면 `.env` 값으로 덮어씁니다.

예시:

```bash
mkdir -p dist
go build -trimpath \
  -ldflags="-s -w \
  -X 'github.com/shinnk10000/supabase-chat/internal/config.BuildDefaultSupabaseURL=https://YOUR-PROJECT.supabase.co' \
  -X 'github.com/shinnk10000/supabase-chat/internal/config.BuildDefaultPublishableKey=YOUR_PUBLISHABLE_KEY'" \
  -o dist/supabase-chat-linux-amd64 .
```

## 실행

```bash
go run . --help
go run . doctor -v -u shinnk -r general
go run . watch -v -d 30s -u shinnk -r general
go run . send -v -u shinnk -r general -m "hello"
go run . interactive -u shinnk -r general
```

## CLI

서브커맨드:
- interactive (i): TUI 채팅
- send (s): 단건 메시지 전송
- watch (w): 일정 시간 메시지 구독
- doctor (d): 환경/네트워크/쿼리 점검

공통 플래그:
- -u, --user (기본: anonymous)
- -r, --room (기본: general)
- -v, --verbose

커맨드 전용 플래그:
- send: -m, --massage, --message
- watch: -d, --duration (기본 30s)

## Interactive 키 입력 정책

- 기본 전송 키는 Enter
- 줄바꿈은 Ctrl+J
- 대화기록 스크롤은 PgUp/PgDn, Home/End
- 마우스 휠 스크롤 지원
- 터미널 환경에 따라 Shift+Enter는 Enter와 동일 신호로 들어오는 경우가 많아,
  기능으로 보장하지 않습니다.

### 왜 Shift+Enter를 기본에 두지 않았나?

여러 터미널/멀티플렉서에서 Shift+Enter가 구분되지 않기 때문입니다.
현재는 Bubble Tea v1의 paste-aware 입력을 사용해 multiline 붙여넣기 안정성을 우선합니다.

## 슬래시 명령

- /help
- /clear
- /nick <name>
- /room <name>
- /quit or /exit

## 문서

- 아키텍처: docs/architecture.md
- 이벤트 시나리오: docs/event-senario.md
- 바이너리 릴리스: docs/binary-release.md

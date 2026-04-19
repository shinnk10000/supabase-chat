# supabase-chat









supabase실시간 채팅기능 사용해서



터미널 전용 도구 만들고 싶어









### command line interface


interactive (for tui mode)
send
watch
doctor (env check)
help

-m, --massage( for send)
-d, --duration (for watch) ( default 30s )
-u, --user (for watch interactive send) ( default annoymous )
-r, --room (for watch interactive send) ( default general )
-v, --verbose (debug log output for send watch )

알겠습니다. 코드 구현에 앞서, **Go 언어의 특성**과 **Supabase의 인프라 구조**를 고려한 설계 도면을 먼저 그려보겠습니다. 터미널 기반 도구이므로 성능보다는 **연결의 안정성**과 **사용자 경험(TUI)**에 초점을 맞춥니다.

---

## 1. 기술 스택 및 라이브러리 선정 (Library Stack)

Go의 생태계에서 가장 검증되고 상호운용성이 좋은 라이브러리들로 구성합니다.

| 분류 | 라이브러리 | 이유 |
| :--- | :--- | :--- |
| **CLI Framework** | `spf13/cobra` | `watch`, `send` 등 서브 커맨드와 플래그(`-m`, `-u`) 처리에 최적화된 표준 도구입니다. |
| **TUI Engine** | `charmbracelet/bubbletea` | 인터랙티브 모드 구현을 위한 Elm 아키텍처 기반 라이브러리입니다. 터미널 화면 제어가 매우 쉽습니다. |
| **TUI Components** | `charmbracelet/bubbles` | 텍스트 입력창(text input), 뷰포트(viewport) 등 채팅 UI 구성 요소가 포함되어 있습니다. |
| **Supabase Client** | `supabase-community/supabase-go` | REST API 및 Auth 처리를 담당합니다. |
| **Realtime Client** | `n0trace/supabase-realtime-go` | Supabase Go 공식 SDK가 실시간 구독을 지원하지 않을 경우, WebSocket 기반의 실시간 통신 전용 라이브러리를 사용합니다. |
| **Environment** | `joho/godotenv` | `.env` 파일에 저장된 `URL`과 `KEY`를 로드합니다. |

---

## 2. 인프라 및 아키텍처 설계 (Infra & Architecture)

도구는 로컬에서 실행되지만, 데이터와 이벤트 흐름은 Supabase 인프라를 관통합니다.

### 데이터 흐름 (Data Flow)
1.  **Send Mode:** 사용자의 입력을 REST API를 통해 Supabase **PostgREST**에 전달 -> DB에 저장.
2.  **Watch/Interactive Mode:** **Realtime Server (Walrus/Realtime)**와 WebSocket 연결을 유지.
3.  **Database:** 테이블의 WAL(Write Ahead Log)에서 변화를 감지하여 구독 중인 클라이언트에 브로드캐스팅.



### 환경 변수 관리 (Environment)
* **SUPABASE_URL:** API 엔드포인트 주소.
* **SUPABASE_ANON_KEY:** 익명 접근용 키 (RLS 정책에 의해 제한됨).
* 이 정보들은 `~/.supabase-chat.env` 또는 현재 디렉토리의 `.env`에서 관리하도록 설계합니다.

---



## 1. 프로젝트 핵심 원칙

본 프로젝트는 정석적이고 표준적인 방식으로 코드를 구성해야합니다


라이브러리

| 분류 | 라이브러리 | 이유 |
| :--- | :--- | :--- |
| **CLI Framework** | `spf13/cobra` | `watch`, `send` 등 서브 커맨드와 플래그(`-m`, `-u`) 처리에 최적화된 표준 도구입니다. |
| **TUI Engine** | `charmbracelet/bubbletea` | 인터랙티브 모드 구현을 위한 Elm 아키텍처 기반 라이브러리입니다. 터미널 화면 제어가 매우 쉽습니다. |
| **TUI Components** | `charmbracelet/bubbles` | 텍스트 입력창(text input), 뷰포트(viewport) 등 채팅 UI 구성 요소가 포함되어 있습니다. |
| **Supabase Client** | `supabase-community/supabase-go` | REST API 및 Auth 처리를 담당합니다. |
| **Realtime Client** | `n0trace/supabase-realtime-go` | Supabase Go 공식 SDK가 실시간 구독을 지원하지 않을 경우, WebSocket 기반의 실시간 통신 전용 라이브러리를 사용합니다. |
| **Environment** | `joho/godotenv` | `.env` 파일에 저장된 `URL`과 `KEY`를 로드합니다. |

supabase.sql 에는 데이터베이스 상태를 공장 초기화 수준으로 되돌리는 멱등성 스크립트를 유지합니다.

---

## 2. 설정 및 세션 상태 관리 아키텍처

앱의 동작을 결정하는 **Config**와 사용자의 활동을 기록하는 **State**를 엄격히 분리하여 관리합니다.

### 앱 설정 관리 (Viper 기반)
* **정적 설정(Configuration):** `SUPABASE_URL`, `PUBLISHABLE_KEY`, `SECRET_KEY`.
* **계층 구조:** `Internal Default` < `.env` < `Environment Variable`.

앱 설정은 기본적으로 빌드시에 포함합니다
환경변수 > .env > 기본 포함

### 세션 상태 저장 (State Persistence)
* **대상:** 마지막 사용 `user_id`, `room_id`.
* **방식:** 로컬 파일 시스템(`~/.supabase-chat.local`)에 JSON 형태로 직렬화하여 저장.
* **시점:** 앱 시작시 인수를 보고 저장합니다.


---

## 3. 기능별 상세 계획 (Detailed Plan)

### 🏥 `doctor` (System Check)
* **네트워크 연결 확인:** Supabase API 서버와 통신이 가능한지 핑(Ping) 테스트.
* **인증 정보 검증:** 제공된 키가 유효한지 간단한 `select` 쿼리로 확인.
* **의존성 확인:** 필요한 로컬 설정 파일이 존재하는지 검크.

### 📡 `send` & `watch` (Stateless Commands)
* **Send:** 일회성 HTTP POST 요청 후 즉시 종료. `--verbose` 시 HTTP 상태 코드 출력.
* **Watch:** * 지정된 `-d` (Duration) 동안 WebSocket을 유지하며 표준 출력(Stdout)으로 메시지 출력. 
    * 시간 만료 시 Graceful Shutdown(안전한 연결 종료) 처리.
    * `--verbose` 시 연결등 정보들를 출력

### 🎮 `interactive` (TUI Mode)
  * 4번에서 자세히


## 4. 실시간 동시성 및 세션 제어 모델 interactive 모드

### ① Session Keep-Alive & Health Checker (연결 관리부)
서버와의 연결이 물리적으로는 붙어있으나 논리적으로 죽어있는 'Zombi Connection'을 방지합니다.
* **Heartbeat/Ping:** 일정 주기마다 서버에 가벼운 패킷을 던져 왕복 시간(RTT)을 측정하고 세션을 유지합니다.
* **Auto Reconnect:** 네트워크 순단이나 서버 재시작으로 연결이 끊겼을 때, 지수 백오프(Exponential Backoff) 알고리즘을 사용하여 재연결을 시도합니다.
* **Session State:** 연결됨/연결중/끊김/인증실패 등의 상태를 실시간으로 UI 계층에 전달합니다.

### ② Background Subscriber (데이터 수신부)
WebSocket 파이프라인에서 들어오는 로우 데이터를 해석(Parsing)하는 전용 고루틴입니다.
* **Stream Decoder:** 들어오는 JSON 스트림을 도메인 객체(Message)로 변환합니다.
* **Event Dispatcher:** 단순 메시지 외에도 '사용자 입장/퇴장', '시스템 공지' 등의 이벤트를 분류하여 적절한 채널로 분배합니다.

### ③ Outbound Message Queue (데이터 송신부)
메시지 전송 시 발생할 수 있는 네트워크 병목이 UI를 멈추게(Blocking) 하지 않도록 분리합니다.
* **Buffered Channel:** 사용자가 입력한 메시지를 즉시 버퍼에 담고 UI 제어권을 반환합니다.
* **Async Sender:** 버퍼에 담긴 메시지를 순차적으로 API 서버에 전송하며, 실패 시 재시도 큐에 담거나 UI에 에러를 통지합니다.

### ④ Main UI Event Loop (입출력 제어부)
모든 비동기 이벤트를 하나로 모아 화면을 그리는 **Single Source of Truth** 루프입니다.
* **Multiplexing (Select):** 다음의 세 가지 입력을 `select` 문으로 동시에 감시합니다.
    1.  사용자의 키보드 입력 (Keyboard Event)
    2.  서버에서 온 새 메시지 채널 (Incoming Channel)
    3.  세션 상태 변화 알림 (Health/Status Channel)

### ⑤ Signal & Lifecycle Handler (자원 정리부)
프로그램의 시작부터 완전한 종료까지의 생명주기를 관리합니다.
* **Context Management:** `context.Context`를 전파하여 부모 고루틴 종료 시 하위의 모든 Subscriber/Heartbeat 고루틴이 즉시 자원을 반환하도록 강제합니다.
* **Atomic State Save:** 종료 시그널 수신 시, 현재까지의 채팅 세션 상태(마지막 방, 유저 정보)를 로컬 파일(`.local`)에 원자적으로 기록한 뒤 프로세스를 종료합니다.



---

## 5. 데이터 흐름 아키텍처 (Sequence)

1.  **Init:** `main`에서 `Session Manager` 실행 -> WebSocket 핸드쉐이크 완료.
2.  **Run:** `Subscriber` 고루틴과 `Health Checker` 고루틴이 독립적으로 가동.
3.  **Input:** 사용자 입력 -> `Outbound Queue` 전달 -> 비동기 HTTP 전송.
4.  **Receive:** 서버 이벤트 발생 -> `Subscriber` 수신 -> `Main Loop` 채널 전달 -> UI 갱신.
5.  **Exit:** `SIGINT` 발생 -> `Context Cancel` -> 모든 고루틴 종료 및 소켓 Close -> 세션 저장 -> 프로세스 종료.

이렇게 분리함으로써, 메시지 전송이 느려져도 화면이 멈추지 않고, 네트워크가 끊겨도 프로그램이 죽지 않으며 자동으로 복구될 수 있는 **정석적인 탄력적(Resilient) 구조**를 갖추게 됩니다.

이 정도 수준의 분리라면 실제 배포 환경에서도 충분히 견고하게 작동할 수 있습니다. 이제 이 구조를 바탕으로 실제 파일 레이아웃에 코드를 채워넣을 준비가 되셨나요?

---

## 5. 표준 프로젝트 레이아웃 (Layout)

Go 커뮤니티의 표준 프로젝트 레이아웃을 준수합니다.

```text
supabase-chat/
├── supabase.sql            # DB 초기화 스크립트
├── main.go                 # 앱 시작 및 의존성 조립 (Wiring)
├── cmd/                    # CLI 커맨드 및 플래그 정의
│   ├── root.go
│   ├── send.go
│   ├── watch.go
│   ├── interactive.go
│   └── doctor.go
├── internal/               # 외부 노출을 제한하는 내부 로직
│   ├── chat/               # 핵심 도메인 모델 및 인터페이스
│   ├── supabase/           # API 및 실시간 소켓 구현체
│   ├── config/             # 설정 로드 및 로컬 상태 관리
│   └── tui/                # 터미널 사용자 인터페이스
└── go.mod
```

---

## 6. 개발 로드맵 (Roadmap)

1.  **초기화 (Step 1):** `supabase.sql` 실행 및 `config` 로드 모듈 구현.
2.  **통신 (Step 2):** 메시지 전송(`HTTP`) 및 실시간 구독(`WS`) 기능 구현.
3.  **인터페이스 (Step 3):** CLI 명령어와 TUI 환경 결합.
4.  **세션 유지 (Step 4):** 로컬 파일 시스템 기반 세션 상태 저장 기능 통합.




> `git -c "core.sshCommand=ssh -i ~/.ssh/id_rsa_shinnk10000" push -u origin main`

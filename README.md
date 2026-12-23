# huma

<p align="center">
  <img src="huma.webp" alt="huma" width="480" />
</p>

[![Version](https://img.shields.io/badge/version-v0.4.1-blue.svg)](https://github.com/park-jun-woo/huma/releases)
[![MIT License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![skills.sh](https://skills.sh/b/park-jun-woo/huma)](https://skills.sh/park-jun-woo/huma)

> [Claude Code](https://claude.ai/code)에서 시험하고 최적화했으므로 이 환경을 권장합니다.

**Hurl Master**는 AI 에이전트가 SaaS 백엔드 API 전체에 [Hurl](https://hurl.dev) 테스트를 작성하도록 진행 상황을 관리합니다.

## huma의 장점

- **엔드포인트 커버리지 100% 목표** 백엔드의 모든 엔드포인트에 Hurl 테스트를 작성합니다.
- **에이전트용 출력** `huma next`가 핸들러 소스, 기대 응답, Hurl 예제와 경로를 제공해 복사하고 붙여 넣는 과정을 줄입니다.
- **래칫** 통과한 엔드포인트의 상태를 유지해 커버리지가 줄지 않습니다.
- **OpenAPI 우선** YAML에서 엔드포인트 목록을 자동으로 읽습니다.
- **두 가지 모드** 서버 없이 정적으로 틀을 만들거나 서버에서 실행해 검증합니다.
- **언어 독립** Go, Python, Node.js에서 같은 방식으로 진행합니다.

## 빠른 시작

```bash
npx skills add park-jun-woo/huma
```

이제 AI 에이전트가 전체 과정을 반복할 수 있습니다. 자세한 내용은 [SKILL.md](SKILL.md)를 참고하세요.

## 작동 원리

[Tomun](https://github.com/park-jun-woo/tomun) 퀘스트 프레임워크를 사용합니다. **생성은 확률적이고 게이트 판정은 결정적입니다. 게이트만 `PASS`를 확정합니다.**

```
openapi.yaml ──► huma scan ──► session
                                  │
                            huma next ──► (read-only) TODO prompt
                              │            handler source + responses + hurl example
                        agent writes .hurl
                              │
                       huma submit ──► CRI gate ──► PASS / IMPROVE / UNVERIFIED
                              ▲                          │
                              └──────── retry ◄──────────┘

   unattended:  huma loop                  (LLM writes .hurl, server measures runtime coverage, gate converges)
                huma loop --measure-only    (measure existing .hurl, no LLM)
```

```bash
# 1. Seed endpoints from OpenAPI (+ optional source-link root for the branch oracle)
huma scan openapi.yaml .          # or just `huma scan` to auto-detect openapi.yaml

# 2a. Manual loop
huma next                          # show next TODO + authoring prompt (read-only)
#    ...agent writes the .hurl file...
huma submit --key <id>             # evaluate that endpoint through the CRI gate
huma status                        # progress + per-endpoint CRI tier

# 2b. Or unattended: the server runs, an LLM generates each endpoint's .hurl, and runtime
#     coverage is measured and converged through the gate
huma loop                          # --model defaults to ollama:gemma4:e4b
huma loop --model claude:sonnet --max-items 50
huma loop --measure-only           # measure existing .hurl only; no LLM
```

## 명령

| 명령 | 설명 |
|---------|-------------|
| `huma scan [openapi] [src-root]` | 엔드포인트를 등록합니다. 첫 인수는 OpenAPI JSON/YAML(생략 시 `openapi.yaml` 자동 탐지), 둘째는 핸들러를 `file:line`에 연결해 분기 검사를 활성화할 소스 루트입니다. |
| `huma next` | 다음 TODO와 작성 프롬프트를 표시합니다. 읽기 전용이며 상태를 바꾸지 않습니다. |
| `huma submit --key <id> [--in <hurl>\|-]` | 한 엔드포인트의 `.hurl`을 CRI 게이트로 정적 평가합니다. `--in`을 생략하면 기본 경로를 사용합니다. |
| `huma loop [--model <b:m>] [--max-items N]` | 서버를 시작해 LLM이 남은 TODO의 `.hurl`을 생성·실행하고 커버리지를 측정합니다. CRI 판정이 PASS/DONE이 될 때까지 반복합니다. 기본 모델은 `ollama:gemma4:e4b`입니다. |
| `huma loop --measure-only` | 기존 `.hurl`만 실제 서버에서 실행해 커버리지를 측정합니다. |
| `huma status` | 진행 상황(TODO/PASS/IMPROVE/UNVERIFIED/DONE/SKIPPED)과 엔드포인트별 CRI 등급을 표시합니다. |
| `huma rules` | 게이트 규칙 목록(M/E/H/S/A/C)을 출력합니다. |
| `huma export` | 최종 결과를 JSONL로 한 번 출력합니다. |

## 두 가지 모드

### 정적 모드(서버 없음)

`manifest.yaml`에 `testing.server`가 없으면 서버 없이 작동합니다.

- OpenAPI 또는 소스 분석으로 예상 상태 코드를 추출합니다.
- Hurl 파일이 해당 상태 코드를 다루는지 확인합니다.
- 에이전트가 테스트의 기본 틀을 작성하도록 안내합니다.

> **정적 모드에서는 Hurl을 실행하지 않습니다.** 예상 상태 코드를 다루도록 작성했는지만 검사하므로 URL, 검증문, 문법이 틀려도 `PASS`가 나올 수 있습니다. [보장 범위](#보장-범위)를 참고하세요.

```yaml
apiVersion: yongol/v1
kind: Project
metadata:
  name: my-project
backend:
  lang: go
  framework: gin
  module: github.com/org/project
testing:
  base_url: "http://localhost:8080"
  hurl_dir: "hurl"
  hurl_variables:
    host: "http://localhost:8080"
```

### 실시간 모드(서버 실행)

`testing.server`를 추가하면 서버에서 테스트를 실행하고 커버리지를 측정합니다.

```yaml
testing:
  # ... same as above, plus:
  server:
    build: "go build -o ./server.test ./cmd/server"
    start: "./server.test"
    ready: "/api/health"
```

`huma loop`가 계측용 서버를 빌드하고 시작합니다. 엔드포인트마다 커버리지를 초기화하고 Hurl을 실행한 후 서버를 종료해 측정값을 기록하고 수집합니다. 기본적으로 LLM이 각 `.hurl`을 작성하고 게이트 판정에 따라 반복합니다. 기존 테스트만 측정하려면 `--measure-only`를 지정하세요.

> **Go 커버리지** Go는 프로세스가 종료될 때 통합 커버리지를 기록합니다. `loop`가 엔드포인트마다 서버를 재시작하므로 서버에서 `SIGINT`를 처리해 정상 종료해야 합니다.

### 인증과 테스트 데이터 및 동적 `{{token}}`(실시간 모드)

토큰은 만료되고 데이터 ID는 실행 중 생성되므로 고정 `hurl_variables`만으로 `Authorization: Bearer {{token}}`을 설정하기 어렵습니다. `huma loop`는 반복 전에 한 번 값을 구한 뒤 모든 엔드포인트에 주입합니다. `--measure-only`에도 적용하며 이름이 겹치면 수집하거나 발급한 값을 우선합니다.

**로그인 후 추출(권장)** `testing.setup`에 로그인하고 `[Captures]`로 토큰과 데이터를 추출하는 `.hurl`을 지정합니다.

```yaml
testing:
  # ... server config as above, plus:
  setup:
    hurl: "setup/auth.hurl"
```

`setup/auth.hurl`:

```
POST {{host}}/api/v1/auth/login
Content-Type: application/json
{"email":"admin@example.com","password":"secret"}
HTTP 200
[Captures]
token: jsonpath "$.token"
# fixtures come free — capture anything the setup hurl declares:
# building_id: jsonpath "$.building.id"
```

준비 파일이 추출한 `token`, `building_id` 등을 `{{token}}`, `{{building_id}}`로 주입합니다. 반복 실행당 한 번 추출하며 무상태 JWT는 서버 재시작 후에도 유효합니다.

**직접 발급(선택)** 서명 비밀값을 보유했다면 `testing.auth`에서 로그인 없이 HS256 토큰을 발급할 수 있습니다.

```yaml
testing:
  auth:
    type: "jwt-hs256"
    secret_env: "GOZHIP_JWT_SECRET"   # secret read from this env var
    claims: { role: "admin", sub: "1", twofa_complete: "true" }
```

환경 변수의 비밀값으로 `{header,claims+exp}`에 서명해 `{{token}}`에 넣습니다. 클레임 값은 문자열이며 앱의 타입과 알고리즘이 일치해야 합니다. RS256/ES256은 로그인 후 추출하세요.

> **관리자 계정 준비** 로그인 방식은 DB에 로그인이 가능한 관리자가 있어야 합니다. 스키마와 해시 방식이 앱마다 달라 자동 생성하지 않습니다. `testing.deps.up`이나 실행 전에 직접 등록하세요. 직접 서명 시에는 필요 없습니다. 추출·발급 실패 시 경고 후 토큰 없이 계속 실행하므로 401 응답을 확인할 수 있습니다.

### NestJS + Supabase

```yaml
apiVersion: yongol/v1
kind: Project
metadata:
  name: my-nestjs-app
backend:
  lang: node
  framework: nestjs
  module: my-nestjs-app
testing:
  base_url: "http://localhost:3000"
  hurl_dir: "hurl"
  hurl_variables:
    host: "http://localhost:3000"
    supabase_url: "http://127.0.0.1:54321"
    supabase_anon_key: "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
    supabase_service_role_key: "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
  deps:
    up: "supabase start"
    down: "supabase stop"
    ready: "http://127.0.0.1:54321/rest/v1/"
  server:
    build: "npm run build"
    start: "node dist/main.js"
    ready: "/health"
```

### Express

```yaml
apiVersion: yongol/v1
kind: Project
metadata:
  name: my-express-app
backend:
  lang: express
  framework: express
  module: my-express-app
testing:
  base_url: "http://localhost:3000"
  hurl_dir: "hurl"
  hurl_variables:
    host: "http://localhost:3000"
  server:
    build: "npm install"
    start: "node src/index.js"
    ready: "/health"
```

### Supabase Edge Functions

```yaml
apiVersion: yongol/v1
kind: Project
metadata:
  name: my-edge-functions
backend:
  lang: deno
  framework: supabase
  module: my-edge-functions
testing:
  base_url: "http://localhost:54321"
  hurl_dir: "hurl"
  hurl_variables:
    host: "http://localhost:54321"
    supabase_anon_key: "eyJ..."
    supabase_service_role_key: "eyJ..."
  deps:
    up: "supabase start"
    down: "supabase stop"
  server:
    start: "supabase functions serve"
    ready: "/functions/v1/health"
```

## 래칫 상태

| 상태 | 의미 |
|-------|---------|
| **TODO** | .hurl 파일이 없습니다. 핸들러 소스, 예상 응답, 예제를 제공합니다. |
| **IMPROVE** | Hurl에서 누락된 상태 코드를 알려 줍니다. |
| **UNVERIFIED** | 소스 연결과 서버 계측이 모두 없어 측정할 수 없습니다. `huma scan`에 소스 루트를 전달하거나 `testing.server`를 추가합니다. |
| **PASS** | 예상 클라이언트 분기를 모두 다루고 요구 CRI 등급을 충족합니다. |
| **DONE** | 재시도에도 커버리지가 늘지 않고 미실행 분기마다 검증 가능한 이유가 `.huma/unreachable.yaml`에 있어 현재 수준으로 완료합니다. |

### 증거 등급(CRI)

`PASS`마다 우회 저항 지수(CRI 0~3)를 기록해 판정 근거의 강도를 구분합니다. `huma status`에서 각 엔드포인트의 등급을 확인합니다.

| 표시 | CRI | 의미 |
|-------|-----|---------|
| **UNVERIFIED** | 0 | 판정 기준, 실행 또는 분모가 없어 통과할 수 없습니다. |
| **SCAFFOLDED** | 1 | Hurl을 작성했으나 실행하지 않았습니다. 정적 모드의 최고 등급입니다. |
| **SMOKE** | 2 | 서버에서 통과했지만 계측하지 않아 분기별 실행 행과 연결되지 않습니다. |
| **COVERED** | 3 | 소스와 실행 기록을 종합해 모든 클라이언트 분기에 실행 근거와 검증문이 있습니다. |

`manifest.yaml`의 `testing.require_cri`로 `PASS`의 최소 등급을 설정합니다. 생략하면 현재 가능한 최고 등급을 요구합니다.

## 보장 범위

huma는 커버리지를 누적합니다. 모드별 검증 범위를 확인하세요.

| | 보장하는 사항 | 별도 확인이 필요한 사항 |
|---|---|---|
| **정적** | `.hurl` 파일이 존재하며 예상 응답 코드를 모두 다룸 | 서버에 접속하지 않으므로 실제 통과 여부 |
| **실시간** | 서버에서 실행해 통과하고 커버리지 측정 | 검증문이 중요한 내용을 충분히 검사하는지 여부 |

**커버리지에 의존하기 전에 직접 Hurl 스모크 테스트를 실행하세요.** 특히 정적 모드의 `PASS`는 잘못된 URL, 검증문, 문법까지 확인하지 못합니다.

```bash
# Smoke-test everything huma generated against a live server
hurl --test --variable host=http://localhost:8080 hurl/*.hurl
```

스모크 테스트가 실패하면 판정과 관계없이 `.hurl`을 수정해야 합니다. huma로 작성 누락을 막고 스모크 테스트로 실행을 검증하세요.

### COVERED(CRI 3)에서도 남는 한계

`COVERED`는 모든 클라이언트 분기를 실행 기록과 검증문에 연결했다는 뜻입니다. 다음 사항은 직접 확인해야 합니다.

- **R-1 의미적 정확성** 응답 형식이 맞아도 값이 업무 규칙과 다를 수 있습니다. 용골과 같은 명세 기반 도메인 검증이 담당합니다.
- **R-2 분석 누락** 정규식 기반 분석기(node/python/php/java/rust/deno)는 동적 라우팅 등의 분기를 놓칠 수 있습니다. Go AST 분석기가 가장 포괄적이며 정규식 분석 결과는 최소 범위로 보세요.
- **R-3 잘못된 판정 기준** 서버 설정 오류로 항상 200을 반환하면 실행 근거(E축)를 신뢰하기 어렵습니다. 준비 상태 확인과 함께 의도적으로 오류를 유발하는 검사도 실행하세요.

## 지원 언어

| 언어 | 어댑터 | 분석기 | `backend.lang` |
|----------|---------|----------|-----------------|
| Go | GoAdapter | go/ast | `go`(기본값) |
| Python | PythonAdapter | regex | `python` |
| Node.js | NodeAdapter | regex | `node` |
| NestJS | NodeAdapter | regex | `nestjs` |
| Express | NodeAdapter | regex | `express` |
| Fastify | NodeAdapter | regex | `fastify` |
| Hono | NodeAdapter | regex | `hono` |
| Supabase Edge Functions | DenoAdapter | regex | `deno` |

## 파이프라인

juicer → huma → yongol 순서로 사용합니다.

```
Legacy codebase
    │
    ▼
juicer ──► openapi.yaml    (extract API spec)
    │
    ▼
huma ──► hurl/*.hurl        (generate tests)
    │
    ▼
yongol ──► refactored code  (SSOT-based rebuild)
```

huma와 용골이 `manifest.yaml`을 공유하므로 설정 변환이 필요 없습니다.

## 용골 CLI 빌드

Go 1.27.5 이상과 `metadata.version`을 지원하는 용골(`yongl`) v1.0.2 이상을 준비합니다. 상대 심볼릭 링크를 지원하는 환경에서 `../tomun`과 `../../tangine/tangine`을 준비하고 huma 루트에서 실행합니다.

```bash
yongl check yongol
make build
./huma --version  # huma version 0.4.1
./huma --help
make test
```

`make build`와 `make install`은 `artifacts/`를 다시 생성합니다. [엔드포인트 정책](yongol/cli/services/humaquest/Policy.md)은 응답 면제와 CRI 근거 등급의 상한을 정합니다. 정책을 변경했다면 CLI 생성 전에 아래 절차로 판정 코드를 갱신합니다.

```bash
ulimit -v 8000000
d=$(mktemp -d)
timeout 60 tangdown gen yongol/cli/services/humaquest -t go -o "$d/humaquest" &&
cp "$d/humaquest/"*.go yongol/cli/custom/pkg/internal/humaquest/ &&
timeout 90 go test ./yongol/cli/custom/pkg/internal/humaquest
```

[매니페스트](yongol/manifest.yaml)는 Tomun 모듈과 기능 목록, 추상 사안, 공통 업무 6개를 상대 링크로 연결한 [템플릿](templates/tomun/yongol/cli)을 불러옵니다. `loop --measure-only` 옵션을 지원하기 위해 [OpenCLI 문서](templates/tomun/yongol/cli/api/opencli.yaml)는 huma에서 관리합니다. Tomun 변경 시 공통 옵션도 맞춰야 합니다.

`submit`과 [실시간 반복](yongol/cli/services/quest/Loop.md)은 [같은 제출 사안](yongol/cli/services/quest/Gate.md)을 평가합니다. huma가 서버 실행과 종료, Hurl 복원, 커버리지 저장을 담당합니다. 평가 오류가 발생하면 판정을 반영하기 전에 중단합니다. 세션과 내보내기 결과, Hurl 파일은 대상 프로젝트에 저장합니다.

## 라이선스

MIT. [LICENSE](LICENSE)를 참고하세요.

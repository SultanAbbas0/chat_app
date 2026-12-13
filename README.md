# Chat App

A real-time chat backend written in Go, built on Clean Architecture with WebSocket messaging, JWT (ECDSA) authentication, friendships, and PostgreSQL persistence via GORM.

![Go](https://img.shields.io/badge/Go-1.25-00ADD8?logo=go)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-GORM-336791?logo=postgresql)
![WebSocket](https://img.shields.io/badge/WebSocket-gorilla%2Fwebsocket-lightgrey)
![JWT](https://img.shields.io/badge/Auth-JWT%20(ES256)-000000)

---

## Overview

This is the backend service for a chat application: users sign up, add friends, and exchange real-time messages over WebSocket rooms scoped to a conversation. Auth is stateless (JWT in an HTTP-only cookie, signed with ECDSA/ES256), and all persistence goes through repository interfaces backed by PostgreSQL/GORM. A single in-memory hub (`ChatService`) fans out messages to connected clients per conversation room.

---

## Engineering Highlights

- **Clean Architecture, actually enforced** — `domain` has zero framework imports; usecases depend on interfaces, not GORM. Swapping Postgres for another store touches `infrastructure/` only.
- **Concurrency done without a shared-state footgun** — the WebSocket hub (`ChatService`) serializes room membership through channels instead of a global mutex, with per-client buffered send channels so one slow reader can't stall the broadcast loop.
- **Real auth, not a tutorial shortcut** — ECDSA (ES256) JWTs, HTTP-only cookies, bcrypt password hashing, and self-provisioning key generation, not hardcoded secrets or plaintext passwords.
- **Production-shaped data access** — cursor-based pagination for message history instead of offset/limit, foreign-key-scoped queries, cascading deletes modeled explicitly in the schema.
- **Protocol-level systems work** — hand-rolled WebSocket upgrade/read-pump/write-pump lifecycle management (not just calling a framework's `.on('message')`), including graceful connection teardown.
- **Dependency injection without a DI framework** — `cmd/server/main.go` is a plain composition root; every usecase and handler takes its dependencies as constructor arguments, so nothing reaches for globals.

---

## Features

### Authentication
- Signup/login with bcrypt-hashed passwords
- JWT issued as an HTTP-only cookie, signed with an ECDSA (ES256) key pair
- Private key auto-generated and persisted on first run (`ec_private.pem`) if none exists
- Middleware split: `CookieJWTAuth` guards protected routes, `CookieJWTLoginSignup` blocks already-authenticated users from hitting login/signup again

### Real-time Messaging
- WebSocket endpoint (`/api/ws?room=<conversationID>`) upgrades the connection and joins the caller to a room
- `ChatService` is a single-goroutine hub coordinated over channels (`join`/`leave`/`publish`) — no shared-state locking beyond one `RWMutex` for reads
- Each client runs an independent read pump and write pump; a per-client buffered channel decouples slow consumers from the broadcast loop
- Messages are persisted to Postgres and broadcast to all subscribers of the conversation's room in the same flow

### Conversations & Friendships
- Friend requests: send, accept, reject, remove, list incoming requests, list friends
- Accepting a friend request provisions a private conversation between the two users
- Conversation titles can be renamed
- Cursor-based pagination (base64-encoded numeric cursor) for message history

### Profiles
- Separate `Profile` record per user (nickname, avatar, bio) with cascading delete tied to the user
- Profile search by query string

---

## Architecture

```mermaid
flowchart LR
  Client -- HTTP --> MW[JWT middleware] --> H[Handlers] --> UC[Usecases] --> R[Repository interfaces] --> DB[(PostgreSQL)]
  Client -- WebSocket --> WS[WS handler] --> Hub[ChatService hub] --> Client
```

The codebase follows **Clean Architecture** — dependencies point inward, toward `domain`:

```
cmd/server/            # composition root — wires dependencies, starts HTTP server
    main.go

internal/
├── domain/             # entities + repository interfaces (no framework deps)
│   ├── user.go, profile.go, conversation.go, conversation_user.go
│   ├── message.go, friendship_request.go
│   └── *_repository.go   # interfaces implemented by infrastructure
│
├── usecase/            # application logic, orchestrates domain + repositories
│   ├── auth_usecase.go, message_usecase.go, conversations_usecase.go
│   ├── friendship_usecase.go, profile_usecase.go
│   ├── chat_service.go   # in-memory pub/sub hub for WebSocket rooms
│   ├── token_service.go  # JWT interface
│   └── ports.go          # Subscriber interface, cross-cutting contracts
│
├── interface/
│   ├── http/
│   │   ├── handler/    # HTTP handlers, one per resource
│   │   ├── dto/         # request/response payloads
│   │   └── middlware/   # JWT cookie auth middleware
│   └── ws/              # WebSocket handler + per-connection Client
│
├── infrastructure/
│   ├── database/        # GORM/Postgres repository implementations
│   └── jwt/             # ECDSA JWT signing/verification service
│
├── security/            # ECDSA key generation/loading
├── pkg/validator/        # email, password, username validation
└── utils/                # cursor pagination helpers
```

**Request flow:** `net/http` mux → JWT middleware → handler → usecase → repository interface → GORM/Postgres.

**Realtime flow:** WebSocket handler authenticates via JWT claims in context → `Client` joins a room on `ChatService` → messages read off the socket are persisted (via usecase) and published to the hub → hub fans out to every `Client` subscribed to that room.

---

## Tech Stack

| Layer | Technology |
|---|---|
| Language | Go 1.25 |
| HTTP routing | standard library `net/http` `ServeMux` |
| Realtime | `gorilla/websocket` |
| Database | PostgreSQL via `gorm.io/gorm` + `gorm.io/driver/postgres` |
| Auth | `golang-jwt/jwt/v5`, ECDSA P-256 (ES256), `golang.org/x/crypto/bcrypt` |
| Config | `joho/godotenv` (`.env` file) |

---

## Key Design Decisions

**Clean Architecture with repository interfaces in `domain`** — usecases depend only on interfaces defined in `domain/*_repository.go`; concrete GORM implementations live in `infrastructure/database`. This keeps business logic testable and decoupled from the ORM.

**Single-goroutine chat hub over channels** — `ChatService` avoids a global mutex for room membership by serializing all join/leave/publish operations through unbuffered channels processed in one `Run()` loop. Reads (`publish`) take an `RWMutex` for concurrent fan-out without blocking other publishes.

**Stateless JWT auth via HTTP-only cookie** — no server-side session store. Claims are attached to the request context by middleware and read by both HTTP handlers and the WebSocket handler, so both entry points share one auth path.

**Self-provisioning ECDSA signing key** — `security.GetOrCreateKey` generates and persists a P-256 key pair on first run rather than requiring a pre-provisioned secret, simplifying local setup at the cost of needing that key file protected in any real deployment.

**Cursor-based pagination over offset** — message history uses a base64-encoded integer cursor rather than page numbers, avoiding skip/limit performance degradation on large conversations.

---

## Getting Started

### Prerequisites

- Go `>= 1.25`
- A running PostgreSQL instance

### Environment

Create a `.env` file in the project root (gitignored):

```env
POSTGRES_DSN=postgres://user:password@localhost:5432/chatapp?sslmode=disable
```

The ECDSA signing key (`ec_private.pem`) is generated automatically on first run if it doesn't already exist — no manual setup required, but keep it out of version control.

### Setup

```bash
# 1. Clone the repo
git clone https://github.com/SultanAbbas0/chat_app.git
cd chat_app

# 2. Install dependencies
go mod download

# 3. Run
go run ./cmd/server
```

The server listens on `:8080`.

### API Surface

| Route | Method(s) via handler | Auth |
|---|---|---|
| `/api/signup`, `/api/login` | POST | public (blocked if already logged in) |
| `/api/logout` | POST | public |
| `/api/me` | GET | protected |
| `/api/ws?room=<conversationID>` | WebSocket upgrade | protected |
| `/api/send-message`, `/api/get-messages` | POST/GET | protected |
| `/api/get-conversation-id`, `/api/change-conversation-title` | GET/POST | protected |
| `/api/add-friend`, `/api/incoming-requests`, `/api/accept-friend-request`, `/api/reject-friend-request`, `/api/friends`, `/api/remove-friend` | POST/GET | protected |
| `/api/profile/get`, `/api/profile/update`, `/api/search-profiles` | GET/POST | protected |

---

## License

Personal project.

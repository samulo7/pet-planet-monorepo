# Repository Guidelines

## Project Structure & Module Organization
- `cmd/server/main.go` is the service entrypoint.
- Core backend code lives under `internal/` with layered modules:
  - `handler/` (HTTP endpoints), `service/` (business logic), `repository/` (DB access), `model/` (entities).
  - `middleware/` for auth/cross-cutting concerns, `database/` and `config/` for bootstrap, `queue/` for async workers, `pkg/` for shared utilities (JWT, Redis, logger, OSS, FFmpeg).
- Runtime and infra files:
  - `config/` for local configuration templates.
  - `migrations/` for ordered SQL schema changes (`001_...sql`, `002_...sql`, etc.).
  - `docker-compose.yaml` and `Dockerfile` for containerized development.
  - `testdata/` for sample media fixtures.

## Build, Test, and Development Commands
- `go mod tidy` — sync and clean Go dependencies.
- `go run ./cmd/server` — start API locally (expects `config/config.yaml`).
- `go build -o out/pet-planet ./cmd/server` — build local binary.
- `go test ./...` — run all Go tests.
- `docker compose up --build` — start app + MySQL + Redis stack.
- `mysql -u <user> -p petplanet < migrations/001_init.sql` — apply migrations manually (repeat in order).

## Coding Style & Naming Conventions
- Follow standard Go formatting: run `gofmt ./...` before opening a PR.
- Naming:
  - Exported identifiers use `PascalCase`; internal/local identifiers use `camelCase`.
  - File names use `snake_case` and should reflect domain scope (example: `user_follow_service.go`).
- Keep layering strict: handlers should parse/validate I/O, services own business logic, repositories own persistence.

## Testing Guidelines
- Use Go’s built-in `testing` package with files named `*_test.go` beside the code under test.
- Prefer table-driven unit tests for `service/` and `repository/` logic.
- For DB/Redis-integrated behavior, use `docker compose` services and seed minimal fixtures only.

## Commit & Pull Request Guidelines
- Use concise, typed commit subjects (pattern seen in history): `<type>: <summary>` (example: `chore: add config template`).
- Keep commits focused; include migration files whenever schema changes.
- PRs should include: purpose, affected modules, setup/migration steps, and sample request/response for API changes.

## Security & Configuration Tips
- Never commit secrets (DB passwords, JWT secrets, OSS keys) in tracked config files.
- Start from `config/config.yaml.example` and keep local sensitive overrides out of commits.

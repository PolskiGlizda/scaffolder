# scaffold

Generate production-ready web project boilerplate in seconds.

## Install

```bash
go install github.com/PolskiGlizda/scaffolder@latest
```

Or build from source:

```bash
make build          # produces bin/scaffold
make install        # go install
```

## Usage

### Interactive (no arguments)

```bash
scaffold
```

Guided prompts walk you through project name, language, pieces, and options.

### Flags

```bash
scaffold --name my-api --language go --module github.com/acme/my-api
scaffold --name my-app --language typescript
scaffold --name my-svc --language python
```

| Flag | Short | Description |
|---|---|---|
| `--name` | `-n` | Project name (filesystem-safe) |
| `--language` | `-l` | Target language: `go`, `typescript`, `python` |
| `--module` | `-m` | Go module path (e.g. `github.com/acme/my-api`) |
| `--config` | `-c` | Path to config file (JSON, YAML, or XML) |
| `--out` | `-o` | Output directory (default: project name) |
| `--dry-run` | | Preview files without writing |
| `--template` | | Custom template source (URL or local path) |

### Config file

Flags take precedence over the config file; both are overridden by prompts only for fields still missing.

**YAML** (flat format):
```yaml
name: my-api
language: go
module: github.com/acme/my-api
pieces:
  - routing
  - database
  - auth
  - logging
  - errorhandling
  - cfgmgmt
  - testing
  - docker
  - cicd
  - linting
  - security
  - makefile
database:
  driver: postgres       # postgres | mariadb | sqlite
auth:
  strategy: jwt          # jwt | session
ci:
  provider: github       # github | gitlab
routing:
  lib: chi               # chi | nethttp  (Go only)
```

Alternatively, nest options under `options:`:
```yaml
options:
  database:
    driver: postgres
  auth:
    strategy: jwt
```

**JSON** and **XML** are also supported.

### Dry run

```bash
scaffold --config myproject.yaml --dry-run
```

Prints every file that would be generated without writing anything.

## Languages

| Language | Runtime | Router | ORM / DB |
|---|---|---|---|
| `go` | Go 1.22+ | net/http or chi | golang-migrate (raw SQL) |
| `typescript` | Bun | Hono | Drizzle ORM |
| `python` | Python 3.12 + uvicorn | FastAPI | SQLAlchemy async + Alembic |

## Pieces

| Name | What it generates |
|---|---|
| `foundation` | `.gitignore`, `README.md`, `.editorconfig`, `.env.example`, dependency manifest |
| `routing` | Server entrypoint, router, `GET /api/v1/health`, request validation helpers |
| `database` | Connection pool, migration setup, seed scaffold, example migration |
| `auth` | JWT (access + refresh tokens) or session-based auth with register/login/logout endpoints |
| `logging` | Structured JSON logging, request logging middleware |
| `errorhandling` | Centralized error handler, panic/exception recovery middleware, JSON error format |
| `cfgmgmt` | Env-loaded config struct, startup validation, dev config example |
| `testing` | Unit test for health handler, integration test, test DB helper |
| `docker` | Multi-stage `Dockerfile`, `.dockerignore`, `docker-compose.yml` |
| `cicd` | GitHub Actions or GitLab CI pipeline (lint → test → build) |
| `linting` | Linter config, `.vscode/settings.json`, pre-commit hooks |
| `security` | CORS, rate limiting, security headers middleware |
| `makefile` | `dev`, `build`, `test`, `migrate`, `lint`, `docker-up`, `docker-down` targets |

`foundation` is always included.

## After generation

### Go
```bash
cd my-api
go mod tidy
cp .env.example .env     # fill in your values
make dev                 # start with hot reload (installs air on first run)
```

### TypeScript / Bun
```bash
cd my-app
bun install
cp .env.example .env     # fill in your values
bun dev
```

### Python / FastAPI
```bash
cd my-svc
python -m venv .venv && source .venv/bin/activate
pip install -r requirements.txt
cp .env.example .env     # fill in your values
make dev                 # uvicorn with --reload
```

## Custom templates

Drop in a template directory that mirrors the `embed/templates/` layout:

```bash
scaffold --template ./my-templates --name my-api --language go
```

Or point at a remote ZIP:

```bash
scaffold --template https://example.com/my-templates.zip --name my-api --language go
```

## Adding a new language

1. Create `embed/templates/<lang>/` mirroring an existing language's structure
2. Add templates for each piece the language supports
3. Update output paths in `internal/piece/<name>/<name>.go` for the new language
4. Rebuild — the new language is available immediately

## Development

```bash
make test     # run tests
make lint     # golangci-lint
make build    # produce bin/scaffold
```

# Contributing to Open Insurance API

Thanks for your interest in contributing. This guide covers how to propose changes and get them merged.

## Code of conduct

Be respectful and constructive. Harassment or discrimination of any kind is not acceptable.

## Ways to contribute

- Report bugs and request features via GitHub Issues
- Improve documentation
- Fix bugs or implement features via pull requests
- Review pull requests from others

## Development setup

### Prerequisites

- Go 1.26+
- Docker and Docker Compose
- Make (optional)
- `curl` (for deploy health checks)

### Bootstrap

```bash
git clone https://github.com/sudocod/open-insurance-api.git
cd open-insurance-api
cp .env.example .env
go mod tidy
make build
```

### Run services locally

```bash
make run-identity
make run-application
make run-storage
```

### Run the full stack with Docker

```bash
make docker-deploy
# or
./scripts/docker-up.sh all
```

## Branching and commits

1. Create a feature branch from `main`:
   ```bash
   git checkout -b feat/short-description
   ```
2. Keep commits focused and use clear messages (imperative mood), for example:
   - `Add claim intake endpoint to application service`
   - `Fix identity session expiry handling`
3. Prefer small pull requests over large multi-purpose ones.

## Package-by-feature layout

Place new domain logic under the owning service, in a feature package:

| Service | Path | Responsibility |
|---------|------|----------------|
| Identity | `services/identity/<feature>/` | AuthN, AuthZ, permissions, sessions |
| Application | `services/application/<feature>/` | Policies, claims, quotes, underwriting |
| Storage | `services/storage/<feature>/` | Documents, objects, metadata |
| Gateway | `gateway/kong/` | Routing and edge policies (Kong) |

Shared cross-cutting helpers belong in `pkg/`. Service entry points live in `cmd/<service>/`.

## Pull request checklist

- [ ] Code builds (`make build`)
- [ ] Relevant Docker path still works if infra changed
- [ ] Docs updated when behavior or setup changes
- [ ] No secrets committed (`.env`, keys, credentials)
- [ ] PR description explains *why* and how to test

## Reporting security issues

Do not open a public issue for security vulnerabilities. Contact the maintainers privately (see [CONTRIBUTORS.md](CONTRIBUTORS.md)).

## License

By contributing, you agree that your contributions are licensed under the [Apache License 2.0](LICENSE).

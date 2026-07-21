# Open Insurance API

Corporate insurance platform API for web and mobile clients — hybrid microservices in a single repository.

[![License](https://img.shields.io/badge/License-Apache_2.0-blue.svg)](LICENSE)
[![Go Version](https://img.shields.io/badge/Go-1.26+-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16-4169E1?logo=postgresql&logoColor=white)](https://www.postgresql.org/)
[![Redis](https://img.shields.io/badge/Redis-7-DC382D?logo=redis&logoColor=white)](https://redis.io/)
[![Apache Kafka](https://img.shields.io/badge/Kafka-3.9-231F20?logo=apachekafka&logoColor=white)](https://kafka.apache.org/)
[![gRPC](https://img.shields.io/badge/gRPC-enabled-244c5a?logo=grpc&logoColor=white)](https://grpc.io/)
[![Temporal](https://img.shields.io/badge/Temporal-workflows-000000)](https://temporal.io/)
[![Kong](https://img.shields.io/badge/Kong-Gateway-003459?logo=kong&logoColor=white)](https://konghq.com/)
[![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?logo=docker&logoColor=white)](https://www.docker.com/)

## Architecture

Hybrid microservices, package-by-feature, one monorepo:

| Component | Stack | Role |
|-----------|-------|------|
| **identity** | Go + gRPC/HTTP | AuthN, AuthZ, permissions, sessions |
| **application** | Go + gRPC/HTTP + Temporal | Core insurance business logic |
| **storage** | Go + gRPC/HTTP | Documents, objects, metadata |
| **gateway** | [Kong](https://konghq.com/) (declarative) | Edge routing, CORS, future auth plugins |

Supporting infrastructure: PostgreSQL, Redis, Kafka (KRaft), Temporal (+ UI).

```
                    ┌─────────────┐
   Web / Mobile ───►│ Kong Gateway│
                    └──────┬──────┘
           ┌───────────────┼───────────────┐
           ▼               ▼               ▼
      identity        application       storage
           │               │               │
           └───────────────┴───────────────┘
                   │    │    │
              Postgres Redis Kafka / Temporal
```

## Repository layout

```
.
├── cmd/                      # Service entry points
│   ├── identity/
│   ├── application/
│   └── storage/
├── services/                 # Package-by-feature domain code
│   ├── identity/             # authn, authz, permissions, sessions
│   ├── application/          # policies, claims, quotes, underwriting
│   └── storage/              # documents, objects, metadata
├── gateway/kong/             # Kong declarative config
├── pkg/                      # Shared libraries (config, logger, health, grpc)
├── proto/                    # gRPC/protobuf definitions (future)
├── deployments/docker/       # Dockerfiles
├── scripts/                  # Docker build / up / down / deploy
├── docker-compose.yml
└── Makefile
```

## Quick start

### Prerequisites

- Go 1.26+
- Docker & Docker Compose

### Local binaries

```bash
cp .env.example .env
go mod tidy
make build
make run-identity      # :8080 / :9090 by default
```

### Full stack (Docker)

```bash
cp .env.example .env
./scripts/docker-deploy.sh
# or
make docker-deploy
```

Useful endpoints after deploy:

| Service | URL |
|---------|-----|
| Gateway proxy | http://localhost:8000 |
| Gateway → identity health | http://localhost:8000/identity/healthz |
| Gateway → application health | http://localhost:8000/application/healthz |
| Gateway → storage health | http://localhost:8000/storage/healthz |
| Temporal UI | http://localhost:8088 |
| Kong admin | http://localhost:8001 |

### Docker scripts

```bash
./scripts/docker-build.sh          # build images
./scripts/docker-up.sh all         # start everything
./scripts/docker-up.sh infra       # postgres, redis, kafka, temporal only
./scripts/docker-down.sh           # stop
./scripts/docker-down.sh --volumes # stop and wipe volumes
./scripts/docker-deploy.sh         # build + up + smoke check
```

## Configuration

Copy `.env.example` to `.env`. Services also read standard env vars such as `POSTGRES_*`, `REDIS_ADDR`, `KAFKA_BROKERS`, and `TEMPORAL_HOST_PORT` (see `pkg/config`).

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) and [CONTRIBUTORS.md](CONTRIBUTORS.md).

## License

Licensed under the [Apache License 2.0](LICENSE).

## Contributors

<table>
  <tr>
    <td align="center">
      <a href="https://github.com/rashintha">
        <img src="https://github.com/rashintha.png?size=100" width="100px;" alt="rashintha"/>
        <br />
        <sub><b>rashintha</b></sub>
      </a>
      <br />
      <sub>Maintainer</sub>
    </td>
    <td align="center">
      <a href="https://github.com/sudocod">
        <img src="https://github.com/sudocod.png?size=100" width="100px;" alt="SudoCod"/>
        <br />
        <sub><b>SudoCod</b></sub>
      </a>
      <br />
      <sub>Organization</sub>
    </td>
  </tr>
</table>

Want to appear here? Follow the steps in [CONTRIBUTORS.md](CONTRIBUTORS.md).

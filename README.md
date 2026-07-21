# Open Insurance API

Corporate insurance platform API for web and mobile clients — hybrid microservices in a single repository.

[![License](https://img.shields.io/badge/Apache_2.0-badge?style=for-the-badge&logo=apache&logoColor=white&label=License&labelColor=blue&color=gray)](LICENSE)
[![Go](https://img.shields.io/badge/1.26+-badge?style=for-the-badge&logo=go&logoColor=white&label=Go&labelColor=%2300ADD8&color=gray)](https://go.dev/)
[![PostgreSQL](https://img.shields.io/badge/16-badge?style=for-the-badge&logo=postgresql&logoColor=white&label=PostgreSQL&labelColor=%234169E1&color=gray)](https://www.postgresql.org/)
[![Redis](https://img.shields.io/badge/7-badge?style=for-the-badge&logo=redis&logoColor=white&label=Redis&labelColor=%23FF4438&color=gray)](https://redis.io/)
[![Apache Kafka](https://img.shields.io/badge/3.9-badge?style=for-the-badge&logo=apachekafka&logoColor=white&label=Kafka&labelColor=%23231F20&color=gray)](https://kafka.apache.org/)
[![gRPC](https://img.shields.io/badge/enabled-badge?style=for-the-badge&logo=grpc&logoColor=white&label=gRPC&labelColor=%23244c5a&color=gray)](https://grpc.io/)
[![Temporal](https://img.shields.io/badge/workflows-badge?style=for-the-badge&logo=temporal&logoColor=white&label=Temporal&labelColor=%23000000&color=gray)](https://temporal.io/)
[![Kong](https://img.shields.io/badge/Gateway-badge?style=for-the-badge&logo=kong&logoColor=white&label=Kong&labelColor=%23003459&color=gray)](https://konghq.com/)
[![Docker](https://img.shields.io/badge/Compose-badge?style=for-the-badge&logo=docker&logoColor=white&label=Docker&labelColor=%232496ED&color=gray)](https://www.docker.com/)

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
├── gateway/kong/             # Kong declarative config (bridge + host variants)
├── pkg/                      # Shared libraries (config, logger, health, grpc)
├── proto/                    # gRPC/protobuf definitions (future)
├── deployments/
│   ├── docker/               # Dockerfiles
│   └── temporal/dynamicconfig/
├── scripts/                  # Docker build / up / down / deploy
│   └── lib/compose.sh        # Compose file helper (supports host-network mode)
├── docker-compose.yml
├── docker-compose.host.yml   # Override when Docker port publishing is broken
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
make docker-deploy
# or
./scripts/docker-deploy.sh
```

If `localhost` port mappings hang or refuse connections (Docker 29.x userland-proxy issue on some hosts), deploy auto-detects this and switches to host networking. For a **permanent** fix so normal bridge mode works:

```bash
make fix-docker-proxy   # adds "userland-proxy": false to /etc/docker/daemon.json (requires sudo)
make docker-deploy
```

To force host networking without changing Docker:

```bash
make docker-deploy-host
# or set DOCKER_HOST_NETWORK=1 in .env, then make docker-deploy
```

Useful endpoints after deploy:

| Service | URL |
|---------|-----|
| Gateway proxy | http://localhost:8000 |
| Gateway → identity health | http://localhost:8000/identity/healthz |
| Gateway → application health | http://localhost:8000/application/healthz |
| Gateway → storage health | http://localhost:8000/storage/healthz |
| Identity (direct) | http://localhost:8081/healthz |
| Application (direct) | http://localhost:8082/healthz |
| Storage (direct) | http://localhost:8083/healthz |
| Temporal UI | http://localhost:8088 |
| Temporal server | localhost:7233 |
| Kong admin | http://localhost:8001 |

### Docker scripts

```bash
./scripts/docker-build.sh          # build images
./scripts/docker-up.sh all         # start everything
./scripts/docker-up.sh infra       # postgres, redis, kafka, temporal only
./scripts/docker-up.sh services    # identity, application, storage, gateway only
./scripts/docker-down.sh           # stop
./scripts/docker-down.sh --volumes # stop and wipe volumes
./scripts/docker-deploy.sh         # build + up + smoke check
make docker-deploy-host            # deploy with host networking override
```

## Configuration

Copy `.env.example` to `.env`. Services read standard env vars such as `POSTGRES_*`, `REDIS_ADDR`, `KAFKA_BROKERS`, and `TEMPORAL_HOST_PORT` (see `pkg/config`).

`DOCKER_HOST_NETWORK` is optional (`unset` = auto-detect, `0` = bridge, `1` = host). When Docker port publishing is broken, deploy falls back to `docker-compose.host.yml` automatically. Run `make fix-docker-proxy` once (sudo) to fix Docker daemon settings permanently.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) and [CONTRIBUTORS.md](CONTRIBUTORS.md).

## License

Licensed under the [Apache License 2.0](LICENSE).

## Contributors

This list is generated automatically from [GitHub repository contributors](https://github.com/sudocod/open-insurance-api/graphs/contributors).

<a href="https://github.com/sudocod/open-insurance-api/graphs/contributors">
  <img src="https://contrib.rocks/image?repo=sudocod/open-insurance-api" alt="Contributors to sudocod/open-insurance-api" />
</a>

See [CONTRIBUTORS.md](CONTRIBUTORS.md) for how recognition works.

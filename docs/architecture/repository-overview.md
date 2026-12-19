# Repository overview

This is a source-backed orientation to the Orbit checkout: where responsibilities live, which entry points assemble them, and what local configuration describes. It is not a deployment inventory or a guarantee that every integration is complete. Follow the implementation links for details and [DEV_SETUP.md](../../DEV_SETUP.md) for setup instructions.

## Components and responsibilities

| Component | Confirmed repository responsibility and evidence |
| --- | --- |
| Web application | [`orbit-www/package.json`](../../orbit-www/package.json) declares Next.js 15, React 19, and Payload 3. [`payload.config.ts`](../../orbit-www/src/payload.config.ts) registers the data model and MongoDB `mongooseAdapter`, using `DATABASE_URI` outside Docker builds. |
| Repository/application operations | [`services/repository/cmd/server/main.go`](../../services/repository/cmd/server/main.go) assembles an HTTP/Connect server with template, deployment, health, build, launch, and agent handlers. All except the template handler depend on a successful Temporal connection. This is broader than repository CRUD; the entry point also still constructs a stub Payload client. |
| Kafka management | [`services/kafka/cmd/server/main.go`](../../services/kafka/cmd/server/main.go) wires PostgreSQL-backed repositories into cluster, topic, schema, and sharing services, exposing a gRPC API with service-auth interceptors. |
| Bifrost gateway | [`services/bifrost/cmd/bifrost/main.go`](../../services/bifrost/cmd/bifrost/main.go) starts the Kafka proxy with virtual-cluster and credential stores, SASL authentication, an administrative gRPC server, and HTTP metrics. It is the multi-tenant gateway, distinct from the management service. |
| Image builds | [`services/build-service/cmd/server/main.go`](../../services/build-service/cmd/server/main.go) registers a separate gRPC BuildService. Its [implementation](../../services/build-service/internal/grpc/build/server.go) analyzes cloned repositories with Railpack, delegates image builds/pushes to a builder, and implements registry quota cleanup and image tracking. |
| Durable workflows | [`temporal-workflows/cmd/worker/main.go`](../../temporal-workflows/cmd/worker/main.go) registers workflows and activities for templates, deployments, builds, Kafka provisioning, launches, repository-spec sync, catalog scans, and infrastructure agents, among others. Definitions live under [`internal/workflows`](../../temporal-workflows/internal/workflows/). |
| Specialized workers | The [Azure worker](../../launches-worker-azure/src/worker.ts) registers activities on the default `launches_azure` queue. The separate [automation worker](../../orbit-www/services/automation-worker/src/worker.ts) ensures a scorecard sweep schedule before polling for automation dispatch and scorecard sweep workflows. Neither is the Next.js request-serving process. |
| API catalog and knowledge modules | [`services/api-catalog`](../../services/api-catalog/) and [`services/knowledge`](../../services/knowledge/) contain Go modules, domain types, Temporal helpers, and tests. Neither has `cmd/server/main.go` or a service declaration in [Compose](../../docker-compose.yml); source presence does not establish standalone runtime availability. |
| Documentation application | [`orbit-docs/package.json`](../../orbit-docs/package.json) defines a separate Next.js/Fumadocs application. Its [source configuration](../../orbit-docs/source.config.ts) reads `content/docs`, not repository Markdown under `docs/`; this overview is not part of that site's configured content source. |

## Web surfaces and data ownership

The [frontend route tree](../../orbit-www/src/app/%28frontend%29/) includes apps, catalog, knowledge, templates, launches, Kafka-related workspace areas, scorecards, automations, and administration. [Server API routes](../../orbit-www/src/app/api/) include authentication, GitHub integration, Kafka, Temporal, webhooks, and internal endpoints. Route presence identifies navigation and integration surfaces, not end-to-end operational readiness.

The [collections directory](../../orbit-www/src/collections/) and [Payload registration](../../orbit-www/src/payload.config.ts) define users, tenants, workspaces, apps, deployments, launches, Kafka records, catalog entities, actions, scorecards, and automations. API schemas have [dedicated collections](../../orbit-www/src/collections/api-catalog/) and a [catalog UI area](../../orbit-www/src/app/%28frontend%29/catalog/apis/); knowledge has [page](../../orbit-www/src/collections/KnowledgePages.ts) and [space](../../orbit-www/src/collections/KnowledgeSpaces.ts) collections plus [frontend routes](../../orbit-www/src/app/%28frontend%29/knowledge/). These web implementations should not be confused with evidence of runnable Go catalog/knowledge servers.

## Contracts, infrastructure, and key entry points

Start with the server and worker source files linked in the table to see actual registrations, dependencies, and startup conditions. [`proto/`](../../proto/) holds protobuf contracts for repository, catalog, knowledge, template, build, launch, Kafka, gateway, and other APIs; contracts alone do not prove a live server exists.

[`docker-compose.yml`](../../docker-compose.yml) configures supporting MongoDB, PostgreSQL, Redis, Temporal and its PostgreSQL/Elasticsearch dependencies, Redpanda, MinIO, BuildKit, routing, and Prometheus, alongside application services and workers. These are configured services, not infrastructure verified running for this document. Container Registry and Health Monitoring remain **frozen capabilities**, accepting no new feature work under the policy in [README.md](../../README.md).

The [Makefile](../../Makefile) defines two useful local entry points:

- `make dev-local` starts core infrastructure and application services in Docker, including the Go Temporal and automation workers; it prints instructions to start the web application separately.
- `make dev-local-full` first runs `dev-local`, then adds MinIO, the registry, BuildKit, build-service, the Azure launch worker, and Prometheus.

The frontend [`dev` script](../../orbit-www/package.json) runs `next dev` through `cross-env` with `NODE_OPTIONS=--no-deprecation`. These commands are orientation references, not commands executed to validate this overview.

### Open questions

- **Which components are deployed in production?** This document describes the checkout and local configuration only; [Compose](../../docker-compose.yml) does not establish live deployment status.
- **What is the intended standalone runtime status of the API catalog and knowledge Go modules?** Their source is confirmed, but their missing entry points and Compose services leave this unresolved. Do not infer that they are operational or deprecated.
- **Where is the DigitalOcean launch worker supplied?** [`launch_workflow.go`](../../temporal-workflows/internal/workflows/launch_workflow.go) accepts `digitalocean` and routes provider activities to `launches_<provider>`. This checkout exposes the Azure worker and its Compose service, but no corresponding DigitalOcean worker was found. Provider routing alone does not establish end-to-end availability.

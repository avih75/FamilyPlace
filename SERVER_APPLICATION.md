# FamilyPlace Server Application

The server application is a Go service that provides the FamilyPlace API and health endpoints.

## Current capabilities

- `GET /` — responsive FamilyPlace welcome page and feature menu
- `GET /health/live` — process liveness
- `GET /health/ready` — database readiness
- `migrate` command — applies the initial database migration

## Runtime configuration

The container reads:

- `FAMILYPLACE_DATABASE_URL`
- `FAMILYPLACE_BASE_URL`
- `FAMILYPLACE_SESSION_SECRET`
- `FAMILYPLACE_ENVIRONMENT`
- `FAMILYPLACE_PORT` — optional, defaults to `8080`

## Container contract

The image:

- Starts the server when run without arguments
- Accepts `migrate` as the first argument
- Runs as a non-root user
- Exposes port `8080`
- Uses PostgreSQL through `FAMILYPLACE_DATABASE_URL`

## Deployment

The `serverApplicationDeploy` GitHub Actions workflow:

1. Runs Go tests and static analysis.
2. Validates the Docker Compose file.
3. Builds and publishes an immutable GHCR image.
4. Deploys to development or production through the matching self-hosted runner.
5. Runs database migrations.
6. Checks the readiness endpoint.
7. Publishes this Markdown file as the production GitHub release description.

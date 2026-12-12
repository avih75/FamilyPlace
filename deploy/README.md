# FamilyPlace Docker Compose Deployment

This directory contains the Docker Compose project used by GitHub Actions for both development and production.

## GitHub environments

Create:

- `development`
- `production`

The `production` environment should require reviewer approval.

## Required environment variables

GitHub environment variables:

- `FAMILYPLACE_PORT`
- `FAMILYPLACE_BASE_URL`

GitHub environment secrets:

- `POSTGRES_PASSWORD`
- `FAMILYPLACE_SESSION_SECRET`
- `GHCR_PASSWORD`
- `GOOGLE_CLIENT_ID`
- `GOOGLE_CLIENT_SECRET`
- `SMTP_HOST`
- `SMTP_PORT`
- `SMTP_USERNAME`
- `SMTP_PASSWORD`
- `SMTP_FROM`

`GHCR_PASSWORD` must be a GitHub credential with `read:packages` permission.

## Runner labels

Development runner:

```text
self-hosted, Windows, X64, development
```

Production runner:

```text
self-hosted, Linux, X64, production
```

The runner must be able to execute `docker compose` and must start automatically after a reboot.

## Application image contract

The repository root must contain a `Dockerfile`.

The application image must:

- Start the server when run without arguments.
- Accept `migrate` as an argument and run database migrations.
- Listen on container port `8080`.
- Expose `GET /health/ready` on port `8080`.
- Read the environment variables declared in `docker-compose.yml`.

The workflow builds an immutable image tagged with the Git commit SHA and deploys that exact tag.

## Compose project

The project creates:

- A separate app container
- A PostgreSQL 18 container
- A dedicated database volume
- A dedicated uploads volume
- A dedicated network

Development and production use separate project names and separate volumes.

## Deployment sequence

1. Build and push the application image to GHCR.
2. Log in to GHCR on the target runner.
3. Pull the application and PostgreSQL images.
4. Run database migrations in a temporary no-restart migration container.
5. Start or update the Compose project.
6. Check `GET /health/ready`.

The deployment scripts create a protected env file in the runner temporary directory. The env file is not committed to the repository.

## Server application pipeline

The `serverApplicationDeploy` workflow:

- Runs Go tests and `go vet`.
- Validates the Compose project.
- Builds and publishes the server image to GHCR.
- Deploys to development or production.
- Runs database migrations.
- Checks `/health/ready`.
- Publishes `SERVER_APPLICATION.md` as GitHub release notes after production deployment.

## Development access

The Linux development deployment keeps the app available on the server at
`http://127.0.0.1:8080` and also binds it to the server's default-route LAN
IPv4 and Tailscale IPv4 addresses on the configured port (8080 by default).
Use the LAN address from another device on the local network, or get the
Tailscale address with `tailscale ip -4` and use it from an authorized device
on the tailnet. Tailscale encrypts traffic between tailnet devices; access is
still subject to the tailnet's access-control policy.

These are explicit interface bindings; the app is not bound to all host
interfaces. The development app is not exposed through Tailscale Funnel or the
public internet.

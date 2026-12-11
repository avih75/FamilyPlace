# FamilyPlace Prerequisites

This file lists the infrastructure and software required before the first deployment.

## 1. Target Machines

### Development Machine

- Windows 11 or newer
- Docker Desktop with WSL2 backend
- Git
- GitHub Actions self-hosted runner
- A local checkout of the FamilyPlace repository
- Optional Tailscale client

### Production Mini PC

- HP EliteDesk 800 G4 Mini
- Ubuntu 26.04
- Intel i5 and Intel UHD Graphics 630
- Git
- Docker Engine and Docker Compose v2
- GitHub Actions self-hosted runner
- Tailscale
- Persistent storage mounted to a stable path

The Kingston storage capacity shown as **3.8 GB** must be verified. If it is 3.8 GB, it is too small for a useful database and container cache. If it is 3.8 TB, it is suitable, but it must still be formatted and mounted correctly.

## 2. Existing Services

The mini PC already has:

- Ubuntu 26.04
- Tailscale
- A web Kubernetes dashboard
- Immich, assuming "Immech" refers to Immich

Before deploying FamilyPlace:

- Confirm whether Immich uses Docker Compose or Kubernetes.
- Confirm that Immich's database and media storage are not on the same filesystem path as FamilyPlace.
- Confirm that FamilyPlace uses a separate Compose project, network, and volumes.

Do not remove or reconfigure existing services during the initial FamilyPlace deployment.

## 3. Required Accounts and Access

- GitHub account with access to the repository
- GitHub Container Registry access
- GitHub Actions permission to create environments
- Tailscale account and a device authorization key
- Optional domain and DNS provider
- Optional email-provider account
- Optional store-provider API accounts for the future shopping comparison phase

## 4. GitHub Configuration

Create two environments:

- `development`
- `production`

For `production`:

- Add required reviewer approval.
- Add production-only secrets.
- Restrict deployment to the `main` branch.

Register two self-hosted runners:

| Machine | Labels |
|---|---|
| Development laptop | `self-hosted`, `Windows`, `X64`, `development` |
| Mini PC | `self-hosted`, `Linux`, `X64`, `production` |

The runner must run as a service and start automatically after a reboot.

For the mini PC, the runner service must be allowed to execute:

- `docker`
- `docker compose`

Use a dedicated GitHub Actions runner account with least privilege. Do not run the runner as root.

## 5. Docker Compose Prerequisites

Install Docker Engine and Docker Compose v2 on the mini PC:

```bash
docker --version
docker compose version
```

Verify that:

- Docker starts automatically after a reboot.
- The runner account can execute Docker commands without using root.
- The runner account can write to the GitHub Actions runner directory.
- The mini PC has at least 4 GB RAM available.
- The mini PC has at least 20 GB free persistent storage.
- The existing Immich workload remains healthy after adding FamilyPlace.

The deployment creates these named volumes automatically:

- `familyplace-production-db`
- `familyplace-production-uploads`

The development laptop uses the same Compose project with the `development` environment and separate development volumes.

## 6. Storage

For a dedicated external storage location, create a mount, for example:

```text
/srv/familyplace
```

The current Compose project uses named Docker volumes for PostgreSQL and uploads. The backup location should be outside the application volume.

Do not store FamilyPlace data under the Immich media directory.

The production database backup must be:

- Created before migrations
- Stored outside the application volume
- Tested by restoring it to a disposable database

## 7. Network and TLS

For local and private remote access:

- Install Tailscale on the mini PC.
- Install Tailscale on each family device.
- Use Tailscale DNS or a private DNS name.
- Use HTTPS for the application.
- Use a trusted certificate or Tailscale certificate provisioning.

Do not forward ports on the home router for the initial deployment.

If a public URL is later required:

- Prefer a private tunnel or reverse proxy.
- Never expose the Kubernetes dashboard publicly.
- Use a separate public-domain certificate and firewall rules.

## 8. Application Prerequisites

The repository will require:

- Go 1.24 or newer
- Node.js 24 LTS or newer
- PostgreSQL 18 or newer
- Docker
- Docker Compose v2
- GitHub Actions workflows
- A database migration tool

The exact versions should be pinned in the repository and CI.

## 9. Pre-Deployment Checklist

- [ ] Confirm exact Kingston drive capacity and mount point.
- [ ] Confirm how Immich is currently deployed.
- [ ] Confirm available CPU, RAM, and disk.
- [ ] Confirm Tailscale access from a phone and desktop.
- [ ] Confirm the GitHub runner is online.
- [ ] Confirm GHCR package permissions.
- [ ] Create development and production GitHub environments.
- [ ] Confirm Docker Compose v2 is available.
- [ ] Confirm named-volume storage is available.
- [ ] Create database backup location.
- [ ] Add required secrets.
- [ ] Verify that existing Immich services remain healthy.

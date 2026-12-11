# Development Self-Hosted Runner Deployment

This document describes the GitHub Actions self-hosted runner installed on the development laptop.

## Repository and runner

- GitHub repository: `https://github.com/avih75/FamilyPlace`
- Runner name: `familyplace-development-laptop`
- Runner location: `C:\actions-runner`
- Operating system: Windows X64
- Runner status: Online

The runner has these labels:

```text
self-hosted
Windows
X64
development
```

The `development` label is used by the deployment workflows to select this laptop.

## Installation process

1. Verified that GitHub authentication was available through Git credential storage.
2. Queried the GitHub API for the repository's runner downloads.
3. Selected the Windows X64 runner package.
4. Downloaded `actions-runner-win-x64-2.338.2.zip`.
5. Extracted the runner to `C:\actions-runner`.
6. Requested a short-lived runner registration token from the GitHub API.
7. Registered the runner with:
   - Repository URL: `https://github.com/avih75/FamilyPlace`
   - Runner name: `familyplace-development-laptop`
   - Label: `development`
   - Work directory: `_work`
8. Started `C:\actions-runner\run.cmd` as a detached process.
9. Verified through the GitHub API that the runner status was `online`.

The registration token was not saved in the repository or in this document.

## Current runtime state

The runner is currently running as a detached process.

It is available to GitHub Actions while that process remains active. It does not currently run as a Windows service, so it will not automatically start after a Windows reboot.

The runner was registered successfully and GitHub reports:

```text
Status = online
Labels = self-hosted, Windows, X64, development
```

## Windows service limitation

The runner was not installed as a Windows service because elevated service configuration was not completed.

To make the runner start automatically after reboot, configure it as a Windows service from an elevated command prompt:

```cmd
cd /d C:\actions-runner
config.cmd --runasservice
```

The service configuration requires an administrator account and a valid Windows account password.

## Docker requirement

The development deployment uses Docker Compose. Docker Desktop is installed on the laptop, but its daemon was not ready during runner setup.

Before running a deployment workflow:

1. Start Docker Desktop.
2. Wait until Docker reports that the engine is running.
3. Verify:

   ```cmd
   docker info
   docker compose version
   ```

The runner can receive GitHub Actions jobs while Docker Desktop is stopped, but the deployment job will fail when it attempts to run `docker compose`.

## GitHub environment configuration

The repository must have a GitHub environment named `development`.

The environment requires:

Variables:

- `FAMILYPLACE_PORT`
- `FAMILYPLACE_BASE_URL`

Secrets:

- `POSTGRES_PASSWORD`
- `FAMILYPLACE_SESSION_SECRET`

The workflow receives `GITHUB_TOKEN` automatically and uses it for GHCR authentication.

## Deployment behavior

When the `serverApplicationDeploy` workflow selects the development runner:

1. GitHub sends the job to `familyplace-development-laptop`.
2. The runner checks out the repository.
3. The runner logs in to GHCR.
4. The runner pulls the immutable application image.
5. The runner runs database migrations in a temporary container.
6. The runner starts the development Compose project.
7. The runner checks `/health/ready`.

The development Compose project uses separate named volumes from production:

```text
familyplace-development-db
familyplace-development-uploads
```

## Security notes

- The runner is a repository self-hosted runner.
- Registration tokens are short-lived and were not persisted.
- GitHub environment secrets are not written to the repository.
- The deployment script writes a protected temporary env file on the runner.
- The runner should not be used for untrusted pull requests.

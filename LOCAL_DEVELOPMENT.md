# Running FamilyPlace Locally for Testing

This guide explains how to run the FamilyPlace server locally with Docker Compose.

The local setup uses a separate database and uploads volume, so it does not use the production database.

## Prerequisites

- Windows 11 or a supported desktop operating system
- Docker Desktop with the Linux engine running
- Docker Compose v2
- Git
- Go 1.24 or newer for source tests

Verify the tools:

```powershell
docker info
docker compose version
go version
```

## 1. Create a local environment file

From the repository root, create `.env.local`.

Do not commit this file.

```dotenv
FAMILYPLACE_IMAGE=familyplace
FAMILYPLACE_IMAGE_TAG=local-test
FAMILYPLACE_ENVIRONMENT=local
FAMILYPLACE_PORT=8080
FAMILYPLACE_BASE_URL=http://127.0.0.1:8080
POSTGRES_PASSWORD=replace-with-a-long-random-password
FAMILYPLACE_SESSION_SECRET=replace-with-a-long-random-session-secret

FAMILYPLACE_GOOGLE_CLIENT_ID=
FAMILYPLACE_GOOGLE_CLIENT_SECRET=

FAMILYPLACE_SMTP_HOST=
FAMILYPLACE_SMTP_PORT=
FAMILYPLACE_SMTP_USERNAME=
FAMILYPLACE_SMTP_PASSWORD=
FAMILYPLACE_SMTP_FROM=
```

Use a different password and session secret from production.

The Google and SMTP values are optional. Without them:

- Google sign-in is unavailable.
- Email invitations are unavailable.
- The admin can still create invitation links and copy the link from the admin page.

## 2. Build the local server image

From the repository root:

```powershell
docker build `
  --build-arg FAMILYPLACE_VERSION=dev `
  --build-arg FAMILYPLACE_COMMIT=local-test `
  -t familyplace:local-test `
  .
```

The Dockerfile builds the Go server and embeds the web pages in the container.

## 3. Start PostgreSQL

```powershell
docker compose `
  --project-name familyplace-local `
  --env-file .env.local `
  -f deploy/docker-compose.yml `
  up -d db
```

Wait until PostgreSQL is healthy:

```powershell
docker compose `
  --project-name familyplace-local `
  --env-file .env.local `
  -f deploy/docker-compose.yml `
  ps db
```

The database status should contain `healthy`.

## 4. Run database migrations

```powershell
docker compose `
  --project-name familyplace-local `
  --env-file .env.local `
  -f deploy/docker-compose.yml `
  run --rm migration
```

The migration command creates:

- Users and sessions
- Local administrator account
- Invitations
- Shopping lists
- Shopping items
- Shopping permissions
- Shopping templates

## 5. Start the server

```powershell
docker compose `
  --project-name familyplace-local `
  --env-file .env.local `
  -f deploy/docker-compose.yml `
  up -d app db
```

Check the containers:

```powershell
docker compose `
  --project-name familyplace-local `
  --env-file .env.local `
  -f deploy/docker-compose.yml `
  ps
```

Open:

```text
http://127.0.0.1:8080
```

## 6. Sign in as the local administrator

Use:

```text
Username: admin
Password: admin
```

The local administrator is seeded by the migration command.

After signing in:

- The welcome page displays **Manage users**.
- Open `/admin/users` to invite or manage users.
- Open `/shopping` to create and manage shopping lists.
- Open `/shopping/templates` to configure products that are automatically added to new lists.

The admin password should be changed in a future account-management update.

## 7. Test the server from source

Run the Go tests:

```powershell
cd server
go test ./...
go vet ./...
go build ./...
```

The tests cover:

- Welcome page rendering
- Adaptive phone/desktop signals
- Version and commit display
- Google OAuth redirect and state validation
- Local admin sign-in
- Admin user-management page
- Invitation signup
- Shopping list index

## 8. Test the application endpoints

Health checks:

```powershell
curl.exe http://127.0.0.1:8080/health/live
curl.exe http://127.0.0.1:8080/health/ready
```

The root page:

```powershell
curl.exe http://127.0.0.1:8080/
```

The current signed-in user:

```powershell
curl.exe http://127.0.0.1:8080/auth/me
```

`/auth/me` returns HTTP 401 when no session cookie is present.

## 9. Test invitation signup

1. Sign in as `admin`.
2. Open `/admin/users`.
3. Enter a family member email and role.
4. Submit **Send invitation**.

When SMTP is not configured:

- The admin page displays the generated invitation URL.
- Open that URL in a browser.
- Complete name, username, password, and phone number.
- The new user is signed in automatically.

## 10. Test shopping lists

Open `/shopping`.

Verify:

- Create a mixed, electric, or beauty list.
- Add a product with quantity, description, brand, and store.
- Review the table fields:
  - Product name
  - Quantity
  - Description
  - Brand
  - Store
  - Added by
  - Date
  - Status
- Change status to new, ordered, deleted, or on hold.
- Duplicate a list.
- Copy selected items to another list.
- Share a list and configure add, delete, and order permissions.
- Configure always-included products under `/shopping/templates`.

## 11. Reset the local database

This removes the local test database and uploads:

```powershell
docker compose `
  --project-name familyplace-local `
  --env-file .env.local `
  -f deploy/docker-compose.yml `
  down --volumes --remove-orphans
```

After resetting, run the migration again before starting the application.

## Troubleshooting

### Docker daemon is not running

Start Docker Desktop and wait until:

```powershell
docker info
```

succeeds.

### Port 8080 is already used

Change `FAMILYPLACE_PORT` in `.env.local`, for example to `8081`, and use:

```text
http://127.0.0.1:8081
```

Update `FAMILYPLACE_BASE_URL` to match the selected port.

### Migration fails

Confirm PostgreSQL is healthy:

```powershell
docker compose `
  --project-name familyplace-local `
  --env-file .env.local `
  -f deploy/docker-compose.yml `
  ps db
```

Then rerun the migration command.

### Local sign-in fails

Confirm:

- The migration completed.
- Username is `admin`.
- Password is `admin`.
- The browser accepted cookies.
- `FAMILYPLACE_SESSION_SECRET` is set.

### Google sign-in is unavailable

Google sign-in is disabled until `FAMILYPLACE_GOOGLE_CLIENT_ID` and `FAMILYPLACE_GOOGLE_CLIENT_SECRET` are configured.

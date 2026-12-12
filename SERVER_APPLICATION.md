# FamilyPlace Server Application

The server application is a Go service that provides the FamilyPlace API and health endpoints.

## Current capabilities

- `GET /` — adaptive FamilyPlace welcome page and feature menu
- `GET /health/live` — process liveness
- `GET /health/ready` — database readiness
- `GET /auth/google` — starts Google sign-in
- `GET /auth/google/callback` — completes Google sign-in
- `GET /auth/logout` — removes the current session
- `GET /auth/me` — returns the current signed-in user
- `GET /signup` — displays an invitation signup page
- `POST /auth/signup` — creates an invited local user
- `GET /admin/users` — displays local user management
- `POST /admin/users/invite` — creates and sends an email invitation
- `GET /shopping` — displays the user's shopping lists
- `GET /shopping/lists/{id}` — displays a shopping list table
- `POST /shopping/lists/{id}/items` — adds a shopping item
- `POST /shopping/lists/{id}/items/{itemId}/status` — updates item status
- `POST /shopping/lists/{id}/duplicate` — duplicates a list
- `POST /shopping/lists/{id}/copy` — copies selected items
- `POST /shopping/lists/{id}/share` — updates member permissions
- `GET /shopping/templates` — displays always-included products
- `POST /shopping/templates` — adds an always-included product
- `migrate` command — applies the initial database migration

## Runtime configuration

The container reads:

- `FAMILYPLACE_DATABASE_URL`
- `FAMILYPLACE_BASE_URL`
- `FAMILYPLACE_SESSION_SECRET`
- `FAMILYPLACE_GOOGLE_CLIENT_ID`
- `FAMILYPLACE_GOOGLE_CLIENT_SECRET`
- `FAMILYPLACE_ENVIRONMENT`
- `FAMILYPLACE_PORT` — optional, defaults to `8080`

The welcome page detects phone or desktop usage from the user-agent, touch capability, and viewport. It uses a single-column touch-friendly layout on phones and a wider multi-column layout on desktops.

The footer displays the semantic application version and the Git commit used to build the container.

Google sign-in creates or updates a database-backed family user and stores a secure, expiring session cookie. The OAuth client secret is used only by the server.

For the complete setup procedure, see [GOOGLE_OAUTH_SETUP.md](./GOOGLE_OAUTH_SETUP.md).

### Google OAuth setup

1. Create a Google OAuth 2.0 Web application in Google Cloud.
2. Configure the OAuth consent screen.
3. Add the development redirect URI:

   ```text
   http://127.0.0.1:8080/auth/google/callback
   ```

4. Add the production redirect URI using the actual HTTPS base URL:

   ```text
   https://<familyplace-host>/auth/google/callback
   ```

5. Store the client ID and client secret in the GitHub environment as:

   ```text
   GOOGLE_CLIENT_ID
   GOOGLE_CLIENT_SECRET
   ```

The server will enable Google sign-in only when both secrets and `FAMILYPLACE_BASE_URL` are configured.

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

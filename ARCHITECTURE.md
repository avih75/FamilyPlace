# FamilyPlace Architecture

## 1. Architecture Goals

- Usable from phones and desktops
- Private by default
- Simple enough for a single-node home server
- Repeatable deployment through GitHub Actions
- Separate development and production data
- Extendable to store-price comparison
- Safe to operate alongside Immich and Kubernetes Dashboard

## 2. Recommended Architecture

```text
Phone / Desktop browser
        |
        | HTTPS
        v
Tailscale / private DNS
        |
        v
Docker Compose project
        |
        +----------------------+
        |                      |
        v                      v
PWA static frontend    Go API server
        |                      |
        |                      v
        |                 PostgreSQL
        |                      |
        |                      v
        |                 Persistent volume
        |
        +--> Browser push notifications

GitHub Actions
        |
        +--> Build/test
        +--> Push image to GHCR
        +--> Deploy to dev runner
        +--> Deploy to prod runner
```

The application is a modular monolith:

- One Go API binary
- One responsive PWA
- One PostgreSQL database
- Independent provider adapters for future integrations

This is preferable to microservices for a family application. It keeps deployment and backups simple while allowing modules to be separated later.

## 3. Components

### 3.1 PWA Frontend

- React or Svelte
- Responsive mobile-first UI
- Installable PWA
- Browser push subscription
- Offline display cache
- Optimistic UI for shopping-list edits
- Realtime updates through Server-Sent Events or WebSockets

The frontend should not contain secrets or provider credentials.

### 3.2 Go API

The API owns:

- Authentication and sessions
- Authorization
- Family membership and roles
- Shopping lists
- Car reservations
- Events
- Notes
- Notifications
- Audit records

Suggested internal packages:

```text
internal/auth
internal/family
internal/shopping
internal/cars
internal/events
internal/notes
internal/notifications
internal/storeproviders
internal/database
```

### 3.3 PostgreSQL

PostgreSQL is recommended because:

- It supports concurrent family edits.
- It provides transactions for reservation conflicts.
- It supports full-text search and JSON fields.
- It is suitable for future notification and provider data.

The database should run in a dedicated Docker Compose service with a named persistent volume.

### 3.4 Notification Service

For the first release, notification delivery can be a worker inside the API binary.

The notification flow is:

```text
Domain change
  -> create notification record
  -> queue delivery job
  -> deliver in-app/browser/email
  -> record delivery status
```

For a larger scale, move the worker to a separate deployment. This is not required for a family.

### 3.5 Store Provider Layer

Store comparison will use provider adapters:

```text
StoreProvider interface
  SearchProducts(...)
  GetPrice(...)
  GetAvailability(...)
  GetDeliveryEstimate(...)
```

Provider implementations should be isolated from the core domain. No provider credentials should be placed in the frontend.

The initial implementation should only use official APIs or documented provider interfaces. Unauthorized scraping must not be used.

## 4. Data Model

Core entities:

- `families`
- `users`
- `family_memberships`
- `shopping_lists`
- `shopping_items`
- `cars`
- `car_reservations`
- `events`
- `event_participants`
- `notes`
- `notifications`
- `notification_preferences`
- `audit_events`

Every family-owned record must include a `family_id`. Authorization must verify family membership on every request.

Car reservations must use database constraints and transactional checks to prevent overlapping reservations.

## 5. Development Deployment

The development laptop uses Docker Compose:

```text
development/
  frontend container
  API container
  PostgreSQL container
  optional Mailpit container
```

The development GitHub Actions job:

1. Runs tests and static analysis.
2. Builds frontend and API images.
3. Pushes an image tagged by commit SHA to GHCR.
4. Runs on the development self-hosted runner.
5. Pulls the image.
6. Runs database migrations.
7. Starts the development Compose stack.
8. Runs a health check.

Development data is isolated from production data.

## 6. Production Deployment

The mini PC uses a separate Docker Compose project:

```text
familyplace-production
  app container
  PostgreSQL container
  familyplace-production-db volume
  familyplace-production-uploads volume
  familyplace-production network
```

The production GitHub Actions job:

1. Requires successful build/test.
2. Requires production environment approval.
3. Runs on the production self-hosted runner.
4. Pulls the immutable image SHA.
5. Pulls the Compose project images.
6. Runs database migration in a temporary app container.
7. Starts the Compose project.
8. Checks the readiness endpoint.
9. Stops the deployment if the health check fails.

Use a GitHub environment named `production` and a runner label `production`.

## 7. Network and Security

- Tailscale provides private device access.
- Tailscale Serve or a reverse proxy terminates HTTPS.
- The application uses secure, HTTP-only session cookies.
- CSRF protection is enabled.
- API authorization uses server-side family membership checks.
- Secrets are provided through the GitHub environment and a protected runner env file.
- The Kubernetes dashboard remains private and is never exposed publicly.
- FamilyPlace is isolated from Immich by a separate Compose project, network, and volumes.

If public access is added later, use a reverse proxy or tunnel and keep the Kubernetes API and dashboard private.

## 8. Storage and Backups

FamilyPlace storage:

- `familyplace-production-db` named volume
- `familyplace-production-uploads` named volume
- Backup location outside the Compose project

Daily production backup:

1. Create a PostgreSQL dump.
2. Encrypt it.
3. Store it on the Kingston drive or another location.
4. Retain daily, weekly, and monthly copies.
5. Test restoration periodically.

The Kingston drive must be mounted at a stable path and must not be shared with Immich.

## 9. Observability

The application should expose:

- `/health/live`
- `/health/ready`
- `/metrics`

Collect:

- API request count and latency
- Database connection count
- Failed authentication attempts
- Notification delivery failures
- Migration status
- Docker container restarts

Do not log passwords, session tokens, API keys, or location data.

## 10. Future Expansion

The architecture allows later additions:

- Separate notification worker
- Redis for caching and queues
- Store-provider integrations
- Object storage for files
- Kubernetes migration
- Public remote access
- Multiple family workspaces

Do not add Redis, message brokers, Kubernetes, or microservices until load or reliability requirements justify them.

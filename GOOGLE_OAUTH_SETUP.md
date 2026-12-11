# Google OAuth Setup for FamilyPlace

This guide explains how to configure Google sign-up/sign-in for FamilyPlace.

The basic Google OAuth 2.0 sign-in flow is free for this family application. A Google Cloud project and OAuth consent screen are required, but the standard OAuth sign-in flow does not require a paid Google Cloud plan.

## 1. Sign in to Google Cloud

1. Open [Google Cloud Console](https://console.cloud.google.com/).
2. Sign in with the Google account that will own the FamilyPlace OAuth application.
3. Select an existing project or create a new project.

Recommended project name:

```text
FamilyPlace
```

The project owner should be a trusted family account or a dedicated account used for the application's administration.

## 2. Configure the OAuth consent screen

1. Open **APIs & Services -> OAuth consent screen**.
2. Choose the user type:
   - **External** for ordinary Google accounts.
   - **Internal** only if the Google Workspace organization supports it.
3. Enter:
   - App name: `FamilyPlace`
   - User support email: the administrator's email
   - Developer contact email: the administrator's email
4. Save the consent screen.

If the app is in **Testing** mode, add the family Google accounts under **Test users**.

For public use, submit the app for Google's verification when required. A private family app may remain in testing while only test users are allowed.

## 3. Create the OAuth 2.0 client

1. Open **APIs & Services -> Credentials**.
2. Select **Create credentials -> OAuth client ID**.
3. Choose **Web application**.
4. Name it:

   ```text
   FamilyPlace Web
   ```

5. Add the authorized redirect URIs.

### Development redirect URI

For the local development laptop:

```text
http://127.0.0.1:8080/auth/google/callback
```

### Production redirect URI

For the production mini PC, replace `<familyplace-host>` with the actual HTTPS host:

```text
https://<familyplace-host>/auth/google/callback
```

Examples:

```text
https://familyplace.example.com/auth/google/callback
https://familyplace.tailnet-name.ts.net/auth/google/callback
```

The redirect URI must match the `FAMILYPLACE_BASE_URL` used by the server exactly.

6. Create the client.
7. Copy:
   - **Client ID**
   - **Client secret**

Do not commit either value to the repository.

## 4. Configure the development GitHub environment

In the GitHub repository, open **Settings -> Environments -> development**.

Add these variables:

| Name | Value |
|---|---|
| `FAMILYPLACE_PORT` | `8080` |
| `FAMILYPLACE_BASE_URL` | `http://127.0.0.1:8080` |

Add these secrets:

| Name | Value |
|---|---|
| `GOOGLE_CLIENT_ID` | Google OAuth client ID |
| `GOOGLE_CLIENT_SECRET` | Google OAuth client secret |
| `POSTGRES_PASSWORD` | Long random database password |
| `FAMILYPLACE_SESSION_SECRET` | Long random session secret |

The GitHub workflow passes these values to the Docker Compose application container.

## 5. Configure the production GitHub environment

Create or configure the GitHub environment named `production`.

Add:

| Name | Value |
|---|---|
| `FAMILYPLACE_PORT` | The production host port, normally `8080` |
| `FAMILYPLACE_BASE_URL` | The full HTTPS FamilyPlace URL |

Add the same secrets as development:

| Name | Value |
|---|---|
| `GOOGLE_CLIENT_ID` | Google OAuth client ID |
| `GOOGLE_CLIENT_SECRET` | Google OAuth client secret |
| `POSTGRES_PASSWORD` | Long random database password |
| `FAMILYPLACE_SESSION_SECRET` | Long random session secret |

Use different database and session secrets for development and production.

## 6. Deploy the server

For development:

1. Open the GitHub repository's **Actions** page.
2. Select `serverApplicationDeploy`.
3. Choose **Run workflow**.
4. Select `development`.
5. Run the workflow.

The workflow:

1. Tests the server.
2. Builds the Docker image.
3. Publishes it to GHCR.
4. Deploys it on the development self-hosted runner.
5. Runs database migrations.
6. Checks `/health/ready`.

## 7. Test Google sign-in

1. Open the FamilyPlace development URL:

   ```text
   http://127.0.0.1:8080
   ```

2. Select **Continue with Google**.
3. Sign in with a Google account.
4. If the OAuth consent screen is in Testing mode, use an account added under **Test users**.
5. Confirm that the page changes to:

   ```text
   Signed in as ...
   ```

6. Confirm that **Sign out** works.

The server stores:

- The Google subject identifier
- The Google email address
- Name
- Profile picture URL
- A secure, expiring session

The Google client secret is never sent to the browser.

## 8. Verify the OAuth API endpoints

The server exposes:

| Endpoint | Purpose |
|---|---|
| `/auth/google` | Starts Google sign-in |
| `/auth/google/callback` | Completes Google sign-in |
| `/auth/logout` | Removes the current session |
| `/auth/me` | Returns the current user as JSON |

Without a valid session:

```text
GET /auth/me
```

returns HTTP 401.

## 9. Troubleshooting

### `redirect_uri_mismatch`

The redirect URI in Google Cloud does not exactly match the server's base URL.

Check:

- Scheme: `http` or `https`
- Host
- Port
- Path: `/auth/google/callback`
- Trailing slash

### Google sign-in is unavailable

The server returns HTTP 503 when the OAuth client ID or client secret is missing.

Confirm:

- `GOOGLE_CLIENT_ID` exists in the GitHub environment.
- `GOOGLE_CLIENT_SECRET` exists in the GitHub environment.
- The workflow was rerun after the secrets were added.
- `FAMILYPLACE_BASE_URL` is set.

### Access denied or unverified app

If the OAuth consent screen is in Testing mode:

- Add the account under **Test users**.
- Confirm the account is allowed to use the app.

If Google displays an unverified-app warning, it is expected while the app remains in Testing mode.

### Session is lost after refresh

Check:

- `FAMILYPLACE_SESSION_SECRET` is configured.
- The browser accepts cookies.
- The production URL uses HTTPS.
- The base URL is the same URL used in the browser.

## 10. Security notes

- Never commit Google client secrets.
- Use GitHub environment secrets.
- Use different development and production secrets.
- Use HTTPS for production.
- Keep OAuth consent-screen test users limited.
- Review Google account access before publishing the app.

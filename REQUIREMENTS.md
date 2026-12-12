# FamilyPlace Requirements

## 1. Purpose

FamilyPlace is a private family application for managing shared household matters from phones and desktop browsers.

The initial scope is:

- Shopping lists
- Car reservations
- Family events
- Shared notes
- Notifications
- A future shopping assistant that compares nearby and online stores

The application is intended for a single family initially. It must be usable from the local network and optionally through a private remote connection.

## 2. Users and Roles

The system will have one or more family workspaces.

Each user must be able to:

- Sign in securely
- View the family workspace
- Create, edit, and complete items
- See who created or changed an item
- Receive notifications for relevant changes
- Configure personal notification preferences

Roles:

- **Owner:** Manages family settings, users, and permissions.
- **Adult:** Can create and change all shared items.
- **Child:** Can manage shopping and notes but cannot change administrative settings.
- **Guest:** Read-only or limited access, configured by the owner.

The owner must be able to invite or remove users and assign roles.

## 3. Functional Requirements

### 3.1 Authentication and Family Management

- Users can authenticate with a local username/password account.
- Google OAuth is supported when Google credentials are configured.
- The initial local administrator is `admin`.
- Passwords must be stored only as strong hashes.
- A user may belong to more than one family workspace.
- A family owner can invite users.
- Invitation links must expire.
- Sessions must expire and support logout from all devices.
- The application must support MFA as a future or optional requirement.
- An administrator can invite a user by email.
- An invitation expires after seven days.
- An invited user must provide name, username, password, and phone number.
- An invited user can sign in after accepting the invitation.

### 3.2 Shopping Lists

- Create multiple named shopping lists.
- Add, edit, remove, reorder, and complete items.
- Assign quantities and units.
- Mark an item as urgent.
- Add a category and optional note.
- Assign a list type: electric, beauty, or mixed.
- Create a list from products configured as always included for that list type.
- Share a list with selected users.
- Configure per-user permissions for add, delete, and order.
- An administrator can perform every list action.
- Display product name, quantity, description, brand, store, added-by user, date, and status.
- Support statuses: new, ordered, deleted, and on hold.
- Copy selected products to another list.
- Duplicate a list and its products.
- Add an item to a list by text input or voice-to-text where the browser supports it.
- Show who added or completed an item.
- Allow one or more users to edit a list concurrently.
- Allow a list to be shared with all family users or selected users.
- Provide an archive of completed lists.
- Support an optional store/location for each list.

### 3.3 Car Reservations

- Create a car resource, including name and optional description.
- Reserve a car for a date and time range.
- Prevent overlapping reservations.
- Allow an optional destination, purpose, driver, and notes.
- Display reservations in calendar and list views.
- Allow users to edit or cancel reservations.
- Notify affected users when a reservation is created, changed, or canceled.

### 3.4 Events

- Create family events with title, date, time, location, and notes.
- Support all-day events.
- Support recurring events.
- Allow event reminders.
- Show events in calendar and list views.
- Allow participants to confirm attendance.
- Notify participants of changes or cancellations.

### 3.5 Notes

- Create shared notes and personal notes.
- Support headings, lists, checkboxes, and links.
- Allow a note to be pinned.
- Show edit history for important shared notes.
- Allow an owner to archive notes.

### 3.6 Notifications

- In-app notification center.
- Browser push notifications.
- Optional email notifications.
- Per-user notification preferences.
- Quiet hours.
- Immediate notification for important changes.
- Daily or weekly summary option.
- Notification delivery must be retryable and observable.

### 3.7 Shopping Store Comparison — Future Phase

The shopping module must be designed so store comparison can be added later.

- The family can configure a search radius in kilometers.
- The system can use the user's location only when permission is granted.
- The system searches nearby physical stores and configured online stores.
- The system compares prices, delivery cost, availability, and estimated delivery time.
- The system identifies the cheapest practical option.
- The system does not use unauthorized scraping.
- Store integrations use official APIs or documented affiliate/provider interfaces.
- A provider can be enabled or disabled by the owner.
- Search results show source, timestamp, and provider limitations.
- The system must clearly state when a price is estimated or not verified.

## 4. Non-Functional Requirements

- Responsive UI for modern mobile and desktop browsers.
- Installable PWA.
- Secure by default.
- HTTPS for every deployment.
- Database backups and tested restore procedure.
- Database migrations must be reversible where practical.
- Deployment must be repeatable through GitHub Actions.
- Production data must not be shared with development.
- Application logs must not contain passwords or tokens.
- The application must remain usable if notification delivery is unavailable.
- Target: 99% availability for the home server, excluding planned maintenance.
- Target: page load in less than 2 seconds on the local network.
- Target: support at least 10 concurrent family users.
- Data must be retained according to family configuration.
- Data export must be available for account or family deletion.

## 5. Security and Privacy

- HTTPS with trusted certificates.
- CSRF protection and secure cookies.
- Role-based authorization on every API operation.
- Input validation on the server.
- Rate limiting for authentication and public endpoints.
- Secrets stored in GitHub Actions environments and protected runner env files.
- Secrets must not be committed to Git.
- Database backups must be encrypted when stored outside the mini PC.
- Location data must be optional and deleted when no longer needed.
- Store-provider credentials must be scoped to the minimum required permissions.

## 6. Acceptance Criteria for the First Release

- A family owner can create a family and invite users.
- Users can sign in on mobile and desktop.
- Two users can edit the same shopping list and see changes without refreshing.
- A car reservation cannot overlap another reservation for the same car.
- Events and notes can be created and viewed by authorized users.
- A notification is delivered in-app and optionally through browser push.
- The application is deployable to the development machine and mini PC by GitHub Actions.
- Production database data survives application redeployment.
- The development environment does not use production data.
- The application is accessible through Tailscale without exposing router ports.

## 7. Open Decisions

- Google OAuth client configuration and verified redirect domains.
- Whether remote access is limited to Tailscale or also uses a public tunnel.
- Whether the family wants email notifications.
- Which store APIs are available in the family's country.
- The exact storage capacity and device name of the Kingston drive.

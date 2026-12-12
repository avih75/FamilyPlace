# FamilyPlace Application

## 1. Product Summary

FamilyPlace is a private family application that centralizes shared household management.

It is designed for:

- Phones
- Desktop browsers
- A family using one shared server
- Local-network use with private remote access through Tailscale

The application should feel like one product rather than separate tools. Users should be able to move between shopping, cars, events, and notes without changing applications.

## 2. Primary User Journey

1. A family owner creates a family workspace.
2. The owner invites family members.
3. Each user signs in on a phone or desktop.
4. The user sees a dashboard with:
   - Shopping items requiring attention
   - Upcoming car reservations
   - Upcoming events
   - Pinned notes
   - Recent notifications
5. The user opens the relevant module and makes a change.
6. Other family members see the change immediately.
7. Relevant users receive an in-app or browser notification.

## 3. Application Modules

### 3.1 Dashboard

- Today's and tomorrow's events
- Upcoming car reservations
- Active shopping lists
- Pinned notes
- Recent notifications
- Quick actions for adding an item, event, reservation, or note

### 3.2 Shopping

- Multiple shopping lists
- List types: grocery, supermarket, household, electronics, beauty, mixed, or other
- Item quantity, unit, category, urgency, and note
- Product name, quantity, description, brand, and store
- Added-by user and date
- Status: new, ordered, deleted, or on hold
- Copy selected products to another list
- Duplicate a list
- Always-included products for each list type
- Per-user add, delete, and order permissions
- Check/uncheck behavior
- Real-time updates
- Completed-item archive
- Optional store and location
- Future comparison of nearby and online stores

The shopping list is displayed as a table on desktop and adapts to touch-friendly cards or stacked rows on phones.

The shopping UI should optimize for fast mobile entry:

- Large tap targets
- One-handed use
- Fast text entry
- Voice input where available
- Minimal confirmation dialogs

### 3.3 Car Reservations

- Family car list
- Calendar view
- Reservation list
- Conflict prevention
- Driver, destination, purpose, and notes
- Notification for changes

The reservation screen should make it easy to answer:

- Which car is available?
- When is it available?
- Who has it?
- Where is it going?

### 3.4 Events

- Calendar and list views
- All-day and timed events
- Recurring events
- Reminders
- Attendance confirmation
- Location and notes

### 3.5 Notes

- Shared and personal notes
- Checklists
- Pinned notes
- Search
- Optional edit history
- Archive

### 3.6 Notifications

- In-app notification center
- Browser push
- Optional email
- Per-user preferences
- Quiet hours
- Daily summary

Notifications should be concise and actionable. For example:

> "Dana changed the shopping list: 2 items added."

The notification should link directly to the relevant item or list.

### 3.7 Family Administration

- Family name and settings
- Invite users
- Assign roles
- Remove users
- Configure notification defaults
- Configure search radius for future store comparison
- Configure enabled store providers

## 4. User Roles

| Role | Shopping | Cars | Events | Notes | Family Admin |
|---|---|---|---|---|---|
| Owner | Full | Full | Full | Full | Full |
| Adult | Full | Full | Full | Full | No |
| Child | Create/edit | View or limited | Create/edit | Create/edit | No |
| Guest | Configurable | Configurable | View | View | No |

The exact child permissions should be configurable by the owner.

## 5. Store Comparison — Future Feature

The future store-comparison feature will:

1. Read the selected shopping items.
2. Use the configured search radius.
3. Use the user's location only with permission.
4. Query enabled nearby-store and online-store providers.
5. Compare:
   - Item price
   - Availability
   - Delivery cost
   - Delivery time
   - Travel distance
   - Store opening status
6. Rank options by total practical cost and convenience.
7. Show the source and freshness of each price.

The first provider integration should be chosen only after verifying official API access in the family's country.

The application must not claim an item is cheapest unless the provider coverage and data freshness are sufficient.

## 6. UX Principles

- Mobile-first and responsive
- English and Hebrew UI with a persistent language switch; Hebrew uses right-to-left layout
- Fast entry with few taps
- Clear ownership and recent changes
- Immediate feedback
- No destructive action without confirmation
- Accessible keyboard and screen-reader behavior
- Clear offline and connection-error messages
- No hidden costs or hidden provider limitations

## 7. MVP Plan

### Phase 1 — Foundation

- Authentication
- Family users and roles
- PWA shell
- PostgreSQL
- GitHub Actions deployment
- Development and production environments

### Phase 2 — Core Family Features

- Shopping lists
- Car reservations
- Events
- Notes
- In-app notifications

### Phase 3 — Notification Expansion

- Browser push
- Email
- Quiet hours
- Daily summaries

### Phase 4 — Shopping Intelligence

- Store provider interface
- Location permission
- Configurable search radius
- Nearby store comparison
- Online store comparison
- Practical cheapest-option ranking

### Phase 5 — Polish

- Offline behavior
- Import/export
- Audit history
- Additional family settings
- Optional public access

## 8. Success Measures

- Family users can add a shopping item in less than 10 seconds.
- Changes appear on another device within 2 seconds on the local network.
- A car reservation conflict is prevented every time.
- Production deployment is repeatable and rollback-capable.
- No family data is shared with development.
- The application remains available when notification providers fail.
- Store comparisons clearly identify the source and date of prices.

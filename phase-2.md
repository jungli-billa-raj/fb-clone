# phase2.md

## 🧠 Goal

Extend the mini social backend into a **more complete, production-like system**.

Continue strict **TDD workflow**:

> Tests define behavior. Code satisfies tests.

---

## 🔴 GLOBAL RULE (REMINDER)

After ANY change:

```bash
go test ./...
```

If anything fails → STOP and fix.

---

# 🔔 PHASE 7 — Notifications

## Features

* Notify users when:

  * Someone follows them
  * Someone likes their post

## API

* `GET /notifications`

## DB Schema

```sql
CREATE TABLE notifications (
    id SERIAL PRIMARY KEY,
    user_id INT REFERENCES users(id) ON DELETE CASCADE,
    type TEXT NOT NULL,
    reference_id INT,
    is_read BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

## Tests

* [ ] Notification created on follow
* [ ] Notification created on like
* [ ] User can fetch notifications
* [ ] Notifications are user-specific
* [ ] Sorted by latest

---

# 🖼️ PHASE 8 — Media Uploads

## Features

* Upload images for posts

## API

* `POST /upload`
* `POST /posts` (now accepts image URL)

## Approach

* Store file locally (initially)
* Return file URL
* Save URL in posts table

## Tests

* [ ] Can upload file
* [ ] File saved correctly
* [ ] URL returned
* [ ] Post can include image

---

# ⚡ PHASE 9 — Real-time (Basic)

## Features

* Real-time notifications

## Approach

* Use WebSockets OR Server-Sent Events (SSE)

## Tests

* [ ] Client receives notification event
* [ ] Event triggered on like/follow

---

# 🔐 PHASE 10 — Authentication (Proper)

## Features

* Secure authentication

## Additions

* JWT tokens
* Middleware to protect routes

## API

* `POST /login` → returns token

## Tests

* [ ] Password is hashed
* [ ] Token returned on login
* [ ] Protected routes reject unauthorized users
* [ ] Valid token allows access

---

# 📄 PHASE 11 — Pagination

## Features

* Avoid loading everything

## API

* `GET /posts?page=1&limit=10`
* `GET /feed?page=1&limit=10`

## Tests

* [ ] Returns limited results
* [ ] Pagination consistent
* [ ] No duplicates across pages

---

# ⚡ PHASE 12 — Caching (Intro)

## Features

* Speed up feed

## Approach

* Use Redis (optional initially)
* Cache feed results

## Tests

* [ ] Cached data returned
* [ ] Cache invalidates on new post

---

# ⏳ PHASE 13 — Background Jobs

## Features

* Async processing

## Use Cases

* Sending notifications
* Heavy processing

## Approach

* Simple worker queue (in-memory or Redis)

## Tests

* [ ] Job gets queued
* [ ] Job processed correctly
* [ ] Does not block API

---

# 🚨 PHASE 14 — Rate Limiting

## Features

* Prevent abuse

## Rules

* Limit requests per user/IP

## Tests

* [ ] Excess requests blocked
* [ ] Valid requests allowed

---

# 📊 PHASE 15 — Logging

## Features

* Track system activity

## Requirements

* Log requests
* Log errors

## Tests

* [ ] Logs generated for requests
* [ ] Errors logged

---

# 🧪 PHASE 16 — Integration Testing

## Features

* Full system testing

## Examples

* Signup → Login → Post → Feed
* Follow → Feed update

## Tests

* [ ] Full user flow works
* [ ] Multiple components interact correctly

---

# 🚀 PHASE 17 — Deployment

## Features

* Run in production-like environment

## Tasks

* [ ] Environment variables
* [ ] Build binary
* [ ] Run server
* [ ] Connect remote DB

## Tests

* [ ] App starts successfully
* [ ] Endpoints accessible

---

# 🧱 STRUCTURE (STAYS SAME)

```text
/cmd
/handlers
/services
/repository
/models
/tests
```

---

# ⚠️ CRUCIAL ADDITIONS (IMPORTANT)

## 1. Idempotency

* Same request should not create duplicates

---

## 2. Data Integrity

* Foreign keys enforced
* No orphan data

---

## 3. Time Handling

* Use consistent timezone (UTC)

---

## 4. Config Management

* No hardcoded values
* Use env variables

---

## 5. Observability (basic)

* Logs + metrics (future)

---

# 🔥 FINAL RULE

> System is only as good as its tests

---

# 🧠 SYSTEM EVOLUTION (FINAL FORM)

1. Core backend (phase1)
2. Interaction + engagement
3. Real-time system
4. Secure system
5. Scalable system

---

# ✅ DONE CRITERIA

* All tests pass (`go test ./...`)
* No regressions
* System behaves consistently

---



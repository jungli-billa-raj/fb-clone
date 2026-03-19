# phase1.md

## 🧠 Goal

Build a **mini social backend** (Facebook-like) using Go with a strong focus on **Test Driven Development (TDD)**.

> Core principle:
> **Tests define progress. Code just satisfies tests.**

---

## ⚙️ Tech Assumptions

* Language: Go
* DB: PostgreSQL
* API: REST
* Testing: Go testing (`testing` package)
* JSON-based APIs

---

## 🔴 TDD RULES (STRICT)

1. **Write test BEFORE implementation**
2. Run test → it should FAIL
3. Write minimal code to PASS
4. Refactor if needed
5. Never break existing tests

---

## 🧪 Why TDD (Important)

* Tracks progress automatically
* Prevents regressions (LLM hallucinations caught early)
* Tests = documentation of system behavior
* Easier to understand than codebase

---

# 🧾 PHASE 0 — Setup

## Features

* Basic server
* Health check
* DB connection

## Tasks

* [ ] Initialize Go module
* [ ] Setup HTTP server
* [ ] Create `GET /ping`
* [ ] Connect PostgreSQL

## Tests

* [ ] `/ping` returns 200
* [ ] DB connection succeeds

---

# 👤 PHASE 1 — Users

## Features

* Signup
* Login (basic)

## API

* `POST /signup`
* `POST /login`

## DB Schema

```sql
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    email TEXT UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

## Tests

* [ ] Can create user
* [ ] Duplicate email fails
* [ ] Login with correct credentials succeeds
* [ ] Login with wrong password fails

---

# 📝 PHASE 2 — Posts

## Features

* Create post
* List posts

## API

* `POST /posts`
* `GET /posts`

## DB Schema

```sql
CREATE TABLE posts (
    id SERIAL PRIMARY KEY,
    user_id INT REFERENCES users(id) ON DELETE CASCADE,
    content TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

## Tests

* [ ] User can create post
* [ ] Post linked to user
* [ ] Can fetch posts
* [ ] Posts sorted by latest

---

# 👥 PHASE 3 — Follow System

## Features

* Follow / Unfollow users

## API

* `POST /follow`
* `POST /unfollow`

## DB Schema

```sql
CREATE TABLE follows (
    follower_id INT REFERENCES users(id) ON DELETE CASCADE,
    following_id INT REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (follower_id, following_id)
);
```

## Tests

* [x] User can follow another user
* [x] Cannot follow same user twice
* [x] Can unfollow
* [x] Follow relation stored correctly

---

# 🧠 PHASE 4 — Feed

## Features

* Personalized feed

## API

* `GET /feed`

## Logic

* Get users I follow
* Fetch their posts
* Sort by latest

## Tests

* [x] Feed shows posts from followed users
* [x] Does NOT show non-followed users
* [x] Sorted correctly

---

# ❤️ PHASE 5 — Likes

## Features

* Like / Unlike posts

## API

* `POST /like`
* `POST /unlike`

## DB Schema

```sql
CREATE TABLE likes (
    user_id INT REFERENCES users(id) ON DELETE CASCADE,
    post_id INT REFERENCES posts(id) ON DELETE CASCADE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, post_id)
);
```

## Tests

* [x] User can like post
* [x] Cannot like twice
* [x] Can unlike
* [x] Like count correct

---

# 💬 PHASE 6 — Comments

## Features

* Comment on posts

## API

* `POST /comments`
* `GET /posts/:id/comments`

## DB Schema

```sql
CREATE TABLE comments (
    id SERIAL PRIMARY KEY,
    user_id INT REFERENCES users(id) ON DELETE CASCADE,
    post_id INT REFERENCES posts(id) ON DELETE CASCADE,
    content TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

## Tests

* [x] User can comment
* [x] Comment linked to post
* [x] Fetch comments for post
* [x] Ordered by time

---

# 🧱 PROJECT STRUCTURE (KEEP IT SIMPLE)

```
/cmd        → main entry
/handlers   → HTTP layer
/services   → business logic
/repository → DB layer
/models     → structs
/tests      → test files
```

---

# 🔑 REPOSITORY PATTERN (LIGHT VERSION)

Each entity:

* `user_repository.go`
* `post_repository.go`

Functions like:

* `CreateUser`
* `GetUserByEmail`
* `CreatePost`

> No interfaces unless needed

---

# ⚠️ IMPORTANT (CRUCIAL BUT NOT DISCUSSED)

## 1. Password Hashing

* Use bcrypt
* NEVER store plain passwords

---

## 2. Input Validation

* Empty fields should fail
* Invalid email format rejected

---

## 3. Error Handling

* Return proper HTTP codes
* Never expose raw DB errors

---

## 4. Migrations

* Use migration tool OR versioned SQL files
* Never manually edit production DB

---

## 5. Seed Data (for testing)

* Create test users/posts automatically
* Makes tests reliable

---

## 6. Test Isolation

* Each test should:

  * Use clean DB OR transactions
  * Not depend on other tests

---

## 7. Deterministic Tests

* No randomness
* No dependency on time (mock if needed)

---

# 🔥 FINAL RULE

> If a feature has no test → it does NOT exist

---

# 🧠 SYSTEM EVOLUTION (WHAT YOU'RE BUILDING)

1. Users
2. Content (posts)
3. Relationships (follow)
4. Feed
5. Interaction (likes/comments)

---

# ✅ DONE CRITERIA

You are done when:

* All tests pass
* APIs work via curl/Postman
* No broken previous features

---

**Next Step (future):**
Auth (JWT), Notifications, Media, Real-time

---

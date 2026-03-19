# general_instructions.md

## 🧠 Core Philosophy

You are building a backend system using **Go 1.19.8** with a strict focus on:

> **Test Driven Development (TDD) + Incremental Progress**

The goal is NOT to write perfect code.
The goal is to build a **working, test-backed system step by step**.

---

## ⚙️ Environment

* Language: Go 1.19.8
* Database: PostgreSQL
* API Style: REST (JSON)
* Testing: Go built-in `testing` package

---

## 🔴 TDD RULES (NON-NEGOTIABLE)

For EVERY feature:

1. Write a test first
2. Run tests → they MUST fail
3. Implement minimal code to pass
4. Run ALL tests again
5. Refactor if needed (tests must still pass)

---

## 🧪 GLOBAL TEST RULE (VERY IMPORTANT)

> Every time:
>
> * A new test is added
> * A new feature is implemented

You MUST run:

```bash id="yco8se"
go test ./...
```

### Human explanation:

Run all tests in all folders recursively to ensure nothing broke.

---

## 🚫 NEVER DO THIS

* ❌ Do NOT run only one test file
* ❌ Do NOT skip tests to “move fast”
* ❌ Do NOT write code without tests
* ❌ Do NOT ignore failing tests

---

## ✅ ALWAYS DO THIS

* ✅ Run full test suite every time
* ✅ Fix broken tests immediately
* ✅ Keep tests passing at all times

---

## 🧱 PROJECT STRUCTURE (MANDATORY)

```id="5nbfs5"
/cmd
/handlers
/services
/repository
/models
/tests
```

---

## 🔁 DEVELOPMENT LOOP

For each feature:

1. Understand requirement
2. Write failing test
3. Implement feature
4. Run ALL tests
5. Ensure everything passes
6. Move to next feature

---

## 🧪 TEST DESIGN RULES

* Each test should test ONE behavior
* Tests should be deterministic (no randomness)
* Tests should not depend on each other
* Use clean DB state (reset or transactions)

---

## 🗄️ DATABASE RULES

* Use PostgreSQL
* Use proper schema (from phase1.md)
* Use migrations (versioned SQL files)
* Never modify DB manually in production

---

## 🔐 SECURITY BASICS

* Always hash passwords (bcrypt)
* Validate inputs
* Never expose internal errors

---

## ⚡ CODE RULES

* Keep functions small
* Avoid unnecessary abstractions
* Use repository layer for DB access
* Keep business logic in services

---

## 🧠 MINDSET

* You are NOT building a “perfect architecture”
* You ARE building a **working system with safety (tests)**

---

## 🔥 GOLDEN RULE

> If all tests pass → you can move forward
> If any test fails → you STOP and fix it

---

## 🚀 SUCCESS CRITERIA

* All tests pass
* Features behave as expected
* No regression after adding new features

---

## 🧩 FINAL NOTE

Tests are your:

* Progress tracker
* Safety net
* Debugging tool

> Trust tests more than your intuition.

---

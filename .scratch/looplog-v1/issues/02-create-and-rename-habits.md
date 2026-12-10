# 02: Create and rename habits

**Status:** ready-for-agent  
**Category:** enhancement  
**Blocked by:** 01 — Run Looplog locally and sign in.

## What to build

Create and rename several habits from the private dashboard. See a separate 12-week habit calendar for each one.

## Acceptance criteria

- [ ] The signed-in owner can create multiple named habits and see all of them after reloading the dashboard.
- [ ] Each habit has a 12-week calendar showing the latest window. Day squares identify their dates, and an empty calendar communicates that its eligible days are Unlogged.
- [ ] A habit’s start date is the date it was created in the configured home timezone, initially Europe/Warsaw. Renaming a habit keeps its identity and start date.
- [ ] Laravel Go validation and a small SQLite-backed habit repository support creation, listing, and renaming. Reads and writes are scoped to the signed-in account.
- [ ] Laravel HTTP tests with isolated SQLite cover creating, listing, and renaming habits, and reject reads or writes for a different account’s habit.

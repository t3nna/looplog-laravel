# 03: Record and edit daily entries

**Status:** ready-for-agent  
**Category:** enhancement  
**Blocked by:** 02 — Create and rename habits.

## What to build

Open an eligible day in any habit calendar to see and edit its daily status and optional note. The calendar reflects the saved results, and the same entry remains available after replacing the app container.

## Acceptance criteria

- [ ] An eligible day opens an editor showing the habit, date, current daily status, and saved daily note. Users can select Done or Didn’t do it, return the status to Unlogged, and add, edit, or remove a note independently.
- [ ] Done days are green. Didn’t do it and Unlogged are visibly distinct, including for a note-only day. Each square has an accessible date and status label.
- [ ] The repository stores at most one daily entry per habit and local calendar date, enforced by the database. Retried saves preserve a single entry, and updating either field alone preserves the other. Entries remain attached when a habit is renamed.
- [ ] A user can edit today or backfill to the habit start date, inclusive. Future and pre-start squares are read-only and the server rejects writes to those dates or another account’s habit. Today follows the configured home timezone and saved dates stay fixed across timezone changes.
- [ ] Laravel HTTP tests with isolated SQLite cover multiple habits, state and note combinations, clearing either field, reloading saved data, date boundaries, and a timezone boundary.
- [ ] A Docker Compose smoke check with a fresh test volume builds and starts the app, runs migrations, provisions a test account, signs in, and saves an entry with a note. Replacing the container while keeping the volume preserves the account and entry.

# 06: Archive a habit and review its history

**Status:** ready-for-agent  
**Category:** enhancement  
**Blocked by:** 05 — Browse earlier calendar windows.

## What to build

Archive a habit when it no longer belongs on the dashboard. Open a separate read-only view to revisit its calendars and notes, including earlier windows.

## Acceptance criteria

- [ ] Archiving removes the habit from the active dashboard and adds it to the separate archive. Its name, start date, and recorded entries are preserved.
- [ ] The account owner can browse an archived habit’s recent and earlier 12-week windows and open saved statuses and notes in a read-only view.
- [ ] The server rejects edits to an archived habit or its entries, including a submission from a day editor opened before the habit was archived.
- [ ] Laravel HTTP tests with isolated SQLite cover archiving, preservation of earlier entries, read-only history, and rejected writes after archiving.

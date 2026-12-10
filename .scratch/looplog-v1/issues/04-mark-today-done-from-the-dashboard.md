# 04: Mark today done from the dashboard

**Status:** ready-for-agent  
**Category:** enhancement  
**Blocked by:** 03 — Record and edit daily entries.

## What to build

Mark today Done for an individual habit directly from the dashboard and preserve any note already written for that day.

## Acceptance criteria

- [ ] Each active habit offers a Mark today done action. One submission marks its current home-timezone date Done and shows the updated square on the dashboard.
- [ ] The action creates an entry when needed or updates the existing status. It preserves any existing note and leaves other dates and habits unchanged.
- [ ] Repeating the action converges on one Done entry and uses the same ownership and date eligibility rules as the day editor.
- [ ] Laravel HTTP tests with isolated SQLite cover quick check-in with an existing note, repeated submissions, and an unaffected second habit.

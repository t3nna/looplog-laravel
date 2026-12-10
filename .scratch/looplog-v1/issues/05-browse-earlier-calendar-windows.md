# 05: Browse earlier calendar windows

**Status:** ready-for-agent  
**Category:** enhancement  
**Blocked by:** 03 — Record and edit daily entries.

## What to build

Move through earlier 12-week windows for a habit to review or correct eligible daily entries beyond the default dashboard view.

## Acceptance criteria

- [ ] Each habit calendar defaults to the latest 12-week window. Navigation opens preceding windows and can return toward the latest window.
- [ ] Adjacent windows have no gaps or duplicate dates, including across month, year, and daylight saving boundaries.
- [ ] Earlier windows show the correct daily statuses and open saved notes for the selected habit. Eligible historical dates use the existing editor and display corrections when revisited.
- [ ] Laravel HTTP tests with isolated SQLite verify the default window, adjacent windows, and viewing and editing an older entry.

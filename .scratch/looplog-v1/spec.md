# Looplog v1 habit tracker

Status: ready-for-agent  
Category: enhancement

## Problem Statement

I want one private place to track habits such as reading, exercise, and skateboarding. I want to see how each habit is going at a glance and open an individual day to record what I did or write a note. My history should survive app restarts and rebuilds. I also want to use this project to learn the official Laravel Go framework and its documented conventions with a small dependency footprint.

## Solution

Looplog is a private, single-account web app that runs locally on a Mac with Docker Compose. Its home screen shows a calendar of small day squares for every active habit, with green squares for completed days and distinct appearances for missed and unlogged days. The default window shows the latest 12 weeks. Each habit calendar can show earlier windows.

A day square opens that habit’s status and note. A shortcut marks today done while keeping any existing note. Retiring a habit moves it into a read-only archive where its history is still available. SQLite stores the account, habits, and daily entries on a persistent Docker volume.

## User Stories

1. As the account owner, I want to run Looplog locally with Docker Compose, so that I can use a consistent setup on my Mac.
2. As the account owner, I want the app to listen only on my machine, so that my dashboard stays private on a shared network.
3. As the account owner, I want a local setup command that asks me for my password privately, so that I can create my account without exposing credentials in command history.
4. As the account owner, I want to sign in with my password, so that my notes and habit history are available only to me.
5. As the account owner, I want to sign out from the app, so that someone using the same browser afterward cannot open my dashboard.
6. As the account owner, I want the app to prompt me to sign in again when my login expires, so that I know how to regain access.
7. As a habit tracker, I want to create several named habits, so that I can track reading, exercise, and skateboarding independently.
8. As a habit tracker, I want to rename a habit, so that its label can change while its history stays attached.
9. As a habit tracker, I want a calendar for each active habit on the home screen, so that I can see recent progress across my habits in one place.
10. As a habit tracker, I want each calendar to open on the latest 12 weeks, so that recent progress is visible as soon as I sign in.
11. As a habit tracker, I want to browse earlier 12-week windows for a habit, so that I can revisit days outside the default dashboard view.
12. As a habit tracker, I want completed days to appear green, so that I can scan my progress quickly.
13. As a habit tracker, I want missed days to look different from unlogged days, so that I can tell an explicit miss from a forgotten check-in.
14. As a habit tracker, I want each day square to identify its date and status, so that I can choose the right day even when I cannot distinguish the colors.
15. As a habit tracker, I want to open a day square, so that I can see the habit, date, current status, and saved note together.
16. As a habit tracker, I want to record Done or Didn’t do it for an eligible day, so that the calendar reflects what happened.
17. As a habit tracker, I want to clear a day’s status, so that I can return it to Unlogged while keeping any note.
18. As a habit tracker, I want to write an optional note on an unlogged or missed day, so that I can keep context regardless of completion.
19. As a habit tracker, I want to edit or remove a note, so that I can correct my journal while preserving the status.
20. As a habit tracker, I want a Mark today done button for each active habit, so that I can check in from the dashboard in one action.
21. As a habit tracker, I want a quick check-in to preserve my existing note, so that I can finish the habit after writing about it earlier in the day.
22. As a habit tracker, I want to backfill or correct entries on past eligible dates, so that I can catch up after missing a check-in.
23. As a habit tracker, I want future dates and dates before a habit started to be read-only, so that I can see which days are outside its tracking period.
24. As a habit tracker, I want today to follow my home timezone, so that checking in around midnight uses the date I expect.
25. As a habit tracker, I want saved entries to stay on their original dates if my home timezone changes, so that earlier calendar history stays accurate.
26. As a habit tracker, I want to archive a habit I stop tracking, so that my dashboard shows the habits I still follow.
27. As a habit tracker, I want a separate read-only view for archived habits, so that I can revisit their calendars and notes.
28. As a habit tracker, I want my entries and notes to survive a restart or rebuild, so that I can rely on Looplog as a long-term record.
29. As a developer learning Laravel Go, I want the app to use the latest official beta and its documented conventions, so that the project teaches me the framework I set out to learn.
30. As a developer learning Laravel Go, I want a small repository for habit data backed by the framework’s database facilities, so that I can practice Go’s repository pattern at a concrete persistence boundary.
31. As a developer learning Laravel Go, I want a Go-based stack with few direct dependencies, so that I can understand, build, and run the project without a separate frontend build.

## Implementation Decisions

- Start from the latest tagged release of the official Laravel Go starter available at implementation time. The release verified during design was v0.3.0. Use its matching Go framework module, with Go 1.27 or newer as required by the release. Obtain the tagged starter over HTTPS and preserve existing workspace documentation. Run all setup and builds without invoking Git or accessing the repository’s Git metadata.
- Use Laravel Go’s routing, request guards, validation, password hashing, models, migrations, and HTML views. Render forms and calendars on the server with Go templates, CSS, and ordinary browser controls. Use the existing decisions on views, local calendar dates, and stateless JWT authentication as architecture references.
- Keep habit and daily entry persistence behind a small Go repository. Scope reads and writes to the authenticated account, including lookups by habit identifier. Keep calendar and request behavior out of persistence.
- Store the account and its password hash in SQLite. Provision a single private account using an interactive command inside the Compose app service. Use password sign-in and issue a signed JWT carrying the account identity and a one-hour expiry.
- Carry the JWT in a host-only, HttpOnly cookie. Verify the signature and expiry on each protected request through Laravel Go’s request guard. Protect state-changing forms from cross-origin submissions without persisting server-side sessions. Signing out clears the browser cookie. Any copy of an issued JWT remains valid until expiry, at which point the user signs in again.
- Store each habit’s owner, name, local start date, and archival state. Renaming updates the name while preserving the same habit and entries. Archiving preserves the habit and its entries while making the habit read-only and removing it from the active dashboard.
- Store at most one daily entry per habit and local calendar date, enforced by the database. Store status and note independently. Unlogged is an unset status, including on a day that has a note. An entirely empty day can be represented by the absence of an entry.
- Make writes safe to retry. Repeat quick check-ins converge on one Done status and preserve the note. Changes to one field preserve the other unless the user explicitly updates both. Validate date eligibility and archival state on the server, including when a previously opened form is submitted.
- Use the configured home timezone, initially Europe/Warsaw, to determine the habit start date and today. Allow edits for active habits from their start date through today, inclusive. Use calendar-date arithmetic across month boundaries and daylight saving changes. Persist entries by their local date so changing the timezone leaves saved dates fixed.
- Show one compact, labeled calendar per active habit and distinguish Done, Didn’t do it, and Unlogged with visible states and accessible day labels. Future and pre-start squares are read-only. Opening an eligible day allows status and note edits. The archive offers read-only access to the prior calendars and notes.
- Build and run the Go app with a single local Docker Compose app service. Publish the HTTP port on loopback and put SQLite in a named volume that survives container replacement. Include documented setup, migration, account creation, and start commands. Keep local secrets out of the image and out of shared configuration.

## Testing Decisions

- Use the Laravel HTTP routes backed by isolated SQLite databases as the primary automated test boundary. Exercise sign-in, authorization, the dashboard, habit management, and daily logging by submitting real form requests and verifying the resulting pages, redirects, cookies, or stored results. Follow the [Laravel Go testing guide](https://laravel.com/go/docs/testing) for HTTP clients and isolated databases. Looplog has no existing application tests.
- Cover valid sign-in, expired or invalid JWTs, sign-out, rejected cross-origin writes, and access to a habit owned by a different test account. Use the real sign-in flow for authentication tests so the token and cookie behavior is exercised.
- Create multiple habits and verify that a status or note affects only the intended habit and date. Cover note-only entries, explicitly missed days, clearing either field, repeated quick check-ins that preserve notes, and reloading saved entries.
- Check that the calendar defaults to the latest 12 weeks and shows earlier windows without gaps or duplicated days. Exercise today, the start date, both out-of-range boundaries, and a timezone boundary. Confirm existing entry dates stay fixed across a timezone change.
- Check that renaming preserves entries and archiving removes the habit from the dashboard, retains readable history, and rejects subsequent writes.
- Run one Docker Compose smoke check against a fresh test volume. Build and start the app, run migrations, provision a test account, sign in, save an entry with a note, replace the container while retaining the volume, and verify that the account and entry are still available.

## Out of Scope

- Public registration, multiple personal accounts per deployment, and social login.
- Password recovery, email delivery, refresh tokens, and server-side token revocation.
- Weekly targets, weekday schedules, reminders, streaks, and quantitative habit goals.
- Restoring or permanently deleting archived habits.
- Public hosting, cross-device deployment, a public API, and a JavaScript frontend build.

## Further Notes

- The workspace contains the glossary and design decisions. This specification describes the first application implementation.
- Use an original dashboard design inspired by contribution calendars.
- Recheck the latest official Laravel Go starter release when installation begins. [Laravel Go releases](https://github.com/laravel/go/releases) · [Laravel Go installation guide](https://laravel.com/go/docs/installation)

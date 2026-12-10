# Looplog SPA and Activity calendar

## Service boundary

Run the React and TypeScript SPA in its own Docker Compose frontend service and build it with Vite. Open Looplog through one loopback address. The frontend serves browser routes and forwards `/api` requests to Laravel Go on the Compose network. Laravel Go owns authentication, calendar rules, habit data, and SQLite persistence. Keep the existing HttpOnly JWT cookie, home timezone, and Compose data volume.

## Dashboard

- Show a card for every active habit. Selecting a card opens that habit's page. Keep **Mark today done** available on the dashboard as a separate action that preserves any saved note.
- Show one Activity calendar for the rolling 12 months through today, based on the configured home timezone. Use progressively brighter green shades for higher daily completion rates.
- Calculate the daily completion rate as the number of tracked habits marked **Done** divided by the number of habits tracked on that date. Count a habit from its start date through its archive date, inclusive. For example, 1 of 1 and 4 of 4 use the same brightest shade, and 1 of 4 uses a darker shade. A note alone leaves the daily status **Unlogged**.
- Let the user select a day by pointer, touch, or keyboard to see the date, exact completion count, and habits grouped by **Done**, **Didn’t do it**, and **Unlogged**. Give days with no tracked habits a distinct label from days with zero completions.
- On narrow screens, stack the habit cards and let the calendar scroll horizontally, starting at its most recent days. Keep the day breakdown usable without relying on color.
- Follow the browser's system appearance with Catppuccin Latte in light mode and Catppuccin Mocha in dark mode. Use Catppuccin colors for both the interface and the Activity calendar.

## Habit pages and cutover

- Give each habit a directly addressable page. Show the latest 12-week Habit calendar by default and support browsing earlier 12-week windows.
- Keep habit creation, renaming, archiving, and editing Daily status and Daily note. Preserve calendar history and read-only access to archived habits.
- Preserve sign-in, sign-out, and the prompt to sign in again when access expires. The SPA takes over browser routes after it covers the existing workflows.

See the [service decision](../../docs/adr/0004-serve-the-spa-separately-from-the-api.md) and [Looplog terminology](../../GLOSSARY.md).

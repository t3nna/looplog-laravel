# Render pages with Laravel Go views

Superseded by [ADR 0004](0004-serve-the-spa-separately-from-the-api.md).

Looplog uses Laravel Go’s built-in HTML templates for its dashboard, habit calendars, and forms. The official starter ships with Inertia and React, and the interactions we need fit server-rendered pages with ordinary browser controls. Using views keeps the learning project focused on Laravel Go and avoids maintaining a JavaScript build for the interface.

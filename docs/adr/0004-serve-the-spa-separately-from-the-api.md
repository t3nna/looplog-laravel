# Serve the SPA separately from the API

Looplog runs the dashboard and habit pages as a single-page app in a dedicated Docker Compose frontend service. The frontend serves the SPA and forwards `/api` requests to Laravel Go through the same browser origin, so the two services can build separately while keeping one local URL and the existing HttpOnly JWT cookie. Laravel Go remains responsible for authentication and SQLite persistence.

This decision replaces [server-rendered Laravel Go views](0001-render-pages-with-laravel-go-views.md).

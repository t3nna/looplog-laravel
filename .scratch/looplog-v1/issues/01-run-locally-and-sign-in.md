# 01: Run Looplog locally and sign in

**Status:** ready-for-agent  
**Category:** enhancement  
**Blocked by:** None (can start immediately).

## What to build

Run Looplog on a Mac with Docker Compose, create the private account from an interactive command, and sign in to a protected dashboard. This establishes a working application on the official Laravel Go framework.

## Acceptance criteria

- [ ] Bootstrap the latest tagged official Laravel Go starter available at implementation time and pin the corresponding framework module. Use Go views and browser-native controls. The setup and build invoke no Git commands and access no Git metadata.
- [ ] Document how to build and start the single Compose app service and run migrations. Compose publishes the HTTP port on the Mac’s loopback interface, SQLite uses a named volume, and local secrets stay outside the image and shared configuration.
- [ ] An interactive command prompts privately for the password and creates the single account with a Laravel-hashed password. A second account cannot be provisioned through that command.
- [ ] Valid credentials open the dashboard. The Laravel request guard checks a signed JWT in a host-only, HttpOnly cookie on each protected request, with a one-hour expiry and no server-side session.
- [ ] Signing out clears the cookie. Guests and users with invalid or expired tokens are directed to sign in. State-changing forms reject cross-origin requests.
- [ ] Laravel HTTP tests with isolated SQLite cover sign-in, sign-out, expiration, invalid tokens, and cross-origin write rejection.

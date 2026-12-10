# Looplog

Looplog is a private habit tracker. The dashboard shows a year of activity across your habits, and each habit has a 12-week calendar for recording daily status and notes. The interface follows your system appearance with [Catppuccin Latte and Mocha](https://catppuccin.com/palette/).

## Run locally

Start your Docker engine and run these commands from the project directory.

```sh
(set -C; umask 077; printf 'APP_KEY=base64:%s\n' "$(openssl rand -base64 32)" > .env)
BUILDX_GIT_INFO=0 BUILDX_GIT_LABELS=0 docker compose build
docker compose run --rm app migrate --force
docker compose run --rm app account:create
docker compose up -d --no-build
```

The first command creates the local application key without overwriting an existing key. Reuse your existing key on subsequent runs. The build flags disable Docker’s Git metadata collection.

The account command prompts for your email address and hides the password as you type. Open [Looplog](http://127.0.0.1:8000) and sign in. The browser stays signed in for one hour.

Compose runs two services. `frontend` builds from `frontend/`, serves the React SPA, and forwards `/api` on the same origin. `app` builds the Laravel Go API from `api/` and stores the SQLite database in the existing `data` volume. Compose publishes the frontend on the Mac’s loopback interface. Use `docker compose down` to stop both services and preserve the data. To use a different local port, add `LOOPLOG_PORT` to your local `.env` file.

If you already set up your account, rebuild, run migrations, and start the updated app with the same `.env` and data volume.

```sh
BUILDX_GIT_INFO=0 BUILDX_GIT_LABELS=0 docker compose build
docker compose run --rm app migrate --force
docker compose up -d --no-build
```

Looplog uses `Europe/Warsaw` for new habit start dates and the current calendar week. Set `LOOPLOG_HOME_TIMEZONE` in your local `.env` to use another IANA timezone. Each calendar starts on Monday and includes the current week.

## Test

From the project directory, run the Laravel API tests against isolated SQLite databases with Go 1.27 or newer. Use Node.js 24 to install the frontend dependencies and verify the production build.

```sh
(cd api && GOVCS='*:off' GOPROXY=https://proxy.golang.org GOFLAGS=-buildvcs=false go test ./...)
npm ci --prefix frontend
npm run build --prefix frontend
```

# Looplog

Looplog is a private habit tracker built with the official Laravel Go v0.3.0 starter. Sign in to create and rename habits and see a 12-week calendar for each one.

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

Compose publishes the app to the Mac’s loopback interface and stores the SQLite database in the `data` volume. Use `docker compose down` to stop the app and preserve the data. To use a different local port, add `LOOPLOG_PORT` to your local `.env` file.

If you already set up your account, rebuild, run migrations, and start the updated app with the same `.env` and data volume.

```sh
BUILDX_GIT_INFO=0 BUILDX_GIT_LABELS=0 docker compose build
docker compose run --rm app migrate --force
docker compose up -d --no-build
```

Looplog uses `Europe/Warsaw` for new habit start dates and the current calendar week. Set `LOOPLOG_HOME_TIMEZONE` in your local `.env` to use another IANA timezone. Each calendar starts on Monday and includes the current week.

## Test

With Go 1.27 or newer installed, run the Laravel HTTP tests against isolated SQLite databases.

```sh
GOVCS='*:off' GOPROXY=https://proxy.golang.org GOFLAGS=-buildvcs=false go test ./...
```

# Web UI and Docker

One `zlib serve` process serves a single account. The UI, JSON API, OPDS 1.2
catalog and health check share a port. No database or Node runtime is needed.

## Start with Docker

From a checkout with [compose.yaml](../compose.yaml), build the current code
locally and start it with Docker Compose.

```sh
docker compose up -d --build
docker compose logs zlib
```

Open [the web UI](http://localhost:8080/). Copy the one-time setup token from
the startup log, choose an admin password of at least 12 characters and sign
in to Z-Library. Keep the log private. Restarting before setup generates a
new token. After setup, restarting signs out web sessions and preserves the
admin password, library login and preferences.

Compose binds to loopback. Set `ZLIB_PORT` to change the host port. The
container runs as UID and GID 1000 with a read-only root filesystem. Two
named volumes keep settings in `/data` and server downloads in `/downloads`.
To use bind mounts, replace the volume entries with `./data:/data` and
`./downloads:/downloads` and grant that user write access first. Protect
the data volume and backups. Passwords for admin and OPDS access are hashed,
but the library session, proxy and SMTP credentials must be readable by zlib.

To use a published image, set `ZLIB_IMAGE` to the desired tag, then run
`docker compose pull && docker compose up -d --no-build`. The release
workflow builds Linux amd64 and arm64 images for GHCR with a version tag
without the leading v. Stable releases also update
`ghcr.io/heartleo/zlib:latest`. Docker Hub publishing is optional and uses
the repository secrets `DOCKERHUB_USERNAME` and `DOCKERHUB_TOKEN`.

## Start without Docker

With a release binary that includes the web UI, run the following command.

```sh
zlib serve --addr 127.0.0.1:8080
```

This is the default address. Use `--addr 0.0.0.0:8080` only on a protected
network. Put the service behind HTTPS before allowing remote access.
Forward the original Host header and all paths, including `/api/v1/` and
`/opds/`. The health endpoint `GET /healthz` checks the server, not the
upstream account.

Set `ZLIB_DATA_DIR` to an absolute directory to isolate state. Otherwise
the server uses the same configuration directory and library login as the
CLI. Disconnecting the library account affects every client using that
directory. Set `ZLIB_DOWNLOAD_DIR` to choose the server download root. It
defaults to `downloads` in the working directory. Restart to change these
paths or the listening address.

## Connect a reader

In Settings, open OPDS, enable the catalog, choose separate reader credentials
and save. For a reverse proxy, set the public origin to an HTTPS origin such
as `https://books.example`. Scan the QR code or enter the catalog address
and credentials in the reader. The QR code contains only the URL.

The local catalog is at [the OPDS endpoint](http://localhost:8080/opds/).
A phone needs an address it can reach. Its own localhost points to the
phone. The standalone [zlib opds](opds.md) command still serves its catalog
at the root of its own listener.

## Use the library

- Search by title, author or ISBN, or press `Ctrl+K` / `Cmd+K` (or `/`) for
  quick search and slash commands (`/search`, `/popular`, `/favorites`,
  `/history`, `/files`, `/doctor`, `/settings`).
- Refine search results with multi-select formats and languages, publication
  year bounds, exact phrase matching, sort order and page size. Filter state
  stays in the URL and can be saved as default preferences.
- Open a cover to inspect metadata, search by author, copy its `id:hash`
  reference, download to your browser, save a server copy or send the book to
  Kindle or WeRead. Each delivery downloads a file against the account quota.
- Manage saved copies under Server files (download, send to Kindle or WeRead,
  or delete) and remove entries from Downloads without deleting local files.
- Set up Kindle SMTP delivery or authorize WeRead by scanning the login QR
  code in WeChat. Delivery files are temporary.
- Favorites starts with the upstream saved feed. Additions and removals
  apply to this server's web UI and OPDS catalog only.
- Settings take effect on the next request. Metadata tool settings apply
  on the next CLI or TUI launch. Security lets you change the admin password
  or sign out other browsers. Sessions expire after 12 hours.

## Build and test

Use Node 22.12 or newer and the Go version in [go.mod](../go.mod).
A plain Go install from source does not run Vite. Run `make build` or
build the assets before compiling.

```sh
cd web
npm ci
npm run build
npx playwright install chromium
npm test
cd ..
go build -o zlib ./cmd/zlib
go test ./...
```

Browser tests start a temporary server and use fixtures for book data.
They do not sign in to an external account.

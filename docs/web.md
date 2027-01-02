# Web UI and Docker

[README](../README.md) · [First sign-in](#first-sign-in) · [Using the library](#use-the-library) · [Backups and upgrades](#back-up-upgrade-and-roll-back) · [Troubleshooting](#troubleshooting)

Each `zlib serve` instance connects to one Z-Library account. The Go binary
serves the embedded web UI, JSON API and optional OPDS 1.2 catalog on one
port. You need neither a database nor Node.js at runtime.

Choose a [release binary](#start-without-docker), [Docker Compose](#start-with-docker)
or a [source build](#build-and-test). For a feature that has yet to ship,
build the checkout locally.

## Start without Docker

1. Choose a [release](https://github.com/heartleo/zlib/releases) that includes
   the web UI. Download the archive for your processor (`arm64` or `x86_64`).
   Choose `darwin` for macOS, `linux` for Linux or `windows` for Windows.
   See [Installation](installation.md#install-script-or-binary-download)
   for verification.
2. Extract `zlib` (`zlib.exe` on Windows) to a directory on your `PATH`. Start
   it from a private working directory and keep the terminal open.

```sh
zlib version
zlib serve
```

The server listens on [127.0.0.1:18766](http://127.0.0.1:18766/) by default.
Open the URL printed at startup. Press `Ctrl+C` to stop.

- Run `zlib serve --port 18767` to choose a local port or `zlib serve --port 0` to let the system pick a free one.
- To reuse a port, set `ZLIB_SERVE_PORT=18767` in the environment or the working directory's `.env`.
- To specify both host and port, use `zlib serve --addr 127.0.0.1:18767`. Either flag overrides `ZLIB_SERVE_PORT`. Use only one flag at a time.

By default the server shares the CLI login and uses a `downloads` folder in
the working directory. To isolate both, set the [storage paths](#storage-and-permissions)
before starting. Continue to [first sign-in](#first-sign-in).

## Start with Docker

The same tag works on all three hosts. Docker [selects the image](https://docs.docker.com/build/building/multi-platform/)
for the Linux engine's architecture, either `linux/amd64` or `linux/arm64`.

| Host | Docker setup |
| --- | --- |
| Windows | [Docker Desktop](https://docs.docker.com/desktop/setup/install/windows-install/) with Linux containers, for example using WSL 2. Switch out of Windows containers mode before pulling. |
| Linux | Docker Engine with the Compose plugin. |
| macOS | [Docker Desktop](https://docs.docker.com/desktop/setup/install/mac-install/) for Apple silicon or Intel, or another Linux Docker engine with Compose. |

In PowerShell or a terminal, check that the server reports `linux` and
that Compose is available.

```sh
docker info --format '{{.OSType}}/{{.Architecture}}'
docker compose version
```

### Published image

Save [compose.yaml](../compose.yaml) in a dedicated directory and run
Compose there. The default tag `ghcr.io/heartleo/zlib:latest` becomes
available after the first stable image release. The `release` alias follows
the same stable build. For a test build, set
`ZLIB_IMAGE` in the project's `.env` to the full `ghcr.io/heartleo/zlib:test-<sha>`
reference from the [test workflow](container-release.md#test-the-current-main-build-on-ghcr).
Use either the first 12 characters or all 40 characters of the commit SHA.
Keep test deployments in their own Compose project to isolate their volumes.

To set up a [Z-Library proxy](#mirror-checks-in-docker) or
[Kindle delivery](#read-kindle-settings-from-the-environment) before first
sign-in, save [.env.example](../.env.example) as `.env` beside `compose.yaml`.
If you already have a private `.env`, add only the entries you need.

To pin a published version, add this line to `.env` beside `compose.yaml`.
Replace `<version>` with the image tag, omitting the release tag's leading
`v`. Compose publishes [127.0.0.1:18765](http://127.0.0.1:18765/) by default.
To change the host port, add `ZLIB_PORT=18768` on another line. The container
listens on port `18765`. When upgrading from a previous port, update both the
image and Compose file, plus any reverse proxy upstream.

```dotenv
ZLIB_IMAGE=ghcr.io/heartleo/zlib:<version>
```

To keep an exact build across retries, [verify its digest](container-release.md#verify-a-published-image)
and set `ZLIB_IMAGE` to `ghcr.io/heartleo/zlib@sha256:<digest>`, replacing
`<digest>` with the hexadecimal part of the verified digest.

In PowerShell or a terminal, check the image name, start the service and
read the setup token in private.

```sh
docker compose config --images
docker compose up -d --pull always
docker compose logs zlib
```

Open [the health check](http://127.0.0.1:18765/healthz) and look for
`"ok":true`. Use your configured port if you changed it. Continue to
[first sign-in](#first-sign-in).

### Local image

From the repository root, build both the UI and the Go binary in Docker.
The supplied Compose file selects an image, so build it first. In a POSIX
shell, run the following commands.

```sh
docker build -t zlib:local .
ZLIB_IMAGE=zlib:local docker compose up -d --pull never
docker compose logs zlib
```

In PowerShell, use the following commands instead.

```powershell
docker build -t zlib:local .
$env:ZLIB_IMAGE = 'zlib:local'
docker compose up -d --pull never
docker compose logs zlib
```

Keep the same `ZLIB_IMAGE=zlib:local` setting for subsequent starts. You
can put it in the Compose `.env` and run `docker compose up -d --pull never`
on any platform. A shell setting overrides the file. To switch back to a
published tag, remove the local override with `Remove-Item Env:ZLIB_IMAGE`
in PowerShell or `unset ZLIB_IMAGE` in a POSIX shell, and update `.env` if
needed. Both Compose options publish the port on loopback only.
Continue to [first sign-in](#first-sign-in).

### Publishing images

Maintainers can follow the [container release guide](container-release.md)
for the [image workflow](../.github/workflows/images.yml), release checks,
GHCR visibility and optional Docker Hub publishing.

## First sign-in

1. Open the web UI on the server machine using [Docker](http://127.0.0.1:18765/)
   or the [standalone binary](http://127.0.0.1:18766/). Use your
   chosen port if you changed it. You can switch languages on the sign-in page.
2. Paste the latest **One-time setup token** from the terminal or container
   logs. Keep those logs private. Restarting before setup replaces the token.
3. Create a separate **Admin password** of at least 12 characters and at most
   256 UTF-8 bytes. It controls the server, including saved files and settings.
4. If **Connect Z-Library** appears, enter your Z-Library email and password.
   Leave **Mirror** on **Automatic** or choose a trusted mirror. Select
   **Connect**. A saved CLI session in the same data directory skips this step.
5. On **Discover**, enter a title, author or ISBN. Open a result to check
   its language, edition and format before [choosing a destination](#use-the-library).

**Sign out** ends this browser session. Sessions expire after 12 hours or
when the server restarts. In **Settings → Security**, you can sign out other
devices with or without changing the admin password. The saved Z-Library
session survives these actions.

Confirming **Settings → Account → Disconnect Z-Library** removes the saved
login for every client sharing the data directory, including the CLI and
OPDS. Saved files, local favorites, preferences and the WeRead login remain.

## Storage and permissions

| Contents | Binary default | Environment variable | Compose volume and mount |
| --- | --- | --- | --- |
| Admin password hash, library logins, favorites, preferences and cover cache | `~/.config/zlib/` | `ZLIB_DATA_DIR` | `data` at `/data` |
| Saved books and temporary delivery files | `./downloads` | `ZLIB_DOWNLOAD_DIR` | `downloads` at `/downloads` |

Keep the two directories separate. The admin can download, send or delete
regular files under the download root. Dedicate it to books. Use an absolute
path for `ZLIB_DATA_DIR`. For example, start the binary in a private directory
with separate storage using a POSIX shell.

```sh
ZLIB_DATA_DIR="$PWD/data" ZLIB_DOWNLOAD_DIR="$PWD/downloads" zlib serve
```

Use the same paths each time. A change takes effect on restart and leaves
existing data at its previous location. Protect the data directory and its
backups. zlib hashes the admin and reader passwords. It needs readable
Z-Library and WeRead sessions, proxy URLs and SMTP credentials.

The container runs as UID and GID 1000 with a read-only root filesystem.
For bind mounts, create `./data` and `./downloads` with write access for that
user first. Replace the two service mounts with `./data:/data` and
`./downloads:/downloads`. Back up and migrate existing volumes before switching.
Use a filesystem with hard links for downloads. zlib uses them to publish
complete files for server saves and temporary deliveries.

## Remote access

Complete setup locally. For access from another device, keep zlib on
loopback behind an HTTPS reverse proxy on the same host. Restrict access
to trusted devices. The server itself speaks plain HTTP.

Serve the app at the origin root, for example `https://books.example/`.
Forward the original `Host` including any port, `Origin`, cookies, OPDS
authorization and all paths, including `/api/v1/`, `/assets/` and `/opds/`.
Keep query strings and credentials out of shared logs. If the proxy runs
on another host, restrict access to the backend port before changing
`--addr` or the Compose port binding.

Check the local health endpoint for [Docker](http://127.0.0.1:18765/healthz)
or the [binary](http://127.0.0.1:18766/healthz). A
response of `{"ok":true}` means the HTTP server is running. Use **Diagnostics**
to check connectivity to Z-Library. **Check mirrors** shows each result as
it arrives. The list stays in place during the check, then puts verified
mirrors first. Select **Use mirror** to switch. If all results arrive at
once, disable response buffering for `/api/v1/doctor` on the reverse proxy.

### Mirror checks in Docker

**Diagnostics** runs inside the Web service. If `zlib doctor` finds more
mirrors on the host, compare the two proxy settings. A container has its own
network and does not automatically use the host CLI's configuration.

Set `ZLIB_PROXY` in the private Compose `.env` file. Replace the example
with a reachable HTTP, HTTPS, SOCKS5 or SOCKS5H proxy URL.

```dotenv
ZLIB_PROXY=http://proxy.example:3128
```

Run `docker compose up -d` to apply a new value. Restarting the existing
container keeps its previous environment. With `docker run`, pass
`--env-file .env` before the image name using a dedicated file that contains
only the variables intended for this service.

With `ZLIB_PROXY` set, **Settings → Network → Z-Library proxy** offers three choices.

| Source | Effect |
| --- | --- |
| **Environment** | Uses the current `ZLIB_PROXY` for mirror checks, sign-in, search, downloads and Kindle SMTP. The browser sees the source only. |
| **Custom proxy** | Uses the URL saved in the Web UI. Switching away from Custom and saving removes that URL. |
| **System default** | Ignores `ZLIB_PROXY` and connects directly for Kindle SMTP. HTTP requests follow the server's `HTTP_PROXY`, `HTTPS_PROXY` and `NO_PROXY` settings. |

Existing volumes with an empty proxy pick up the environment automatically.
A saved custom URL or an explicit System default selection takes priority.
Choose **Environment** and save to resume using the injected proxy. Open
**Diagnostics** to confirm the source and select **Check mirrors**. Removing
`ZLIB_PROXY` and recreating the container restores the usual Web proxy field.
WeRead has its own proxy setting.

Inside the container, `127.0.0.1` points to the container itself. For a proxy
running on the host, [Docker Desktop](https://docs.docker.com/desktop/features/networking/networking-how-tos/)
provides `host.docker.internal`. Use that hostname with the proxy's scheme
and port. On other Docker setups, choose an address reachable from that
container. Only use a proxy you trust for Z-Library sign-in and transfers.

## Use the library

On **Discover**, use the arrows or swipe through a shelf. **See all** opens
the collection. Open a book to read its synopsis, check the edition, search
by author or copy its `id:hash` reference for the CLI. See the
[phone layout](web-book-mobile.jpg). Viewing covers and details leaves
download quota untouched. The toolbar and **Settings → Account** show
the remaining daily quota when Z-Library reports it.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../web/screenshots/discover-en-dark.jpg">
  <img src="../web/screenshots/discover-en-light.jpg" width="100%" alt="Search and popular books on Discover">
</picture>

### Download to the right device

**Download to device** saves the book on the computer or phone running
your browser, even when zlib runs on a remote host or in Docker. It uses
the same suggested filename as `zlib download`. A browser or operating
system may replace unsupported characters or add a suffix for duplicates.
Changing **Settings → Download** only changes the names and location of
server copies.

When the server reports a file size, the button shows progress. For books
of at least 64 MiB, a [supported browser](https://developer.mozilla.org/en-US/docs/Web/API/Window/showSaveFilePicker)
can offer a save dialog and write directly to disk if the response arrives
while the click is still active. Otherwise, the browser holds the file in
memory before handing it to its download manager.

| Choose | Result | Z-Library download |
| --- | --- | --- |
| **Download to device** in book details | A browser download, without creating a saved server copy | Yes, unless a saved copy is shown |
| **Download to server** | A file in the server download directory. Duplicate names get a numbered suffix. | Yes |
| **Kindle** or **WeRead** in book details | Delivery through a temporary server file once configured | Yes, unless a saved copy is shown |
| **Download to device**, **Kindle** or **WeRead** in **Server library** | Reuse a saved file | No |
| A download link in an OPDS reader | Stream the book to the reader | Yes |

For multiple destinations, choose **Download to server** once. While book
details show the saved path, downloads and sends reuse that copy. After a
reload, open **Downloads → Saved copies** or enter `/files` in **Commands**.
This opens **Server library**, where files download under their saved names.
Filter by file or folder name and format across all saved files, then browse
50 per page. The admin can still use this page after disconnecting Z-Library.

Opening reader setup consumes no quota. The app checks known formats before
sending. Z-Library may still count a download if you cancel the save dialog,
the transfer fails, or the reader rejects a file after download.

### Search and shortcuts

On **Search**, open **Filters** to select several formats or languages, set
publication years, match an exact phrase or change the page size. Choose a
sort order. While the panel is open, edit several options and choose
**Apply filters** or **Search** to submit them together. With the panel
closed, a format or sort change immediately searches the text in the field.
The URL carries the query and applied filters. Use the browser's Back
button to restore the previous results. **Save as default** applies these choices to new searches on
Discover, in Commands and in the embedded OPDS catalog. Selecting a format
in Commands overrides only that filter.

Recent searches stay in this browser after sign-out. Open **Search** without
a query and choose **Clear history** to remove the suggestions. URLs can
still appear in your browser history.

| Key | Action |
| --- | --- |
| `?` outside a text field | Open the built-in **Help** guide, also available offline |
| `Ctrl+K`, `Cmd+K` or `/` outside a text field | Open **Commands**. Type a query to search or start with `/` to filter commands. |
| `↑` / `↓`, `Enter`, `Esc` | Select, run or dismiss a command |
| `←` / `→` on search results | Change pages outside a form field or dialog |

Commands include `/discover`, `/search`, `/popular`, `/recommended`,
`/dashboard`, `/favorites`, `/history`, `/files`, `/doctor`, `/opds`,
`/settings` and `/theme`. Both `/config` and `/profile` open Settings.
On a phone, use the toolbar to open the menu or Commands.

### Favorites, downloads and the dashboard

- **Favorites** combines the Z-Library saved list with changes stored for
  this account on this server. The heart adds or hides entries in the web UI
  and its OPDS catalog only. Your Z-Library saved list stays unchanged.
- **Downloads** shows the account's Z-Library download history. Covers load
  on demand. Deleting an entry removes it from the account history and
  leaves saved files intact. In **Server library**, deleting a file removes
  that copy from disk and leaves the account history intact.
- **Dashboard** counts distinct book IDs by format on the pages loaded so
  far. Different editions can count separately. Use **Load more downloads**
  and **Load more favorites** until both lists are complete. If only favorites
  stored on this server are available, use **Retry** when Z-Library is
  reachable again.

Once both lists are complete, the dashboard compares favorites against the
current download history. If both groups have books, switch between
**Not downloaded** and **Downloaded**. Removing a history entry can move a
book into **Not downloaded** even if its file still exists. Use **Refresh**
to pick up changes made elsewhere. The filters on **Favorites** and
**Downloads** affect only their current page.

![Dashboard comparing sample favorites with download history](web-dashboard.jpg)

## Settings

Open **Settings** with the gear in the navigation menu or go to `/config`.
On smaller screens, use the section selector below the page title. Choose
**Save** before leaving a section, or **Discard changes** to return to its
saved values. Leave a configured password or proxy field blank to keep it.
To remove one, select **Clear saved value** and save.

The sun or moon in the toolbar saves light or dark mode immediately, even
when you have unsaved edits in another field. To follow the device again,
choose **Settings → Appearance → Theme → System** and save.

| Section | What to change |
| --- | --- |
| Domain | Select a trusted HTTPS mirror or automatic discovery. **Custom** accepts an already trusted origin. [Add your own mirror](configuration.md#your-own-mirrors) in the same data directory and restart to load it. |
| Network | Set download retries and the [Z-Library proxy](#mirror-checks-in-docker). |
| Search | Expand language and format lists for multiple selections. Clear a list to remove the restriction. **Custom** accepts years outside the presets. |
| Download | Set a server subfolder such as `Books/Fiction` or leave it blank for the root. Avoid hidden directories and `..`. Select a filename or a pattern such as `{title} [{authors}]`. Existing files keep their names. |
| Appearance | Preview Teal, Indigo, Amber or Rose in light, dark or system mode. Save the language and default grid or list view here too. |
| Metadata | Save sources, result limit and keys separately. These apply to the next [CLI or TUI metadata lookup](metadata.md) using this data directory. Environment overrides still apply. |
| About | Check the running version and open the project on GitHub. |

### Send to Kindle or WeRead

In book details or **Server library**, **Set up Kindle** and **Connect WeRead**
open the corresponding settings without starting a download. After setup,
choose **Back to book** if you started in book details. Use `/files` to
send a saved copy.

- **Settings → Kindle**. Add the sender to Amazon's approved list. Enter
  one or more named devices, sender address, SMTP host, port, encryption mode and
  SMTP password. Automatic uses TLS on port 465 and STARTTLS otherwise.
  Re-enter the password after changing the sender or host. A successful
  send means the mail server accepted the message. See [Kindle delivery](kindle.md).
- **Settings → WeRead**. Select **Get login QR code**, scan with WeChat,
  confirm on the phone, then select **Finish authorization** in the browser.
  If asked, enter the verification code on your phone and select **Finish
  authorization** again. Request a new QR code if it expires or you decline
  the login. The WeRead proxy and login are separate
  from Z-Library. The [WeRead guide](weread.md) lists formats and import
  limits. A WeRead metadata API key only enables metadata lookups.

The first Kindle device is selected by default. Later additions are opt-in.
With multiple devices, choose recipients before sending from book details or
the server library. All accepted devices share one visible recipient list.
If the server rejects some addresses, retry only those devices. See
[partial delivery](kindle.md#partial-delivery).

If WeRead doesn't confirm an import, check your shelf before retrying.
Another attempt may count toward your import limit.

### Read Kindle settings from the environment

**Docker Compose** uses a separate data volume. Before the first
`docker compose up -d`, export the variables below or fill in the Kindle
section of the [Compose template](../.env.example). Shell variables take
precedence over the project's `.env`. To reuse CLI settings, copy the
`to` or `devices`, `from`, `smtp_host`, `smtp_port` and optional `smtp_security` values
from `kindle.json` into the corresponding variables and supply the same
`ZLIB_SMTP_PWD`. Keep the password in a private environment file.

**Standalone server** users can run `zlib serve` with the CLI data directory.
It reads `ZLIB_SMTP_PWD` and uses `kindle.json` for the delivery settings.
The following variables also work without that file.

| Variable | Value |
| --- | --- |
| `ZLIB_KINDLE_TO` | Kindle recipient, such as `reader@kindle.com` |
| `ZLIB_KINDLE_DEVICES` | JSON array of named devices instead of `ZLIB_KINDLE_TO` |
| `ZLIB_KINDLE_FROM` | Approved sender, such as `user@example.com` |
| `ZLIB_SMTP_HOST` | SMTP server, such as `smtp.example.com` |
| `ZLIB_SMTP_PORT` | Provider port, usually `587` or `465` |
| `ZLIB_SMTP_SECURITY` | Optional `tls` or `starttls`. Omit for automatic selection. |
| `ZLIB_SMTP_PWD` | SMTP password or provider app password |

Use only one recipient variable. Either replaces the full device list from
`kindle.json`. Setting both or supplying an invalid list blocks sending.
Use unique IDs of 1–64 letters (ASCII), digits, underscores or hyphens.
An omitted ID is derived from the email address and changes with it.

```dotenv
ZLIB_KINDLE_DEVICES='[{"id":"home","name":"Home","email":"reader@kindle.com","default":true},{"id":"travel","name":"Travel","email":"reader@example.org","default":false}]'
```

At startup, process variables take precedence over the working directory's
`.env`, then the data directory's `.env`. For Compose, set these variables in
the private `.env` beside `compose.yaml` and run `docker compose up -d` after
each change. A container restart alone keeps the previous environment.
Restart a standalone server after editing its files. Keep environment files,
container inspection output and expanded Compose configuration private.

Setting any of these variables to a nonempty value makes **Settings → Kindle**
read-only. Environment values override the matching fields in `kindle.json`.
The password stays on the server. Missing fields appear in the panel and
block delivery before any download. To manage delivery in the browser again,
remove the variables and restart or recreate the service.

## Connect a reader

1. In **Settings → OPDS**, turn on **Enable OPDS**. Choose a separate
   reader username and password of at least 12 characters. Readers use
   HTTP Basic authentication and share your Z-Library download quota.
2. For a reverse proxy, set **Public origin** to the HTTPS address readers
   can reach, such as `https://books.example`. Leave off the `/opds/` path.
   This setting controls generated links. It does not expose the port.
3. Save, then scan the QR code or copy the displayed URL into an OPDS 1.2
   reader. Enter the reader credentials separately. The QR code contains
   only the address.

Open the local catalog for [Docker](http://127.0.0.1:18765/opds/) or the
[binary](http://127.0.0.1:18766/opds/) on the server machine. On a phone, loopback refers to the phone itself. Configure
[remote access](#remote-access) first. The optional catalog uses the
connected account's feeds. The standalone [zlib opds](opds.md) command
serves its own root path and needs a different port to run alongside it.

## Back up, upgrade and roll back

1. **Back up.** Record the running version and the exact image tag or digest.
   Stop the service with `docker compose stop zlib` or `Ctrl+C`. Stop other
   writers sharing the same data. Take a private snapshot of both [storage
   directories](#storage-and-permissions), including hidden files and
   permissions. With Compose, back up both named volumes, `compose.yaml`
   and its `.env`. A copy of the Compose file alone contains no books.
2. **Upgrade.** For a published image, update the pinned tag, then run the
   commands below from the same Compose project. For a local image, repeat
   the [local build](#local-image). For a binary, keep the previous executable,
   [upgrade it](installation.md#verify-and-upgrade) and restart with the
   same directories and flags.
3. **Verify.** Check `/healthz`, sign in again and verify **Settings → About**,
   **Favorites** and **Server library**. If first-time setup appears
   unexpectedly, stop and check the data path, mounts and Compose project
   name before creating another admin password.
4. **Roll back.** Stop the service. Keep a copy of any newer data. Restore
   the previous binary or image and, if needed, the matching data and
   downloads snapshots with their original permissions. Start and verify
   again. Restoring an older snapshot can lose subsequent local changes.
   It cannot undo actions on Z-Library, Kindle or WeRead.

```sh
docker compose config --images
docker compose up -d --pull always
docker compose ps
```

Keep the Compose project name stable so it reuses the same volumes.
**Avoid `docker compose down -v`** on your library. It deletes the project's
named volumes, including credentials, preferences and saved books.

## Troubleshooting

| Symptom | What to check |
| --- | --- |
| `serve` missing or `web assets missing` | Check `zlib version` and install a release with the UI, or [build both parts](#build-and-test). A plain `go install` skips Vite. |
| GHCR reports a missing tag or denied access | Check `docker compose config --images`. Confirm the tag exists without a leading `v` and the package is accessible. Use a [local image](#local-image) before publication. |
| Port already in use | Run `zlib serve --port 0` and open the printed URL. For Docker, change `ZLIB_PORT` in the Compose `.env` and run `docker compose up -d` again. |
| Setup or sign-in fails | Use the newest setup token on first run and the server admin password thereafter. After too many attempts, wait one minute. |
| No reachable mirror or expired library login | In **Diagnostics**, select **Check mirrors**, then **Use mirror** on a reachable result. Check the server proxy. Reconnect under **Settings → Account**. |
| An interrupted or empty download | Check the network and mirror. Check history and quota before repeating a new download. Saved copies support HTTP range requests if the browser can resume a transfer. |
| Cannot save a file | For device downloads, check local free space and write permissions. For server copies, also check the relative folder and filesystem support for hard links. |
| Requests fail behind a proxy | Preserve the original host and port, serve from the origin root and refresh the page after signing in again. |
| Reader returns 404, 401 or 503 | Check that OPDS is enabled and the URL ends in `/opds/` (404), verify reader credentials (401) or reconnect Z-Library (503). |

For [support](https://github.com/heartleo/zlib/issues), include the version,
installation method, failing step and sanitized error. Omit startup logs,
account data, passwords, QR codes, cookies and download links.

## Build and test

Use Node.js 22.12 or newer with npm and the Go version in [go.mod](../go.mod).
Start from the [repository checkout](installation.md#build-from-source).
With Make, run `make build` and then `./zlib serve`. Without Make, build the
assets before compiling the Go binary.

```sh
cd web
npm ci
npm run build
cd ..
go build -o zlib ./cmd/zlib
./zlib serve
```

On Windows, use `go build -o zlib.exe ./cmd/zlib` and `.\zlib.exe serve`
for the last two commands. Rebuild the UI and binary after frontend edits.

For live frontend development, run `npm run dev` in `web/` with `zlib serve`
running. Vite forwards `/api` and `/opds` to port `18766` on loopback.
For a custom port, set `ZLIB_SERVE_PORT` in Vite's shell to the actual port
printed by the server.

Run the tests from the checkout after building the assets.

```sh
go test ./...
cd web
npx playwright install chromium
npm test
cd ..
```

Browser tests start isolated servers and use fixtures for book data.
They do not sign in to an external account. For all three browser engines,
run `npx playwright install chromium firefox webkit` and then
`npx playwright test --browser=all --workers=3` in `web/`.

To check the local image, run `sh scripts/docker-smoke.sh zlib:local` at
the repository root. It verifies health, embedded assets, setup, admin
sign-in and persistence across a restart in a temporary Compose project.
It removes that project's volumes on exit.

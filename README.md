<div align="center">

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/logo-dark-theme.svg">
  <source media="(prefers-color-scheme: light)" srcset="docs/logo-light-theme.svg">
  <img src="docs/logo-light-theme.svg" alt="zlib" width="260">
</picture>

A Z-Library CLI for you and your AI agents.

<a href="go.mod"><img src="https://img.shields.io/github/go-mod/go-version/heartleo/zlib" alt="Go version" height="20"/></a> <a href="https://github.com/heartleo/zlib/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/heartleo/zlib/ci.yml" alt="CI" height="20"/></a> <a href="https://github.com/heartleo/zlib/releases/latest"><img src="https://img.shields.io/github/v/release/heartleo/zlib" alt="Release" height="20"/></a> <a href="https://github.com/heartleo/zlib/releases"><img src="https://img.shields.io/github/downloads/heartleo/zlib/total" alt="Downloads" height="20"/></a> <a href="https://github.com/heartleo/zlib/pkgs/container/zlib"><img src="https://img.shields.io/badge/dynamic/regex?url=https://github.com/heartleo/zlib/pkgs/container/zlib&search=Total%20downloads.*%3F%3Ch3%5B%5E%3E%5D*%3E%5Cs*%28%5B0-9.,%5D%2B%5BKMB%5D%3F%29&flags=s&replace=%241&label=GHCR%20pulls&color=brightgreen" alt="GHCR Pulls" height="20"/></a> <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-green" alt="License" height="20"/></a>

<a href="https://trendshift.io/repositories/135168" target="_blank" rel="noopener noreferrer">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="https://trendshift.io/api/badge/repositories/135168?theme=dark"/>
    <img src="https://trendshift.io/api/badge/repositories/135168" alt="heartleo/zlib | Trendshift" width="250" height="55"/>
  </picture>
</a>

English | [简体中文](README.zh.md)

[Install](#install) · [Quick start](#quick-start) · [Web UI](#web-ui) · [Docker](#docker) · [Terminal interface](#terminal-interface) · [Commands](#commands) · [Agent setup](#agent-setup) · [Docs](#documentation)

</div>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/search.gif">
  <source media="(prefers-color-scheme: light)" srcset="docs/search-light.gif">
  <img src="docs/search.gif" width="100%" alt="Book search in the terminal">
</picture>

## Features

🔍 **Search books and articles** — find books and papers; filter results by year, language, and format\
📚 **Browse** — view favorites, recommendations, popular books, and download history\
📥 **Download** — view book details and choose a download directory\
🖥️ **Web UI** — search, browse, download, and send books to Kindle or WeRead from your [browser](docs/web.md)\
🐳 **Docker** — run the web UI and OPDS catalog with [Docker Compose](docs/web.md#start-with-docker)\
📡 **OPDS support** — search, browse, and download books on [OPDS-compatible e-readers](docs/opds.md)\
🖼️ **Covers** — show book [covers](docs/covers.md) in the terminal\
🏷️ **Metadata** — look up and edit e-book [metadata](docs/metadata.md)\
📖 **Send to Kindle** — deliver files to your [Kindle address](docs/kindle.md)\
🌏 **Send to WeRead** — import books into your [WeRead](docs/weread.md) shelf\
🕒 **Profile** — check your daily download quota\
🎨 **Themes** — change the color theme\
🌐 **Network** — test mirrors, trust [your own mirror](docs/configuration.md#your-own-mirrors), or use a proxy\
🤖 **AI Agent Integration** — use zlib in Claude Code, Codex, and Grok via [Agent plugins](#agent-setup)

## Install

macOS / Linux with Homebrew:

```bash
brew install heartleo/tap/zlib-cli
```

> [!IMPORTANT]
> The Homebrew formula was renamed from `zlib` to **`zlib-cli`**.  
> Use the command above. The installed command is still `zlib`.

macOS / Linux with the install script (installs to `/usr/local/bin`, may ask for `sudo`):

```bash
curl -fsSL https://raw.githubusercontent.com/heartleo/zlib/main/install.sh | sh
```

Windows with winget:

```powershell
winget install --id heartleo.zlib --exact
```

Or download a binary from [Releases](https://github.com/heartleo/zlib/releases/latest)
and put it on your `PATH`. See [Installation](docs/installation.md) for Go
installation, source builds, and upgrades.

For browser access, [start the web UI](#web-ui) or [deploy with Docker](#docker).

## Quick start

You need a Z-Library account. For the terminal, start by finding a reachable domain.

```sh
zlib doctor
```

Log in with one of the working domains (replace the example URL below) and enter
your email and password in the prompt:

```sh
zlib login --domain https://z-lib.gd
zlib tui
```

Press `/`, choose `/search`, enter a title, author, or ISBN, and press `Ctrl+S`.
You can also type `/search dune` and press `Enter`. Select a book, press `Enter`
and confirm the download.

Downloads default to the current directory. You can choose another folder before
downloading. Login is saved locally; subsequent sessions only need `zlib tui`.

If no domain works or login fails, see [Troubleshooting](docs/troubleshooting.md).
Existing browser sessions can be [imported as cookies](docs/troubleshooting.md#login-returns-authorization-failed).

## Web UI

Search, browse, download, and send books to Kindle or WeRead from your browser.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="web/screenshots/discover-en-dark.jpg">
  <img src="web/screenshots/discover-en-light.jpg" width="100%" alt="Discover in the zlib web UI, with a search box and a shelf of popular books">
</picture>

- **Download directly or keep a copy**: save books straight to your device, or store a copy on the server to re-download or send again without spending extra quota.
- **Search & organize**: browse discovery shelves, filter by format, language, and year, and compare favorites with download history to find books not yet downloaded.
- **Send to your readers**: deliver books to Kindle, import into WeRead by QR code, or enable a password-protected OPDS 1.2 catalog from one settings page.
- **Themes, diagnostics & shortcuts**: switch light and dark palettes, test mirrors live, and open the command palette with `Ctrl+K` or `Cmd+K`.

Start the server from a [release](https://github.com/heartleo/zlib/releases)
with the embedded UI, or [build from source](docs/web.md#build-and-test):

```sh
zlib serve
```

Use `zlib serve --port 18767` to choose a port or `zlib serve --port 0` to pick a free one.

### First sign-in

1. Open the URL printed at startup (default [127.0.0.1:18766](http://127.0.0.1:18766/)) and paste the one-time setup token from the logs. Keep the logs private.
2. Set an admin password (12+ characters) and connect Z-Library if prompted. The binary shares your saved CLI login by default.
3. Search by title, author, or ISBN, then download, save to the server, or send to Kindle or WeRead.

The server accepts local connections only by default. Put it behind
[HTTPS](docs/web.md#remote-access) for remote access. See the
[Web UI guide](docs/web.md) for shortcuts, storage paths, and reader setup.

## Docker

Deploy the web UI and OPDS catalog with Docker Compose (`linux/amd64` and
`linux/arm64`).

Save [compose.yaml](compose.yaml) in a dedicated directory and start the
service:

```sh
docker compose up -d --pull always
docker compose logs zlib
```

Open [127.0.0.1:18765](http://127.0.0.1:18765/), paste the one-time setup
token from the logs, and continue from step 2 of [First sign-in](#first-sign-in).

- **Custom settings**: uses `ghcr.io/heartleo/zlib:latest` by default. Copy [.env.example](.env.example) to a private `.env` to set `ZLIB_PORT`, pin `ZLIB_IMAGE` (without `v`), or configure `ZLIB_PROXY` and Kindle SMTP, then run `docker compose up -d`.
- **Backups**: stop the container and back up the `data` and `downloads` volumes before upgrading. Avoid `docker compose down -v`, which deletes both volumes.

See the [Docker guide](docs/web.md#start-with-docker) for
[local builds](docs/web.md#local-image),
[storage permissions](docs/web.md#storage-and-permissions),
[upgrades and rollback](docs/web.md#back-up-upgrade-and-roll-back), and
[image publishing](docs/container-release.md).

## Terminal interface

`zlib tui` opens one persistent shell. Every screen lists its keys at the bottom;
these cover a first session:

| Key            | Action                                                                       |
| -------------- | ---------------------------------------------------------------------------- |
| `/`            | Open the command list: search, favorites, history, profile, metadata, settings, themes |
| `↑/↓` or `j/k` | Select a book                                                                |
| `←/→`          | Previous or next page of results                                             |
| `Enter`        | Download the selected book, after a confirmation                             |
| `Ctrl+F`       | Change the query and filters of the current search                           |
| `Esc`          | Go back                                                                      |
| `/quit`        | Exit                                                                         |

Terminals with Kitty graphics or Sixel support (at least 100×20) show covers on
the selected book card; others show text only ([Book covers](docs/covers.md)).
`/meta` opens a file picker, looks up the e-book online, and lets you review
each field before writing; no login required ([E-book metadata](docs/metadata.md)).

Settings live under `/config` (network, downloads, search formats, metadata, Kindle, WeRead). See
[Terminal interface](docs/tui.md) for every screen and key.

## Commands

Run `zlib search` to open the search form. Pass a query for table output
or add `--json` to a query for scripts.

Search defaults to books. For articles, use `--type article` with keywords,
a DOI, or a DOI link. In the terminal, open `/search` and select **Articles**.

```sh
zlib search "dune" --ext epub
zlib search "dune" --ext epub --json --count 10
zlib search --type article "10.1021/jp952903y"
```

| Task                             | Command                        |
| -------------------------------- | ------------------------------ |
| Browse favorites                 | `zlib favorites`               |
| Browse recommendations           | `zlib recommended`             |
| Browse popular books             | `zlib most-popular`            |
| Browse download history          | `zlib history`                 |
| Check account and quota          | `zlib profile`                 |
| Send to [Kindle](docs/kindle.md) | `zlib kindle send ./book.epub` |
| Send to [WeRead](docs/weread.md) | `zlib weread import ./book.epub` |
| Show a file's [metadata](docs/metadata.md) | `zlib meta book.epub` |
| Look up a file's metadata | `zlib meta book.epub --fetch` |
| Edit a file's metadata | `zlib meta book.epub -t "Dune" -a "Frank Herbert" --rename` |

To download, replace `id:hash` with a book's complete `id` from
the results:

```sh
zlib download "id:hash"
```

Run `zlib <command> --help` for flags. [Usage](docs/usage.md) covers filters,
pagination, and download options.

## Agent setup

Install the plugin, or register the MCP server (`zlib mcp`). The plugin includes
the skills and the MCP server. If `zlib` is missing, the skills install it on
first use; the MCP server needs it on `PATH`. Log in yourself with `zlib login`
so your password stays out of chat.

### Claude Code

Plugin:

```text
/plugin marketplace add heartleo/zlib
/plugin install zlib@zlib-plugin-cc
```

### Codex

Plugin:

```sh
codex plugin marketplace add heartleo/zlib
codex plugin add zlib@zlib
```

### Grok

Plugin:

```sh
grok plugin marketplace add heartleo/zlib
grok plugin install zlib --trust
```

### MCP server

Register `zlib mcp` as a local stdio server. `zlib` must be on `PATH` and signed in:

```sh
# Claude Code
claude mcp add -s user zlib -- zlib mcp

# Codex
codex mcp add zlib -- zlib mcp

# Grok
grok mcp add zlib -- zlib mcp
```

Add `--read-only` after `mcp` to hide download, history deletion, Kindle
delivery, WeRead import and metadata editing. See [MCP server](docs/mcp.md) for other clients, flags, and tools.

## Documentation

| Guide                                      | Covers                                         |
| ------------------------------------------ | ---------------------------------------------- |
| [Installation](docs/installation.md)       | Install methods, source builds, `zlib update`  |
| [Usage](docs/usage.md)                     | Search, downloads, favorites, history          |
| [Terminal interface](docs/tui.md)          | Commands and keyboard controls                 |
| [Book covers](docs/covers.md)              | Supported terminals, limits and cache          |
| [E-book metadata](docs/metadata.md)        | Lookup sources, editing, renaming, formats     |
| [Configuration](docs/configuration.md)     | Domains, proxies, folders, configuration paths |
| [Themes](docs/themes.md)                   | Available palettes and preview controls        |
| [Kindle](docs/kindle.md)                   | SMTP setup and delivery                        |
| [WeRead](docs/weread.md)                   | QR login and imports into WeRead               |
| [MCP server](docs/mcp.md)                  | Client setup, flags, and tools for `zlib mcp`  |
| [Web UI](docs/web.md#use-the-library)      | First sign-in, search, downloads, delivery, and settings |
| [Docker](docs/web.md#start-with-docker)    | Compose, proxy, storage, backups, and upgrades        |
| [OPDS catalog](docs/opds.md)               | Browse and download from an e-reader app       |
| [Troubleshooting](docs/troubleshooting.md) | Login and network problems                     |

Report bugs in [Issues](https://github.com/heartleo/zlib/issues) with your
`zlib version`, OS, command, and error. Omit passwords, cookies, and session files.
Report security vulnerabilities privately as described in [SECURITY.md](.github/SECURITY.md).

## Star History

<a href="https://www.star-history.com/?repos=heartleo%2Fzlib&type=date&legend=bottom-right">
 <picture>
   <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/chart?repos=heartleo/zlib&type=date&theme=dark&legend=top-left" />
   <source media="(prefers-color-scheme: light)" srcset="https://api.star-history.com/chart?repos=heartleo/zlib&type=date&legend=top-left" />
   <img alt="Star History Chart" src="https://api.star-history.com/chart?repos=heartleo/zlib&type=date&legend=top-left" />
 </picture>
</a>

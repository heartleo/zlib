# OPDS catalog

[README](../README.md) · [Usage](usage.md) · [Configuration](configuration.md)

`zlib opds` serves your Z-Library account as an [OPDS 1.2](https://specs.opds.io/opds-1.2)
catalog, so an e-reader app can search, browse and download books without a
terminal. It speaks the widely supported OPDS 1.2 Atom format, so it should work
with any reader that can add an OPDS catalog; compatibility with specific apps
has not been verified.

The server uses the saved zlib session (`zlib login`) and the same `.env`
settings as the CLI. Every download it serves counts against that account's daily
quota, exactly as `zlib download` does.

## Start the server

```sh
zlib opds
```

It prints the catalog address, `http://127.0.0.1:8080/` by default. Add that
address to your reader as an OPDS catalog. Press Ctrl+C to stop.

| Flag | Default | Meaning |
| --- | --- | --- |
| `--addr` | `127.0.0.1:8080` | Address to listen on, as `host:port` |
| `--user` | `zlib` | HTTP Basic user name |
| `--base-url` | none | Public origin to put in catalog links, such as `https://books.example.com`; a non-loopback origin requires `ZLIB_OPDS_PASSWORD` |

## Reach it from another device

Listening on anything but a loopback address exposes your Z-Library account, so
zlib refuses to start unless a password is set. Put it in the environment, never
in a flag, where it would show in the process list:

```sh
ZLIB_OPDS_PASSWORD='choose-a-long-password' zlib opds --addr 0.0.0.0:8080
```

The reader then asks for the user name (`zlib` unless you set `--user`) and that
password. The server speaks plain HTTP, so use it on a network you trust, or put
a reverse proxy that terminates TLS in front of it and pass the public address
with `--base-url`. A public `--base-url` needs the password too, even when the
server itself listens on a loopback address, because the proxy makes the catalog
reachable from other machines. For example, a reader on the same network opens
`http://192.0.2.10:8080/`.

Two further guards protect a server on your own machine from web pages open in
your browser:

- It refuses requests whose `Host` header is not `localhost`, `127.0.0.1` or
  `::1` (plus the `--base-url` host), which stops DNS rebinding.
- It refuses to start a download when the browser marks the request as coming
  from another site (`Sec-Fetch-Site`), so a page cannot spend your quota by
  embedding a download link. Reader apps send no such header and are not
  affected.

Older browsers that send no `Sec-Fetch-Site` header are not covered by the second
guard. Do not browse untrusted pages with such a browser while the server runs.

## What the catalog offers

| Path | Shows |
| --- | --- |
| `/` | Start page linking the feeds below and search |
| `/search?q=<terms>` | Search results, paged with `page=` |
| `/recommended` | Recommended books |
| `/popular` | Most popular books |
| `/favorites` | Saved books, paged |
| `/history` | Download history, paged |

Search uses your default search formats (`ZLIB_SEARCH_EXTENSIONS`, see
[Configuration](configuration.md)). Each book links to its file at
`/download/<id>/<hash>.<ext>`; the server fetches it from Z-Library when the
reader asks and streams it through, without saving a copy. A `HEAD` request to
that link answers locally and never contacts Z-Library.

History entries that lack the reference a download needs are listed without a
download link.

## Errors

If the session is missing or expired, the catalog answers `503` with a note to
run `zlib login` on the machine running the server. It does not answer `401`, so
a reader does not mistake it for a wrong catalog password. Error text never
includes download links or proxy credentials.

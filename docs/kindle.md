# Send to Kindle

[README](../README.md) · [Configuration](configuration.md)

zlib sends local files to one or more Kindle devices through your SMTP server.
Sending a local file does not require a Z-Library session.

## Set up delivery

Find your Kindle email address in Amazon's Personal Document Settings and add
your sender email to the approved sender list. Then run:

```sh
zlib kindle config
```

Enter the Kindle address, sender address, SMTP host, port and security. You can
also edit each value with `zlib config kindle` or `/config kindle` in the shell.
The CLI saves these settings in `~/.config/zlib/kindle.json`.

### Manage devices

Each device has a unique name, an email address and a stable ID. Approve the
shared sender for each destination. The first device is a default. New devices
do not receive automatic sends unless you explicitly select them as defaults.
Keep at least one default and at most 15 devices. Edit the last device in place.

In `zlib config kindle`, press Ctrl+D to manage devices. You can also use these
commands after configuring delivery. A single existing address appears as
`Kindle`. Adapt the names to the output of the first command.

```sh
zlib kindle devices
zlib kindle devices edit Kindle --name Home
zlib kindle devices add --name Travel --email reader@example.org
zlib kindle devices edit Travel --default
zlib kindle devices edit Travel --default=false
zlib kindle devices --json
zlib kindle devices remove Travel
```

Editing or removing takes the exact name or ID. Keep IDs in scripts that must
survive a rename. Listing devices includes personal addresses. Keep that output
private. The CLI reads a legacy `to` without rewriting the file. Editing the
device list replaces it with `devices` and clears `to`. Before downgrading to
a single-address client, restore a backup or set one `to` and remove `devices`.
The SMTP password stays outside the file.

### Repair a device list

If a manual edit leaves the list invalid, run `zlib kindle devices` to
inspect it. Use a unique name or ID to correct the row. For example,
`zlib kindle devices edit Home --default` restores a missing default.
For a missing, invalid or duplicate ID, use
`zlib kindle devices edit Travel --reset-id` and update scripts that refer
to that device. A valid, unique ID cannot be reset.

The terminal editor also lets you select a row directly. Each save must
leave the whole list valid. If several rows need simultaneous changes,
the JSON cannot be parsed, or both `to` and `devices` are set, correct
`kindle.json` directly. Unrelated settings remain available.

### Optional EPUB check

Select **Check EPUB content before sending** in Kindle settings to check
the reading order and text encoding. The setting (`check_content` in
`kindle.json`) defaults to off. Other formats skip the check.

When enabled, the sender checks the EPUB before connecting to the mail
server. If a chapter is missing, its UTF-8 is invalid, or the check cannot
finish, zlib reports the problem and stops without sending. This includes
chapters that exceed the check size limits. The original file stays unchanged.

Only a successful check advances to **Sending to Kindle**. Scripts receive
diagnostics on stderr and a nonzero exit status if the check fails.

### SMTP security

SMTP security (`smtp_security`) selects how zlib protects the connection. Use
the mode and port that your provider documents together.

| `smtp_security` | Connection | Standard port | Examples |
| --- | --- | --- | --- |
| `tls` | TLS starts as soon as zlib connects. Providers often label this SSL or SSL/TLS. | `465` | `smtp.qq.com:465`, `smtp.163.com:465` or `994` |
| `starttls` | zlib connects in plain text, then upgrades with STARTTLS before logging in | `587` | `smtp.gmail.com:587` |
| empty | Port `465` uses `tls`; every other port uses `starttls` | | |

Set `tls` explicitly for any other SSL/TLS port, such as 163.com's `994`.

zlib always requires TLS. If a `starttls` server does not offer STARTTLS, zlib
stops before it sends the password or the book. A missing STARTTLS can also
mean someone on the network removed it.

When you send interactively without `ZLIB_SMTP_PWD`, a masked prompt asks for the
SMTP password. Saving writes it to the [global `.env`
file](configuration.md#create-or-edit-the-global-file) and makes it available to
the current send. Use an app password if your mail provider requires one. For
non-interactive sends, set `ZLIB_SMTP_PWD` in that file beforehand.

### SMTP proxy

Set [`ZLIB_PROXY`](configuration.md) to an HTTP, HTTPS, SOCKS5 or SOCKS5H
proxy URL. HTTP and HTTPS proxies must allow CONNECT to the SMTP port.
Both SOCKS modes resolve the mail hostname at the proxy. The proxy sees
the destination. zlib still verifies the mail server's TLS certificate
before sending SMTP credentials or the book.

Without an explicit proxy, SMTP connects directly, even when
`HTTPS_PROXY` is set. A failed proxy connection stops the send.
[Web](web.md#mirror-checks-in-docker) uses its selected proxy source.

## Send a file

```sh
zlib kindle send ./book.epub
```

`zlib kindle` and `zlib kindle send` open the same file picker as `/kindle`.
In a terminal, sending a path without flags asks for confirmation. With
multiple devices, Space toggles a device and Ctrl+A selects or clears all.
Press Enter to review the selection. Esc cancels without changing defaults.
Explicit device flags or `--json` require a path and send directly. The settings, password,
progress, error, and result pages are shared with the TUI; closing a standalone
page returns to the terminal. Non-interactive sends still run directly.

Scripts use the defaults unless you repeat `--device` for specific devices or
use `--all`. A one-time selection leaves the defaults unchanged.

```sh
zlib kindle send ./book.epub --device Travel
zlib kindle send ./book.epub --device Home --device Travel --json
zlib kindle send ./book.epub --all
```

For a download, pass `--send-to-kindle`. Optionally add repeated
`--kindle-device` flags or `--kindle-all`.

```sh
zlib download "id:hash" --send-to-kindle
```

Replace `id:hash` with the selected result. SMTP success confirms that the sender's
mail server accepted the message; delivery to the device depends on Amazon's
sender and document checks.

### Partial delivery

One message carries the attachment once. **All accepted recipients can see
each other's addresses in the To header.** Send separately for privacy.
If the server rejects individual addresses, zlib continues with the others.
If it rejects all addresses, zlib skips the upload.

With `--json`, sends and downloads report device names. Only successful
legacy single-address sends include the `to` address. The `sent` flag
means the server accepted the message for every selected device.
A partial result has `sent: false`, `partial: true` and lists of
`accepted` and `rejected` device names. The command exits nonzero. Retry only
the rejected devices using the saved file. A dropped connection during
submission can leave delivery uncertain. Check before resending.

## If delivery fails

| Symptom | Check |
| --- | --- |
| SMTP password not set | Enter it in the TUI prompt, or set `ZLIB_SMTP_PWD` in the global `.env` for non-interactive use |
| SMTP authentication failed | Check the sender account and provider's app-password requirements |
| `dial tcp …: i/o timeout` | No connection was established and no mail was sent. Check the host, port and network access. |
| `SMTP proxy connection failed` | Check the proxy URL and whether the proxy allows the SMTP port. HTTP 407 means the proxy requires authentication. |
| `smtp send failed: host:port (smtp_security …): …` | After connecting, a timeout, `EOF` or a non-TLS reply can indicate a security mode mismatch. Check the provider's settings. If the message may have been submitted, check your inbox before retrying. |
| `server does not offer STARTTLS` | The port does not support STARTTLS, or something on the network removed it. Use the provider's SSL/TLS port with `smtp_security` set to `tls` |
| Send succeeded but no book arrived | Check the Kindle address, approved sender list and Amazon's response email. A missing chapter in the reading order can cause an E999 rejection. |
| Text appears garbled | Check whether chapters marked as UTF-8 contain bytes from another encoding. Correct the source and export the EPUB again. |

Use `zlib kindle --help` and `zlib kindle send --help` for command options.

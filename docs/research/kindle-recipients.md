# SMTP acceptance for multiple Kindle devices

Can a single upload report which devices succeeded? Counting successful
`RCPT TO` replies alone would overstate success if the server rejected
the message body. Requiring a successful `QUIT` would invite duplicate
sends after the server had queued the message.

## Offline experiment

Run the [SMTP fixture](../../internal/zlib/kindle_smtp_test.go) with
Go 1.26.12. The tested fixture has Git blob ID `1b4e0d6214c7`.

```sh
go test ./internal/zlib -run 'TestKindle(RecipientOutcomes|DataFailureDoesNotClaimPartialSuccess|ServiceShutdownDuringRecipients|DefaultHeaderOverSTARTTLS)$' -count=3 -v
```

All four tests passed on three runs. For three recipients, each run
exercised all eight acceptance patterns over implicit TLS. Seven patterns
produced one upload with one attachment and only accepted addresses in
the To header. The all-refused case issued `QUIT` without uploading.
Losing the reply to `QUIT` left both acceptance and rejection results intact.

A 554 response after the body invalidated the provisional recipient
success. A 421 during recipient selection stopped the transaction.
Both errors preserved the status code and omitted the server's reply
text, which can include recipient addresses.
The STARTTLS control sent to the two defaults and excluded the third
device from the envelope and folded header.

Report accepted devices only after the final body acknowledgement. A
connection lost while awaiting that reply leaves the outcome uncertain.
Avoid automatic retries. Repeat when changing the SMTP transport or retry
policy. These tests cannot establish provider limits or delivery by Amazon.

## Proxy tunnels

Can a proxy handshake consume the SMTP greeting? The
[proxy fixture](../../internal/zlib/kindle_proxy_test.go) writes the
CONNECT response and SMTP greeting together. Dropping the HTTP reader's
buffer would leave the client waiting for a greeting already received.

```sh
go test ./internal/zlib -run '^TestKindle.*Proxy' -count=3
```

On Go 1.26.12, all three runs authenticated over STARTTLS after HTTP
CONNECT and over implicit TLS after HTTPS CONNECT. The proxy received
only its own credentials. Both SOCKS variants passed the hostname to
the proxy. A rejected tunnel never reached the direct SMTP listener.
Repeat when changing proxy negotiation or socket buffering.

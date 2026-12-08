# Paperless-ngx

**What it does:** one read-only widget with the number of documents in the inbox
of Paperless-ngx and the newest of them, and documents of Paperless-ngx in the
search field. A document opens in Paperless-ngx. Waylight never changes
anything there.

This is not the [documents module](documents.md), which keeps warranties and
receipts in Waylight itself.

## Requirements

- A Paperless-ngx that offers REST API version 9, such as a current 2.x or 3.x.
- An address Waylight can reach, usually `http://…:8000` or the address of your
  reverse proxy. Over plain `http://` the token is sent unencrypted.
- An inbox tag in Paperless-ngx. The inbox is every document that carries a tag
  marked as _Inbox tag_; without one, the widget shows an empty inbox.

## Configuration

1. In Paperless-ngx, open your user menu → _My Profile_ and copy the
   _API Auth Token_; create one first if there is none.
2. Choose **Connect** in the widget and enter the address, for example
   `http://paperless.example.lan:8000`, and the token. An address copied from
   the web interface works too.

A token has all rights of its user. Waylight only reads, but consider creating a
separate user that may only view documents and tags. Waylight shows what that
user sees to **everyone signed in to Waylight**, whatever their own account in
Paperless-ngx may see. Only guests and kiosk displays are left out: they get no
documents, neither the inbox nor search results, even with the widget on their
tab.

The connection is tested before it is kept. It is saved as a named connection
([Integrations](integrations.md)) with the token encrypted, and is renamed or
removed under _Settings → Connections_. The module keeps no settings of its
own, so it needs the `integrations` module, and only admins set it up.

The widget shows every Paperless-ngx connection. Choose single ones in the
widget settings.

## Search

From three characters on, what you type in the search field is also sent to
every Paperless-ngx connection, and up to five matching documents of each are
listed in the order Paperless-ngx ranks them. It is the full text search of Paperless-ngx with its
[query syntax](https://docs.paperless-ngx.com/usage/#basic-usage_searching): it
matches whole words, so a word may only be found once it is typed completely.

## Limits

- Not tested against a real Paperless-ngx yet. The module follows the API
  documentation and source of Paperless-ngx and is tested against example
  answers.
- Uploading, editing, tagging, previews, thumbnails, downloads, correspondents
  and saved views are not supported.
- Signing in with a user name and password, and pinning a self-signed
  certificate, are not supported.
- At most 10 connections are read at once. The widget lists the 10 newest
  documents of the inbox and counts the others. An answer larger than 1 MiB is
  not accepted.

## Outbound requests

To the addresses of the connections only, with `GET /api/documents/`:

- for the inbox (`is_in_inbox=true`) while a Paperless-ngx widget is open or the
  connection status is checked, at most once a minute;
- for a search (`query=…`) while someone types in the search field.

Only the ID, title and date of the documents are asked for, not their text. The
token is sent in the `Authorization` header. A refused token is not retried for
15 minutes unless the connection changes or a connection check succeeds.

## API

`GET /api/paperless/inbox` (optionally `?connection=<id>`, repeated) and
`GET /api/paperless/search?q=<query>`, see `api/modules/paperless.yaml`.

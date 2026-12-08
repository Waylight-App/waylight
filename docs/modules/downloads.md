# Downloads (qBittorrent, SABnzbd)

**What it does:** one read-only widget with the download queue of qBittorrent
and SABnzbd: progress, download speed, time left and what each entry is doing
(downloading, preparing, no sources, queued, paused). Waylight never adds,
pauses or removes anything.

## Configuration

Choose **Connect** in the widget, pick the client and enter its address:

- **qBittorrent:** the WebUI user name and password
  (_Tools → Options → WebUI_).
- **SABnzbd:** the **API Key** from _Config → General → Security_. The NZB key
  is not enough.

The connection is tested before it is kept. It is saved as a named connection
([Integrations](integrations.md)) with its credential encrypted, and is renamed
or removed under _Settings → Connections_. The module keeps no settings of its
own, so it needs the `integrations` module, and only admins set it up.

The widget shows every download client connection. Choose single ones in the
widget settings.

If SABnzbd refuses a host name, add it to `host_whitelist` in SABnzbd
([host name check](https://sabnzbd.org/wiki/extra/hostname-check.html)) or use
the IP address.

## Limits

- Neither client has been tested against a real installation yet. The module
  follows the documented APIs and is tested against example answers.
- qBittorrent 4.1 or newer. 4.x and 5.x name some states and the login answer
  differently; both forms are handled. API keys of qBittorrent are not
  supported, nor is a login bypassed for local addresses without a password.
- Only unfinished downloads are listed. Seeding torrents and torrents in an
  error state are not.
- SABnzbd reports one speed for its whole queue, so single entries show none.
  Jobs that are being verified or unpacked have left the queue and are not
  listed.
- At most 20 downloads are listed; the widget counts the rest. A queue whose
  answer exceeds 16 MiB (qBittorrent) or 4 MiB (SABnzbd) is not read.

## Outbound requests

The addresses of the connections only, while a downloads widget is open or
the connection status is checked, at most every five seconds:

- qBittorrent: `POST /api/v2/auth/login`,
  `GET /api/v2/torrents/info?filter=downloading`, `POST /api/v2/auth/logout`.
- SABnzbd: `POST /api` with `mode=queue`; the key is sent in the body, not in
  the address.

A refused password or key, and a ban by qBittorrent, are not retried for 15
minutes unless the connection changes.

## API

`GET /api/downloads/queue` (optionally `?connection=<id>`, repeated), see
`api/modules/downloads.yaml`.

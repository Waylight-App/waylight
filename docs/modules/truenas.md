# TrueNAS

**What it does:** one read-only widget with the storage pools of TrueNAS,
their usage and state, and the active alerts. Pools with problems and alerts
from the level _warning_ on also appear on the
[attention list](../dashboard.md#what-needs-your-attention). Waylight never
changes anything at TrueNAS.

## Requirements

- TrueNAS 25.04 or newer. Waylight reads the
  [JSON-RPC API](https://api.truenas.com/) at `/api/current`; the older REST
  API was removed in TrueNAS 26 and is not used.
- An `https://` address. **TrueNAS revokes an API key that reaches it without
  encryption**, so Waylight never sends the key over `http://`. The same
  applies to a reverse proxy in front of TrueNAS: it has to reach TrueNAS
  over https too.

## Configuration

1. In TrueNAS, create a user for Waylight with the read-only administrator
   role, or pick an existing one.
2. Add an [API key](https://www.truenas.com/docs/scale/25.10/scaletutorials/toptoolbar/managingapikeys/)
   for that user, under _My API Keys_ in the top toolbar or from the user in
   _Credentials → Users_, and copy it.
3. Choose **Connect** in the widget and enter the address, for example
   `https://nas.example.lan`, the user name and the key. An address copied from
   the web interface works too; `/ui` and what follows is ignored.

TrueNAS comes with a self-signed certificate. Enter its SHA-256 fingerprint to
trust exactly that certificate; your browser shows it in the certificate
details, or run:

```sh
openssl s_client -connect nas.example.lan:443 </dev/null | openssl x509 -noout -fingerprint -sha256
```

Leave the field empty when the certificate is signed by a CA this server
trusts. After TrueNAS gets a new certificate, save the new fingerprint.

The connection is tested before it is kept. It is saved as a named connection
([Integrations](integrations.md)) with the key encrypted, and is renamed or
removed under _Settings → Connections_. The module keeps no settings of its
own, so it needs the `integrations` module, and only admins set it up.

The widget shows every TrueNAS connection. Choose single ones in the widget
settings.

## What is shown

- A pool has a problem when its status is not `ONLINE` or TrueNAS calls it
  unhealthy, and a warning when TrueNAS says so.
- Usage is what ZFS reports for the pool: raw space, which includes parity in
  RAIDZ layouts. It can therefore differ from the usable capacity TrueNAS
  shows for the datasets.
- Alerts are shown in the words of TrueNAS, the most serious first. Dismissed
  ones are left out.

## Limits

- Not tested against a real TrueNAS yet. The module follows the API
  documentation and middleware source of TrueNAS 25.04 and 25.10 and is tested
  against example answers.
- TrueNAS before 25.04, including 24.10 and TrueNAS CORE, is not supported.
- The boot pool, datasets, disks, apps and virtual machines are not read, and
  alerts cannot be dismissed from Waylight.
- Password sign-in and the SCRAM sign-in with API keys are not supported.
- Every read signs in anew, so TrueNAS records a sign-in in its audit log up
  to once a minute.
- At most 10 connections are read at once. At most 20 pools and 20 alerts are
  listed; the widget counts the rest. More than 8 MiB per read are not
  accepted.

## Outbound requests

To the addresses of the connections only, while a TrueNAS widget is open or the
connection status is checked, at most every minute: one WebSocket connection to
`/api/current` over TLS with the calls `auth.login_ex` (user name and API
key), `pool.query` and `alert.list`.

A refused key is not retried for 15 minutes unless the connection changes or a
connection check succeeds.

## API

`GET /api/truenas/overview` (optionally `?connection=<id>`, repeated), see
`api/modules/truenas.yaml`.

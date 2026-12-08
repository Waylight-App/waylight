# Uptime Kuma

**What it does:** one read-only widget with the monitors of Uptime Kuma and
whether each is up, down, pending or in maintenance. Monitors that are down
come first and appear on the
[attention list](../dashboard.md#what-needs-your-attention). Waylight never
changes anything in Uptime Kuma.

## Configuration

In Uptime Kuma, add a key under _Settings → API Keys_. Then choose **Connect**
in the widget and enter the address and the key.

The connection is tested before it is kept. It is saved as a named connection
([Integrations](integrations.md)) with the key encrypted, and is renamed or
removed under _Settings → Connections_. The module keeps no settings of its
own, so it needs the `integrations` module, and only admins set it up.

The widget shows every Uptime Kuma connection. Choose single ones in the widget
settings.

Uptime Kuma stops accepting the user name and password on its metrics as soon
as the first API key exists. Anything else that reads them has to use a key
too.

## Limits

- Not tested against a real installation yet. The module follows the
  [Prometheus integration](https://github.com/louislam/uptime-kuma/wiki/Prometheus-Integration)
  of Uptime Kuma 1.23 and 2.x and is tested against example answers. A newer
  version that has the metrics switched off by default needs them enabled in
  its settings.
- Status pages, a login with user name and password and an instance with
  authentication switched off but no key are not supported.
- Only the name and the state of a monitor are shown: no response times, uptime
  figures, certificates or history.
- Paused monitors and monitors that have not been checked yet are not in the
  metrics. Groups are left out, since their monitors are listed.
- The attention list has one entry for Uptime Kuma, which names up to three
  monitors that are down. It is checked every two minutes at most.
- At most 50 monitors are listed; the widget counts the rest. Metrics above
  16 MiB are not read.

## Outbound requests

`GET /metrics` at the addresses of the connections only, with the API key in
the `Authorization` header, while an Uptime Kuma widget is open or the
connection status is checked, at most every 30 seconds.

A refused key is not retried for five minutes unless the connection changes.
Uptime Kuma allows 60 requests a minute with API keys and refuses further ones
like a wrong key.

## API

`GET /api/uptimekuma/monitors` (optionally `?connection=<id>`, repeated), see
`api/modules/uptimekuma.yaml`.

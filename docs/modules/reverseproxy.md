# Traefik, Nginx Proxy Manager

**What it does:** one read-only widget with the proxy hosts of Nginx Proxy
Manager and the HTTP routers of Traefik. Entries with errors come first, and
certificates that have expired or expire within 14 days are highlighted. Both
appear on the [attention list](../dashboard.md#what-needs-your-attention).
Waylight never changes anything at a proxy.

## Configuration

Choose **Connect** in the widget, pick the proxy and enter its address.

- **Traefik:** the [API](https://doc.traefik.io/traefik/reference/install-configuration/api-dashboard/)
  has to be enabled. Enter the address without `/dashboard` or `/api`, for
  example `http://proxy.example.lan:8080`. User name and password are only
  needed when a basic auth middleware protects the API; leave both empty
  otherwise.
- **Nginx Proxy Manager:** enter the address of the admin interface, for
  example `http://proxy.example.lan:81`, and the email address and password of
  an account. Create one that may only view proxy hosts and certificates. Its
  item visibility has to be _All items_ to see what others created.

The connection is tested before it is kept. It is saved as a named connection
([Integrations](integrations.md)) with the password encrypted, and is renamed
or removed under _Settings → Connections_. The module keeps no settings of its
own, so it needs the `integrations` module, and only admins set it up.

The widget shows every reverse proxy connection. Choose single ones in the
widget settings. Traefik routers are listed without the provider, except where
two have the same name.

## What counts as an error

| Proxy | Error | Warning | Disabled |
| --- | --- | --- | --- |
| Traefik | router status `disabled`, which Traefik sets when it cannot use the router | router status `warning` | not possible |
| Nginx Proxy Manager | nginx rejected the configuration of an enabled host | not reported | host switched off |

## Limits

- Not tested against a real Traefik or Nginx Proxy Manager yet. The module
  follows the API of Traefik 3 and of Nginx Proxy Manager 2 as found in their
  source code and is tested against example answers.
- Certificate expiry from Traefik needs Traefik 3.7 or newer, the first with a
  certificate list in its API. Older versions show routers only.
- Whether the server behind a host or router answers is not checked. Error
  messages of the proxy are not shown; look them up in the proxy.
- Traefik's TCP and UDP routers, services and middlewares are not read, nor
  are redirection hosts, 404 hosts and streams of Nginx Proxy Manager.
- Digest auth, forward auth and client certificates in front of Traefik's API
  are not supported, nor are accounts with two-factor sign-in at Nginx Proxy
  Manager.
- Certificates have to be trusted by this server when the address starts with
  `https://`.
- The limit of 14 days suits certificates that are renewed weeks ahead.
  Short-lived ones, for example from an internal CA, are always highlighted.
- Nginx Proxy Manager lists certificates no host uses as well; an expired one
  stays highlighted until you delete it.
- At most 10 connections are read at once, taking turns between the two
  proxies.
- At most 50 hosts and 20 certificates are listed; the widget counts the rest
  of the hosts and of the expiring certificates. Answers above 16 MiB are not
  read.
- The attention list has one entry for the reverse proxies, which names up to
  three hosts with errors, or else up to three certificates.

## Outbound requests

To the addresses of the connections only, while a reverse proxy widget is open
or the connection status is checked, at most every minute:

- Traefik: `GET /api/http/routers` and `GET /api/certificates`, with the user
  name and password in the `Authorization` header when set.
- Nginx Proxy Manager: `POST /api/tokens` with the email address and password,
  then `GET /api/nginx/proxy-hosts` and `GET /api/nginx/certificates` with the
  token, which is not kept.

A refused sign-in is not retried for 15 minutes unless the connection changes.

## API

`GET /api/reverseproxy/overview` (optionally `?connection=<id>`, repeated), see
`api/modules/reverseproxy.yaml`.

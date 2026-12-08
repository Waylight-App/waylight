# Portainer

**What it does:** one read-only widget with the environments of Portainer and
the state of the containers in them. Unreachable environments and failed
containers also appear on the
[attention list](../dashboard.md#what-needs-your-attention). Waylight never
changes anything in Portainer.

For the containers of the host Waylight itself runs on, the
[Docker widget](../host-integrations.md) needs no Portainer.

## Requirements

- A Portainer that offers
  [access tokens](https://docs.portainer.io/api/access).
- An address Waylight can reach, by default `https://…:9443`. Plain `http://`
  works where Portainer has it enabled, but sends the token unencrypted.

## Configuration

1. In Portainer, open your user name → _My account_ → _Access tokens_ →
   _Add access token_ and copy the token; it is shown once.
2. Choose **Connect** in the widget and enter the address, for example
   `https://portainer.example.lan:9443`, and the token. An address copied from
   the web interface works too; the setup drops what follows `#`.

A token has all rights of its user and cannot be limited further. Waylight only
reads, but consider creating a separate user that has access to just the
environments to show. Which environments are listed depends on that access.

Portainer comes with a self-signed certificate. Enter its SHA-256 fingerprint to
trust exactly that certificate; your browser shows it in the certificate
details, or run:

```sh
openssl s_client -connect portainer.example.lan:9443 </dev/null | openssl x509 -noout -fingerprint -sha256
```

Leave the field empty when the certificate is signed by a CA this server
trusts. After Portainer gets a new certificate, save the new fingerprint.

The connection is tested before it is kept. It is saved as a named connection
([Integrations](integrations.md)) with the token encrypted, and is renamed or
removed under _Settings → Connections_. The module keeps no settings of its
own, so it needs the `integrations` module, and only admins set it up.

The widget shows every Portainer connection. Choose single ones in the widget
settings.

## What is shown

- Per environment the number of running, stopped and unhealthy containers and
  the containers themselves, troubled ones first.
- A container needs attention by the same rules as in the Docker widget: it is
  unhealthy, restarting or dead, or it exited with an error. One that finished
  cleanly or was stopped on purpose does not count.
- An environment is unreachable when Portainer reports it as down, and for an
  Edge agent when it has not checked in lately.
- Edge agent environments show the counts of Portainer's last snapshot, without
  a container list. Reading the containers would open a tunnel to the device
  and keep it open. Until Portainer has a snapshot, the widget says so.

## Limits

- Not tested against a real Portainer yet. The module follows the API
  documentation and source of Portainer 2.x and is tested against example
  answers.
- Kubernetes and Azure environments are listed without their containers.
- Starting, stopping, logs, stacks, services, images and volumes are not
  supported.
- Signing in with a user name and password is not supported.
- At most 10 connections are read at once, and per connection the first 20
  environments by name; the widget counts the others. At most 50 containers per
  environment are listed. An answer larger than 4 MiB is not accepted.

## Outbound requests

To the addresses of the connections only, while a Portainer widget is open or
the connection status is checked, at most every 30 seconds: `GET /api/endpoints`
and, for each reachable Docker environment without an Edge agent,
`GET /api/endpoints/{id}/docker/containers/json`. The token is sent in the
`X-API-Key` header.

A refused token is not retried for 15 minutes unless the connection changes or a
connection check succeeds.

## API

`GET /api/portainer/overview` (optionally `?connection=<id>`, repeated), see
`api/modules/portainer.yaml`.

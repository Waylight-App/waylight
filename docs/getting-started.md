# Getting started

This guide gets Waylight running and takes you through the first login.
It takes about ten minutes.

## Pick an installation

| You have … | Use | Guide |
| --- | --- | --- |
| A server that already runs Docker | Docker Compose | below |
| A Debian, Ubuntu or Raspberry Pi OS machine without Docker | The `.deb` package, a hardened systemd service | [Native install](native-install.md) |
| A spare Raspberry Pi and nothing else | The ready-made SD card image, updates itself | [Raspberry Pi](raspberry-pi.md) |

All three run the same program and store the same database, so you can move
between them later. Docker Compose is the most common setup and the one this
page describes.

## Install with Docker Compose

You need git and Docker with the Compose plugin. The repository is only used for
`compose.yaml`, the example configuration and a few optional helper scripts;
the image itself comes from `ghcr.io/waylight-app/waylight` (amd64 and
arm64).

```sh
git clone https://github.com/Waylight-App/waylight.git
cd waylight
cp .env.example .env
sed -i "s|^SECRET_KEY=.*|SECRET_KEY=$(openssl rand -base64 32)|" .env
sudo docker compose up -d --wait
```

`--wait` returns once the container reports healthy, so the setup token is in
the log by then.

`SECRET_KEY` encrypts the passwords and tokens you later enter for your
integrations. Keep a copy somewhere safe: a database backup is of limited use
without it.

Two settings in `.env` are worth a look before you go further:

- `BIND_ADDRESS`: set it to your server's LAN address so the port is not
  published on every interface.
- `ALLOWED_CIDRS`: the networks that may open the app. The default allows
  loopback and all private ranges. Narrow it if your LAN is shared.

Every other variable is described in the [configuration reference](configuration.md).

## Create your account

The first start prints a one-time setup token to the log:

```sh
sudo docker compose logs waylight | grep setup_token
```

Open `http://<server-ip>:8090`, enter the token and choose a password of at
least 12 characters. The token stops working as soon as the account exists.

After the login a setup wizard opens, one screen per step. Every step can be
skipped, *Set up later* closes the wizard, and everything can be changed in
the settings.

1. **Your name** for the greeting, the **language** and **your place**, found
   by search or with *Use my location* (the browser asks first). The place is
   saved as *Home* and used by weather, rain radar, fuel prices and
   departures. Times follow the time zone of the device you use; Waylight has
   no time zone setting of its own.
2. **Look**: a design and an accent colour, applied right away.
3. **Name of this Waylight**, only when the branding of the organisation
   edition is licensed.
4. **Widgets**: start from a template (Family, Homelab or Work, see
   [Templates](dashboard.md#templates)), switch single widgets on or off, or
   choose *Empty*.
5. **Search**: examples of questions to try.

People you invite later get the same wizard without the instance name, and
without the widget step once their dashboard has content.

The first start also creates example data: to-dos, a welcome note and an
example dashboard with a *Home* and a *Server* tab behind the wizard. If you
tick *Load examples from the internet* on the setup screen, you also get news
feeds, bookmarks, service tiles and the weather of an example place; see
[what that connects to](outbound-requests.md#examples-from-the-internet).
Choosing a template or *Empty* in the widget step replaces the example
dashboard; skipping the step keeps it. The example to-dos, notes and bookmarks
stay in every case; delete them whenever you like. If you set
`SAMPLE_DATA=false` before the first start, there is no example data or
example dashboard.

Widgets and settings for a home server or network (Docker, Proxmox,
Pi-hole, …) are shown on a new installation. If you do not need them, set
**Settings → Appearance → The start page shows** to *Everyday*. Switching
only shows or hides widgets and settings and never deletes anything.

A short guided tour follows the wizard. You can restart it later under
Settings → About.

## Secure the account

Two steps are worth doing right away:

1. **Turn on two-factor authentication** under Settings → Account. You get
   ten recovery codes; store them outside Waylight.
2. **Do not forward the port on your router.** Use a VPN such as WireGuard to
   reach the dashboard from outside. If you want HTTPS, a public name or
   passkeys, put Waylight behind a [reverse proxy](reverse-proxy.md).

## Next steps

- [First steps](first-steps.md) shows you how to arrange tabs and widgets.
- [Backups](backups.md) explains what is backed up automatically and how to
  copy backups off the server.
- [Updates](updates.md) covers updating, pinning a version and rolling back.

## If something goes wrong

**The page does not load.** Check that the container is healthy with
`sudo docker compose ps`. If your browser runs on a network outside
`ALLOWED_CIDRS`, the server refuses the connection and logs the address it
rejected: `sudo docker compose logs waylight | grep -i denied`.

**You lost the setup token.** Run the `grep` command above again; the token
is printed on every start until the account exists.

**You forgot your password.** Reset the account and set it up again with a
new token. This removes the owner's sign-in data (password, two-factor,
passkeys, sessions); your tabs, widgets and everything in them stay.

```sh
sudo docker compose exec waylight /waylight reset-account
sudo docker compose restart waylight
sudo docker compose up -d --wait
sudo docker compose logs waylight | grep setup_token
```

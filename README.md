# Waylight

[![CI](https://github.com/Waylight-App/waylight/actions/workflows/ci.yml/badge.svg)](https://github.com/Waylight-App/waylight/actions/workflows/ci.yml)

**The self-hosted start page for your household: your day and your home
server on one page.**

[Try the live demo](https://demo.getwaylight.app/): sample data, no sign-up.

![A widget is added to a tab, dragged and resized, then the page switches to dark mode](docs/screenshots/start-page.gif)

Arrange widgets on tabs, in the spirit of iGoogle: the weather, your
calendar, to-dos and the next train next to the state of your home server,
its containers and its backups. It runs as one small program with an SQLite
database, on a home server, a NAS or a Raspberry Pi.

- **Lean.** One binary with the web interface built in, a container image
  under 12 MB and under 85 MB of memory when idle. CI enforces these budgets
  ([ADR 0011](docs/adr/0011-lean-by-default.md)).
- **Private by default.** Sign-in is always on, with optional two-factor
  authentication or passkeys, a network allow-list and no telemetry. Every
  outside request is listed
  ([outbound requests](docs/outbound-requests.md)).
- **Least privilege.** Read-only Docker access, no WireGuard keys in the
  container, and every action that changes another system is off until you
  list exactly what may be changed ([security model](docs/security-model.md)).
- **Accessible.** Works with keyboard and screen reader and aims for WCAG
  2.2 AA; automated checks in CI cover every main view and dialog
  ([accessibility](docs/accessibility.md)).
- **Modular.** More than 60 modules, from notes and habits to Proxmox, Home
  Assistant and Jellyfin, and each one can be switched off
  ([features](docs/features.md)).

<details>
<summary>Screenshots (home, dark mode, server tab, mobile, Dark Amber theme)</summary>

![The Home tab with the evening card, to-dos, notes, calendar, bookmarks and news](docs/screenshots/home-desktop-light.png)

| Dark mode                                                        | Server tab                                                                                       |
| ---------------------------------------------------------------- | ------------------------------------------------------------------------------------------------ |
| ![Home tab in dark mode](docs/screenshots/home-desktop-dark.png) | ![Server tab with services, system metrics and Docker](docs/screenshots/server-desktop-dark.png) |

| Mobile (light)                                                  | Mobile (dark)                                                 |
| --------------------------------------------------------------- | ------------------------------------------------------------- |
| ![Mobile layout, light](docs/screenshots/home-mobile-light.png) | ![Mobile layout, dark](docs/screenshots/home-mobile-dark.png) |

| Dark Amber theme                                                                 | Widget picker                                                              |
| -------------------------------------------------------------------------------- | -------------------------------------------------------------------------- |
| ![Home tab in the Dark Amber theme](docs/screenshots/home-amber-dark-desktop.png) | ![Widget picker in dark mode](docs/screenshots/picker-desktop-dark.png) |

The screenshots are taken from a demo instance with every release
([demo mode](docs/demo.md)).

</details>

## Quick start

With git, Docker and the Compose plugin:

```sh
git clone https://github.com/Waylight-App/waylight.git
cd waylight
cp .env.example .env
sed -i "s|^SECRET_KEY=.*|SECRET_KEY=$(openssl rand -base64 32)|" .env
sudo docker compose up -d --wait
sudo docker compose logs waylight | grep setup_token
```

Open `http://<server-ip>:8090`, enter the setup token and choose a password.
[Getting started](docs/getting-started.md) explains each step and what to
secure first.

No Docker? There is a [Debian package](docs/native-install.md) that runs as a
hardened systemd service, and a [Raspberry Pi image](docs/raspberry-pi.md)
you flash with Raspberry Pi Imager and that updates itself.

## Documentation

The [documentation](docs/index.md) is organised by what you want to do:

- **Deciding:** [what Waylight is and is not](docs/about.md),
  [features](docs/features.md), [comparison with Homarr, Homepage, Glance
  and Dashy](docs/comparison.md), [FAQ](docs/faq.md)
- **Using:** [first steps](docs/first-steps.md),
  [tabs and widgets](docs/dashboard.md), [search](docs/search.md),
  [accounts, guests and kiosk displays](docs/accounts.md)
- **Running:** [configuration](docs/configuration.md),
  [backups](docs/backups.md), [updates](docs/updates.md),
  [host integrations](docs/host-integrations.md),
  [notifications](docs/notifications.md), [reverse proxy](docs/reverse-proxy.md)
- **Developing:** [development setup](docs/development.md),
  [developer guide](docs/developer-guide.md),
  [architecture](docs/architecture.md), [decision records](docs/adr/README.md)

## Contributing

Contributions are welcome. [CONTRIBUTING.md](CONTRIBUTING.md) covers the
setup, the rules for pull requests, new modules and translations. Planned
work is on the [roadmap](ROADMAP.md); the changelog of every version is in
the [release notes](https://github.com/Waylight-App/waylight/releases), which
the release pipeline writes from the merged pull requests. Issues labelled
[good first issue](https://github.com/Waylight-App/waylight/labels/good%20first%20issue)
name the files and tests to touch and are a good way in. Questions and
ideas go to [Discussions](https://github.com/Waylight-App/waylight/discussions).
Please follow the [Code of Conduct](CODE_OF_CONDUCT.md), and report security
problems as described in [SECURITY.md](SECURITY.md).

## Licence

[MIT](LICENSE) for everything outside `ee/`. The directory [`ee/`](ee/README.md)
holds the features for organisations and is not open source: it is under the
[Elastic License 2.0](ee/LICENSE.md), needs a licence key and never becomes
MIT.

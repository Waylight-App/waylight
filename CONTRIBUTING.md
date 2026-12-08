# Contributing

Thanks for your interest in Waylight! Please follow our
[Code of Conduct](CODE_OF_CONDUCT.md). Planned work is in the
[roadmap](ROADMAP.md), and issues labelled
[good first issue](https://github.com/Waylight-App/waylight/labels/good%20first%20issue)
are a good place to start.

Do not report security vulnerabilities in a public issue or pull request.
[SECURITY.md](SECURITY.md) describes how to report them privately.

## Where things go

| You have | Go to |
| --- | --- |
| A question or a setup problem | [Q&A](https://github.com/Waylight-App/waylight/discussions/categories/q-a) |
| An idea | [Ideas](https://github.com/Waylight-App/waylight/discussions/categories/ideas); accepted ideas become an issue |
| A bug | The [bug report form](https://github.com/Waylight-App/waylight/issues/new/choose) |
| Something you built with Waylight | [Show and tell](https://github.com/Waylight-App/waylight/discussions/categories/show-and-tell) |

## Pull requests

Comment on an issue before you start, so that nobody works on it twice. Every
pull request is reviewed, and the maintainer decides whether it is merged.

## Development setup (about 10 minutes)

Requirements: Go (version in `go.mod`), Node.js 22 or newer, `make`, and
Docker only if you want to build the image.

```sh
git clone https://github.com/Waylight-App/waylight.git && cd waylight
make deps          # Go modules, npm packages and the code generators
make ci            # lint, architecture tests, unit tests, type check, build
cp .env.example .env && sed -i "s|^SECRET_KEY=.*|SECRET_KEY=$(openssl rand -base64 32)|" .env
make run           # terminal 1: backend on :8090, data in ./data
cd web && npm run dev   # terminal 2: Vite with hot reload, proxies /api to :8090
```

Open the URL printed by Vite, enter the setup token from the backend log and
pick a password; the sample data fills the dashboard. Add `DEMO_MODE=true` to
`.env` to skip the setup entirely (see [docs/demo.md](docs/demo.md)). The
end-to-end smoke test runs with `cd web && npx playwright install chromium`
once and then `make smoke`.

## Rules

1. Read [docs/architecture.md](docs/architecture.md). Every change must
   respect the dependency rule; `make lint` and `make test` enforce it.
2. Every change starts with an issue (use the issue forms); new ideas are
   discussed first (see [where things go](#where-things-go)). Pull requests
   reference it with `Closes #<number>`. Keep changes small and focused. New features usually belong in a module
   (see [adding a module](docs/adding-a-module.md)).
3. Code, comments and documentation are written in English. Exported Go
   identifiers get GoDoc comments starting with their name; comments explain
   *why*, not *what*.
4. Commit messages follow [Conventional Commits](https://www.conventionalcommits.org/)
   (`feat:`, `fix:`, `docs:`, `refactor:`, `test:`, `chore:` …).
5. Run `make ci` before opening a pull request. If you change a DTO, run
   `make generate` and commit the generated TypeScript types.
6. Significant decisions get an ADR in `docs/adr/`.
7. **Lean by default** ([ADR 0011](docs/adr/0011-lean-by-default.md)): prefer
   the standard library, lazy-load what the first paint does not need, and
   justify every new runtime dependency in the PR. CI fails when a budget in
   `budgets.json` is exceeded.

## Licence of contributions

- Contributions to everything outside `ee/` are made under the MIT licence,
  the same licence the code is published under. There is nothing to sign.
- The directory `ee/` is under the [Elastic License 2.0](ee/LICENSE.md) and is
  also sold under commercial terms, which only works while one party holds
  the rights to it. Please open an issue before working on `ee/`; such a pull
  request needs a written agreement with the maintainer first.

## Adding a module

New to the code base? Follow the [developer guide](docs/developer-guide.md):
it builds a quote-of-the-day widget from scratch and explains every ring.

Scaffold a complete module with one command:

```sh
make new-module NAME=recipes TITLE="Recipes"
```

This creates `internal/modules/recipes` (domain, use case, gateway with a
migration, presenter, controller, module wiring, all with tests) and
`web/src/features/recipes` (domain, use case, API adapter, widget, tests,
`i18n/en.ts` and `de.ts`). The glue is made of **files of the module itself**,
so the generator edits no existing file and parallel module branches do not
conflict (#193): `cmd/server/module_recipes.go`, `web/src/app/widgets/recipes.ts`,
`web/src/app/services/recipes.ts`, `web/src/shared/i18n/locales/server-de/recipes.ts`
and `docs/modules/recipes.md`. tygo and the backend message catalogue find the
module by convention (`make generate`). The result passes `make ci` unchanged;
then replace the example `Item` entity with your own model.

A module that needs a settings section adds `web/src/app/settings/<name>.ts`
(see `settings/proxmox.ts`). Describe the module in `docs/modules/<name>.md`
and add one line to the [feature overview](docs/features.md).

A module that should answer in the smart search (`/` or `Ctrl+K`, #155) adds
`web/src/app/search/<name>.ts` with `defineSearch` (see `search/speedtest.ts`): its
intents as data (terms, weights, optional slots) and a source that wraps the
existing use cases and returns one of the five answer kinds. Add a few lines to
the regression table in `web/src/app/search/search.test.ts`.

**Keep it that way:** do not append to shared lists (`modules.go`, `widgets.ts`,
`container.ts`, `en.ts`, `de.ts`, `tygo.yaml`). The few files every module may
still touch are listed in [docs/modules/README.md](docs/modules/README.md).

## Adding an integration

Integrations (Home Assistant, Pi-hole, Jellyfin, …) are tracked in
[#91](https://github.com/Waylight-App/waylight/issues/91). Every integration
follows the same pattern:

1. **Scaffold** a module with `make new-module NAME=pihole`.
2. **Domain types independent of the vendor:** model what the widget shows
   (e.g. `DNSStats` with queries and blocked share), not the vendor's JSON.
3. **Provider port** in the use case ring (e.g. `StatsProvider`); the vendor
   client is a gateway adapter implementing it. A second vendor (AdGuard Home
   vs. Pi-hole) is then just another adapter.
4. **Opt-in outbound requests:** nothing is contacted until the user saves a
   URL in the settings. Use the shared HTTP client passed to `New`, set
   timeouts, cache results in the use case and add the host to
   [outbound requests](docs/outbound-requests.md).
5. **Encrypted secrets:** API keys and passwords go through the `Cipher`
   (`SECRET_KEY`, AES-256-GCM) and are only ever returned as "set / not set".
6. **Demo:** if the widget should look good in the demo, add a fixture to
   `internal/platform/demo/transport.go`.

Anything that only needs to show a value from a JSON endpoint does not need
its own module: use the generic JSON widget
([#48](https://github.com/Waylight-App/waylight/issues/48)).

## Sharing a municipality's waste calendar

The waste widget reads the collection dates from an ICS address that the user
enters. There is no list of municipalities yet. To share one so it can be
added later, open an issue that refers to
[#695](https://github.com/Waylight-App/waylight/issues/695) and give:

- **Place:** municipality name and postcode, as on the municipality's own page.
- **ICS address:** the full `https://` address that returns the calendar file
  without signing in.
- **Source page:** the municipality's page that offers the calendar, so the
  address can be checked.
- **What it covers:** the whole municipality, or only a district or a street.
  If the address depends on a street, say how it is chosen.
- **Stays valid:** whether the address is the same every year, or changes with
  the year.
- **Checked:** the date you opened the address and saw the expected dates.

Share only addresses the municipality publishes for everyone. An address that
contains a personal token or an account is not shared.

## UI texts and translations

Every text shown in the UI comes from a message catalogue (see ADR 0010).
Texts of a feature live next to it in `web/src/features/<name>/i18n/en.ts` and
`de.ts` (#193); only truly shared texts stay in `web/src/shared/i18n/locales/`.
Add the key to `en.ts` and the German text to `de.ts` and use it with
`t('feature.key', { name })`. `npm run check` fails if a German text is
missing or a key does not exist, and a unit test verifies that placeholders
match. A feature's `en.ts` declares its keys to the type system with the
`FeatureMessages` augmentation (copy it from an existing feature).

**Backend error messages** are translated too (#102): create them with
`kernel.NewPublicError(kind, "English text.")` or, with values,
`kernel.NewPublicErrorf(kind, "At most {max} items.", "max", n)` — always with
a string literal, never by concatenating strings. `make generate` extracts
them into `web/src/shared/api-client/generated/server-messages/<module>.ts`
(one file per module; a message used by several modules goes to `shared.ts`);
add the German text to `web/src/shared/i18n/locales/server-de/<module>.ts` (the
compiler lists missing keys, the English original is in a comment above each
entry). The frontend translates known messages and falls back to the English
text.

**Plain words (#699).** Texts that people see without setting up a server use
everyday words. Explain a technical term once, where it is asked for, and show
no status codes, internal names or file formats. Names that another product
shows on its own screen stay as they are, so people can find them there.

| Prefer | Avoid |
| --- | --- |
| access key, access token | API key, bearer token (outside the API tokens settings) |
| address | URL, endpoint |
| file | JSON, payload |
| certificate | TLS certificate, SSL |
| connection | integration, provider |
| does not work, cannot be reached | error code, HTTP 5xx, timeout |
| password | credential, secret |

The German texts follow the same rule: Zugangsschlüssel instead of API-Key,
Adresse instead of URL, Datei instead of JSON, Verbindung instead of
Integration.

**Adding a language** (e.g. French):

1. Copy `web/src/shared/i18n/locales/de.ts` to `fr.ts`, rename the export and
   translate the values (the type `Record<MessageKey, string>` makes the
   compiler report every missing key).
2. Register it in `catalogs` and `intlLocale` in
   `web/src/shared/i18n/i18n.svelte.ts` and add the option to the language
   select in the appearance settings.
3. Allow the code in `internal/modules/appearance/domain` (`Languages`) and
   extend the completeness test in `i18n.test.ts`.


## Releasing

Releases follow [Semantic Versioning](https://semver.org) and are cut by the
maintainer by pushing a tag on `main`:

```sh
git tag -a v1.2.0 -m v1.2.0 && git push origin v1.2.0
```

Before a minor release (x.**y**.0): review [docs/comparison.md](docs/comparison.md)
against the current versions of the compared projects and update its date.

The release workflow builds `linux/amd64` and `linux/arm64` images, pushes
`ghcr.io/waylight-app/waylight:1.2.0`, `:1.2` and `:latest`, smoke-tests both
architectures, copies the same tags to the legacy name
`ghcr.io/itadori26/waylight`, attaches an SPDX SBOM and publishes release notes generated
from the Conventional Commit messages (`scripts/release-notes.sh`, also usable
locally to preview the notes).

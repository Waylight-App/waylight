# Settings as a YAML file

Waylight can write its settings into one readable file, `waylight.yaml`, and read them back. Keep that file in Git, review changes before you apply them, or set up a second instance the same way as the first. This page explains what the file contains, how to export and apply it, and where its limits are.

## What the file contains

The file has six sections. Each one belongs to a module and is written in the order below:

| Section | Contents |
|---|---|
| `appearance` | Colour scheme, accent colour, background image, language, greeting, launcher, profile and custom CSS |
| `search` | Web search provider, whether results open in a new tab, the quick capture prefixes, your `!` shortcuts and your own keywords |
| `services` | The service tiles you created yourself, in display order |
| `integrations` | Named connections to a service (service, name and address), sorted by service and name; their credentials are entered in the settings |
| `bookmarks` | Bookmarks without a folder, then each folder with its bookmarks |
| `dashboard` | Tabs with their background, default-tab rules and widgets, including each widget's settings and its place in the phone layout |

The file never contains passwords, API tokens or other secrets, and nothing that changes on its own such as notes, to-dos or feed items. Those belong in [backups](backups.md) and the JSON export.

A short example:

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/Waylight-App/waylight/main/docs/schema/waylight.v1.schema.json
version: 1
appearance:
  theme: dark
  accentColor: "#3b6ef5"
services:
  - name: Jellyfin
    url: https://jf.${HOME_DOMAIN}
    icon: 🎬
bookmarks:
  - title: Router
    url: http://192.168.178.1
  - folder: Work
    bookmarks:
      - { title: Wiki, url: "https://wiki.${HOME_DOMAIN}", tags: [docs] }
dashboard:
  tabs:
    - name: Home
      rules: [{ days: [1, 2, 3, 4, 5], from: "07:00", to: "09:00" }]
      widgets:
        - kind: clock
          at: { x: 0, y: 0, w: 4, h: 2 }
        - kind: bookmarks
          at: { x: 4, y: 0, w: 4, h: 4 }
          phone: { order: 1, rows: 4, size: medium }
        - kind: todos
          at: { x: 8, y: 0, w: 3, h: 2 }
          size: small
```

`size` is optional: `small`, `medium`, `large` or `strip` give the widget one
of the [widget sizes](dashboard.md#widget-sizes) on the web dashboard, and
small and strip show its compact view. Without it the widget is a freely
sized tile. `at` still sets its cells.

`autoHeight: true` gives the widget a [dynamic size](dashboard.md#dynamic-size):
the web dashboard takes its height from the content, and `at.h` applies when
the option is off.

A tab with `zones: true` is laid out in [zones](dashboard.md#zones), and a
widget's optional `zone` (`today`, `mine` or `system`) moves it out of the
zone its kind gives it.

`phone.size` is optional: `small`, `medium`, `large` or `strip` place the
widget on the phone grid ([dashboard](dashboard.md#the-phone-layout)); without
it the widget takes the full width. `phone.favourite: true` marks a favourite,
which the mobile app shows first on its home screen.

Things are referred to by name, not by internal IDs, and lists keep their order. Exporting, applying and exporting again gives exactly the same file, so a diff in Git only shows what you really changed.

## Export the file

Open **Settings → Import & export** and choose **Download waylight.yaml**. Or use the API with an [API token](api-tokens.md) that has *read* access to **transfer**:

```sh
curl -H "Authorization: Bearer $WAYLIGHT_TOKEN" https://home.example.org/api/transfer/config > waylight.yaml
```

## Apply a file

On the same settings page, choose **Apply waylight.yaml** and pick the file, or send it to the API with a token that has *read & write* access to **transfer**:

```sh
curl -X POST -H "Authorization: Bearer $WAYLIGHT_TOKEN" -H "Content-Type: application/yaml" \
  --data-binary @waylight.yaml https://home.example.org/api/transfer/config
```

Waylight first reads the whole file. A YAML error, an unknown section or field (often a typo), a missing environment variable or a newer file version rejects the file, and nothing changes.

After that check, each section in the file replaces the settings of its module completely: a tile that is not in `services` is removed, a tab that is not in `dashboard` is removed with its widgets. A section that is missing from the file is not touched, so a file with only `bookmarks:` changes only the bookmarks. If one section fails its own checks, for example because a widget belongs to a disabled module, that section stays as it was and the answer names the reason; the other sections are still applied.

Some things are kept on purpose. A service tile or a tab with the same name as before keeps its internal ID, so uptime history and guest access to a tab survive. A bookmark with the same URL keeps its fetched icon and link check. Service tiles that came from Docker labels are not part of the file and are left alone.

## Coming from Homepage or Homarr

**Settings → Import & export → Import from another dashboard** reads the configuration of [Homepage](https://gethomepage.dev) or Homarr and adds it to Waylight:

- **Homepage:** choose `services.yaml`, `bookmarks.yaml` and `widgets.yaml` from its config folder, any of them. Services become tiles in their order (nested groups are flattened, since tiles have no groups), bookmark groups become folders. Of the information widgets, `datetime`, `resources` and the weather widgets with coordinates have a counterpart.
- **Homarr 1.65 and newer:** download a backup in Homarr (**Manage → Tools → Backup**) and choose the ZIP file. Every app with an http(s) link becomes a tile with its description and, if it is a URL, its icon. Addresses typed into a bookmarks widget become bookmarks in a folder named after the widget, and clock and weather widgets are carried over.
- **Homarr 0.x:** choose the board file from `data/configs`, usually `default.json`. Apps become tiles (with the external URL when there is one), `date` and `weather` widgets are carried over.

You first get a preview: how many tiles, bookmarks and widgets would be added, a list of everything that cannot be imported (service widgets such as Sonarr, icons given only by name, unsupported widgets), and the result as YAML. **Import** then applies it.

### What a Homarr backup does not bring over

- Integrations, their credentials, users, groups and permissions. Connect services again under **Settings**.
- Boards, sections, positions and sizes. Apps are one list in Homarr and become one list of tiles; supported widgets go to one new tab.
- Bookmark groups inside a widget, ping addresses, Docker container assignments, uploaded pictures, themes and custom CSS.
- All other widgets. The preview names them and how often they occur.

Homarr only offers the backup when it uses SQLite, its default; with MySQL or PostgreSQL there is nothing to upload. The ZIP also contains the key that decrypts the credentials stored in Homarr. Waylight never reads that file or the tables with credentials, and it keeps nothing of the upload, but treat the backup itself like a password file and delete it when you are done.

The importer was built from Homarr's source code and database migrations (version 2.16.0) and has not been tried with a backup from a running Homarr. If yours is not read correctly, please [open an issue](https://github.com/Waylight-App/waylight/issues) without attaching the backup.

### How an import behaves

An import only adds. A tile whose name exists, or a bookmark whose URL exists, is skipped, and the new tab (named "Homepage" or "Homarr") is only created once, so importing the same files again changes nothing. Icons are only taken when they are a full URL: icon names would make the browser load pictures from a public CDN, which Waylight avoids. Managed sections (see below) are left alone.

Imported text stays as it is: `${NAME}` in a foreign file is not replaced by an environment variable. A user name or password inside an address is removed, but a token in the rest of an address cannot be recognised, so look through the preview. One import takes at most 500 tiles, 1000 bookmarks and 12 widgets, cuts names and descriptions that are too long, and says what it left out.

## Secrets and private host names

Connections in the file carry no credential. A connection that the file keeps by service and name keeps the credential entered for it; when its address changes, the credential is dropped and has to be entered again, so it never goes to another host. Entering a credential stays possible while the file manages the section.


Any text value may contain `${NAME}`. When the file is applied, Waylight replaces it with the environment variable `NAME` of the server process, for example from your `.env` file. That keeps private domains and similar values out of the repository. An unset variable is an error rather than an empty string. Write `$${NAME}` if you need the literal text `${NAME}`.

Variables only work inside text values. A number such as a widget's coordinates cannot come from the environment.

## Editor support

The first line of an exported file points to a [JSON Schema](https://raw.githubusercontent.com/Waylight-App/waylight/main/docs/schema/waylight.v1.schema.json). Editors with the YAML language server, such as VS Code with the Red Hat YAML extension, use it to complete keys and mark mistakes while you type. Widget settings (`config`) are free-form there, because each widget defines its own; the server checks them when the file is applied.

## Managed mode

If the file should be the only source of truth, let Waylight apply it at every start. Mount it into the container and set `CONFIG_FILE`:

```yaml
services:
  waylight:
    environment:
      CONFIG_FILE: /config/waylight.yaml
    volumes:
      - ./waylight.yaml:/config/waylight.yaml:ro
```

At start, Waylight applies the file before it accepts requests. Every section must pass; if one does not, the server does not start and the log says which section failed and why. That is deliberate: a dashboard that quietly differs from the file in Git would be worse than a clear error.

The sections in the file then become read-only until the next start:

- Changes to them through the app or the API are refused with `409`. The *Edit* entry in the account menu and the `E` shortcut are disabled when the dashboard is managed, and **Settings → Import & export** lists the managed sections.
- Uploading a `waylight.yaml` or a JSON export leaves managed sections alone and reports them as "managed by CONFIG_FILE".
- Sample data is not added to managed sections after the first setup.

Actions that do not change the settings keep working: health checks and Wake-on-LAN of services, fetching titles and icons and link checks of bookmarks, Docker discovery, and saving tab templates. Sections that are not in the file stay editable as usual, so a file with only `dashboard:` locks the layout and nothing else.

To change a managed setting, edit the file and restart Waylight (`sudo docker compose restart waylight`).

## Limits

- Widget settings are copied as they are stored. A widget that points to something by ID, such as a single service, still points to that ID on another instance.
- The file has no secrets, so integration passwords and tokens have to be entered again on a new instance.
- Every widget gets a new internal ID when its tab is applied.
- In managed mode the settings dialog still shows the forms of managed sections; saving them answers with the read-only message.

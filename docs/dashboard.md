# Tabs and widgets

Everything you see in Waylight is a widget on a tab. This page explains
how to arrange them, how the phone layout works and how to make a tab open
by itself. For a guided first run, see [first steps](first-steps.md).

## Edit mode

Press `e`, or choose *Edit* in the account menu, to change the dashboard.
Edit mode shows resize handles on each widget and a `⋯` menu in its title
bar with its size, settings, duplicating and removing it, and the tab bar
gains controls for adding, renaming, moving and deleting tabs. Press `e` again or choose *Done* to
leave. There is no save button; each change is stored as soon as you make
it.

`Ctrl+Z` undoes the last change in edit mode and `Ctrl+Shift+Z` or `Ctrl+Y`
redoes it. A removed widget comes back with its settings and its content.

## Adding and arranging widgets

**+ Add widget** opens the picker. Widgets are grouped into *Everyday*,
*Information*, *Server* and *Network & integrations*. Type to filter, use the
arrow keys to move through the list and `Enter` to add it to the current
tab.

A click on a widget adds it in its default size. The ⊞ button in the corner
of each entry shows the widget in every [size](#widget-sizes) side by side
instead, with example data, so you can see what a small tile or a strip will
say before the widget is set up. Choosing a preview adds the widget in that
size.

The grid has twelve columns. Drag a widget by its title bar to move it, and
drag its right edge, its bottom edge or its lower right corner to resize it;
other widgets move out of the way. With
the keyboard, focus a widget and use the arrow keys to move it or `Shift`
with the arrow keys to resize it. A screen reader announces the new
position.

## Widget sizes

In edit mode the `⋯` menu of every widget offers the same
sizes as the phone layout: *Small*, *Medium*, *Large* and *Strip*. The size
decides what the widget shows. Medium and large tiles show the full widget.
Small tiles and strips show its compact view, one or two lines such as
*3 open · 1 overdue*, and a click on the tile opens the full widget in a
panel at the side of the screen (a sheet from the bottom on phones). `Escape`
or the close button closes the panel and puts the focus back on the tile.
Below the widget the panel offers *Edit widget* when you may change the tab
and the widget has settings, and for widgets that watch something that can
fail (services, backups, drives) admins get *Notify me when this fails*,
which opens the notification settings. Kiosk displays show the compact view
without the panel.

When a narrow window makes a medium or large tile too small for its full
view, the widget switches to its compact view instead of cutting its content
off.

Dragging an edge of a sized widget turns it into a freely sized tile; one
dragged down to a single row or to a small tile shows the compact view. With
the keyboard, `Shift` and the arrow keys step through the sizes. *Free size*
in the menu also frees a widget, which then shows the full widget. Widgets
placed before sizes existed stay free until you pick a size, so existing
dashboards keep their look.

## Dynamic size

With *Dynamic size* in its `⋯` menu, a widget is as high as its content: it
grows when there is more to show and shrinks when there is less, between two
and eight rows. A longer list, such as a news feed, scrolls beyond that. The
width stays the one you gave it, and the widgets below move along.

Newly added widgets have it switched on, unless you add them as *Small* or
*Strip*. Widgets already on a dashboard keep their height until you switch it
on. Changing the height by hand switches it off again. Clock, weather,
calendar, web page, photo frame, rain radar, Grafana panel and Tonight fit
their layout to the space they get, so they do not offer it. Phones have their
own layout and ignore it.

Some compact views carry one quick action next to the short state, so the
most common step needs no panel: habits tick off the next habit due today
and to-dos tick off the most urgent one (overdue first, then the earliest due
date). A smart home tile with one device shows its state and turns it on or
off (or runs a button, script or scene) when actions are enabled for it with
`SMARTHOME_ACTIONS_ENTITIES`. The focus timer offers **Start** or **Pause**
and shows the running phase as *Focus · 12:40*; the timer is kept per
account on the server, so the full widget, the compact view and your other
devices show the same one. The button gives feedback at once; when the server refuses, its
message is shown and nothing changes. Guests and kiosk displays do not see
quick actions.

Compact views exist for services and the status overview (*11 of 12
running*, and which service is down), the backup status, drive health, the
calendar (the next event), to-dos (the built-in list), habits, the focus
timer, smart home tiles with one device, Docker (running containers), parcels
(on the way and arriving today), the speed test (the latest measurement),
Proxmox (running guests), the DNS filter (share of blocked queries),
WireGuard (connected peers), the weather (temperature and sky at the
widget's location), electricity prices (the current price and when the
cheapest hours begin) and, with the `ee` features, presence (with chips for
your own status).
Widgets whose content is the point, such as the clock, bookmarks or
notes, show their full view at every size.

You can put the same kind of widget on a tab more than once, for example two
weather widgets for two towns. **Duplicate** copies a widget with its
settings.

## Tabs

A tab has a name, an optional background image and its own set of widgets.
In edit mode you can:

- add a tab with **+ Tab**, either empty or from a template;
- save a tab as a template, so you can stamp out similar tabs later
  (templates keep the layout and widget settings, not the content such as
  notes or to-dos);
- choose a background for one tab, which overrides the background of all
  tabs (see [background image](appearance.md#background-image));
- move tabs left and right, rename and delete them.

`1` to `9` switch to the first nine tabs.

## Templates

Waylight has four templates. The setup wizard on the first sign-in offers
Family, Homelab and Work while the dashboard is still empty or holds only the
example tabs of the sample data. All four are available when you add a tab.

| Template | Today | My things | System (admins) |
| --- | --- | --- | --- |
| Family | Tonight card, to-dos, calendar, waste collection, parcels, meal plan, chores, family board | Shopping list, birthdays, notes, countdown, habits, bookmarks, quick links | Services |
| Homelab | Tonight card, to-dos | Bookmarks, news, notes, quick links | Services, backups, host metrics, containers, drive health, internet speed |
| Work | Tonight card, calendar, to-dos, focus timer | Mail, notes, bookmarks, habits, news, countdown, quick links | Services |
| Wall tablet | Tonight card, weather, calendar, departures, birthdays, countdown, quick links | | Services |

A template creates a tab laid out in [zones](#zones) with its widgets
placed, including the phone layout. Every template starts with the Tonight card
in the Today zone, and every row of a zone fills the full width: Family adds
small tiles beside it and medium tiles below, Homelab and Work pair it with
half-width tiles, and the services span the System zone.
Status widgets in the System zone feed the attention line.
The Tonight card shows the weather of your place, which you set in the setup
wizard or on the widget. Widgets that need a service or a
setting show *Set up* or what is missing. Kiosk mode, night dimming and large
text for a wall tablet are set on the kiosk display itself;
[Set up a wall tablet](accounts.md#setting-up-a-wall-tablet) does both in
one go.

In the wizard, a template can be trimmed or extended widget by widget before
it is created. With sample data, a template or *Empty* replaces the example
tabs and removes the example services; the example to-dos, notes and
bookmarks stay. Skipping the step keeps the example tabs.

Example services are checked like your own but do not count towards the
status pill, the summary of the services widget or the attention line. Until
you add a service of your own, the pill reads *No services yet* and opens
Settings → Services. Editing an example service makes it your own.

The same templates appear when you create a tab (**+ Tab**), above your own
saved templates. They are YAML files in the format of the `dashboard`
section of [waylight.yaml](config-as-code.md), one tab each, under
`internal/modules/dashboard/adapter/configfile/templates/`; the tests check
that each one parses, places its widgets without overlap, puts every widget
in a zone and gives sized widgets the cells of their size.

## Opening a tab by default

Normally the dashboard opens the first tab. With **Open by default** you can
give any tab rules for when it should open instead. A rule combines
weekdays, a time window and client networks, and each part is optional:

| Rule | Opens the tab … |
| --- | --- |
| Mon–Fri, 06:00–09:30 | on weekday mornings |
| 192.168.10.0/24 | when the browser is in that network, for example at work over VPN |
| Sat–Sun | at weekends, all day |

A tab can have several rules; any one of them is enough. When several tabs
match, the first tab in the tab bar wins. Rules use the server's time zone
(`TZ`). Network rules see your real address only if Waylight trusts your
reverse proxy (`TRUSTED_PROXIES`, see [configuration](configuration.md)).

Right after you create a tab, a short question above the grid offers three
quick choices: mornings (06:00–10:00), weekdays from 08:00 to 17:00, and "in
this network". The last one only appears when your browser is in a private
network; it uses the /24 (IPv4) or /64 (IPv6) around your address. Each
choice becomes an ordinary rule you can change later under **Open by
default**. If you answer **No, thanks** or reload the page, the question does
not come back for that tab.

## The phone layout

On narrow screens (640 px and below) the tabs move to a navigation bar at the
bottom of the screen and the widgets are stacked in one column. The last entry
of that bar, **Widgets**, opens the widget picker to add a widget to the
current tab. By default the
order follows the desktop layout, row by row. Each tab can have its own
phone layout instead: in edit mode on a phone, move widgets up and down, make
them shorter or taller, or hide them on phones only. **Reset from desktop
layout** discards the phone layout of that tab.

Give a widget a size to place it on a grid of four columns, as on a phone's
home screen: **Small** (two by two, two side by side), **Medium** (full width,
two cells high), **Large** (four by four) or **Strip** (one cell high). Widgets
without a size keep the full width and their height. The mobile app shows the
same grid.

In the mobile app's edit mode, a star marks a widget as a favourite. The app
shows favourites first on its home screen. The web interface keeps the
favourites when you change the phone layout here.

The phone layout belongs to the tab, not to the device, so it applies to
every phone you use.

## The attention line and the system summary

When something on a tab needs a look, one line at the top says what it is,
for example *Services: 11 of 12 running · Nextcloud is down*, and how many
other things need a look as well. **View** scrolls to the widget and puts the
focus on it. The line takes the status widgets of the tab whose short state
is amber or red (services, backups, drives) and connections that stopped
working, such as an expired sign-in. It disappears when all is well. Colour
is used only for what needs action: amber asks for a look, red means
something is broken.

When exactly one service is down, the line adds when it was last reachable,
for example *Services: 11 of 12 running · Nextcloud is down · Last reachable 4
min ago*, and the service's tile in the services widget shows the same. The
time is the last successful health check; Waylight stores it for each service,
so it survives a restart. It is not shown while the service is up or if the
service has never been seen up. With two or more services down the line shows
no time, because one time would not fit them all; their tiles still show theirs.

Each tile of the services widget ends in four dots: reachable, response time
(amber above one second), certificate (amber when it expires soon, red when it
has expired) and the HTTP answer (amber for 4xx, red for 5xx). A hollow dot
means there is nothing to judge yet, for example no certificate on a plain
HTTP service. The dots use the data of the existing health check; backup state
is not part of a service and is not shown there.

The services widget can also draw a **network map**: choose *Network map* in
the widget settings and the services appear as nodes around a central host.
A node's colour follows the worst of its four dots, and its link text names
the state. The map shows up to 12 services and needs a widget at least about
300 pixels wide; a narrower widget keeps the list. It does not show real
network links, because Waylight does not know how your services connect.

**Snooze** hides the entry on the line until 06:00 the next morning in your
time zone, so a problem you already know about stops taking the top of the
page. The snooze belongs to your account and applies on every device you sign
in on. A snoozed entry comes back at once if it gets worse: an amber entry
turns red, or more things fail behind it, for example a second service goes
down. It stays visible in its widget the whole time, and the dot and the list
under Settings → Needs your attention are not affected. Snooze is not offered
to guests, kiosk displays or API tokens, and not for entries that only
appear in the summary line below, which has no snooze. The app and scripts can
read, set and end snoozes with `/api/attention/snoozes` (see the API reference);
a snooze can last at most 48 hours and an account can have 100 at a time.

A tab with two or more status widgets also gets a summary line while one of
them is amber or red, for example *Services: 12 of 12 running · Backups: 1 of
6 failed · Disk health: 3 drives healthy*. While all is well there is no
summary line. **Collapse** folds the status widgets into that line and
**Show all** brings them back. The choice is remembered per tab in this
browser; in edit mode, and while all is well, all widgets are shown.

## Zones

A tab can be laid out in three zones instead of the free grid: **Today**
(clock, weather, calendar, waste collection, to-dos), **My things** and
**System** (server and network widgets). Switch them on in edit mode with
**Zones** in the action bar above the widgets; the setting is stored with the tab.

Each widget falls into a zone by its kind. To put it somewhere else, pick
another zone in its `⋯` menu in edit mode. Within a zone the
widgets keep their size and follow the order they had in the free grid, so
switching zones off again brings back the old layout unchanged. On phones the
zones stack, one widget below the other.

Only admins see the System zone; members and guests see Today and My things.
A widget with nothing to show, such as a calendar without upcoming events, a
to-do list with nothing open or no parcels on the way, stays in its place
with a quiet empty state and one action: a small tile offers to open the
widget, where you add something or connect the source. The dashboard looks
the same outside and inside edit mode, so starting edit mode moves nothing.

Every widget names itself the same way: its icon and title in one header,
with the `⋯` menu at the end of that line in edit mode. Colour is kept
for what needs action. A running service or a healthy drive gets a neutral
mark; amber means something needs a look and red means a problem.

## Widget status

Widgets that load data from the server refresh on their own, at an interval
that suits the source. They pause while the browser tab is in the background
or the widget is scrolled out of view. Hover over a widget or move the keyboard focus into
it to see when its data was last updated and to refresh it by hand. When the data is older than expected or the last update failed, the
badge stays visible and changes colour, so a broken integration does not
look like current data.

Some widgets also have a short state: one line such as *3 open · 1 overdue*
for to-dos, *2 of 5 today* for habits or *50 min focus today* for the focus
timer, with a level (none, ok, attention, problem). Small tiles and strips
on the dashboard ([widget sizes](#widget-sizes)), the app's home screen
widgets and the watch show it instead of the full widget; it is
served at `GET /api/<module>/compact` with the same permissions as the
module's other endpoints. `GET /api/modules` lists under `compact` which
modules you may use have one, with the path and the query parameters it
takes (the smart home device needs `?entity=`), so clients do not need a list
of their own.

## Quick links

The *Quick links* widget shows up to 24 favourite bookmarks as tiles with
the icon and the full name. Open its settings to choose the bookmarks and their
order; without a choice it shows your first bookmarks. While the dashboard has
focus and no field is active, the keys `1` to `9` open the first nine links in
a new tab. Tabs are switched with `Alt+1` to `Alt+9`. If a tab holds more than
one quick links widget, the first one owns the digits. A widget three rows high
or more shows icon and name; lower or narrow widgets show icons only, with the
name in the tooltip. Only `http` and `https` links open from the keyboard.

The *Add* tile at the end creates a bookmark from a name and an address and puts
it into the widget. You can attach your own icon (PNG, JPEG, WebP, GIF or ICO);
it is scaled in the browser to 64 pixels. This helps for sites in your network,
which Waylight does not fetch icons from. Without an own icon the browser tries
`/favicon.ico` of the site and falls back to the initials. Guests, kiosk
displays and team tabs have no *Add* tile. Without a server (browser-only mode)
icons cannot be uploaded.

## Help on a widget

Every widget has a `?` in its title bar; it shows on hover, on touch screens
always, and in edit mode all the time. A card without a title
bar, such as a compact view, shows it in the top right corner instead, also on
hover and on keyboard focus. It opens a short help:
what the widget shows, how to set it up and a link to the matching page of
this documentation. Kiosk displays do not show it.

The server owns these texts, so the web interface and the app say the same.
`GET /api/help/widgets` lists the help of every widget kind you can see,
each text as a key with the text like a compact state, in German for
`?lang=de` or an `Accept-Language` that prefers German and in English
otherwise, and
`GET /api/help/docs` serves the index of this documentation that the search
uses for questions ([asking a question](search.md#asking-a-question)).

## Setting up a widget in place

A widget that is not set up shows a symbol, one short sentence and one button,
**Connect** (**Set up** for the waste calendar). The button opens the same
setup dialog for every integration: a title, one sentence on what the widget
needs, and everything it asks for on one screen as numbered steps. Each step
has a note under it that says where to find the value.

1. **Address.** Enter where the service runs, for example
   `http://192.168.178.20:2283` for Immich. For admins Waylight first looks
   for the service in the home network and offers what it found
   ("Immich found at http://172.18.0.5:2283"); entering an address by hand
   always works.
2. **Access key.** The note lists the steps in the service's own words,
   for example *Account Settings → API Keys → New API Key* in Immich, and
   *Open Immich* takes you to that page in a new tab. Paste the key or token,
   or press **Enter on phone**.

**Connect** tries the connection before it saves anything. When it works you
see a green message with real data (the number of photos and three of today's
memories, a few entities of Home Assistant, the calendars found and your next
events) and the button becomes **Done**. **Later** closes the dialog without
saving.

When the check fails, the message says why and what to try: the key was not
accepted, nothing answers at the address, something other than the expected
service answers there, or the certificate is not trusted.

When you have already saved a connection to the service under Settings, the
widget offers it first as **Use** *name*; choosing it skips the dialog.

![An Immich widget that is not set up, offering a saved connection and Connect](screenshots/setup-connection.png)

*A widget that is not connected yet.*

![The setup dialog for Immich with the address, the steps in Immich's words, the key field and a QR code](screenshots/setup-credential.png)

*The setup dialog: the address, the service's own steps, the field for the key and the QR code of Enter on phone.*

### Entering the key on your phone

Typing a long key on a keyboard you do not like is the part people skip, so
the dialog also offers **Enter on phone** next to the key. Copy the key on your
phone, scan the QR code with the Waylight app (or open `waylight://paste`)
and send it. The key appears in the field and you press *Connect* as
usual. The code behind the QR code works once, lives in memory for a few
minutes and can only be read by the account that asked for it.

### Signing in instead of pasting a key

For Nextcloud (the Nextcloud widget, the calendar and a shopping list on
Nextcloud) and for Home Assistant the dialog offers **Sign in with Nextcloud instead** or **Sign in with
Home Assistant instead** next to the key. Pressing it opens the
service's sign-in page in a new window. You sign in there and allow access,
then come back: the dialog says when it has the access and checks the
connection as usual. Nothing has to be copied, and the key never passes
through your browser. The key's field stays available at any time.

Nextcloud uses its [Login Flow v2](https://docs.nextcloud.com/server/latest/developer_manual/client_apis/LoginFlow/).
Waylight starts the flow on the Nextcloud address you entered and asks that
address every two seconds whether you have granted access, for at most ten
minutes or until you close the dialog. Nextcloud then creates an app
password named *Waylight*, which you can revoke under *Settings → Security →
Devices & sessions*. For a shopping list the Nextcloud address is taken from
the list address (the part before `/remote.php/`); other CalDAV servers keep
the pasted password.

Home Assistant uses OAuth with Waylight's own address as the client ID, so
nothing has to be registered in Home Assistant. That address comes from
`PUBLIC_URL`: Home Assistant sends your browser back to
`PUBLIC_URL/api/setup/signin/oauth/callback`, so the browser that signs in
must be able to open it. Without `PUBLIC_URL` the dialog explains this
and asks for a long-lived access token. After signing in, Waylight keeps a
refresh token, encrypted like any other key, and renews the short-lived
access token by itself. Home Assistant lists the sign-in under your profile
as a refresh token for Waylight's address; deleting it there disconnects
the widget until you set it up again.

A sign-in lives in memory only, for ten minutes, and belongs to the account
that started it. The link back from Home Assistant carries a random value
that works once; a sign-in that was not finished, or that another account
started, cannot be used.

The dialog exists for Immich, Home Assistant, the Nextcloud calendar,
Nextcloud, Grafana, Proxmox VE, Sonarr, Radarr and Prowlarr, Jellyfin and
Plex, AdGuard Home, Pi-hole, Speedtest Tracker, the FRITZ!Box, fuel prices,
qBittorrent and SABnzbd, Uptime Kuma, Traefik and Nginx Proxy Manager,
TrueNAS, Portainer, Paperless-ngx, and a CalDAV task list for the shopping
list. Where one widget covers several products, the first step asks which
one runs there. Proxmox usually runs with a self-signed certificate; pin it
under Settings → Proxmox VE, the dialog does not ask for the fingerprint.
Speedtest thresholds stay off until you set them under Settings → Speedtest
Tracker. The FRITZ!Box internet widget works without a FRITZ!Box user
(status over UPnP); the call list needs one. Fuel prices ask for a place
instead of an address and find it with the place search of the weather
module; radius (5 km) and fuel (E10) are changed in the settings. The
shopping list creates a list on Waylight with one button and offers
**Connect a list** for CalDAV, for every account that is not a guest. For
the calendar you enter the Nextcloud address, your user name and an app
password; Waylight finds your calendars itself. Immich and Home Assistant
are set up for the whole instance, so only admins see *Connect* there; every
account can connect its own calendar. The settings pages stay the place to
change a connection later.

### Waste calendar

The waste calendar has no account to connect. Its setup dialog shows the two
ways side by side: **Paste a link** to the calendar of your municipality (the
dates keep themselves up to date) or **Upload a file** you downloaded. A note
says where to look, since there is no central source: the website of the
municipality or the waste company, usually under the collection dates. The
link or file is an `.ics` calendar. The file is checked when you choose it.

### How services are found

Waylight looks only when a setup opens, never in the background. It checks
Docker containers whose image belongs to the service (when the docker
module can read the Docker API), services that announce themselves in the
local network by mDNS / DNS-SD (Home Assistant as `_home-assistant._tcp`),
the names the service usually has in a home network such as
`homeassistant.local`, and the service's default port on the gateway. Only private addresses (RFC 1918, ULA) that `ALLOWED_CIDRS`
also allows are tried, on a fixed port per service and at most twelve
requests per search; ports are never scanned. Each address must answer like
the service (Immich's ping, Home Assistant's manifest, Nextcloud's
`status.php`) before it is offered. Results are kept for three minutes and
not stored.

For mDNS Waylight sends one query per service type and search over IPv4
and collects answers for about a second; it does not listen on port 5353
or announce anything. Multicast only reaches Waylight when its container
uses the host network (`network_mode: host`) or runs outside Docker; in a
bridge network the other sources still work.

Besides Immich, Home Assistant and Nextcloud, the setup finds the FRITZ!Box
(its TR-064 description on port 49000), Jellyfin (its public system info),
Grafana (its health check) and AdGuard Home (its login page). Plex, Pi-hole,
Proxmox VE, the *arr apps, qBittorrent, SABnzbd, Uptime Kuma, Traefik, Nginx
Proxy Manager, TrueNAS, Portainer, Paperless-ngx and Speedtest Tracker are
entered by hand.

## What needs your attention

Waylight keeps a list of what needs your attention: widgets on your own tabs
that miss a setting (a departures widget without a stop) and services behind
your widgets that are not set up or stopped answering (Immich, Home
Assistant, Nextcloud, Grafana, the FRITZ!Box, Proxmox, the media server,
Sonarr/Radarr/Prowlarr, qBittorrent/SABnzbd, Uptime Kuma, Traefik/Nginx
Proxy Manager, TrueNAS, Portainer, Paperless-ngx and Speedtest Tracker for
now). Monitors that Uptime Kuma reports as down are listed too, as are
errors and expiring certificates of the reverse proxies, pool problems and
alerts of TrueNAS, and unreachable environments and failed containers of
Portainer. Admins also see broken connections of the instance that none of
their widgets use. Shared tabs of others and integrations you never set up
are left out. Each entry names one thing to do, such as *choose a stop* or
*check again*.

In the web interface a dot with the number of entries appears in the top
bar as soon as something needs you; it is hidden while everything works.
It opens **Settings → Needs your attention**, which lists what stopped
working first and what is not set up yet below. The button next to an entry
opens the widget's own settings on its tab, opens the integration's
settings, or asks the service again. The list updates by itself while the
page is open, so a fixed entry disappears without reloading.

The app reads the same list from `GET /api/attention` (see the API
reference). A service's state is kept for two minutes; *Check again* and
closing the settings after a change ask the services right away
(`?refresh=true`).

## Services and places

**Settings → Connections & services** has two pages. *Connected services* lists every
service your widgets connect to with its state: connected, with a problem
(and the cause), or not set up yet. Each entry names the widgets that use it
and opens the service's settings; *Check all again* asks every service right
away. Admins see all services of the instance; other accounts see their own
connections and the instance services their widgets depend on. *Places*
holds the places you entered once for weather, rain radar and fuel prices
(see [Places](modules/places.md)).

## Related pages

- [Feature overview](features.md): every widget and what it can do.
- [Accounts, guests and kiosk displays](accounts.md): share tabs with others.
- [Accessibility](accessibility.md): all keyboard shortcuts.

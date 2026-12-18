# Birthdays

**What it does:** Shows the next birthdays, with the age when the year of birth is known. Entries come from four places: typed in by hand, imported from a vCard or calendar file, read from a CardDAV address book, or read from a birthday calendar link. A push reminder on the day and a line in the daily briefing are optional (#287).

## Configuration

Add the **Birthdays** widget. Its **+** button adds a person by hand; the year can stay empty.

Under **Settings → Birthdays** you can:

- **import a vCard file** (`.vcf`, as exported by most phones, Google Contacts, Outlook or Thunderbird). Only contacts with a birthday are taken; a person with the same name and day that is already in the list is skipped, so importing the same file twice does no harm.
- **import a calendar file** (`.ics`, or `.cal` when it contains iCalendar data). The file is imported once, like a vCard file; the entries can be deleted in the widget.
- **connect a birthday calendar** by its subscription link (`https://`, `http://` or `webcal://`). Use a calendar that contains only birthdays, such as the birthday calendar of Google, Apple or Nextcloud Contacts. The link is read when you save and then every six hours; its entries replace the previously synced ones and are changed or removed in the calendar itself. Each all-day event is one birthday: month and day come from the start date, the start year is the year of birth (1604, which Apple uses for "unknown", counts as no year), and the name is the event title without wording such as "birthday", "Geburtstag von" or a trailing "(1990)". Timed events and events without a title are skipped. If your calendar starts the events in the year they were created instead of the year of birth, the ages are wrong; in that case leave the year out when you create them. Clearing the field removes the calendar and its entries.
- **connect a CardDAV address book**, for example Nextcloud (`https://cloud.example.org/remote.php/dav/addressbooks/users/<name>/contacts/`). Use an app password. The address book is read when you save and then every six hours; its entries replace the previously synced ones and are changed or removed in the address book itself, not in Waylight.
- **turn on the reminder**: at the chosen time each day, one push per birthday through the notification channels. It covers the birthdays the admin sees; those not shared with everyone stay out of the timeline, which every account can read.

The daily briefing gets a **Birthdays** section with today's and tomorrow's birthdays; it can be switched off or moved in the briefing's settings like the other sections.

## Outbound requests

Only to the CardDAV server and the calendar link you enter: one `REPORT` or `GET` request each when you save and every six hours. Nothing goes out until an address book or calendar is connected. The calendar link may contain a private token; it is stored with your settings and left out of data exports. The password is stored encrypted and never sent to the browser.

## Limits

At most 2,000 entries; a calendar file or feed is read up to 5 MB. Recurrence rules, time zones and attendees are ignored: only the start date of each all-day event is used. Untested with calendars from providers other than the formats above. A birthday on 29 February is shown on 28 February in other years. Contacts without a name or without a valid `BDAY` are skipped.

## API

`GET /api/birthdays?limit=5`, `POST /api/birthdays`, `DELETE /api/birthdays/{id}`, `POST /api/birthdays/import` (vCard or calendar file), `GET`/`PUT /api/birthdays/settings` – see `api/modules/birthdays.yaml`.

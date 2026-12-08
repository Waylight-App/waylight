# Team calendar

With a licence key that includes `absences` ([licence keys](licence-keys.md)),
which covers absences and the team calendar, members and admins share
their connected Google and Microsoft calendar accounts with a group or with
everyone. This needs a server built with the `ee` features. Calendar
subscriptions are [shared without a licence](modules/calendar.md#share-a-calendar).

## Share an account

Under **Settings → Team calendar**, choose who sees each connected account:
only you, everyone, or one of your groups (admins can pick any group).
Sharing an account shares the calendars you enabled for your agenda. Its
events are read with your connection; when its token needs renewing, it is
renewed and stored as yours, whoever opened the calendar, so your connection
keeps working.

## What others see

- The events are added to each person's agenda when it is shown, with that
  person's groups at that moment: leaving the group or a removed key hides
  them at once.
- Guests and kiosk displays keep seeing the owner's calendars, nothing
  shared.

## API

| Method | Path | |
| --- | --- | --- |
| GET | `/api/teamcalendar/accounts` | Your own connected accounts with `id`, `name`, `visibility` |
| PUT | `/api/teamcalendar/accounts/{id}` | `{visibility}`: `private`, `everyone` or `group:<id>` |

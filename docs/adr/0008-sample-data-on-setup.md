# 0008 – Sample data after the first setup

- Status: Accepted
- Date: 2026-11-10

## Context

An empty start page does not show what the application can do; new users
would have to discover every widget and setting on their own.

## Decision

When the account is created, the auth module notifies a `SetupObserver`
output port. The composition root implements it by calling every module
that implements the optional `modules.Seeder` interface. Each module seeds
only its own data through an idempotent use case (it does nothing if the
module already has data), so modules stay independent and a reset followed
by a second setup creates no duplicates. A module whose examples make the
server or the browser connect to the internet implements
`modules.OnlineSeeder`; the root calls it only when the owner ticked the
checkbox on the setup screen. Example feeds and service tiles
are fetched/checked in the background so the setup request stays fast.
`SAMPLE_DATA=false` disables seeding; `SAMPLE_WEATHER_LOCATION` and
`SAMPLE_FEEDS` adapt the examples.

## Consequences

- The first login shows two populated tabs (Home, Server).
- Without the checkbox, setup causes no outbound requests and the feed,
  bookmark and service examples are missing.
- New modules can contribute sample data without touching other modules.

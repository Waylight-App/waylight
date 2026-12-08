import type { TonightConfig, TonightHour, TonightWeather } from './tonight';

/** The evening starts at this hour of the day; earlier hours belong to the afternoon. */
export const EVENING_START_HOUR = 18;
/** Tomorrow morning is the commute window from this hour ... */
export const MORNING_START_HOUR = 6;
/** ... up to, but not including, this hour. */
export const MORNING_END_HOUR = 9;
/** The suggested wake-up time is this many minutes before the first appointment. */
export const WAKE_LEAD_MINUTES = 90;
/** Only appointments that start before this hour get a wake-up time. */
export const WAKE_LATEST_HOUR = 12;
/** At or below this temperature (°C) the morning counts as frosty. */
export const FROST_MAX_TEMP = 0;
/** Wet roads at or below this temperature (°C) may freeze over. */
export const ICE_MAX_TEMP = 1;
/** An hour counts as wet from this precipitation probability (%) ... */
export const WET_PROBABILITY = 50;
/** ... or from this amount of precipitation (mm), the server's rain notice rule. */
export const WET_MM = 0.2;
/** Appointments listed per day; the rest are counted on the last line. */
export const MAX_EVENTS_PER_DAY = 3;

const MINUTE_MS = 60_000;
const HOUR_MS = 60 * MINUTE_MS;
const DAY_MS = 24 * HOUR_MS;
/** Average length of a lunar cycle in days. */
const SYNODIC_MONTH = 29.530588853;
/** A known new moon (2000-01-06 18:14 UTC), the start of the count. */
const NEW_MOON_EPOCH = Date.UTC(2000, 0, 6, 18, 14);

/** The eight phases of the moon, starting at new moon. */
export const MOON_PHASES = [
  'new',
  'waxing_crescent',
  'first_quarter',
  'waxing_gibbous',
  'full',
  'waning_gibbous',
  'last_quarter',
  'waning_crescent',
] as const;
export type MoonPhase = (typeof MOON_PHASES)[number];

/** An appointment of the calendar. */
export interface TonightEvent {
  title: string;
  start: Date;
  end: Date;
  /** The calendar days of an all-day event (YYYY-MM-DD, until exclusive). */
  days?: { from: string; until: string };
}

/** An open to-do with a due date (YYYY-MM-DD). */
export interface TonightTodo {
  title: string;
  due: string;
}

export type PollenLevel = 'moderate' | 'high';
export type UVLevel = 'high' | 'very_high' | 'extreme';

/**
 * The pollen and UV index of the day after a feed's issue date, as far as
 * they call for attention. The feeds count "tomorrow" from the day they were
 * issued, so the issue time decides which day the values belong to.
 */
export interface TonightHealth {
  /** Allergens with at least moderate burden; the label is already in the UI language. */
  pollen: { label: string; level: PollenLevel }[];
  /** When the pollen feed was issued; null when unknown. */
  pollenIssued: Date | null;
  /** Null unless the UV index is high or above. */
  uv: { index: number; level: UVLevel } | null;
  /** When the UV feed was issued; null when unknown. */
  uvIssued: Date | null;
}

/** A waste type with its next collection days (YYYY-MM-DD). */
export interface TonightWaste {
  label: string;
  days: string[];
}

/** What the other features add to the card; every part is empty when its source is off or failed. */
export interface TonightAgenda {
  /** Whether the account could connect a calendar and has none. */
  calendarMissing: boolean;
  /** Appointments of today and tomorrow. */
  events: TonightEvent[];
  todos: TonightTodo[];
  waste: TonightWaste[];
  /** Names of the services that are down now. */
  servicesDown: string[];
  health: TonightHealth;
}

export const emptyAgenda = (): TonightAgenda => ({
  calendarMissing: false,
  events: [],
  todos: [],
  waste: [],
  servicesDown: [],
  health: { pollen: [], pollenIssued: null, uv: null, uvIssued: null },
});

/** One appointment of today or tomorrow. */
export interface AppointmentLine {
  kind: 'event';
  event: TonightEvent;
  tomorrow: boolean;
  /** Set on tomorrow's first appointment when it is a morning one. */
  wakeAt: Date | null;
  /** Appointments of the same day that are not listed. */
  more: number;
}

/** One line of the outlook; the card words it. */
export type OutlookLine =
  | { kind: 'services'; names: string[] }
  | { kind: 'evening'; from: number; to: number; rainFrom: Date | null; snow: boolean }
  | AppointmentLine
  | { kind: 'connect_calendar' }
  | { kind: 'morning'; min: number; frost: boolean; ice: boolean }
  | { kind: 'waste'; labels: string[] }
  | { kind: 'todos'; titles: string[] }
  | { kind: 'pollen'; items: TonightHealth['pollen'] }
  | { kind: 'uv'; index: number; level: UVLevel }
  | { kind: 'sunset'; at: Date }
  | { kind: 'moon'; phase: MoonPhase; clear: boolean };

/** The calendar day (YYYY-MM-DD) of a moment in a time zone; '' is the browser's zone. */
export function dayKey(date: Date, timeZone: string): string {
  return new Intl.DateTimeFormat('en-CA', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    timeZone: timeZone || undefined,
  }).format(date);
}

/** The hour of the day (0–23) of a moment in a time zone; '' is the browser's zone. */
export function hourOf(date: Date, timeZone: string): number {
  const h = new Intl.DateTimeFormat('en', {
    hour: 'numeric',
    hourCycle: 'h23',
    timeZone: timeZone || undefined,
  }).format(date);
  return Number(h);
}

/** The calendar day n days after a day key, by calendar arithmetic, so DST days count once. */
export function addDays(key: string, n: number): string {
  const [y, m, d] = key.split('-').map(Number);
  return new Date(Date.UTC(y ?? 1970, (m ?? 1) - 1, (d ?? 1) + n)).toISOString().slice(0, 10);
}

/**
 * The day whose evening the card describes. Until the morning window starts
 * the night still belongs to the evening before, so someone checking the
 * card after midnight sees the coming morning as "tomorrow".
 */
export function eveningDay(now: Date, timeZone: string): string {
  const today = dayKey(now, timeZone);
  return hourOf(now, timeZone) < MORNING_START_HOUR ? addDays(today, -1) : today;
}

/** The phase of the moon at a moment, from the mean lunar cycle. */
export function moonPhase(date: Date): MoonPhase {
  const age =
    ((((date.getTime() - NEW_MOON_EPOCH) / DAY_MS) % SYNODIC_MONTH) + SYNODIC_MONTH) % SYNODIC_MONTH;
  const index = Math.round((age / SYNODIC_MONTH) * MOON_PHASES.length) % MOON_PHASES.length;
  return MOON_PHASES[index] ?? 'new';
}

const isWet = (h: TonightHour) => h.precipitationProbability >= WET_PROBABILITY || h.precipitation >= WET_MM;

/** The hours of the rest of this evening, the current one included. */
function eveningHours(hours: readonly TonightHour[], now: Date, zone: string): TonightHour[] {
  const day = eveningDay(now, zone);
  return hours.filter(
    (h) =>
      h.time.getTime() + HOUR_MS > now.getTime() &&
      dayKey(h.time, zone) === day &&
      hourOf(h.time, zone) >= EVENING_START_HOUR,
  );
}

/** Whether rain in one of the hours may freeze: the temperature drops to the limit after it fell. */
function mayIce(night: readonly TonightHour[]): boolean {
  return night.some(
    (h, i) =>
      h.freezing || (isWet(h) && Math.min(...night.slice(i).map((x) => x.temperature)) <= ICE_MAX_TEMP),
  );
}

function weatherLines(w: TonightWeather, now: Date, zone: string): OutlookLine[] {
  const lines: OutlookLine[] = [];
  const evening = eveningHours(w.hours, now, zone);
  const first = evening[0];
  const last = evening[evening.length - 1];
  if (first && last) {
    const wet = evening.find(isWet);
    lines.push({
      kind: 'evening',
      from: first.temperature,
      to: last.temperature,
      rainFrom: wet?.time ?? null,
      snow: wet?.snow ?? false,
    });
  }

  const tomorrow = addDays(eveningDay(now, zone), 1);
  const morning = w.hours.filter((h) => {
    const hour = hourOf(h.time, zone);
    return dayKey(h.time, zone) === tomorrow && hour >= MORNING_START_HOUR && hour < MORNING_END_HOUR;
  });
  const morningEnd = morning[morning.length - 1];
  // A partly covered window could hide the coldest hour, so it shows only when complete.
  if (morningEnd && morning.length === MORNING_END_HOUR - MORNING_START_HOUR) {
    // Rain overnight freezes when it gets cold afterwards, so the night counts too.
    const night = w.hours.filter((h) => h.time > now && h.time <= morningEnd.time);
    const min = Math.min(...morning.map((h) => h.temperature));
    lines.push({ kind: 'morning', min, frost: min <= FROST_MAX_TEMP, ice: mayIce(night) });
  }
  return lines;
}

/** Whether a feed issued at this moment describes tomorrow with its "tomorrow" values. */
const issuedToday = (issued: Date | null, today: string, zone: string) =>
  issued !== null && dayKey(issued, zone) === today;

/**
 * The appointments of today and tomorrow that have not ended, all-day ones
 * first. Appointments of the night before the morning window belong to today.
 */
export function appointments(events: readonly TonightEvent[], now: Date, zone: string) {
  const today = eveningDay(now, zone);
  const tomorrow = addDays(today, 1);
  const sorted = [...events]
    .filter((e) => e.days || e.end > now)
    .sort((x, y) => Number(!x.days) - Number(!y.days) || x.start.getTime() - y.start.getTime());
  const covers = (e: TonightEvent, day: string) => !!e.days && e.days.from <= day && day < e.days.until;
  const isNight = (e: TonightEvent) =>
    dayKey(e.start, zone) === tomorrow && hourOf(e.start, zone) < MORNING_START_HOUR;
  return {
    today: sorted.filter((e) => (e.days ? covers(e, today) : dayKey(e.start, zone) <= today || isNight(e))),
    // An all-day event that runs on from today is listed once, under today.
    tomorrow: sorted.filter((e) =>
      e.days ? covers(e, tomorrow) && !covers(e, today) : dayKey(e.start, zone) === tomorrow && !isNight(e),
    ),
  };
}

/** The lines of one day's appointments, capped at MAX_EVENTS_PER_DAY with room for a timed one. */
function appointmentLines(events: TonightEvent[], tomorrow: boolean): AppointmentLine[] {
  const shown = events.slice(0, MAX_EVENTS_PER_DAY);
  // All-day events sort first, so they must not push every timed one off the list.
  const timed = events.find((e) => !e.days);
  if (timed && !shown.includes(timed)) shown[shown.length - 1] = timed;
  return shown.map((event, i) => ({
    kind: 'event',
    event,
    tomorrow,
    wakeAt: null,
    more: i === shown.length - 1 ? events.length - shown.length : 0,
  }));
}

/** When to get up for tomorrow's first appointment; null unless it is a morning one still ahead. */
function wakeUpFor(event: TonightEvent, now: Date, zone: string): Date | null {
  const wakeAt = new Date(event.start.getTime() - WAKE_LEAD_MINUTES * MINUTE_MS);
  return hourOf(event.start, zone) < WAKE_LATEST_HOUR && wakeAt > now ? wakeAt : null;
}

function agendaLines(a: TonightAgenda, now: Date, zone: string): OutlookLine[] {
  const today = eveningDay(now, zone);
  const tomorrow = addDays(today, 1);
  const lines: OutlookLine[] = [];
  const days = appointments(a.events, now, zone);
  const next = appointmentLines(days.tomorrow, true);
  const firstTimed = next.find((l) => !l.event.days);
  if (firstTimed) firstTimed.wakeAt = wakeUpFor(firstTimed.event, now, zone);
  lines.push(...appointmentLines(days.today, false), ...next);

  const waste = a.waste.filter((w) => w.days.includes(tomorrow)).map((w) => w.label);
  if (waste.length) lines.push({ kind: 'waste', labels: waste });
  const due = a.todos.filter((t) => t.due === tomorrow).map((t) => t.title);
  if (due.length) lines.push({ kind: 'todos', titles: due });
  const h = a.health;
  if (h.pollen.length && issuedToday(h.pollenIssued, today, zone))
    lines.push({ kind: 'pollen', items: h.pollen });
  if (h.uv && issuedToday(h.uvIssued, today, zone)) lines.push({ kind: 'uv', ...h.uv });
  return lines;
}

/**
 * The outlook of the card: what is left of today and what tomorrow starts
 * with. Lines come in the order the card shows them and drops them when space
 * runs out: problems first, then tonight, then tomorrow, then the sky.
 * Weather lines use the place's time zone, the agenda the card's.
 */
export function outlook(
  weather: TonightWeather | null,
  agenda: TonightAgenda,
  now: Date,
  cfg: TonightConfig,
): OutlookLine[] {
  const lines: OutlookLine[] = [];
  if (agenda.servicesDown.length) lines.push({ kind: 'services', names: agenda.servicesDown });
  const placeZone = weather?.timeZone || cfg.timeZone;
  const sky = weather ? weatherLines(weather, now, placeZone) : [];
  const evening = sky.filter((l) => l.kind === 'evening');
  const morning = sky.filter((l) => l.kind === 'morning');
  const plans = agendaLines(agenda, now, cfg.timeZone);
  const isToday = (l: OutlookLine) => l.kind === 'event' && !l.tomorrow;
  const connect: OutlookLine[] = agenda.calendarMissing ? [{ kind: 'connect_calendar' }] : [];
  lines.push(
    ...evening,
    ...connect,
    ...plans.filter(isToday),
    ...morning,
    ...plans.filter((l) => !isToday(l)),
  );

  if (weather) {
    const today = dayKey(now, placeZone);
    const sunset = weather.days
      .map((d) => d.sunset)
      .find((s) => s && s > now && dayKey(s, placeZone) === today);
    if (sunset) lines.push({ kind: 'sunset', at: sunset });
    const hours = eveningHours(weather.hours, now, placeZone);
    const clear = hours.length > 0 && hours.every((h) => h.clear);
    lines.push({ kind: 'moon', phase: moonPhase(now), clear });
  }
  return lines;
}

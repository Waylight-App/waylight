import type { TonightConfig, TonightHour, TonightWeather } from './tonight';

/** The evening starts at this hour of the day; earlier hours belong to the afternoon. */
export const EVENING_START_HOUR = 18;
/** Tomorrow morning is the commute window from this hour ... */
export const MORNING_START_HOUR = 6;
/** ... up to, but not including, this hour. */
export const MORNING_END_HOUR = 9;
/** The suggested wake-up time is this many minutes before the first appointment. */
export const WAKE_LEAD_MINUTES = 90;
/** At or below this temperature (°C) the morning counts as frosty. */
export const FROST_MAX_TEMP = 0;
/** Wet roads at or below this temperature (°C) may freeze over. */
export const ICE_MAX_TEMP = 1;
/** An hour counts as wet from this precipitation probability (%) ... */
export const WET_PROBABILITY = 50;
/** ... or from this amount of precipitation (mm), the server's rain notice rule. */
export const WET_MM = 0.2;
/** Appointments named in the "tonight" line; the rest are counted. */
export const MAX_EVENTS_TONIGHT = 1;

const MINUTE_MS = 60_000;
const DAY_MS = 24 * 60 * MINUTE_MS;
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

/** A timed appointment. */
export interface TonightEvent {
  title: string;
  start: Date;
}

/** An open to-do with a due date (YYYY-MM-DD). */
export interface TonightTodo {
  title: string;
  due: string;
}

export type PollenLevel = 'moderate' | 'high';
export type UVLevel = 'high' | 'very_high' | 'extreme';

/** Tomorrow's pollen and UV index, as far as they call for attention. */
export interface TonightHealth {
  /** Allergens with at least moderate burden tomorrow; the label is already in the UI language. */
  pollen: { label: string; level: PollenLevel }[];
  /** Null unless tomorrow's UV index is high or above. */
  uv: { index: number; level: UVLevel } | null;
}

/** What the other features add to the card; every part is empty when its source is off or failed. */
export interface TonightAgenda {
  /** Timed appointments of today and tomorrow. */
  events: TonightEvent[];
  todos: TonightTodo[];
  /** Waste types collected tomorrow. */
  wasteTomorrow: string[];
  /** Names of the services that are down now. */
  servicesDown: string[];
  health: TonightHealth;
}

export const emptyAgenda = (): TonightAgenda => ({
  events: [],
  todos: [],
  wasteTomorrow: [],
  servicesDown: [],
  health: { pollen: [], uv: null },
});

/** One line of the outlook; the card words it. */
export type OutlookLine =
  | { kind: 'services'; names: string[] }
  | { kind: 'evening'; from: number; to: number; rainFrom: Date | null }
  | { kind: 'events'; first: TonightEvent; more: number }
  | { kind: 'morning'; min: number; frost: boolean; ice: boolean }
  | { kind: 'first_event'; event: TonightEvent; wakeAt: Date }
  | { kind: 'waste'; labels: string[] }
  | { kind: 'todos'; titles: string[] }
  | { kind: 'pollen'; items: TonightHealth['pollen'] }
  | { kind: 'uv'; index: number; level: UVLevel }
  | { kind: 'sunset'; at: Date }
  | { kind: 'moon'; phase: MoonPhase; clear: boolean };

/** The calendar day (YYYY-MM-DD) of a moment in the configured zone. */
export function dayKey(date: Date, cfg: Pick<TonightConfig, 'timeZone'>): string {
  return new Intl.DateTimeFormat('en-CA', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    timeZone: cfg.timeZone || undefined,
  }).format(date);
}

/** The hour of the day (0–23) of a moment in the configured zone. */
export function hourOf(date: Date, cfg: Pick<TonightConfig, 'timeZone'>): number {
  const h = new Intl.DateTimeFormat('en', {
    hour: 'numeric',
    hourCycle: 'h23',
    timeZone: cfg.timeZone || undefined,
  }).format(date);
  return Number(h);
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
function eveningHours(hours: readonly TonightHour[], now: Date, cfg: TonightConfig): TonightHour[] {
  const today = dayKey(now, cfg);
  return hours.filter(
    (h) =>
      h.time.getTime() + 60 * MINUTE_MS > now.getTime() &&
      dayKey(h.time, cfg) === today &&
      hourOf(h.time, cfg) >= EVENING_START_HOUR,
  );
}

function weatherLines(w: TonightWeather, now: Date, cfg: TonightConfig): OutlookLine[] {
  const lines: OutlookLine[] = [];
  const evening = eveningHours(w.hours, now, cfg);
  const first = evening[0];
  const last = evening[evening.length - 1];
  if (first && last) {
    lines.push({
      kind: 'evening',
      from: first.temperature,
      to: last.temperature,
      rainFrom: evening.find(isWet)?.time ?? null,
    });
  }

  const tomorrow = dayKey(new Date(now.getTime() + DAY_MS), cfg);
  const morning = w.hours.filter((h) => {
    const hour = hourOf(h.time, cfg);
    return dayKey(h.time, cfg) === tomorrow && hour >= MORNING_START_HOUR && hour < MORNING_END_HOUR;
  });
  const morningEnd = morning[morning.length - 1];
  if (morningEnd) {
    // Rain overnight freezes when the morning is cold, so the night counts too.
    const night = w.hours.filter((h) => h.time > now && h.time <= morningEnd.time);
    const min = Math.min(...morning.map((h) => h.temperature));
    const coldest = Math.min(...night.map((h) => h.temperature));
    const ice = night.some((h) => h.freezing) || (night.some(isWet) && coldest <= ICE_MAX_TEMP);
    lines.push({ kind: 'morning', min, frost: min <= FROST_MAX_TEMP, ice });
  }
  return lines;
}

function agendaLines(a: TonightAgenda, now: Date, cfg: TonightConfig): OutlookLine[] {
  const today = dayKey(now, cfg);
  const tomorrow = dayKey(new Date(now.getTime() + DAY_MS), cfg);
  const lines: OutlookLine[] = [];
  const events = [...a.events].sort((x, y) => x.start.getTime() - y.start.getTime());

  const tonight = events.filter((e) => e.start > now && dayKey(e.start, cfg) === today);
  const next = tonight[0];
  if (next) lines.push({ kind: 'events', first: next, more: tonight.length - MAX_EVENTS_TONIGHT });

  const firstTomorrow = events.find((e) => dayKey(e.start, cfg) === tomorrow);
  if (firstTomorrow) {
    lines.push({
      kind: 'first_event',
      event: firstTomorrow,
      wakeAt: new Date(firstTomorrow.start.getTime() - WAKE_LEAD_MINUTES * MINUTE_MS),
    });
  }

  if (a.wasteTomorrow.length) lines.push({ kind: 'waste', labels: a.wasteTomorrow });
  const due = a.todos.filter((t) => t.due === tomorrow).map((t) => t.title);
  if (due.length) lines.push({ kind: 'todos', titles: due });
  if (a.health.pollen.length) lines.push({ kind: 'pollen', items: a.health.pollen });
  if (a.health.uv) lines.push({ kind: 'uv', ...a.health.uv });
  return lines;
}

/**
 * The outlook of the card: what is left of today and what tomorrow starts
 * with. Lines come in the order the card shows them and drops them when space
 * runs out: problems first, then tonight, then tomorrow, then the sky.
 */
export function outlook(
  weather: TonightWeather | null,
  agenda: TonightAgenda,
  now: Date,
  cfg: TonightConfig,
): OutlookLine[] {
  const lines: OutlookLine[] = [];
  if (agenda.servicesDown.length) lines.push({ kind: 'services', names: agenda.servicesDown });
  const sky = weather ? weatherLines(weather, now, cfg) : [];
  const evening = sky.filter((l) => l.kind === 'evening');
  const morning = sky.filter((l) => l.kind === 'morning');
  const plans = agendaLines(agenda, now, cfg);
  const tonightPlans = plans.filter((l) => l.kind === 'events');
  lines.push(...evening, ...tonightPlans, ...morning, ...plans.filter((l) => l.kind !== 'events'));

  if (weather) {
    const today = dayKey(now, cfg);
    const sunset = weather.days.find((d) => dayKey(d.date, cfg) === today)?.sunset;
    if (sunset && sunset > now) lines.push({ kind: 'sunset', at: sunset });
    const hours = eveningHours(weather.hours, now, cfg);
    const clear = hours.length > 0 && hours.every((h) => h.clear);
    lines.push({ kind: 'moon', phase: moonPhase(now), clear });
  }
  return lines;
}

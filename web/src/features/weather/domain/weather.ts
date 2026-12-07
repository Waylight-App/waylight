import { intlLocale, type MessageKey, t } from '../../../shared/i18n';
/** Configuration of a weather widget. */
export interface WeatherConfig {
  lat: number;
  lon: number;
  label: string;
  /** Number of forecast days to show (0–5). */
  days: number;
  /** Show official warnings (DWD, Germany only). */
  warnings: boolean;
  /** DWD pollen region (0 = no pollen section, #56). */
  pollenRegion: number;
  /** Pollen types to show (empty = all). */
  pollenTypes: PollenType[];
  /** DWD UV index city ('' = no UV index). */
  uvCity: string;
}

/** The eight allergens of the DWD pollen forecast, in season order. */
export const POLLEN_TYPES = [
  'hazel',
  'alder',
  'ash',
  'birch',
  'grasses',
  'rye',
  'mugwort',
  'ambrosia',
] as const;
export type PollenType = (typeof POLLEN_TYPES)[number];

export type PollenBurden = 'none' | 'low' | 'moderate' | 'high' | 'unknown';
export type UVLevel = 'low' | 'moderate' | 'high' | 'very_high' | 'extreme' | 'unknown';

/** Pollen forecast of one allergen; levels in DWD notation ("0-1"), '' = no data. */
export interface PollenDay {
  type: PollenType;
  today: string;
  tomorrow: string;
  todayBurden: PollenBurden;
  tomorrowBurden: PollenBurden;
}

/** Pollen and UV index of a widget; a part is null when not configured or unknown. */
export interface HealthReport {
  /** updatedAt is when the feed was issued; its today and tomorrow count from that day. */
  pollen: { regionName: string; days: PollenDay[]; updatedAt: Date | null } | null;
  uv: {
    city: string;
    today: number;
    tomorrow: number;
    todayLevel: UVLevel;
    tomorrowLevel: UVLevel;
    updatedAt: Date | null;
  } | null;
}

/** Selectable DWD pollen regions and UV cities. */
export interface HealthOptions {
  regions: { id: number; name: string }[];
  cities: string[];
}

/** The config fields of a widget without pollen and UV index. */
export const noHealth: Pick<WeatherConfig, 'pollenRegion' | 'pollenTypes' | 'uvCity'> = {
  pollenRegion: 0,
  pollenTypes: [],
  uvCity: '',
};

/** Whether the widget shows the pollen/UV section at all. */
export const wantsHealth = (c: Pick<WeatherConfig, 'pollenRegion' | 'uvCity'>): boolean =>
  c.pollenRegion > 0 || c.uvCity !== '';

/** One forecast day. */
export interface ForecastDay {
  date: Date;
  min: number;
  max: number;
  code: number;
  precipitationProbability: number;
  /** Null on polar days and nights, and where the source has none. */
  sunrise: Date | null;
  sunset: Date | null;
}

/** One forecast hour; time is the start of the hour. */
export interface ForecastHour {
  time: Date;
  temperature: number;
  code: number;
  precipitationProbability: number;
  /** Millimetres. */
  precipitation: number;
}

/** When precipitation starts within the next hours (server rule: ≥ 50 % or ≥ 0.2 mm). */
export interface RainNotice {
  from: Date;
  kind: 'rain' | 'snow';
  /** Already wet in the current hour. */
  ongoing: boolean;
}

/** Current conditions and outlook. */
export interface Forecast {
  temperature: number;
  apparentTemperature: number;
  humidity: number;
  windSpeed: number;
  /** Degrees the wind comes from (0 = north, 90 = east); null when unknown (#118). */
  windDirection: number | null;
  code: number;
  isDay: boolean;
  /** IANA time zone of the place; empty when the source has none. */
  timeZone: string;
  /** The next hours, starting with the current one. */
  hours: ForecastHour[];
  /** Null when no precipitation is due. */
  rainNotice: RainNotice | null;
  days: ForecastDay[];
  updatedAt: Date;
}

/**
 * Whether the sun is up at the place at the given moment (#853), from the
 * sunrise and sunset of the forecast days, so every display shows the same
 * icon however old its copy of the forecast is. Outside the known sun times
 * the source's own day flag decides. Mirrors Forecast.IsDayAt on the server.
 */
export function isDayAt(
  f: { isDay: boolean; days: readonly Pick<ForecastDay, 'sunrise' | 'sunset'>[] },
  now: Date,
): boolean {
  const events = f.days
    .flatMap((d) => [
      { at: d.sunrise, rise: true },
      { at: d.sunset, rise: false },
    ])
    .filter((e): e is { at: Date; rise: boolean } => e.at !== null)
    .sort((a, b) => a.at.getTime() - b.at.getTime());
  const first = events[0];
  if (!first) return f.isDay;
  const last = events.filter((e) => e.at <= now).pop();
  // Before the first sun event: the night before a sunrise, the day before a sunset.
  if (!last) return !first.rise;
  if (now.getTime() - last.at.getTime() > 24 * 3600_000) return f.isDay;
  return last.rise;
}

/** What a forecast hint warns of (#509). */
export type HintKind = 'storm' | 'frost' | 'heat' | 'rain';

/** One hint for the next days: what, and on which day (0 = today). */
export interface ForecastHint {
  kind: HintKind;
  day: number;
  date: Date;
}

/**
 * When a day earns a hint, most important first: a thunderstorm before
 * frost before heat before likely rain. Frost and heat use the daily
 * minimum and maximum, rain the daily probability of precipitation.
 */
export const hintRules: readonly { kind: HintKind; applies: (d: ForecastDay) => boolean }[] = [
  // WMO 95–99 are thunderstorms, 82 violent rain showers.
  { kind: 'storm', applies: (d) => d.code >= 95 || d.code === 82 },
  { kind: 'frost', applies: (d) => d.min <= 0 },
  { kind: 'heat', applies: (d) => d.max >= 30 },
  { kind: 'rain', applies: (d) => d.precipitationProbability >= 70 },
];

/** How many days, from today, a hint looks ahead. */
export const HINT_DAYS = 3;

/**
 * The one hint the weather widget shows, or null: the most important kind
 * that occurs in the next HINT_DAYS days, on the earliest day it occurs.
 * One hint only, so the widget does not turn into a list of warnings; the
 * official warnings (DWD) are shown separately.
 */
export function forecastHint(days: ForecastDay[]): ForecastHint | null {
  const near = days.slice(0, HINT_DAYS);
  for (const rule of hintRules) {
    const day = near.findIndex(rule.applies);
    const hit = near[day];
    if (hit) return { kind: rule.kind, day, date: hit.date };
  }
  return null;
}

/** A geocoding result. */
export interface Place {
  name: string;
  region: string;
  country: string;
  lat: number;
  lon: number;
}

/** Reads a stored widget configuration; returns null if no location is set. */
export function parseWeatherConfig(raw: Record<string, unknown>): WeatherConfig | null {
  const lat = raw['lat'];
  const lon = raw['lon'];
  if (typeof lat !== 'number' || typeof lon !== 'number') return null;
  const days = typeof raw['days'] === 'number' ? Math.max(0, Math.min(5, Math.round(raw['days']))) : 3;
  return {
    lat,
    lon,
    label: typeof raw['label'] === 'string' ? raw['label'] : '',
    days,
    warnings: raw['warnings'] !== false,
    pollenRegion: typeof raw['pollenRegion'] === 'number' ? Math.max(0, Math.round(raw['pollenRegion'])) : 0,
    pollenTypes: Array.isArray(raw['pollenTypes'])
      ? POLLEN_TYPES.filter((p) => (raw['pollenTypes'] as unknown[]).includes(p))
      : [],
    uvCity: typeof raw['uvCity'] === 'string' ? raw['uvCity'] : '',
  };
}

/**
 * The kinds of weather the icons draw (#508). Day and night differ only where
 * the sun or the moon is visible.
 */
export type WeatherIcon =
  | 'clear-day'
  | 'clear-night'
  | 'partly-day'
  | 'partly-night'
  | 'cloudy'
  | 'fog'
  | 'drizzle'
  | 'rain'
  | 'sleet'
  | 'snow'
  | 'thunder'
  | 'unknown';

/** Human readable label and icon for a WMO weather code. */
export interface Condition {
  label: string;
  icon: WeatherIcon;
}

const conditions: Record<number, Condition> = {
  0: { label: 'weather.cond.clear_sky', icon: 'clear-day' },
  1: { label: 'weather.cond.mainly_clear', icon: 'partly-day' },
  2: { label: 'weather.cond.partly_cloudy', icon: 'partly-day' },
  3: { label: 'weather.cond.overcast', icon: 'cloudy' },
  45: { label: 'weather.cond.fog', icon: 'fog' },
  48: { label: 'weather.cond.rime_fog', icon: 'fog' },
  51: { label: 'weather.cond.light_drizzle', icon: 'drizzle' },
  53: { label: 'weather.cond.drizzle', icon: 'drizzle' },
  55: { label: 'weather.cond.dense_drizzle', icon: 'drizzle' },
  56: { label: 'weather.cond.freezing_drizzle', icon: 'sleet' },
  57: { label: 'weather.cond.freezing_drizzle', icon: 'sleet' },
  61: { label: 'weather.cond.light_rain', icon: 'rain' },
  63: { label: 'weather.cond.rain', icon: 'rain' },
  65: { label: 'weather.cond.heavy_rain', icon: 'rain' },
  66: { label: 'weather.cond.freezing_rain', icon: 'sleet' },
  67: { label: 'weather.cond.freezing_rain', icon: 'sleet' },
  71: { label: 'weather.cond.light_snow', icon: 'snow' },
  73: { label: 'weather.cond.snow', icon: 'snow' },
  75: { label: 'weather.cond.heavy_snow', icon: 'snow' },
  77: { label: 'weather.cond.snow_grains', icon: 'snow' },
  80: { label: 'weather.cond.rain_showers', icon: 'rain' },
  81: { label: 'weather.cond.rain_showers', icon: 'rain' },
  82: { label: 'weather.cond.violent_showers', icon: 'thunder' },
  85: { label: 'weather.cond.snow_showers', icon: 'snow' },
  86: { label: 'weather.cond.snow_showers', icon: 'snow' },
  95: { label: 'weather.cond.thunderstorm', icon: 'thunder' },
  96: { label: 'weather.cond.thunderstorm_with_hail', icon: 'thunder' },
  99: { label: 'weather.cond.thunderstorm_with_hail', icon: 'thunder' },
};

/** WMO codes of freezing drizzle and freezing rain. */
const FREEZING_CODES: ReadonlySet<number> = new Set([56, 57, 66, 67]);
/** WMO codes of a clear and a mainly clear sky. */
const CLEAR_CODES: ReadonlySet<number> = new Set([0, 1]);

/** Whether a WMO code is freezing drizzle or freezing rain. */
export const isFreezing = (code: number): boolean => FREEZING_CODES.has(code);

/** WMO codes of snowfall; mirrors isSnow on the server. */
const SNOW_CODES: ReadonlySet<number> = new Set([71, 73, 75, 77, 85, 86]);

/** Whether a WMO code is snowfall. */
export const isSnow = (code: number): boolean => SNOW_CODES.has(code);

/** Whether a WMO code means a clear or mainly clear sky. */
export const isClearSky = (code: number): boolean => CLEAR_CODES.has(code);

/** Night versions of the icons that show the sun. */
const atNight: Partial<Record<WeatherIcon, WeatherIcon>> = {
  'clear-day': 'clear-night',
  'partly-day': 'partly-night',
};

/** Maps a WMO weather code to a label and icon; the moon instead of the sun at night. */
export function describe(code: number, isDay = true): Condition {
  const c = conditions[code] ?? { label: 'weather.cond.unknown', icon: 'unknown' };
  const label = t(c.label as MessageKey);
  return { label, icon: (!isDay && atNight[c.icon]) || c.icon };
}

/** Formats a place for display, e.g. "Oldenburg, Lower Saxony, Germany". */
export function placeLabel(p: Place): string {
  return [p.name, p.region, p.country]
    .filter((s) => s && s !== p.name)
    .reduce((a, s) => `${a}, ${s}`, p.name);
}

/** Severity of an official warning. */
export type WarningSeverity = 'minor' | 'moderate' | 'severe' | 'extreme';

/** An official weather warning. */
export interface WeatherWarning {
  id: string;
  event: string;
  headline: string;
  description: string;
  instruction: string;
  severity: WarningSeverity;
  onset: Date | null;
  expires: Date | null;
}

/** DWD warning colors per severity (levels 1–4). */
export const severityColors: Record<WarningSeverity, string> = {
  minor: '#ffeb3b',
  moderate: '#fb8c00',
  severe: '#e53935',
  extreme: '#880e4f',
};

/** Validity text such as "until Thu 17:00" or "from Fri 09:00". */
export function validity(w: Pick<WeatherWarning, 'onset' | 'expires'>, now: Date): string {
  const fmt = (d: Date) =>
    d.toLocaleString(intlLocale(), { weekday: 'short', hour: '2-digit', minute: '2-digit' });
  if (w.onset && w.onset > now) return t('weather.valid_from', { time: fmt(w.onset) });
  if (w.expires) return t('weather.valid_until', { time: fmt(w.expires) });
  return '';
}

/** Cache-busting key that changes every five minutes (radar refresh). */
export function radarKey(now: Date): number {
  return Math.floor(now.getTime() / 300_000);
}

/** The eight points of the compass rose. */
export type Compass = 'n' | 'ne' | 'e' | 'se' | 's' | 'sw' | 'w' | 'nw';

const COMPASS: readonly Compass[] = ['n', 'ne', 'e', 'se', 's', 'sw', 'w', 'nw'];

/**
 * The compass point a direction in degrees belongs to. Each point covers 45°
 * centred on itself, so north is [337.5°, 22.5°). Angles outside 0-360 wrap
 * around (-45 is north-west).
 */
export function compass(degrees: number): Compass {
  const normalised = ((degrees % 360) + 360) % 360;
  return COMPASS[Math.round(normalised / 45) % 8] ?? 'n';
}

import type { TonightSource } from '../../features/tonight';
import type { PollenLevel, TonightHealth, UVLevel } from '../../features/tonight/domain/outlook';
import {
  TONIGHT_DAYS,
  type TonightWarning,
  type TonightWeather,
} from '../../features/tonight/domain/tonight';
import {
  describe,
  type Forecast,
  type HealthReport,
  isClearSky,
  isDayAt,
  isFreezing,
  isSnow,
  parseWeatherConfig,
  validity,
} from '../../features/weather/domain/weather';
import type { WeatherUseCases } from '../../features/weather/usecase/weatherUseCases';
import { t } from '../../shared/i18n';

/**
 * Feeds the Tonight card from the weather feature, so it shares the forecast
 * requests of the weather widget instead of fetching on its own. Only this
 * file knows both features.
 */
export class WeatherTonightSource implements TonightSource {
  constructor(private readonly uc: WeatherUseCases) {}

  async weather(config: Record<string, unknown>): Promise<TonightWeather | null> {
    const cfg = parseWeatherConfig(config);
    if (!cfg) return null;
    return toTonight(await this.uc.forecast({ ...cfg, days: TONIGHT_DAYS }), cfg.label);
  }

  watch(config: Record<string, unknown>, onweather: (w: TonightWeather) => void): () => void {
    const cfg = parseWeatherConfig(config);
    if (!cfg) return () => {};
    return this.uc.watch({ ...cfg, days: TONIGHT_DAYS }, (f) => onweather(toTonight(f, cfg.label)));
  }

  async warnings(config: Record<string, unknown>): Promise<TonightWarning[]> {
    const cfg = parseWeatherConfig(config);
    if (!cfg) return [];
    const now = new Date();
    return (await this.uc.warnings(cfg)).map((w) => ({
      id: w.id,
      title: w.event || w.headline,
      validity: validity(w, now),
      severity: w.severity,
    }));
  }

  async health(config: Record<string, unknown>): Promise<TonightHealth> {
    const cfg = parseWeatherConfig(config);
    const report = cfg ? await this.uc.health(cfg) : null;
    return toHealth(report);
  }
}

const POLLEN_LEVELS: Partial<Record<string, PollenLevel>> = { moderate: 'moderate', high: 'high' };
const UV_LEVELS: Partial<Record<string, UVLevel>> = {
  high: 'high',
  very_high: 'very_high',
  extreme: 'extreme',
};

/** The pollen and UV index of the day after each feed's issue, keeping only what calls for attention. */
export function toHealth(report: HealthReport | null): TonightHealth {
  const pollen = (report?.pollen?.days ?? []).flatMap((d) => {
    const level = POLLEN_LEVELS[d.tomorrowBurden];
    return level ? [{ label: t(`weather.pollen_${d.type}`), level }] : [];
  });
  const uvLevel = report?.uv ? UV_LEVELS[report.uv.tomorrowLevel] : undefined;
  const uv = report?.uv && uvLevel ? { index: report.uv.tomorrow, level: uvLevel } : null;
  return {
    pollen,
    pollenIssued: report?.pollen?.updatedAt ?? null,
    uv,
    uvIssued: report?.uv?.updatedAt ?? null,
  };
}

function toTonight(f: Forecast, place: string): TonightWeather {
  const now = describe(f.code, isDayAt(f, new Date()));
  return {
    temperature: f.temperature,
    feelsLike: f.apparentTemperature,
    condition: now.label,
    icon: now.icon,
    place,
    timeZone: f.timeZone,
    hours: f.hours.map((h) => ({
      time: h.time,
      temperature: h.temperature,
      precipitationProbability: h.precipitationProbability,
      precipitation: h.precipitation,
      freezing: isFreezing(h.code),
      snow: isSnow(h.code),
      clear: isClearSky(h.code),
    })),
    days: f.days.map((d) => {
      const c = describe(d.code);
      return {
        date: d.date,
        icon: c.icon,
        label: c.label,
        max: d.max,
        min: d.min,
        rain: d.precipitationProbability,
        sunset: d.sunset,
      };
    }),
  };
}

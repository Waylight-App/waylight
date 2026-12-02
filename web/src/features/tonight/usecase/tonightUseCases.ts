import {
  emptyAgenda,
  type TonightAgenda,
  type TonightEvent,
  type TonightHealth,
  type TonightTodo,
} from '../domain/outlook';
import type { TonightWarning, TonightWeather } from '../domain/tonight';

/** Output port: where the card gets its weather; the composition root adapts the weather feature. */
export interface TonightSource {
  /** The current weather and the next days; null when the widget has no location yet. */
  weather(config: Record<string, unknown>): Promise<TonightWeather | null>;
  /** Active warnings at the widget's location. */
  warnings(config: Record<string, unknown>): Promise<TonightWarning[]>;
  /** Calls back with every newer observation, so the card agrees with the other weather displays; returns the stop function. */
  watch?(config: Record<string, unknown>, onweather: (w: TonightWeather) => void): () => void;
  /** Tomorrow's pollen and UV index at the widget's location, if set up in its settings. */
  health?(config: Record<string, unknown>): Promise<TonightHealth>;
}

/**
 * Output port: what the other features add to the outlook. Each method
 * resolves empty when its feature is switched off.
 */
export interface TonightAgendaSource {
  /** Timed appointments of today and tomorrow. */
  events(): Promise<TonightEvent[]>;
  /** Open to-dos with a due date. */
  todos(): Promise<TonightTodo[]>;
  /** Waste types collected tomorrow. */
  wasteTomorrow(): Promise<string[]>;
  /** Names of the services that are down. */
  servicesDown(): Promise<string[]>;
}

/** What one refresh of the card loads. */
export interface TonightSnapshot {
  /** Null without a location. */
  weather: TonightWeather | null;
  warnings: TonightWarning[];
}

/** Application logic of the Tonight card. */
export class TonightUseCases {
  constructor(
    private readonly source: TonightSource,
    private readonly agendaSource?: TonightAgendaSource,
  ) {}

  /**
   * Loads the weather and the warnings. Warnings are optional, so a failure
   * there leaves the card usable; a failing forecast is the caller's error.
   */
  async snapshot(config: Record<string, unknown>): Promise<TonightSnapshot> {
    const [weather, warnings] = await Promise.all([
      this.source.weather(config),
      this.source.warnings(config).catch((): TonightWarning[] => []),
    ]);
    return { weather, warnings: weather ? warnings : [] };
  }

  /**
   * Loads what the outlook needs besides the weather. Every part is optional:
   * a failing source leaves its part empty and the rest of the card intact.
   */
  async agenda(config: Record<string, unknown>): Promise<TonightAgenda> {
    const empty = emptyAgenda();
    const a = this.agendaSource;
    const quiet = <T>(p: Promise<T> | undefined, fallback: T): Promise<T> =>
      (p ?? Promise.resolve(fallback)).catch(() => fallback);
    const [events, todos, wasteTomorrow, servicesDown, health] = await Promise.all([
      quiet(a?.events(), empty.events),
      quiet(a?.todos(), empty.todos),
      quiet(a?.wasteTomorrow(), empty.wasteTomorrow),
      quiet(a?.servicesDown(), empty.servicesDown),
      quiet(this.source.health?.(config), empty.health),
    ]);
    return { events, todos, wasteTomorrow, servicesDown, health };
  }

  /** Follows newer observations of the card's place (#853). */
  watch(config: Record<string, unknown>, onweather: (w: TonightWeather) => void): () => void {
    return this.source.watch?.(config, onweather) ?? (() => {});
  }
}

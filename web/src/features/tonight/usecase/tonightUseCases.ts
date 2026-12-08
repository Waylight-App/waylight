import {
  emptyAgenda,
  type TonightAgenda,
  type TonightEvent,
  type TonightHealth,
  type TonightTodo,
  type TonightWaste,
} from '../domain/outlook';
import { showsAgenda, type TonightWarning, type TonightWeather } from '../domain/tonight';

/** Output port: where the card gets its weather; the composition root adapts the weather feature. */
export interface TonightSource {
  /** The current weather and the next days; null when the widget has no location yet. */
  weather(config: Record<string, unknown>): Promise<TonightWeather | null>;
  /** Active warnings at the widget's location. */
  warnings(config: Record<string, unknown>): Promise<TonightWarning[]>;
  /** Calls back with every newer observation, so the card agrees with the other weather displays; returns the stop function. */
  watch?(config: Record<string, unknown>, onweather: (w: TonightWeather) => void): () => void;
  /** The pollen and UV index at the widget's location, if set up in its settings. */
  health?(config: Record<string, unknown>): Promise<TonightHealth>;
}

/** What the other features add to the outlook; a part is empty when its feature is off. */
export interface TonightPlans {
  /** Whether the account could connect a calendar and has none. */
  calendarMissing: boolean;
  /** Appointments of today and the next days. */
  events: TonightEvent[];
  /** Open to-dos with a due date. */
  todos: TonightTodo[];
  /** Waste types with their next collection days. */
  waste: TonightWaste[];
  /** Names of the services that are down. */
  servicesDown: string[];
}

/** Output port: the server collects the plans in one request (#941). */
export interface TonightAgendaSource {
  plans(): Promise<TonightPlans>;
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
   * a failing source leaves its part empty and the rest of the card intact,
   * and a card with the agenda switched off does not ask for it.
   */
  async agenda(config: Record<string, unknown>): Promise<TonightAgenda> {
    const empty = emptyAgenda();
    const plans = showsAgenda(config) ? this.agendaSource?.plans() : undefined;
    const [p, health] = await Promise.all([
      (plans ?? Promise.resolve(empty)).catch(() => empty),
      (this.source.health?.(config) ?? Promise.resolve(empty.health)).catch(() => empty.health),
    ]);
    return {
      calendarMissing: p.calendarMissing,
      events: p.events,
      todos: p.todos,
      waste: p.waste,
      servicesDown: p.servicesDown,
      health,
    };
  }

  /** Follows newer observations of the card's place (#853). */
  watch(config: Record<string, unknown>, onweather: (w: TonightWeather) => void): () => void {
    return this.source.watch?.(config, onweather) ?? (() => {});
  }
}

import { TonightUseCases, type TonightAgendaSource } from '../../features/tonight';
import type { TonightEvent, TonightTodo, TonightWaste } from '../../features/tonight/domain/outlook';
import type { Container } from '../container';
import { WeatherTonightSource } from './weatherSource';

/** Today and tomorrow: what the outlook reads from the calendar. */
const AGENDA_DAYS = 2;

/** How long one module list serves the four sources of an agenda poll. */
const MODULES_TTL_MS = 60_000;

/** The calendar day (YYYY-MM-DD) of a local date. */
const localDay = (d: Date) =>
  `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;

/**
 * Feeds the outlook of the Tonight card from the calendar, to-dos, waste
 * collection and services features. Only this file knows them together; a
 * module that is switched off is not asked at all.
 */
export class ContainerAgendaSource implements TonightAgendaSource {
  private modules: { at: number; list: Promise<Set<string>> } | undefined;

  constructor(
    private readonly c: Container,
    private readonly clock: () => number = Date.now,
  ) {}

  /**
   * The module list depends on the signed-in account, which may change in
   * the same tab, so it is loaded again for every poll; the sources of one
   * poll share it.
   */
  private enabled(module: string): Promise<boolean> {
    const now = this.clock();
    if (!this.modules || now - this.modules.at >= MODULES_TTL_MS) {
      const list = this.c.enabledModules().then((m) => m.modules);
      list.catch(() => (this.modules = undefined));
      this.modules = { at: now, list };
    }
    return this.modules.list.then((m) => m.has(module));
  }

  async events(): Promise<TonightEvent[]> {
    if (!(await this.enabled('calendar'))) return [];
    const agenda = await this.c.calendar.events(AGENDA_DAYS);
    return agenda.events.filter((e) => !e.allDay).map((e) => ({ title: e.summary, start: e.start }));
  }

  async todos(): Promise<TonightTodo[]> {
    if (!(await this.enabled('todos'))) return [];
    const todos = await this.c.todos.list(false);
    return todos.filter((t) => !t.done && t.due !== '').map((t) => ({ title: t.title, due: t.due }));
  }

  async waste(): Promise<TonightWaste[]> {
    if (!(await this.enabled('waste'))) return [];
    const overview = await this.c.waste.upcoming();
    return overview.types.map((w) => ({ label: w.label, days: w.dates.map(localDay) }));
  }

  async servicesDown(): Promise<string[]> {
    if (!(await this.enabled('services'))) return [];
    const services = await this.c.services.list();
    return services.filter((s) => s.state === 'offline' && !s.example && !s.hidden).map((s) => s.name);
  }
}

const cache = new WeakMap<Container, TonightUseCases>();

/** The card's use cases over the container's features; one instance per container. */
export function tonightFor(c: Container): TonightUseCases {
  let uc = cache.get(c);
  if (!uc) {
    uc = new TonightUseCases(new WeatherTonightSource(c.weather), new ContainerAgendaSource(c));
    cache.set(c, uc);
  }
  return uc;
}

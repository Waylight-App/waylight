import { TonightUseCases, type TonightAgendaSource } from '../../features/tonight';
import type { TonightEvent, TonightTodo } from '../../features/tonight/domain/outlook';
import type { Container } from '../container';
import { WeatherTonightSource } from './weatherSource';

/** Today and tomorrow: what the outlook reads from the calendar. */
const AGENDA_DAYS = 2;

/**
 * Feeds the outlook of the Tonight card from the calendar, to-dos, waste
 * collection and services features. Only this file knows them together; a
 * module that is switched off is not asked at all.
 */
export class ContainerAgendaSource implements TonightAgendaSource {
  private modules: Promise<Set<string>> | undefined;

  constructor(private readonly c: Container) {}

  /** Loads the enabled modules once; a failed load is tried again next time. */
  private enabled(module: string): Promise<boolean> {
    this.modules ??= this.c.enabledModules().then(
      (m) => m.modules,
      (err: unknown) => {
        this.modules = undefined;
        throw err;
      },
    );
    return this.modules.then((m) => m.has(module));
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

  async wasteTomorrow(): Promise<string[]> {
    if (!(await this.enabled('waste'))) return [];
    const overview = await this.c.waste.upcoming();
    return overview.types.filter((w) => w.daysUntil === 1).map((w) => w.label);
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

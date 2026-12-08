import type { HttpClient } from '../../../../shared/api-client/http';
import type { AgendaDTO } from '../../../../shared/api-client/generated/weather';
import type { TonightAgendaSource, TonightPlans } from '../../usecase/tonightUseCases';

/** Midnight of a calendar day (YYYY-MM-DD) in the browser's zone. */
const localDate = (day: string) => new Date(`${day}T00:00:00`);

/** The outlook's agenda from GET /api/weather/tonight/agenda (#941). */
export class TonightAgendaApi implements TonightAgendaSource {
  constructor(private readonly http: HttpClient) {}

  async plans(): Promise<TonightPlans> {
    const dto = await this.http.get<AgendaDTO>('/api/weather/tonight/agenda');
    return {
      calendarMissing: dto.calendarMissing,
      events: dto.events.map((e) =>
        e.allDay
          ? {
              title: e.title,
              start: localDate(e.start),
              end: localDate(e.end),
              days: { from: e.start, until: e.end },
            }
          : { title: e.title, start: new Date(e.start), end: new Date(e.end) },
      ),
      todos: dto.todos.map((t) => ({ title: t.title, due: t.due })),
      waste: dto.collections.map((c) => ({ label: c.label, days: [...c.days] })),
      servicesDown: [...dto.servicesDown],
    };
  }
}

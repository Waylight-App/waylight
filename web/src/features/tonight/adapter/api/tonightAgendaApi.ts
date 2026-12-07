import type { HttpClient } from '../../../../shared/api-client/http';
import type { AgendaDTO } from '../../../../shared/api-client/generated/weather';
import type { TonightAgendaSource, TonightPlans } from '../../usecase/tonightUseCases';

/** The outlook's agenda from GET /api/weather/tonight/agenda (#941). */
export class TonightAgendaApi implements TonightAgendaSource {
  constructor(private readonly http: HttpClient) {}

  async plans(): Promise<TonightPlans> {
    const dto = await this.http.get<AgendaDTO>('/api/weather/tonight/agenda');
    return {
      events: dto.events.map((e) => ({ title: e.title, start: new Date(e.start) })),
      todos: dto.todos.map((t) => ({ title: t.title, due: t.due })),
      waste: dto.collections.map((c) => ({ label: c.label, days: [...c.days] })),
      servicesDown: [...dto.servicesDown],
    };
  }
}

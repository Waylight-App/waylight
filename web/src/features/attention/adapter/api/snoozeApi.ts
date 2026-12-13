import type { HttpClient } from '../../../../shared/api-client/http';
import type { SnoozeDTO } from '../../../../shared/api-client/generated/attention';
import type { Snooze } from '../../domain/snooze';
import type { SnoozeGateway } from '../../usecase/snoozeUseCases';

const toSnooze = (d: SnoozeDTO): Snooze => ({
  entryId: d.entryId,
  level: d.level,
  count: d.count,
  until: new Date(d.until),
});

/** SnoozeGateway backed by /api/attention/snoozes (#1104). */
export class SnoozeApi implements SnoozeGateway {
  constructor(private readonly http: HttpClient) {}

  async list(): Promise<Snooze[]> {
    return (await this.http.get<SnoozeDTO[]>('/api/attention/snoozes')).map(toSnooze);
  }

  async set(s: Snooze): Promise<void> {
    const body: SnoozeDTO = {
      entryId: s.entryId,
      level: s.level,
      count: s.count,
      until: s.until.toISOString(),
    };
    await this.http.put('/api/attention/snoozes', body);
  }
}
